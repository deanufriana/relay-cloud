package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type fakeDeviceRepo struct {
	byKey map[string]domain.Device
	calls int
}

func (f *fakeDeviceRepo) key(storeID uuid.UUID, name string) string {
	return storeID.String() + ":" + strings.ToLower(name)
}

func (f *fakeDeviceRepo) GetByName(_ context.Context, storeID uuid.UUID, name string) (domain.Device, error) {
	if d, ok := f.byKey[f.key(storeID, name)]; ok {
		return d, nil
	}
	return domain.Device{}, domain.ErrNotFound
}

func (f *fakeDeviceRepo) Get(_ context.Context, storeID, id uuid.UUID) (domain.Device, error) {
	for _, d := range f.byKey {
		if d.StoreID == storeID && d.ID == id {
			return d, nil
		}
	}
	return domain.Device{}, domain.ErrNotFound
}

func (f *fakeDeviceRepo) Create(_ context.Context, d domain.Device) (domain.Device, error) {
	f.calls++
	if f.byKey == nil {
		f.byKey = map[string]domain.Device{}
	}
	f.byKey[f.key(d.StoreID, d.Name)] = d
	return d, nil
}

func (f *fakeDeviceRepo) Upsert(_ context.Context, d domain.Device) (domain.Device, error) {
	f.calls++
	if f.byKey == nil {
		f.byKey = map[string]domain.Device{}
	}
	k := f.key(d.StoreID, d.Name)
	if existing, ok := f.byKey[k]; ok {
		existing.Platform = d.Platform
		existing.AppVersion = d.AppVersion
		f.byKey[k] = existing
		return existing, nil
	}
	f.byKey[k] = d
	return d, nil
}

func (f *fakeDeviceRepo) Update(_ context.Context, storeID, id uuid.UUID, p repository.DevicePatch) (domain.Device, error) {
	for k, d := range f.byKey {
		if d.StoreID == storeID && d.ID == id {
			if p.Name != nil {
				newKey := f.key(storeID, *p.Name)
				if newKey != k {
					if _, exists := f.byKey[newKey]; exists {
						return domain.Device{}, domain.ErrDuplicate
					}
					delete(f.byKey, k)
					k = newKey
				}
				d.Name = *p.Name
			}
			if p.Platform != nil {
				d.Platform = *p.Platform
			}
			if p.AppVersion != nil {
				d.AppVersion = *p.AppVersion
			}
			f.byKey[k] = d
			return d, nil
		}
	}
	return domain.Device{}, domain.ErrNotFound
}

func (f *fakeDeviceRepo) List(_ context.Context, storeID uuid.UUID) ([]domain.Device, error) {
	var out []domain.Device
	for _, d := range f.byKey {
		if d.StoreID == storeID {
			out = append(out, d)
		}
	}
	return out, nil
}

type fakeDeviceTokenRepo struct {
	revoked []uuid.UUID
	created []repository.OfflineCredential
}

func (f *fakeDeviceTokenRepo) CreateRefreshToken(context.Context, repository.RefreshToken) error {
	return nil
}

func (f *fakeDeviceTokenRepo) GetRefreshTokenByHash(context.Context, string) (repository.RefreshToken, error) {
	return repository.RefreshToken{}, domain.ErrNotFound
}

func (f *fakeDeviceTokenRepo) RevokeRefreshToken(context.Context, uuid.UUID) error {
	return nil
}

func (f *fakeDeviceTokenRepo) RevokeRefreshTokensForDevice(_ context.Context, deviceID uuid.UUID) error {
	f.revoked = append(f.revoked, deviceID)
	return nil
}

func (f *fakeDeviceTokenRepo) RevokeOtherRefreshTokens(context.Context, uuid.UUID, *uuid.UUID) error {
	return nil
}

func (f *fakeDeviceTokenRepo) DeleteExpiredRefreshTokens(context.Context) (int64, error) {
	return 0, nil
}

func (f *fakeDeviceTokenRepo) CreateOfflineCredential(_ context.Context, c repository.OfflineCredential) error {
	f.created = append(f.created, c)
	return nil
}

func (f *fakeDeviceTokenRepo) GetOfflineCredentialByHash(context.Context, string) (repository.OfflineCredential, error) {
	return repository.OfflineCredential{}, domain.ErrNotFound
}

