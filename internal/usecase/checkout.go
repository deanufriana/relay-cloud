package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/pkg/invoice"
	"gitlab.com/pos-system3031735/server/internal/pkg/money"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// TxnUsecase covers §6.1, §6.2 and §9.7.
type TxnUsecase interface {
	Checkout(ctx context.Context, actor domain.Actor, idem *IdempotencyGuard, key string, in domain.CheckoutInput) (domain.CheckoutResult, error)
	Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Transaction, error)
	List(ctx context.Context, actor domain.Actor, f domain.TxnFilter) (domain.Page[domain.Transaction], error)
	// ExportTxnBytes renders the filtered ledger as a downloadable sheet (§9.7).
	ExportTxnBytes(ctx context.Context, actor domain.Actor, f domain.TxnFilter, format ExportFormat) ([]byte, string, error)
	Receipt(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Transaction, error)
	Void(ctx context.Context, actor domain.Actor, idem *IdempotencyGuard, key string, id uuid.UUID, reason string) (domain.Transaction, error)
	Refund(ctx context.Context, actor domain.Actor, idem *IdempotencyGuard, key string, in domain.RefundInput) (domain.Transaction, error)
}

type txnService struct {
	repos repository.Repository
}

// NewTxnService builds the usecase.
func NewTxnService(repos repository.Repository) *txnService { return &txnService{repos: repos} }

