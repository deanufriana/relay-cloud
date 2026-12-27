package usecase

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type fakeSettingsStoreRepo struct {
	repository.StoreRepo
	store     domain.Store
	samples   []string
	sampleErr error
	updated   bool
}

func (f *fakeSettingsStoreRepo) Get(_ context.Context, _ uuid.UUID) (domain.Store, error) {
	return f.store, nil
}

func (f *fakeSettingsStoreRepo) SampleInvoiceNos(_ context.Context, _ uuid.UUID, _ int) ([]string, error) {
	if f.sampleErr != nil {
		return nil, f.sampleErr
	}
	return f.samples, nil
}

func (f *fakeSettingsStoreRepo) Update(_ context.Context, _ uuid.UUID, p repository.StorePatch) (domain.Store, error) {
	f.updated = true
	if p.Timezone != nil {
		f.store.Timezone = *p.Timezone
	}
	if p.InvoiceFormat != nil {
		f.store.InvoiceFormat = *p.InvoiceFormat
	}
	return f.store, nil
}

type fakeSettingsRepo struct {
	repository.SettingRepo
}

func (f *fakeSettingsRepo) ListGroup(_ context.Context, _ uuid.UUID, _ string) ([]repository.SettingRow, error) {
	return nil, nil
}

func (f *fakeSettingsRepo) UpsertMany(_ context.Context, _ uuid.UUID, _ []repository.SettingRow) error {
	return nil
}

type fakeSettingsTx struct {
	repos  repository.Repository
	called bool
}

func (t *fakeSettingsTx) InTx(ctx context.Context, fn func(ctx context.Context, repos repository.Repository) error) error {
	t.called = true
	return fn(ctx, t.repos)
}

func newSettingsTestService(store domain.Store, samples []string, sampleErr error) (*settingsService, *fakeSettingsStoreRepo, *fakeSettingsTx) {
	storeRepo := &fakeSettingsStoreRepo{store: store, samples: samples, sampleErr: sampleErr}
	repos := repository.Repository{
		Store:   storeRepo,
		Setting: &fakeSettingsRepo{},
	}
	txm := &fakeSettingsTx{repos: repos}
	return NewSettingsService(repos, txm), storeRepo, txm
}

func settingsOwnerActor(storeID uuid.UUID) domain.Actor {
	return domain.Actor{
		UserID:       uuid.NewV7(),
		StoreID:      storeID,
		Role:         domain.RoleOwner,
		IsSuperAdmin: true,
	}
}

func TestSettingsUpdateRejectsUnknownTimezone(t *testing.T) {
	storeID := uuid.NewV7()
	svc, _, txm := newSettingsTestService(domain.Store{
		ID:            storeID,
		Timezone:      "Asia/Jakarta",
		InvoiceFormat: "INV-{YYYYMMDD}-{seq:4}",
	}, nil, domain.ErrNotFound)

	tz := "Mars/Olympus"
	_, err := svc.Update(context.Background(), settingsOwnerActor(storeID), SettingsPatch{
		Timezone: &tz,
	})
	vErr, ok := errors.AsType[*domain.ValidationError](err)
	if !ok {
		t.Fatalf("expected *domain.ValidationError, got %T (%v)", err, err)
	}
	if len(vErr.Fields) == 0 || vErr.Fields[0].Field != "timezone" {
		t.Fatalf("expected field error on timezone, got %+v", vErr.Fields)
	}
	if txm.called {
		t.Fatal("expected InTx not to be called on invalid timezone")
	}
}

func TestSettingsUpdateRejectsInvalidInvoiceFormat(t *testing.T) {
	storeID := uuid.NewV7()
	svc, _, txm := newSettingsTestService(domain.Store{
		ID:            storeID,
		Timezone:      "Asia/Jakarta",
		InvoiceFormat: "INV-{YYYYMMDD}-{seq:4}",
	}, nil, domain.ErrNotFound)

	badFormat := "INV-{YYYYMMDD}"
	_, err := svc.Update(context.Background(), settingsOwnerActor(storeID), SettingsPatch{
		InvoiceFormat: &badFormat,
	})
	vErr, ok := errors.AsType[*domain.ValidationError](err)
	if !ok {
		t.Fatalf("expected *domain.ValidationError, got %T (%v)", err, err)
	}
	if len(vErr.Fields) == 0 || vErr.Fields[0].Field != "invoiceFormat" {
		t.Fatalf("expected field error on invoiceFormat, got %+v", vErr.Fields)
	}
	if txm.called {
		t.Fatal("expected InTx not to be called on invalid invoiceFormat")
	}
}

func TestSettingsUpdateRejectsIncompatibleInvoiceFormat(t *testing.T) {
	storeID := uuid.NewV7()
	svc, _, txm := newSettingsTestService(domain.Store{
		ID:            storeID,
		Timezone:      "Asia/Jakarta",
		InvoiceFormat: "INV-{YYYYMMDD}-{seq:4}",
	}, []string{"INV-20261020-0001"}, nil)

	newFormat := "POS-{YYYYMMDD}-{seq:4}"
	_, err := svc.Update(context.Background(), settingsOwnerActor(storeID), SettingsPatch{
		InvoiceFormat: &newFormat,
	})
	if _, ok := errors.AsType[*domain.InvoiceFormatError](err); !ok {
		t.Fatalf("expected *domain.InvoiceFormatError, got %T (%v)", err, err)
	}
	if txm.called {
		t.Fatal("expected InTx not to be called on incompatible invoiceFormat")
	}
}

func TestSettingsUpdateAllowsCompatibleOrUnusedInvoiceFormat(t *testing.T) {
	tests := []struct {
		name      string
		current   string
		next      string
		samples   []string
		sampleErr error
	}{
		{
			name:      "no issued invoices",
			current:   "INV-{YYYYMMDD}-{seq:4}",
			next:      "POS-{YYYYMMDD}-{seq:4}",
			sampleErr: domain.ErrNotFound,
		},
		{
			name:    "format unchanged",
			current: "INV-{YYYYMMDD}-{seq:4}",
			next:    "INV-{YYYYMMDD}-{seq:4}",
			samples: []string{"INV-20261020-0001"},
		},
		{
			name:    "same skeleton shape",
			current: "INV-{YYYYMMDD}-{seq:4}",
			next:    "INV-{YY}{MM}{DD}-{seq:5}",
			samples: []string{"INV-20261020-0001"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			storeID := uuid.NewV7()
			svc, _, txm := newSettingsTestService(domain.Store{
				ID:            storeID,
				Timezone:      "Asia/Jakarta",
				InvoiceFormat: tc.current,
			}, tc.samples, tc.sampleErr)

			next := tc.next
			view, err := svc.Update(context.Background(), settingsOwnerActor(storeID), SettingsPatch{
				InvoiceFormat: &next,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !txm.called {
				t.Fatal("expected InTx to be called")
			}
			if view.Store.InvoiceFormat != tc.next {
				t.Fatalf("InvoiceFormat = %q, want %q", view.Store.InvoiceFormat, tc.next)
			}
		})
	}
}
