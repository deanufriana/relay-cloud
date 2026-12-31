package usecase

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/midtrans"
	"tunaique-cloud/internal/repository"
)

type fakeSnap struct {
	enabled bool
	status  midtrans.StatusResponse
	statErr error
}

func (f fakeSnap) Enabled() bool { return f.enabled }
func (f fakeSnap) CreateSnapTransaction(_ context.Context, _ midtrans.SnapRequest) (midtrans.SnapResponse, error) {
	return midtrans.SnapResponse{Token: "tok", RedirectURL: "https://pay.test/tok"}, nil
}
func (f fakeSnap) GetTransactionStatus(_ context.Context, _ string) (midtrans.StatusResponse, error) {
	return f.status, f.statErr
}

type fakeBillingRepo struct {
	repository.BillingRepo
	orders map[string]domain.BillingOrder
}

func (f *fakeBillingRepo) GetByCodeForUpdate(_ context.Context, orderCode string) (domain.BillingOrder, error) {
	o, ok := f.orders[orderCode]
	if !ok {
		return domain.BillingOrder{}, domain.ErrNotFound
	}
	return o, nil
}

func (f *fakeBillingRepo) MarkPaid(_ context.Context, orderCode, providerRef, paymentType string, paidAt time.Time) (domain.BillingOrder, error) {
	o, ok := f.orders[orderCode]
	if !ok || o.Status == domain.BillingStatusPaid {
		return domain.BillingOrder{}, domain.ErrNotFound
	}
	o.Status = domain.BillingStatusPaid
	o.ProviderRef = providerRef
	o.PaymentType = paymentType
	o.PaidAt = &paidAt
	f.orders[orderCode] = o
	return o, nil
}

func (f *fakeBillingRepo) UpdateStatus(_ context.Context, orderCode string, status domain.BillingOrderStatus, providerRef, paymentType string) (domain.BillingOrder, error) {
	o, ok := f.orders[orderCode]
	if !ok || (o.Status == domain.BillingStatusPaid && status != domain.BillingStatusRefunded) {
		return domain.BillingOrder{}, domain.ErrNotFound
	}
	o.Status = status
	if providerRef != "" {
		o.ProviderRef = providerRef
	}
	if paymentType != "" {
		o.PaymentType = paymentType
	}
	f.orders[orderCode] = o
	return o, nil
}

type fakeLicenseRepo struct {
	repository.LicenseRepo
	lic      *domain.License
	renewCnt int
}

func (f *fakeLicenseRepo) GetLiveForUpdate(_ context.Context, _ uuid.UUID) (domain.License, error) {
	if f.lic == nil {
		return domain.License{}, domain.ErrNotFound
	}
	return *f.lic, nil
}

func (f *fakeLicenseRepo) Renew(_ context.Context, storeID uuid.UUID, plan domain.Plan, mode domain.LicenseMode, seats int, expiresAt *time.Time) (domain.License, error) {
	f.renewCnt++
	l := domain.License{
		StoreID:     storeID,
		Plan:        plan,
		Mode:        mode,
		DeviceSeats: seats,
		ExpiresAt:   expiresAt,
	}
	f.lic = &l
	return l, nil
}

func (f *fakeLicenseRepo) Create(_ context.Context, l domain.License) (domain.License, error) {
	f.renewCnt++
	cp := l
	f.lic = &cp
	return l, nil
}

type fakeBillingAuditRepo struct {
	repository.AuditRepo
	actions []string
}

func (f *fakeBillingAuditRepo) Create(_ context.Context, e repository.AuditEntry) error {
	f.actions = append(f.actions, e.Action)
	return nil
}

type fakeBillingTxManager struct {
	repos repository.Repository
}

func (f fakeBillingTxManager) InTx(ctx context.Context, fn func(ctx context.Context, repos repository.Repository) error) error {
	return fn(ctx, f.repos)
}

func signMidtrans(orderID, statusCode, grossAmount, serverKey string) string {
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	return hex.EncodeToString(sum[:])
}