// Checkout records a sale. The client sends intent; every money figure is computed here
// (§6.1).
//
// The sequence is the PRD's, and each step exists for a reason:
//
//  1. Resolve the store, so tax, rounding and the invoice template come from settings
//  2. Validate the basket shape
//  3. Resolve business_date from the device clock, clamped (§6.5)
//  4. Hand TxnRepo.Checkout a PURE pricing function
//
// The sub-steps of 4 happen inside the repository's transaction, because that is the only
// way the product rows can stay locked while the money is computed:
//
//	4a. lock the products in ASCENDING id order (§5.5.3)
//	4b. check each product exists, is active, and has enough stock
//	4c. check any client-sent price still matches
//	4d. run the money pipeline
//
// Anything the pricing function needs from the database is read BEFORE it is handed over. A
// pricing function that issued its own queries would run them on a different connection,
// outside the transaction, and could block behind the very rows it is holding.
func (s *txnService) Checkout(
	ctx context.Context, actor domain.Actor, idem *IdempotencyGuard, key string, in domain.CheckoutInput,
) (domain.CheckoutResult, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.CheckoutResult{}, err
	}
	if !actor.Role.AtLeast(domain.RoleKasir) && !actor.IsSuperAdmin {
		return domain.CheckoutResult{}, domain.ErrForbidden
	}

	// 1. store settings drive the hot path.
	store, err := s.repos.Store.Get(ctx, actor.StoreID)
	if err != nil {
		return domain.CheckoutResult{}, err
	}

	// 2. basket shape.
	if err := validateBasket(in); err != nil {
		return domain.CheckoutResult{}, err
	}

	// 3. business_date. §6.5: derived from the DEVICE clock in the store timezone, clamped,
	//    so a sale taken offline on 3 Oct and synced on 8 Oct still counts for 3 Oct.
	businessDate, err := ResolveBusinessDate(store.Location(), in.ClientCreatedAt)
	if err != nil {
		return domain.CheckoutResult{}, err
	}

	// max_discount is a setting, so it is read here rather than inside the transaction.
	maxDiscount := s.maxDiscount(ctx, actor.StoreID)

	// The transaction id is minted here because the client may have chosen it: an offline
	// terminal's id is already the sync key (§7.2), so letting the client pick it means the
	// synced row and the offline row are the same row rather than two.
	txnID := uuid.Must(uuid.NewV7())
	if in.ClientID != nil {
		txnID = *in.ClientID
	}

	// The customer name is a SNAPSHOT (§5.4): editing the customer later must not rewrite a
	// receipt printed today. Walk-in sales have no customer row to snapshot from.
	const walkInName = "Pelanggan Umum"

	// §7.7: a replayed offline sale is applied even when it oversells. Refusing it would throw
	// away a real sale, the money changed hands at the counter hours or days earlier.
	//
	// offlineSync is the CLIENT's claim and cannot be verified here: the server has no way to
	// see whether the device was offline. So it is gated on a plausibility signal rather than
	// trusted bare, a genuine replay always carries the clock reading from when the sale
	// happened, while a live sale on a connected till has no reason to send one, and every
	// honoured oversell is written to the row (is_synced_offline + sync_warning) for the owner
	// to review. Offline, prevention is not available; visibility is. When /sync/push lands the
	// server sets this from the operation type instead of believing the client.
	offlineSync := in.OfflineSync && in.ClientCreatedAt != nil

	// Everything the pricing step needs, captured before the transaction opens. §6.1 reads
	// the store's tax, rounding and discount cap from settings rather than from the client.
	planIn := planInput{
		Items:           in.Items,
		StoreID:         actor.StoreID,
		CashierID:       actor.UserID,
		CashierName:     s.cashierName(ctx, actor),
		CustomerID:      in.CustomerID,
		CustomerName:    walkInName,
		DeviceID:        in.DeviceID,
		TxnID:           txnID,
		BusinessDate:    businessDate,
		ClientCreatedAt: in.ClientCreatedAt,
		DiscountType:    in.DiscountType,
		DiscountValue:   in.DiscountValue,
		PaymentMethod:   in.PaymentMethod,
		PaidAmount:      in.PaidAmount,
		Note:            in.Note,
		TaxRateBP:       store.TaxRateBP,
		RoundingStep:    store.PriceRounding,
		MaxDiscount:     maxDiscount,
		OfflineSync:     offlineSync,
	}

	// 4. the pure pricing function: locked products in, the complete sale shape out.
	price := func(locked []repository.LockedProduct) (repository.CheckoutPlan, error) {
		return buildCheckoutPlan(planIn, locked)
	}

	created, err := s.repos.Txn.Checkout(ctx, repository.CheckoutInput{
		StoreID:      actor.StoreID,
		Items:        requestedLines(in.Items),
		Price:        price,
		PeriodKey:    invoice.PeriodKey(store.InvoiceFormat, businessDate),
		Prefix:       invoice.DefaultPrefix,
		Format:       store.InvoiceFormat,
		SeqWidth:     store.InvoiceSeqWidth,
		BusinessDate: businessDate,
	})
	if err != nil {
		return domain.CheckoutResult{}, err
	}

	// The figures reported back are read off the committed row, not off the plan. The row is
	// the truth; if the two ever disagreed, reporting the row is the honest choice.
	return domain.CheckoutResult{
		Transaction: created,
		Pricing: domain.Pricing{
			Subtotal:       created.Subtotal,
			DiscountAmount: created.DiscountAmount,
			AfterDiscount:  created.Subtotal - created.DiscountAmount,
			TaxAmount:      created.TaxAmount,
			Total:          created.Total,
			PaidAmount:     created.PaidAmount,
			ChangeAmount:   created.ChangeAmount,
		},
	}, nil
}

// requestedLines converts the domain basket to the repository's request shape. Only the
// product ids and quantities are carried across: the price is re-validated against the locked
// row, and the money is computed from that.
func requestedLines(items []domain.CheckoutItem) []repository.RequestedLine {
	out := make([]repository.RequestedLine, 0, len(items))
	for _, item := range items {
		out = append(out, repository.RequestedLine{
			ProductID: item.ProductID,
			Qty:       item.Qty,
			Price:     item.Price,
		})
	}
	return out
}

