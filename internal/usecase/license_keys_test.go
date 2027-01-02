package usecase

import (
	"context"
	"testing"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type stubKeyLicenseRepo struct {
	fakeLicenseRepo
	key domain.LicenseKey
}

func (s *stubKeyLicenseRepo) GetKeyByHash(_ context.Context, _ string) (domain.LicenseKey, error) {
	return s.key, nil
}

func (s *stubKeyLicenseRepo) RedeemKey(_ context.Context, _ string, _ uuid.UUID) (domain.LicenseKey, error) {
	now := time.Now()
	s.key.UsedAt = &now
	return s.key, nil
}

func (s *stubKeyLicenseRepo) CountSeats(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

func TestRedeemKeyStacksOnlineExpiry(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	existingExpiry := now.AddDate(0, 0, 15)
	storeID := uuid.New()

	licRepo := &stubKeyLicenseRepo{
		lic: &domain.License{
			ID:          uuid.New(),
			StoreID:     storeID,
			Plan:        domain.PlanStandard,
			Mode:        domain.ModeOnline,
			DeviceSeats: 2,
			StartsAt:    now.AddDate(0, -1, 0),
			ExpiresAt:   &existingExpiry,
		},
		key: domain.LicenseKey{
			ID:          uuid.New(),
			Plan:        domain.PlanStandard,
			Mode:        domain.ModeOnline,
			Months:      1,
			DeviceSeats: 2,
		},
	}

	actor := domain.Actor{UserID: uuid.New(), StoreID: storeID, Role: domain.RoleOwner}
	svc := &licenseService{
		repos: repository.Repository{
			License: licRepo,
			Audit:   stubAuditRepo{},
			Member: &stubMemberRepo{members: map[uuid.UUID]domain.StoreMember{
				actor.UserID: {StoreID: storeID, UserID: actor.UserID, Role: domain.RoleOwner, Status: "active"},
			}},
		},
		now: func() time.Time { return now },
	}

	view, err := svc.RedeemKey(t.Context(), actor, "TNQ-TEST-KEY-1234", uuid.Nil())
	if err != nil {
		t.Fatalf("RedeemKey failed: %v", err)
	}
	want := existingExpiry.AddDate(0, 1, 0)
	if view.ExpiresAt == nil || !view.ExpiresAt.Equal(want) {
		t.Fatalf("ExpiresAt = %v, want %v (stacked from active expiry)", view.ExpiresAt, want)
	}
}
