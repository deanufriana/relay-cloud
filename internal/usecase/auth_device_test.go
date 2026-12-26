package usecase

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

type stubAuthMemberRepo struct {
	repository.MemberRepo
	memberships []domain.Membership
}

func (r *stubAuthMemberRepo) ListByUser(_ context.Context, _ uuid.UUID) ([]domain.Membership, error) {
	return r.memberships, nil
}

type stubAuthDeviceRepo struct {
	repository.DeviceRepo
	devices    map[uuid.UUID]domain.Device
	createErr  error
	createCall int
	onConflict func()
}

func (r *stubAuthDeviceRepo) Get(_ context.Context, storeID, id uuid.UUID) (domain.Device, error) {
	if d, ok := r.devices[id]; ok && d.StoreID == storeID {
		return d, nil
	}
	return domain.Device{}, domain.ErrNotFound
}

func (r *stubAuthDeviceRepo) Create(_ context.Context, d domain.Device) (domain.Device, error) {
	r.createCall++
	if r.createErr != nil {
		if r.onConflict != nil {
			r.onConflict()
		}
		return domain.Device{}, r.createErr
	}
	if r.devices == nil {
		r.devices = map[uuid.UUID]domain.Device{}
	}
	if _, exists := r.devices[d.ID]; exists {
		return domain.Device{}, domain.ErrDuplicate
	}
	r.devices[d.ID] = d
	return d, nil
}

func TestEnsureDeviceForUser_AutoRegistersOnFirstActiveStore(t *testing.T) {
	store1 := uuid.NewV7()
	store2 := uuid.NewV7()
	userID := uuid.NewV7()
	deviceID := uuid.NewV7()

	members := &stubAuthMemberRepo{
		memberships: []domain.Membership{
			{StoreID: store1, Status: "inactive"},
			{StoreID: store2, Status: "active"},
		},
	}
	devices := &stubAuthDeviceRepo{devices: map[uuid.UUID]domain.Device{}}
	svc := &authService{repos: repository.Repository{Member: members, Device: devices}}

	if err := svc.ensureDeviceForUser(context.Background(), userID, deviceID, AuthInput{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if devices.createCall != 1 {
		t.Fatalf("createCall = %d, want 1", devices.createCall)
	}
	got, ok := devices.devices[deviceID]
	if !ok {
		t.Fatal("device was not created")
	}
	if got.StoreID != store2 {
		t.Errorf("StoreID = %s, want %s", got.StoreID, store2)
	}
	if got.Platform != "web" {
		t.Errorf("Platform = %q, want %q", got.Platform, "web")
	}
	if got.Name == "" {
		t.Error("expected non-empty Name")
	}
}

func TestEnsureDeviceForUser_AlreadyRegisteredOnSecondStore(t *testing.T) {
	store1 := uuid.NewV7()
	store2 := uuid.NewV7()
	userID := uuid.NewV7()
	deviceID := uuid.NewV7()

	members := &stubAuthMemberRepo{
		memberships: []domain.Membership{
			{StoreID: store1, Status: "active"},
			{StoreID: store2, Status: "active"},
		},
	}
	devices := &stubAuthDeviceRepo{
		devices: map[uuid.UUID]domain.Device{
			deviceID: {ID: deviceID, StoreID: store2, Name: "Counter 2", Platform: "desktop"},
		},
	}
	svc := &authService{repos: repository.Repository{Member: members, Device: devices}}

	if err := svc.ensureDeviceForUser(context.Background(), userID, deviceID, AuthInput{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if devices.createCall != 0 {
		t.Errorf("createCall = %d, want 0", devices.createCall)
	}
}

func TestEnsureDeviceForUser_OwnedByAnotherStoreDenied(t *testing.T) {
	userStore := uuid.NewV7()
	otherStore := uuid.NewV7()
	userID := uuid.NewV7()
	deviceID := uuid.NewV7()

	members := &stubAuthMemberRepo{
		memberships: []domain.Membership{{StoreID: userStore, Status: "active"}},
	}
	devices := &stubAuthDeviceRepo{
		devices: map[uuid.UUID]domain.Device{
			deviceID: {ID: deviceID, StoreID: otherStore, Name: "Other Terminal", Platform: "desktop"},
		},
	}
	svc := &authService{repos: repository.Repository{Member: members, Device: devices}}

	err := svc.ensureDeviceForUser(context.Background(), userID, deviceID, AuthInput{})
	if !errors.Is(err, domain.ErrStoreAccessDenied) {
		t.Fatalf("err = %v, want %v", err, domain.ErrStoreAccessDenied)
	}
}

func TestEnsureDeviceForUser_ConcurrentCreateRaceSucceeds(t *testing.T) {
	storeID := uuid.NewV7()
	userID := uuid.NewV7()
	deviceID := uuid.NewV7()

	members := &stubAuthMemberRepo{
		memberships: []domain.Membership{{StoreID: storeID, Status: "active"}},
	}
	devices := &stubAuthDeviceRepo{
		devices:   map[uuid.UUID]domain.Device{},
		createErr: domain.ErrDuplicate,
	}
	devices.onConflict = func() {
		devices.devices[deviceID] = domain.Device{ID: deviceID, StoreID: storeID, Name: "Race Device", Platform: "web"}
	}
	svc := &authService{repos: repository.Repository{Member: members, Device: devices}}

	if err := svc.ensureDeviceForUser(context.Background(), userID, deviceID, AuthInput{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if devices.createCall != 1 {
		t.Errorf("createCall = %d, want 1", devices.createCall)
	}
}

func TestEnsureDeviceForUser_NoActiveMembershipDenied(t *testing.T) {
	userID := uuid.NewV7()
	deviceID := uuid.NewV7()

	for _, tc := range []struct {
		name        string
		memberships []domain.Membership
	}{
		{name: "empty", memberships: nil},
		{name: "inactive only", memberships: []domain.Membership{{StoreID: uuid.NewV7(), Status: "inactive"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			members := &stubAuthMemberRepo{memberships: tc.memberships}
			devices := &stubAuthDeviceRepo{devices: map[uuid.UUID]domain.Device{}}
			svc := &authService{repos: repository.Repository{Member: members, Device: devices}}

			err := svc.ensureDeviceForUser(context.Background(), userID, deviceID, AuthInput{})
			if !errors.Is(err, domain.ErrStoreAccessDenied) {
				t.Fatalf("err = %v, want %v", err, domain.ErrStoreAccessDenied)
			}
			if devices.createCall != 0 {
				t.Errorf("createCall = %d, want 0", devices.createCall)
			}
		})
	}
}