func (s *txnService) Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Transaction, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Transaction{}, err
	}
	txn, err := s.repos.Txn.Get(ctx, actor.StoreID, id)
	if err != nil {
		return domain.Transaction{}, err
	}
	adjustments, err := s.repos.Txn.Adjustments(ctx, actor.StoreID, id)
	if err != nil {
		return domain.Transaction{}, err
	}
	txn.Adjustments = adjustments
	return txn, nil
}

// Receipt is the same read as Get; it exists so §9.7 can grow its own shape without
// changing the transaction endpoint's contract.
func (s *txnService) Receipt(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Transaction, error) {
	return s.Get(ctx, actor, id)
}

func (s *txnService) List(ctx context.Context, actor domain.Actor, f domain.TxnFilter) (domain.Page[domain.Transaction], error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Page[domain.Transaction]{}, err
	}
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return domain.Page[domain.Transaction]{}, domain.NewValidation("invalid range",
			domain.FieldError{Field: "from", Message: "must not be after to"})
	}
	return s.repos.Txn.List(ctx, actor.StoreID, f)
}

// Void cancels a sale. Allowed only for `paid`, and only by owner/admin or by the original
// cashier within the same business day (§6.2).
func (s *txnService) Void(
	ctx context.Context, actor domain.Actor, idem *IdempotencyGuard, key string, id uuid.UUID, reason string,
) (domain.Transaction, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Transaction{}, err
	}

	store, err := s.repos.Store.Get(ctx, actor.StoreID)
	if err != nil {
		return domain.Transaction{}, err
	}
	txn, err := s.repos.Txn.Get(ctx, actor.StoreID, id)
	if err != nil {
		return domain.Transaction{}, err
	}
	if !txn.Voidable() {
		return domain.Transaction{}, &domain.StateConflictError{
			Message: "transaksi hanya dapat dibatalkan saat statusnya paid",
			Current: txn.Status,
		}
	}
	if !s.canVoid(ctx, actor, store, txn) {
		return domain.Transaction{}, domain.ErrForbidden
	}

	return s.repos.Txn.Void(ctx, domain.VoidInput{
		StoreID: actor.StoreID,
		TxnID:   id,
		Actor:   actor,
		Reason:  reason,
	})
}

// canVoid implements the §6.2 permission: owner/admin always, or the original cashier within
// the same business day.
func (s *txnService) canVoid(ctx context.Context, actor domain.Actor, store domain.Store, txn domain.Transaction) bool {
	if actor.Role.AtLeast(domain.RoleAdmin) || actor.IsSuperAdmin {
		return true
	}
	if txn.CashierID != actor.UserID {
		return false
	}
	// "Same business day" is evaluated in the store's timezone, not the server's.
	return SameBusinessDay(txn.BusinessDate, StoreToday(store.Location()), store.Location())
}

