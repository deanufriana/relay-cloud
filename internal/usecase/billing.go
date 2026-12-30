package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/midtrans"
	"tunaique-cloud/internal/repository"
)

type SnapProvider interface {
	Enabled() bool
	CreateSnapTransaction(ctx context.Context, req midtrans.SnapRequest) (midtrans.SnapResponse, error)
}

type CheckoutBillingInput struct {
	PlanCode   domain.BillingPlanCode
	Cycle      domain.BillingCycle
	ExtraSeats int
}

type MidtransWebhookInput struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionID     string `json:"transaction_id"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
}

type BillingConfigView struct {
	Enabled           bool   `json:"enabled"`
	ClientKey         string `json:"clientKey,omitempty"`
	IsProduction      bool   `json:"isProduction"`
	StarterMonthlyIDR int64  `json:"starterMonthlyIdr"`
	StarterAnnualIDR  int64  `json:"starterAnnualIdr"`
	ExtraSeatMonthIDR int64  `json:"extraSeatMonthIdr"`
	ExtraSeatYearIDR  int64  `json:"extraSeatYearIdr"`
	BranchMonthlyIDR  int64  `json:"branchMonthlyIdr"`
	BranchAnnualIDR   int64  `json:"branchAnnualIdr"`
}

type BillingOrderView struct {
	ID          uuid.UUID                 `json:"id"`
	OrderCode   string                    `json:"orderCode"`
	StoreID     uuid.UUID                 `json:"storeId"`
	PlanCode    domain.BillingPlanCode    `json:"planCode"`
	Cycle       domain.BillingCycle       `json:"cycle"`
	Months      int                       `json:"months"`
	DeviceSeats int                       `json:"deviceSeats"`
	AmountIDR   int64                     `json:"amountIdr"`
	Status      domain.BillingOrderStatus `json:"status"`
	Provider    string                    `json:"provider"`
	PaymentType string                    `json:"paymentType,omitempty"`
	SnapToken   string                    `json:"snapToken,omitempty"`
	PaymentURL  string                    `json:"paymentUrl,omitempty"`
	PaidAt      *time.Time                `json:"paidAt,omitempty"`
	CreatedAt   time.Time                 `json:"createdAt"`
}

type BillingUsecase interface {
	Config() BillingConfigView
	Checkout(ctx context.Context, actor domain.Actor, in CheckoutBillingInput) (BillingOrderView, error)
	ListOrders(ctx context.Context, actor domain.Actor, limit int) ([]BillingOrderView, error)
	HandleMidtransWebhook(ctx context.Context, in MidtransWebhookInput) error
}

type billingService struct {
	repos        repository.Repository
	tx           repository.TxManager
	snap         SnapProvider
	serverKey    string
	clientKey    string
	isProduction bool
	now          func() time.Time
}

func NewBillingService(
	repos repository.Repository,
	tx repository.TxManager,
	snap SnapProvider,
	serverKey, clientKey string,
	isProduction bool,
	now func() time.Time,
) BillingUsecase {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &billingService{
		repos:        repos,
		tx:           tx,
		snap:         snap,
		serverKey:    strings.TrimSpace(serverKey),
		clientKey:    strings.TrimSpace(clientKey),
		isProduction: isProduction,
		now:          now,
	}
}

func (s *billingService) Config() BillingConfigView {
	return BillingConfigView{
		Enabled:           s.snap != nil && s.snap.Enabled(),
		ClientKey:         s.clientKey,
		IsProduction:      s.isProduction,
		StarterMonthlyIDR: domain.StarterMonthlyIDR,
		StarterAnnualIDR:  domain.StarterAnnualIDR,
		ExtraSeatMonthIDR: domain.StarterExtraSeatMonth,
		ExtraSeatYearIDR:  domain.StarterExtraSeatAnnual,
		BranchMonthlyIDR:  domain.BranchMonthlyIDR,
		BranchAnnualIDR:   domain.BranchAnnualIDR,
	}
}

func (s *billingService) Checkout(ctx context.Context, actor domain.Actor, in CheckoutBillingInput) (BillingOrderView, error) {
	if actor.Role != domain.RoleOwner && !actor.IsSuperAdmin {
		return BillingOrderView{}, domain.ErrForbidden
	}
	if s.snap == nil || !s.snap.Enabled() {
		return BillingOrderView{}, domain.NewValidation("payment gateway is not configured",
			domain.FieldError{Field: "provider", Message: "midtrans server key is not configured"})
	}

	quote, err := domain.QuoteBilling(in.PlanCode, in.Cycle, in.ExtraSeats)
	if err != nil {
		return BillingOrderView{}, err
	}

	store, err := s.repos.Store.Get(ctx, actor.StoreID)
	if err != nil {
		return BillingOrderView{}, err
	}
	user, err := s.repos.User.Get(ctx, actor.UserID)
	if err != nil {
		return BillingOrderView{}, err
	}

	now := s.now()
	orderCode := generateOrderCode(now)
	order := domain.BillingOrder{
		ID:              uuid.New(),
		OrderCode:       orderCode,
		StoreID:         actor.StoreID,
		CreatedByUserID: actor.UserID,
		PlanCode:        quote.PlanCode,
		Cycle:           quote.Cycle,
		Months:          quote.Months,
		DeviceSeats:     quote.DeviceSeats,
		AmountIDR:       quote.AmountIDR,
		Status:          domain.BillingStatusPending,
		Provider:        "midtrans",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	order, err = s.repos.Billing.Create(ctx, order)
	if err != nil {
		return BillingOrderView{}, err
	}

	itemName := fmt.Sprintf("Tunaique %s (%d bln, %d terminal)", quote.PlanCode, quote.Months, quote.DeviceSeats)
	snapResp, err := s.snap.CreateSnapTransaction(ctx, midtrans.SnapRequest{
		OrderCode:     order.OrderCode,
		GrossAmount:   order.AmountIDR,
		ItemID:        string(quote.PlanCode) + "-" + string(quote.Cycle),
		ItemName:      itemName,
		CustomerName:  firstNonEmpty(user.FullName, store.Name),
		CustomerEmail: user.Email,
		CustomerPhone: firstNonEmpty(user.Phone, store.Phone),
	})
	if err != nil {
		_, _ = s.repos.Billing.UpdateStatus(ctx, order.OrderCode, domain.BillingStatusFailed, "", "")
		return BillingOrderView{}, fmt.Errorf("create payment transaction: %w", err)
	}

	order, err = s.repos.Billing.SetSnap(ctx, order.StoreID, order.ID, snapResp.Token, snapResp.RedirectURL)
	if err != nil {
		return BillingOrderView{}, err
	}
	return toBillingOrderView(order), nil
}

func (s *billingService) ListOrders(ctx context.Context, actor domain.Actor, limit int) ([]BillingOrderView, error) {
	if actor.Role != domain.RoleOwner && actor.Role != domain.RoleAdmin && !actor.IsSuperAdmin {
		return nil, domain.ErrForbidden
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	orders, err := s.repos.Billing.ListByStore(ctx, actor.StoreID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]BillingOrderView, 0, len(orders))
	for _, o := range orders {
		out = append(out, toBillingOrderView(o))
	}
	return out, nil
}

func (s *billingService) HandleMidtransWebhook(ctx context.Context, in MidtransWebhookInput) error {
	if in.OrderID == "" || in.StatusCode == "" || in.GrossAmount == "" {
		return domain.NewValidation("incomplete webhook payload",
			domain.FieldError{Field: "order_id", Message: "order_id, status_code, and gross_amount are required"})
	}
	if !midtrans.VerifySignature(in.OrderID, in.StatusCode, in.GrossAmount, s.serverKey, in.SignatureKey) {
		return domain.ErrUnauthenticated
	}

	paidAmount, err := parseMidtransGrossAmount(in.GrossAmount)
	if err != nil {
		return domain.NewValidation("invalid gross_amount",
			domain.FieldError{Field: "gross_amount", Message: err.Error()})
	}

	targetStatus := mapMidtransStatus(in.TransactionStatus, in.FraudStatus)
	now := s.now()

	return s.tx.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		order, err := repos.Billing.GetByCodeForUpdate(ctx, in.OrderID)
		if err != nil {
			return err
		}
		if order.AmountIDR != paidAmount {
			return domain.NewValidation("gross_amount mismatch",
				domain.FieldError{Field: "gross_amount", Message: "does not match order total"})
		}

		// Allow paid -> refunded transitions; keep paid -> paid and other retries idempotent.
		if order.Status == domain.BillingStatusPaid && targetStatus != domain.BillingStatusRefunded {
			return nil
		}

		if targetStatus != domain.BillingStatusPaid {
			if targetStatus == domain.BillingStatusPending {
				return nil
			}
			updated, err := repos.Billing.UpdateStatus(ctx, order.OrderCode, targetStatus, in.TransactionID, in.PaymentType)
			if errors.Is(err, domain.ErrNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			if targetStatus == domain.BillingStatusRefunded {
				// shortcut: license expiry/seats are adjusted manually by ops after verifying partial vs full refund.
				afterJSON, _ := json.Marshal(map[string]any{
					"orderCode":     updated.OrderCode,
					"amountIdr":     updated.AmountIDR,
					"paymentType":   updated.PaymentType,
					"transactionId": in.TransactionID,
					"txnStatus":     in.TransactionStatus,
				})
				return auditWith(ctx, repos, domain.Actor{
					StoreID: updated.StoreID,
					UserID:  updated.CreatedByUserID,
					Role:    domain.RoleOwner,
				}, "billing.refunded", updated.StoreID, "{}", string(afterJSON))
			}
			return nil
		}

		paidOrder, err := repos.Billing.MarkPaid(ctx, order.OrderCode, in.TransactionID, in.PaymentType, now)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil
			}
			return err
		}

		if err := extendStoreLicense(ctx, repos, paidOrder, now); err != nil {
			return err
		}
		afterJSON, _ := json.Marshal(map[string]any{
			"orderCode":   paidOrder.OrderCode,
			"amountIdr":   paidOrder.AmountIDR,
			"months":      paidOrder.Months,
			"deviceSeats": paidOrder.DeviceSeats,
			"paymentType": paidOrder.PaymentType,
		})
		return auditWith(ctx, repos, domain.Actor{
			StoreID: paidOrder.StoreID,
			UserID:  paidOrder.CreatedByUserID,
			Role:    domain.RoleOwner,
		}, "billing.paid", paidOrder.StoreID, "{}", string(afterJSON))
	})
}

func extendStoreLicense(ctx context.Context, repos repository.Repository, order domain.BillingOrder, now time.Time) error {
	base := now
	seats := order.DeviceSeats

	existing, err := repos.License.GetLiveForUpdate(ctx, order.StoreID)
	switch {
	case err == nil:
		// Preserve remaining paid days on early renewal of an online licence.
		if existing.Mode == domain.ModeOnline && existing.ExpiresAt != nil && existing.ExpiresAt.After(now) {
			base = *existing.ExpiresAt
		}
		if existing.DeviceSeats > seats {
			seats = existing.DeviceSeats
		}
		end := base.AddDate(0, order.Months, 0)
		_, err = repos.License.Renew(ctx, order.StoreID, domain.PlanStandard, domain.ModeOnline, seats, &end)
		return err
	case errors.Is(err, domain.ErrNotFound):
		end := base.AddDate(0, order.Months, 0)
		_, err = repos.License.Create(ctx, domain.License{
			ID:          uuid.New(),
			StoreID:     order.StoreID,
			Plan:        domain.PlanStandard,
			Mode:        domain.ModeOnline,
			DeviceSeats: seats,
			StartsAt:    now,
			ExpiresAt:   &end,
		})
		return err
	default:
		return err
	}
}

func mapMidtransStatus(txnStatus, fraudStatus string) domain.BillingOrderStatus {
	switch strings.ToLower(strings.TrimSpace(txnStatus)) {
	case "capture":
		if strings.ToLower(strings.TrimSpace(fraudStatus)) == "challenge" {
			return domain.BillingStatusPending
		}
		return domain.BillingStatusPaid
	case "settlement":
		return domain.BillingStatusPaid
	case "expire":
		return domain.BillingStatusExpired
	case "cancel", "deny", "failure":
		return domain.BillingStatusFailed
	case "refund", "partial_refund":
		return domain.BillingStatusRefunded
	default:
		return domain.BillingStatusPending
	}
}

func parseMidtransGrossAmount(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("must be a positive integer")
	}
	whole, frac, hasDot := strings.Cut(s, ".")
	if whole == "" {
		return 0, fmt.Errorf("must be a positive integer")
	}
	if hasDot {
		if frac == "" {
			return 0, fmt.Errorf("invalid decimal format")
		}
		for i := 0; i < len(frac); i++ {
			if frac[i] != '0' {
				return 0, fmt.Errorf("fractional rupiah is not allowed")
			}
		}
	}
	v, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("must be a positive integer")
	}
	return v, nil
}

func generateOrderCode(now time.Time) string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("TNQ-%s-%s", now.UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(b[:])))
}

func toBillingOrderView(o domain.BillingOrder) BillingOrderView {
	return BillingOrderView{
		ID:          o.ID,
		OrderCode:   o.OrderCode,
		StoreID:     o.StoreID,
		PlanCode:    o.PlanCode,
		Cycle:       o.Cycle,
		Months:      o.Months,
		DeviceSeats: o.DeviceSeats,
		AmountIDR:   o.AmountIDR,
		Status:      o.Status,
		Provider:    o.Provider,
		PaymentType: o.PaymentType,
		SnapToken:   o.SnapToken,
		PaymentURL:  o.PaymentURL,
		PaidAt:      o.PaidAt,
		CreatedAt:   o.CreatedAt,
	}
}
