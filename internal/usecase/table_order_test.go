package usecase

import (
	"context"
	"errors"
	"testing"
	"time"
	"unicode/utf8"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

func TestCanTransitionTableOrder(t *testing.T) {
	cases := []struct {
		from string
		to   string
		want bool
	}{
		{domain.TableOrderPending, domain.TableOrderConfirmed, true},
		{domain.TableOrderPending, domain.TableOrderPaid, true},
		{domain.TableOrderPending, domain.TableOrderCancelled, true},
		{domain.TableOrderPending, domain.TableOrderReady, false},
		{domain.TableOrderConfirmed, domain.TableOrderReady, true},
		{domain.TableOrderConfirmed, domain.TableOrderPaid, true},
		{domain.TableOrderReady, domain.TableOrderPaid, true},
		{domain.TableOrderPaid, domain.TableOrderCancelled, false},
		{domain.TableOrderCancelled, domain.TableOrderPending, false},
	}
	for _, tc := range cases {
		if got := domain.CanTransitionTableOrder(tc.from, tc.to); got != tc.want {
			t.Errorf("CanTransitionTableOrder(%q, %q) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestValidateStoreSlug(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"Kopi-Senja", "kopi-senja"},
		{"abc", "abc"},
		{"toko123", "toko123"},
	}
	for _, tc := range valid {
		got, err := validateStoreSlug(tc.in)
		if err != nil {
			t.Errorf("validateStoreSlug(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("validateStoreSlug(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	invalid := []string{"ab", "-abc", "abc-", "kopi_senja", "www", "api", "app", "m", "kopi senja"}
	for _, in := range invalid {
		if _, err := validateStoreSlug(in); err == nil {
			t.Errorf("validateStoreSlug(%q) expected error, got nil", in)
		}
	}
}

func TestTruncateRunesPreservesUTF8(t *testing.T) {
	in := "Es Kopi ☕☕☕ Less Sugar"
	got := truncateRunes(in, 10)
	if !utf8.ValidString(got) {
		t.Fatalf("truncateRunes produced invalid UTF-8: %q", got)
	}
	if len([]rune(got)) != 10 {
		t.Fatalf("len(runes) = %d, want 10", len([]rune(got)))
	}
}

type stubTableOrderRepo struct {
	repository.TableOrderRepo
	order        domain.TableOrder
	gotExpected  string
	updateErr    error
	createdOrder domain.TableOrder
}

func (s *stubTableOrderRepo) Get(_ context.Context, _, _ uuid.UUID) (domain.TableOrder, error) {
	return s.order, nil
}

func (s *stubTableOrderRepo) UpdateStatus(_ context.Context, _, _ uuid.UUID, expectedStatus, status string, _ *uuid.UUID) (domain.TableOrder, error) {
	s.gotExpected = expectedStatus
	if s.updateErr != nil {
		return domain.TableOrder{}, s.updateErr
	}
	out := s.order
	out.Status = status
	return out, nil
}

func (s *stubTableOrderRepo) CountSince(_ context.Context, _ uuid.UUID, _ time.Time) (int64, error) {
	return 0, nil
}

func (s *stubTableOrderRepo) Create(_ context.Context, o domain.TableOrder) (domain.TableOrder, error) {
	s.createdOrder = o
	return o, nil
}

type stubDiningTableRepo struct {
	repository.DiningTableRepo
	table domain.DiningTable
}

func (s *stubDiningTableRepo) GetByToken(_ context.Context, _ string) (domain.DiningTable, error) {
	return s.table, nil
}

type stubTableOrderSettingRepo struct {
	repository.SettingRepo
}

func (s *stubTableOrderSettingRepo) Get(_ context.Context, _ uuid.UUID, _, _ string) ([]byte, error) {
	return []byte(`true`), nil
}

type stubTableOrderStoreRepo struct {
	repository.StoreRepo
	store domain.Store
}

func (s *stubTableOrderStoreRepo) Get(_ context.Context, _ uuid.UUID) (domain.Store, error) {
	return s.store, nil
}

type stubBatchProductRepo struct {
	repository.ProductRepo
	products  map[uuid.UUID]domain.Product
	lastIDs   []uuid.UUID
	callCount int
}

func (s *stubBatchProductRepo) GetByIDs(_ context.Context, _ uuid.UUID, ids []uuid.UUID) ([]domain.Product, error) {
	s.callCount++
	s.lastIDs = append([]uuid.UUID(nil), ids...)
	out := make([]domain.Product, 0, len(ids))
	for _, id := range ids {
		if p, ok := s.products[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func TestTableOrderUpdateStatusConcurrentConflict(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	storeID := uuid.NewV7()
	orderID := uuid.NewV7()
	exp := now.AddDate(0, 1, 0)

	orderRepo := &stubTableOrderRepo{
		order:     domain.TableOrder{ID: orderID, StoreID: storeID, Status: domain.TableOrderPending},
		updateErr: domain.ErrNotFound,
	}
	repos := repository.Repository{
		TableOrder: orderRepo,
		License: &fakeLicenseRepo{lic: &domain.License{
			StoreID: storeID, Plan: domain.PlanStandard, Mode: domain.ModeOnline,
			StartsAt: now.AddDate(0, -1, 0), ExpiresAt: &exp,
		}},
	}
	svc := &tableOrderService{repos: repos, broker: NewTableOrderEventBroker(), now: func() time.Time { return now }}
	actor := domain.Actor{UserID: uuid.NewV7(), StoreID: storeID, Role: domain.RoleKasir}

	_, err := svc.UpdateOrderStatus(t.Context(), actor, orderID, domain.TableOrderConfirmed, nil)
	if !errors.Is(err, domain.ErrStateConflict) {
		t.Fatalf("got err %v, want ErrStateConflict", err)
	}
	if orderRepo.gotExpected != domain.TableOrderPending {
		t.Fatalf("expectedStatus = %q, want %q", orderRepo.gotExpected, domain.TableOrderPending)
	}
}

func TestTableOrderCreatePublicOrderBatchesProducts(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	storeID := uuid.NewV7()
	tableID := uuid.NewV7()
	prodID := uuid.NewV7()
	missingID := uuid.NewV7()
	exp := now.AddDate(0, 1, 0)

	orderRepo := &stubTableOrderRepo{}
	prodRepo := &stubBatchProductRepo{
		products: map[uuid.UUID]domain.Product{
			prodID: {ID: prodID, StoreID: storeID, Code: "KOP-1", Name: "Kopi", SellPrice: 20_000, Stock: 5, IsActive: true},
		},
	}
	repos := repository.Repository{
		TableOrder:  orderRepo,
		DiningTable: &stubDiningTableRepo{table: domain.DiningTable{ID: tableID, StoreID: storeID, Label: "Meja 1", IsActive: true}},
		Product:     prodRepo,
		Setting:     &stubTableOrderSettingRepo{},
		Store:       &stubTableOrderStoreRepo{store: domain.Store{ID: storeID, Timezone: "Asia/Jakarta"}},
		License: &fakeLicenseRepo{lic: &domain.License{
			StoreID: storeID, Plan: domain.PlanStandard, Mode: domain.ModeOnline,
			StartsAt: now.AddDate(0, -1, 0), ExpiresAt: &exp,
		}},
	}
	svc := &tableOrderService{
		repos:  repos,
		tx:     fakeBillingTxManager{repos: repos},
		broker: NewTableOrderEventBroker(),
		now:    func() time.Time { return now },
	}

	// Duplicate product lines should trigger a single deduplicated GetByIDs call and sum quantities.
	order, err := svc.CreatePublicOrder(t.Context(), "tok-1", PublicOrderInput{
		CustomerName: "Budi",
		Items: []PublicOrderItemInput{
			{ProductID: prodID, Qty: 2, Note: "less ice"},
			{ProductID: prodID, Qty: 1, Note: "hot"},
		},
	})
	if err != nil {
		t.Fatalf("CreatePublicOrder failed: %v", err)
	}
	if prodRepo.callCount != 1 || len(prodRepo.lastIDs) != 1 || prodRepo.lastIDs[0] != prodID {
		t.Fatalf("GetByIDs calls=%d ids=%v, want 1 call with [%s]", prodRepo.callCount, prodRepo.lastIDs, prodID)
	}
	if order.Subtotal != 60_000 || len(order.Items) != 2 {
		t.Fatalf("order subtotal=%d items=%d, want 60000 and 2", order.Subtotal, len(order.Items))
	}

	// Missing product ID should fail with ErrNotFound.
	_, err = svc.CreatePublicOrder(t.Context(), "tok-1", PublicOrderInput{
		Items: []PublicOrderItemInput{{ProductID: missingID, Qty: 1}},
	})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing product got err %v, want ErrNotFound", err)
	}
}