func TestMapMidtransStatus(t *testing.T) {
	cases := []struct {
		txn   string
		fraud string
		want  domain.BillingOrderStatus
	}{
		{"settlement", "", domain.BillingStatusPaid},
		{"capture", "accept", domain.BillingStatusPaid},
		{"capture", "challenge", domain.BillingStatusPending},
		{"pending", "", domain.BillingStatusPending},
		{"expire", "", domain.BillingStatusExpired},
		{"cancel", "", domain.BillingStatusFailed},
		{"deny", "", domain.BillingStatusFailed},
		{"refund", "", domain.BillingStatusRefunded},
	}
	for _, tc := range cases {
		if got := mapMidtransStatus(tc.txn, tc.fraud); got != tc.want {
			t.Errorf("mapMidtransStatus(%q, %q) = %q, want %q", tc.txn, tc.fraud, got, tc.want)
		}
	}
}

func TestParseMidtransGrossAmount(t *testing.T) {
	if got, err := parseMidtransGrossAmount("99000.00"); err != nil || got != 99000 {
		t.Fatalf("got (%d, %v), want (99000, nil)", got, err)
	}
	if got, err := parseMidtransGrossAmount("2490000"); err != nil || got != 2490000 {
		t.Fatalf("got (%d, %v), want (2490000, nil)", got, err)
	}
	if _, err := parseMidtransGrossAmount("99000.50"); err == nil {
		t.Fatal("expected fractional rupiah to fail")
	}
	if _, err := parseMidtransGrossAmount("-100"); err == nil {
		t.Fatal("expected negative amount to fail")
	}
}