// Refund returns all or part of a sale. Idempotent per item: refunded_qty is tracked on the
// line, so refunding the same quantity twice is refused rather than double-refunded.
func (s *txnService) Refund(
	ctx context.Context, actor domain.Actor, idem *IdempotencyGuard, key string, in domain.RefundInput,
) (domain.Transaction, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Transaction{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.Transaction{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Reason) == "" {
		return domain.Transaction{}, domain.NewValidation("reason is required",
			domain.FieldError{Field: "reason", Message: "a refund must say why"})
	}

	store, err := s.repos.Store.Get(ctx, actor.StoreID)
	if err != nil {
		return domain.Transaction{}, err
	}
	// §6.2: the refund posts to TODAY, and the original row keeps its own business_date.
	in.BusinessDate = StoreToday(store.Location())
	in.StoreID = actor.StoreID
	in.Actor = actor

	return s.repos.Txn.Refund(ctx, in)
}

// maxDiscount reads settings.tax.max_discount, which is a RUPIAH cap (§5.4). A missing or
// unparseable value means "no cap", which is the documented default.
func (s *txnService) maxDiscount(ctx context.Context, storeID uuid.UUID) int64 {
	raw, err := s.repos.Setting.Get(ctx, storeID, domain.SettingGroupTax, "max_discount")
	if err != nil {
		return 0
	}
	var value *int64
	if err := jsonUnmarshal(raw, &value); err != nil {
		return 0
	}
	if value == nil {
		return 0
	}
	return *value
}

// translateMoneyError maps the pure pricing errors onto the §8.3 contract.
func translateMoneyError(err error) error {
	switch {
	case errors.Is(err, money.ErrPaymentShort):
		return domain.ErrInsufficientPayment
	case errors.Is(err, money.ErrDiscountTooLarge):
		return domain.ErrMaxDiscount
	case errors.Is(err, money.ErrBadDiscount), errors.Is(err, money.ErrBadPaymentMethod):
		return domain.NewValidation("invalid checkout", domain.FieldError{
			Field: "discountType", Message: err.Error(),
		})
	default:
		return err
	}
}

// validateBasket rejects a malformed basket before anything is locked.
func validateBasket(in domain.CheckoutInput) error {
	var fields []domain.FieldError
	if len(in.Items) == 0 {
		fields = append(fields, domain.FieldError{Field: "items", Message: "at least one item is required"})
	}
	if len(in.Items) > 200 {
		fields = append(fields, domain.FieldError{Field: "items", Message: "at most 200 items per sale"})
	}
	seen := map[uuid.UUID]bool{}
	for i, item := range in.Items {
		if item.ProductID == uuid.Nil {
			fields = append(fields, domain.FieldError{
				Field: fmt.Sprintf("items[%d].productId", i), Message: "is required",
			})
			continue
		}
		if item.Qty <= 0 {
			fields = append(fields, domain.FieldError{
				Field: fmt.Sprintf("items[%d].qty", i), Message: "must be >= 1",
			})
		}
		if item.Qty > 100_000 {
			fields = append(fields, domain.FieldError{
				Field: fmt.Sprintf("items[%d].qty", i), Message: "is unrealistically large",
			})
		}
		if item.Price != nil && *item.Price < 0 {
			fields = append(fields, domain.FieldError{
				Field: fmt.Sprintf("items[%d].price", i), Message: "must be >= 0",
			})
		}
		if seen[item.ProductID] {
			// Merging silently would change line totals and confuse the receipt; the client
			// should send one line per product.
			fields = append(fields, domain.FieldError{
				Field:   fmt.Sprintf("items[%d].productId", i),
				Message: "appears more than once; merge the quantities",
			})
		}
		seen[item.ProductID] = true
	}
	if in.PaymentMethod != domain.PaymentCash && in.PaymentMethod != domain.PaymentQRIS {
		fields = append(fields, domain.FieldError{
			Field: "paymentMethod", Message: "must be cash or qris",
		})
	}
	if in.DiscountValue < 0 {
		fields = append(fields, domain.FieldError{Field: "discountValue", Message: "must be >= 0"})
	}
	if in.PaidAmount < 0 {
		fields = append(fields, domain.FieldError{Field: "paidAmount", Message: "must be >= 0"})
	}
	if len(fields) > 0 {
		return domain.NewValidation("invalid checkout", fields...)
	}
	return nil
}

func normaliseDiscountType(s string) string {
	if s == "" {
		return string(money.DiscountPercent)
	}
	return s
}

// cashierName returns the cashier display name for the snapshot. The JWT carries only
// the role, so it falls back to reading the user row; a missing name degrades to empty
// rather than failing a sale over cosmetics.
func (s *txnService) cashierName(ctx context.Context, actor domain.Actor) string {
	if name := actor.FullName(); name != "" {
		return name
	}
	if u, err := s.repos.User.Get(ctx, actor.UserID); err == nil {
		return u.FullName
	}
	return ""
}

func jsonUnmarshal(raw []byte, target any) error { return json.Unmarshal(raw, target) }

// uuidLess compares two UUIDs byte-wise, i.e. the ascending order §5.5.3 mandates.
func uuidLess(a, b uuid.UUID) bool {
	for i := 0; i < 16; i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