func (f *fakeDeviceTokenRepo) RevokeOfflineCredentialsForDevice(_ context.Context, deviceID uuid.UUID) error {
	f.revoked = append(f.revoked, deviceID)
	return nil
}

func (f *fakeDeviceTokenRepo) TouchOfflineCredential(context.Context, uuid.UUID) error {
	return nil
}

type fakeAuditRepo struct {
	entries []repository.AuditEntry
}

func (f *fakeAuditRepo) Create(_ context.Context, e repository.AuditEntry) error {
	f.entries = append(f.entries, e)
	return nil
}

func (f *fakeAuditRepo) List(context.Context, uuid.UUID, repository.AuditFilter) ([]repository.AuditEntry, error) {
	return nil, nil
}

type fakeTxManager struct {
	repos repository.Repository
}

func (f *fakeTxManager) InTx(ctx context.Context, fn func(context.Context, repository.Repository) error) error {
	return fn(ctx, f.repos)
}

func TestDeviceServiceRegister(t *testing.T) {
	ctx := t.Context()
	storeID := uuid.NewV7()
	actor := domain.Actor{StoreID: storeID, UserID: uuid.NewV7(), Role: domain.RoleKasir}
	fixedNow := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

	devs := &fakeDeviceRepo{}
	tokens := &fakeDeviceTokenRepo{}
	audits := &fakeAuditRepo{}
	repos := repository.Repository{Device: devs, Token: tokens, Audit: audits}
	svc := NewDeviceService(repos, &fakeTxManager{repos: repos}, 365*24*time.Hour)
	svc.now = func() time.Time { return fixedNow }

	// First registration creates the device, defaults platform to "web", revokes prior creds, hashes token, and audits.
	reg1, err := svc.Register(ctx, actor, RegisterDeviceInput{Name: "  Kasir 1  ", AppVersion: "1.0.0"})
	if err != nil {
		t.Fatalf("first Register error: %v", err)
	}
	if reg1.OfflineCredential == "" {
		t.Fatal("expected non-empty offline credential")
	}
	if want := fixedNow.Add(365 * 24 * time.Hour); !reg1.OfflineExpiresAt.Equal(want) {
		t.Errorf("OfflineExpiresAt = %v, want %v", reg1.OfflineExpiresAt, want)
	}
	if len(tokens.revoked) != 1 || tokens.revoked[0] != reg1.DeviceID {
		t.Errorf("revoked = %v, want [%s]", tokens.revoked, reg1.DeviceID)
	}
	if len(tokens.created) != 1 {
		t.Fatalf("created credentials = %d, want 1", len(tokens.created))
	}
	if tokens.created[0].TokenHash != HashToken(reg1.OfflineCredential) {
		t.Error("stored token hash does not match SHA-256 of returned credential")
	}
	if tokens.created[0].TokenHash == reg1.OfflineCredential {
		t.Error("raw credential must never be stored")
	}
	if len(audits.entries) != 1 || audits.entries[0].Action != "device.register" {
		t.Errorf("expected 1 device.register audit entry, got %+v", audits.entries)
	}

	// Re-registering with different case reuses the same device ID and rotates the credential.
	reg2, err := svc.Register(ctx, actor, RegisterDeviceInput{Name: "kasir 1", Platform: "desktop", AppVersion: "1.1.0"})
	if err != nil {
		t.Fatalf("second Register error: %v", err)
	}
	if reg2.DeviceID != reg1.DeviceID {
		t.Errorf("DeviceID changed on re-register: %s -> %s", reg1.DeviceID, reg2.DeviceID)
	}
	if reg2.OfflineCredential == reg1.OfflineCredential {
		t.Error("expected rotated offline credential on re-register")
	}
	if len(tokens.revoked) != 2 || tokens.revoked[1] != reg1.DeviceID {
		t.Errorf("expected second revoke for %s, got %v", reg1.DeviceID, tokens.revoked)
	}

	// Validation errors.
	for _, tc := range []struct {
		name string
		in   RegisterDeviceInput
	}{
		{"empty name", RegisterDeviceInput{Name: "   "}},
		{"name too long", RegisterDeviceInput{Name: strings.Repeat("a", 101)}},
		{"bad platform", RegisterDeviceInput{Name: "Kasir 2", Platform: "smartfridge"}},
	} {
		if _, err := svc.Register(ctx, actor, tc.in); !errors.Is(err, domain.ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", tc.name, err)
		}
	}
}