func TestQuoteBilling(t *testing.T) {
	q, err := domain.QuoteBilling(domain.BillingPlanStarter, domain.BillingCycleMonthly, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.AmountIDR != 158_000 || q.Months != 1 || q.DeviceSeats != 3 {
		t.Fatalf("unexpected quote: %+v", q)
	}

	q, err = domain.QuoteBilling(domain.BillingPlanBranch, domain.BillingCycleAnnual, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.AmountIDR != 2_490_000 || q.Months != 12 || q.DeviceSeats != 5 {
		t.Fatalf("unexpected quote: %+v", q)
	}

	if _, err := domain.QuoteBilling("unknown", domain.BillingCycleMonthly, 0); err == nil {
		t.Fatal("expected invalid planCode error")
	}
	if _, err := domain.QuoteBilling(domain.BillingPlanStarter, "weekly", 0); err == nil {
		t.Fatal("expected invalid cycle error")
	}

	custom := domain.BillingPricing{
		StarterMonthlyIDR: 120_000,
		ExtraSeatMonthIDR: 50_000,
	}
	q, err = domain.QuoteBillingWithPricing(custom, domain.BillingPlanStarter, domain.BillingCycleMonthly, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.AmountIDR != 220_000 || q.DeviceSeats != 4 {
		t.Fatalf("unexpected custom quote: %+v", q)
	}
}

func TestBillingCheckoutRejectsNonOwner(t *testing.T) {
	svc := NewBillingService(repository.Repository{}, fakeBillingTxManager{}, fakeSnap{enabled: true}, "secret", "client", false, domain.DefaultBillingPricing(), nil)
	_, err := svc.Checkout(t.Context(), domain.Actor{
		StoreID: uuid.New(),
		UserID:  uuid.New(),
		Role:    domain.RoleAdmin,
	}, CheckoutBillingInput{
		PlanCode: domain.BillingPlanStarter,
		Cycle:    domain.BillingCycleMonthly,
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestHandleMidtransWebhookFlows(t *testing.T) {
	const serverKey = "SB-Mid-server-secret"
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	existingExpiry := now.AddDate(0, 0, 10)
	storeID := uuid.New()
	orderCode := "TNQ-20261230-TEST0001"

	billingRepo := &fakeBillingRepo{orders: map[string]domain.BillingOrder{
		orderCode: {
			ID:              uuid.New(),
			OrderCode:       orderCode,
			StoreID:         storeID,
			CreatedByUserID: uuid.New(),
			PlanCode:        domain.BillingPlanStarter,
			Cycle:           domain.BillingCycleMonthly,
			Months:          1,
			DeviceSeats:     2,
			AmountIDR:       99_000,
			Status:          domain.BillingStatusPending,
		},
	}}
	licRepo := &fakeLicenseRepo{lic: &domain.License{
		StoreID:     storeID,
		Plan:        domain.PlanStandard,
		Mode:        domain.ModeOnline,
		DeviceSeats: 2,
		ExpiresAt:   &existingExpiry,
	}}
	auditRepo := &fakeBillingAuditRepo{}
	repos := repository.Repository{Billing: billingRepo, License: licRepo, Audit: auditRepo}
	svc := NewBillingService(repos, fakeBillingTxManager{repos: repos}, fakeSnap{enabled: true}, serverKey, "client", false, domain.DefaultBillingPricing(), func() time.Time { return now })

	// 1. Bad signature rejected.
	err := svc.HandleMidtransWebhook(t.Context(), MidtransWebhookInput{
		OrderID: orderCode, StatusCode: "200", GrossAmount: "99000.00",
		SignatureKey: "bad", TransactionStatus: "settlement",
	})
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("expected ErrUnauthenticated for bad signature, got %v", err)
	}

	// 2. Amount mismatch rejected.
	err = svc.HandleMidtransWebhook(t.Context(), MidtransWebhookInput{
		OrderID: orderCode, StatusCode: "200", GrossAmount: "1000.00",
		SignatureKey: signMidtrans(orderCode, "200", "1000.00", serverKey), TransactionStatus: "settlement",
	})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for amount mismatch, got %v", err)
	}

	// 3. Valid settlement extends from existing online expiry (early renewal keeps remaining 10 days).
	paidInput := MidtransWebhookInput{
		OrderID: orderCode, StatusCode: "200", GrossAmount: "99000.00",
		SignatureKey:      signMidtrans(orderCode, "200", "99000.00", serverKey),
		TransactionID:     "tx-1",
		TransactionStatus: "settlement",
		PaymentType:       "qris",
	}
	if err := svc.HandleMidtransWebhook(t.Context(), paidInput); err != nil {
		t.Fatalf("expected settlement to succeed, got %v", err)
	}
	wantExpiry := existingExpiry.AddDate(0, 1, 0)
	if licRepo.lic == nil || licRepo.lic.ExpiresAt == nil || !licRepo.lic.ExpiresAt.Equal(wantExpiry) {
		t.Fatalf("expected expiry %v, got %+v", wantExpiry, licRepo.lic)
	}
	if licRepo.renewCnt != 1 || billingRepo.orders[orderCode].Status != domain.BillingStatusPaid {
		t.Fatalf("unexpected state after settlement: renewCnt=%d status=%s", licRepo.renewCnt, billingRepo.orders[orderCode].Status)
	}

	// 4. Duplicate settlement retry is idempotent (must NOT double-extend).
	if err := svc.HandleMidtransWebhook(t.Context(), paidInput); err != nil {
		t.Fatalf("expected duplicate settlement to return nil, got %v", err)
	}
	if licRepo.renewCnt != 1 || !licRepo.lic.ExpiresAt.Equal(wantExpiry) {
		t.Fatalf("duplicate settlement extended licence: renewCnt=%d expiry=%v", licRepo.renewCnt, licRepo.lic.ExpiresAt)
	}

	// 5. Refund webhook updates paid -> refunded.
	err = svc.HandleMidtransWebhook(t.Context(), MidtransWebhookInput{
		OrderID: orderCode, StatusCode: "200", GrossAmount: "99000.00",
		SignatureKey:      signMidtrans(orderCode, "200", "99000.00", serverKey),
		TransactionID:     "tx-1",
		TransactionStatus: "refund",
		PaymentType:       "qris",
	})
	if err != nil {
		t.Fatalf("expected refund webhook to succeed, got %v", err)
	}
	if billingRepo.orders[orderCode].Status != domain.BillingStatusRefunded {
		t.Fatalf("expected order status refunded, got %s", billingRepo.orders[orderCode].Status)
	}
	if !slices.Contains(auditRepo.actions, "billing.refunded") {
		t.Fatalf("expected billing.refunded audit action, got %v", auditRepo.actions)
	}
}

func TestSyncOrderStatusFlows(t *testing.T) {
	now := time.Date(2026, 12, 31, 8, 0, 0, 0, time.UTC)
	storeID := uuid.New()
	otherStoreID := uuid.New()
	orderCode := "TNQ-20261231-SYNC0001"
	owner := domain.Actor{StoreID: storeID, UserID: uuid.New(), Role: domain.RoleOwner}

	newFixture := func(snap SnapProvider) (BillingUsecase, *fakeBillingRepo, *fakeLicenseRepo) {
		bRepo := &fakeBillingRepo{orders: map[string]domain.BillingOrder{
			orderCode: {
				ID:              uuid.New(),
				OrderCode:       orderCode,
				StoreID:         storeID,
				CreatedByUserID: owner.UserID,
				PlanCode:        domain.BillingPlanStarter,
				Cycle:           domain.BillingCycleMonthly,
				Months:          1,
				DeviceSeats:     2,
				AmountIDR:       99_000,
				Status:          domain.BillingStatusPending,
			},
		}}
		lRepo := &fakeLicenseRepo{}
		aRepo := &fakeBillingAuditRepo{}
		repos := repository.Repository{Billing: bRepo, License: lRepo, Audit: aRepo}
		svc := NewBillingService(repos, fakeBillingTxManager{repos: repos}, snap, "secret", "client", false, domain.DefaultBillingPricing(), func() time.Time { return now })
		return svc, bRepo, lRepo
	}

	t.Run("cross-store returns ErrNotFound", func(t *testing.T) {
		svc, _, _ := newFixture(fakeSnap{enabled: true})
		_, err := svc.SyncOrderStatus(t.Context(), domain.Actor{StoreID: otherStoreID, UserID: uuid.New(), Role: domain.RoleOwner}, orderCode)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("disabled gateway returns current order without failing", func(t *testing.T) {
		svc, _, lRepo := newFixture(nil)
		got, err := svc.SyncOrderStatus(t.Context(), owner, orderCode)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Status != domain.BillingStatusPending || lRepo.renewCnt != 0 {
			t.Fatalf("expected untouched pending order, got status=%s renewCnt=%d", got.Status, lRepo.renewCnt)
		}
	})

	t.Run("midtrans 404 keeps order pending", func(t *testing.T) {
		svc, _, lRepo := newFixture(fakeSnap{enabled: true, statErr: errors.New("midtrans status returned 404: Transaction doesn't exist")})
		got, err := svc.SyncOrderStatus(t.Context(), owner, orderCode)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Status != domain.BillingStatusPending || lRepo.renewCnt != 0 {
			t.Fatalf("expected pending order on 404, got status=%s renewCnt=%d", got.Status, lRepo.renewCnt)
		}
	})

	t.Run("settled status marks paid and activates license", func(t *testing.T) {
		svc, bRepo, lRepo := newFixture(fakeSnap{
			enabled: true,
			status: midtrans.StatusResponse{
				OrderID:           orderCode,
				StatusCode:        "200",
				GrossAmount:       "99000.00",
				TransactionID:     "tx-sync-1",
				TransactionStatus: "settlement",
				PaymentType:       "qris",
			},
		})
		got, err := svc.SyncOrderStatus(t.Context(), owner, orderCode)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Status != domain.BillingStatusPaid || bRepo.orders[orderCode].Status != domain.BillingStatusPaid {
			t.Fatalf("expected paid status, got view=%s stored=%s", got.Status, bRepo.orders[orderCode].Status)
		}
		wantExpiry := now.AddDate(0, 1, 0)
		if lRepo.renewCnt != 1 || lRepo.lic == nil || lRepo.lic.ExpiresAt == nil || !lRepo.lic.ExpiresAt.Equal(wantExpiry) {
			t.Fatalf("expected licence activated until %v, got renewCnt=%d lic=%+v", wantExpiry, lRepo.renewCnt, lRepo.lic)
		}
	})
}
