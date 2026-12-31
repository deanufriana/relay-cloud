package usecase

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/pkg/invoice"
	"tunaique-cloud/internal/pkg/money"
	"tunaique-cloud/internal/repository"
)

// TxnUsecase covers §6.1, §6.2 and §9.7.
type TxnUsecase interface {
	Checkout(ctx context.Context, actor domain.Actor, in domain.CheckoutInput) (domain.CheckoutResult, error)
	Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Transaction, error)
	List(ctx context.Context, actor domain.Actor, f domain.TxnFilter) (domain.Page[domain.Transaction], error)
	// ExportTxnBytes renders the filtered ledger as a downloadable sheet (§9.7).
	ExportTxnBytes(ctx context.Context, actor domain.Actor, f domain.TxnFilter) ([]byte, string, error)
	Receipt(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Transaction, error)
	Void(ctx context.Context, actor domain.Actor, id uuid.UUID, reason string) (domain.Transaction, error)
	Refund(ctx context.Context, actor domain.Actor, in domain.RefundInput) (domain.Transaction, error)
}

type txnService struct {
	repos repository.Repository
}

func NewTxnService(repos repository.Repository) *txnService { return &txnService{repos: repos} }

// Checkout computes all money server-side (§6.1) via a pure pricing callback run inside
// TxnRepo.Checkout's transaction after rows are locked in ascending id order (§5.5.3).
// Read any extra DB state before constructing the callback.
func (s *txnService) Checkout(
	ctx context.Context, actor domain.Actor, in domain.CheckoutInput,
) (domain.CheckoutResult, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.CheckoutResult{}, err
	}
	if !actor.Role.AtLeast(domain.RoleKasir) && !actor.IsSuperAdmin {
		return domain.CheckoutResult{}, domain.ErrForbidden
	}

	store, err := s.repos.Store.Get(ctx, actor.StoreID)
	if err != nil {
		return domain.CheckoutResult{}, err
	}

	if err := validateBasket(in); err != nil {
		return domain.CheckoutResult{}, err
	}

	// §6.5: derive business_date from device clock in store timezone.
	businessDate, err := ResolveBusinessDate(store.Location(), in.ClientCreatedAt)
	if err != nil {
		return domain.CheckoutResult{}, err
	}

	maxDiscount := s.maxDiscount(ctx, actor.StoreID)

	// Allow client-chosen UUIDv7 so offline rows share the same sync key (§7.2).
	txnID := uuid.NewV7()
	if in.ClientID != nil {
		txnID = *in.ClientID
	}

	const walkInName = "Pelanggan Umum"

	// §7.7: allow replayed offline oversells only when accompanied by ClientCreatedAt.
	offlineSync := in.OfflineSync && in.ClientCreatedAt != nil

	// §7.3: honour a client-supplied invoice number only on offline replay and only when
	// its shape matches the store's template (trailing sequence digits + skeleton match).
	var clientInvoiceNo string
	if offlineSync {
		if trimmed := strings.TrimSpace(in.InvoiceNo); trimmed != "" {
			prefix, digits := invoice.SplitTrailingDigits(trimmed)
			if digits == "" || invoice.CollapseShape(prefix) != invoice.Skeleton(store.InvoiceFormat) {
				return domain.CheckoutResult{}, domain.NewValidation("invalid invoiceNo for store format",
					domain.FieldError{Field: "invoiceNo", Message: "does not match store invoice format"})
			}
			clientInvoiceNo = trimmed
		}
	}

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
		InvoiceNo:    clientInvoiceNo,
	})
	if err != nil {
		return domain.CheckoutResult{}, err
	}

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

// Void cancels a paid sale (owner/admin, or original cashier on same business day, §6.2).
func (s *txnService) Void(
	ctx context.Context, actor domain.Actor, id uuid.UUID, reason string,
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
	ctx context.Context, actor domain.Actor, in domain.RefundInput,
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
	// §6.2: refunds post to today in the store timezone; original row stays unchanged.
	in.BusinessDate = StoreToday(store.Location())
	in.StoreID = actor.StoreID
	in.Actor = actor
	in.ActorName = s.cashierName(ctx, actor)

	return s.repos.Txn.Refund(ctx, in)
}

// maxDiscount reads settings.tax.max_discount (IDR cap, §5.4); 0 means no cap.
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
	case errors.Is(err, money.ErrTooLarge):
		return domain.NewValidation("invalid checkout", domain.FieldError{
			Field: "items", Message: "amount is unrealistically large",
		})
	default:
		return err
	}
}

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
		if item.ProductID == uuid.Nil() {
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
	return cmp.Or(s, string(money.DiscountPercent))
}

// cashierName falls back to the user row because the JWT omits the display name.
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

// uuidLess compares UUIDs byte-wise (ascending lock order, §5.5.3).
func uuidLess(a, b uuid.UUID) bool {
	for i := range 16 {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