func TestDeviceServiceRegisterWithDeviceID(t *testing.T) {
	ctx := t.Context()
	storeID := uuid.NewV7()
	actor := domain.Actor{StoreID: storeID, UserID: uuid.NewV7(), Role: domain.RoleKasir}

	devs := &fakeDeviceRepo{byKey: map[string]domain.Device{}}
	tokens := &fakeDeviceTokenRepo{}
	audits := &fakeAuditRepo{}
	repos := repository.Repository{Device: devs, Token: tokens, Audit: audits}
	svc := NewDeviceService(repos, &fakeTxManager{repos: repos}, 365*24*time.Hour)

	// Simulate the ghost row created by POST /auth/login.
	loginID := uuid.NewV7()
	devs.byKey[devs.key(storeID, "Device "+loginID.String()[:8])] = domain.Device{
		ID:       loginID,
		StoreID:  storeID,
		Name:     "Device " + loginID.String()[:8],
		Platform: "web",
	}

	// Registering with that same deviceId updates the row in place instead of minting a second UUID.
	regExisting, err := svc.Register(ctx, actor, RegisterDeviceInput{
		DeviceID:   &loginID,
		Name:       "Kasir Desktop - ABCD",
		Platform:   "desktop",
		AppVersion: "1.2.0",
	})
	if err != nil {
		t.Fatalf("Register existing deviceId error: %v", err)
	}
	if regExisting.DeviceID != loginID {
		t.Errorf("DeviceID = %s, want %s", regExisting.DeviceID, loginID)
	}
	if len(devs.byKey) != 1 {
		t.Fatalf("devices count = %d, want 1 (updated in place)", len(devs.byKey))
	}
	got, err := devs.Get(ctx, storeID, loginID)
	if err != nil {
		t.Fatalf("Get updated device error: %v", err)
	}
	if got.Name != "Kasir Desktop - ABCD" || got.Platform != "desktop" || got.AppVersion != "1.2.0" {
		t.Errorf("updated device = %+v, want name=Kasir Desktop - ABCD platform=desktop appVersion=1.2.0", got)
	}

	// Registering with a brand-new deviceId creates it with that ID.
	newID := uuid.NewV7()
	regNew, err := svc.Register(ctx, actor, RegisterDeviceInput{
		DeviceID:   &newID,
		Name:       "Kasir Desktop - EFGH",
		Platform:   "desktop",
		AppVersion: "1.2.0",
	})
	if err != nil {
		t.Fatalf("Register new deviceId error: %v", err)
	}
	if regNew.DeviceID != newID {
		t.Errorf("DeviceID = %s, want %s", regNew.DeviceID, newID)
	}
	if _, err := devs.Get(ctx, storeID, newID); err != nil {
		t.Fatalf("expected device %s to exist: %v", newID, err)
	}

	// Registering without deviceId still mints a new UUID v7.
	regMinted, err := svc.Register(ctx, actor, RegisterDeviceInput{
		Name:       "Kasir Desktop - MINT",
		Platform:   "desktop",
		AppVersion: "1.2.0",
	})
	if err != nil {
		t.Fatalf("Register without deviceId error: %v", err)
	}
	if regMinted.DeviceID == uuid.Nil() || regMinted.DeviceID == loginID || regMinted.DeviceID == newID {
		t.Errorf("expected freshly minted DeviceID, got %s", regMinted.DeviceID)
	}
}

func TestDeviceService_ReleaseSeatRevokesOfflineAndRefreshTokens(t *testing.T) {
	storeID := uuid.NewV7()
	deviceID := uuid.NewV7()
	devices := &fakeDeviceRepo{
		byKey: map[string]domain.Device{
			storeID.String() + ":counter 1": {ID: deviceID, StoreID: storeID, Name: "Counter 1"},
		},
	}
	tokens := &fakeDeviceTokenRepo{}
	svc := NewDeviceService(repository.Repository{Device: devices, Token: tokens}, nil, 0)

	if err := svc.ReleaseSeat(t.Context(), domain.Actor{StoreID: storeID, UserID: uuid.NewV7()}, deviceID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens.revoked) != 2 || tokens.revoked[0] != deviceID || tokens.revoked[1] != deviceID {
		t.Fatalf("revoked = %v, want offline + refresh token revocation for %s", tokens.revoked, deviceID)
	}
}
