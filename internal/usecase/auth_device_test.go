package usecase

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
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

	if err := svc.ensureDeviceForUser(t.Context(), userID, deviceID, AuthInput{}); err != nil {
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

	if err := svc.ensureDeviceForUser(t.Context(), userID, deviceID, AuthInput{}); err != nil {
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

	err := svc.ensureDeviceForUser(t.Context(), userID, deviceID, AuthInput{})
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

	if err := svc.ensureDeviceForUser(t.Context(), userID, deviceID, AuthInput{}); err != nil {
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

			err := svc.ensureDeviceForUser(t.Context(), userID, deviceID, AuthInput{})
			if !errors.Is(err, domain.ErrStoreAccessDenied) {
				t.Fatalf("err = %v, want %v", err, domain.ErrStoreAccessDenied)
			}
			if devices.createCall != 0 {
				t.Errorf("createCall = %d, want 0", devices.createCall)
			}
		})
	}
}

type stubAuthLicenseRepo struct {
	repository.LicenseRepo
	lic         domain.License
	licenses    map[uuid.UUID]domain.License
	getLiveErr  error
	activeSeats int
	seatsByLic  map[uuid.UUID]int
	heldDevices map[uuid.UUID]bool
	upserts     int
}

func (r *stubAuthLicenseRepo) GetLive(_ context.Context, storeID uuid.UUID) (domain.License, error) {
	if r.getLiveErr != nil {
		return domain.License{}, r.getLiveErr
	}
	if r.licenses != nil {
		if lic, ok := r.licenses[storeID]; ok {
			return lic, nil
		}
		return domain.License{}, domain.ErrNotFound
	}
	return r.lic, nil
}

func (r *stubAuthLicenseRepo) GetLiveForUpdate(ctx context.Context, storeID uuid.UUID) (domain.License, error) {
	return r.GetLive(ctx, storeID)
}

func (r *stubAuthLicenseRepo) GetSeat(_ context.Context, _, deviceID uuid.UUID) (domain.LicenseSeat, error) {
	if r.heldDevices[deviceID] {
		return domain.LicenseSeat{LicenseID: r.lic.ID, DeviceID: deviceID}, nil
	}
	return domain.LicenseSeat{}, domain.ErrNotFound
}

func (r *stubAuthLicenseRepo) CountSeats(_ context.Context, licenseID uuid.UUID) (int, error) {
	if r.seatsByLic != nil {
		return r.seatsByLic[licenseID], nil
	}
	return r.activeSeats, nil
}

func (r *stubAuthLicenseRepo) UpsertSeat(_ context.Context, licenseID, storeID, deviceID uuid.UUID) (domain.LicenseSeat, error) {
	r.upserts++
	if r.heldDevices == nil {
		r.heldDevices = map[uuid.UUID]bool{}
	}
	r.heldDevices[deviceID] = true
	if r.seatsByLic != nil {
		r.seatsByLic[licenseID]++
	} else {
		r.activeSeats++
	}
	return domain.LicenseSeat{LicenseID: licenseID, StoreID: storeID, DeviceID: deviceID}, nil
}

func TestEnsureDeviceForUser_SeatLimit(t *testing.T) {
	storeID := uuid.NewV7()
	licID := uuid.NewV7()
	userID := uuid.NewV7()
	heldDevice := uuid.NewV7()
	newDevice := uuid.NewV7()
	existingUnseated := uuid.NewV7()

	members := &stubAuthMemberRepo{
		memberships: []domain.Membership{{StoreID: storeID, Status: "active"}},
	}

	t.Run("new device blocked when seats full", func(t *testing.T) {
		devices := &stubAuthDeviceRepo{devices: map[uuid.UUID]domain.Device{}}
		licRepo := &stubAuthLicenseRepo{
			lic:         domain.License{ID: licID, StoreID: storeID, DeviceSeats: 1},
			activeSeats: 1,
			heldDevices: map[uuid.UUID]bool{heldDevice: true},
		}
		svc := &authService{repos: repository.Repository{Member: members, Device: devices, License: licRepo}}

		err := svc.ensureDeviceForUser(t.Context(), userID, newDevice, AuthInput{})
		if !errors.Is(err, domain.ErrSeatExhausted) {
			t.Fatalf("err = %v, want %v", err, domain.ErrSeatExhausted)
		}
		if devices.createCall != 0 {
			t.Errorf("createCall = %d, want 0 (must not register refused device)", devices.createCall)
		}
	})

	t.Run("existing unseated device blocked when seats full", func(t *testing.T) {
		devices := &stubAuthDeviceRepo{
			devices: map[uuid.UUID]domain.Device{
				existingUnseated: {ID: existingUnseated, StoreID: storeID, Name: "Old Unseated", Platform: "desktop"},
			},
		}
		licRepo := &stubAuthLicenseRepo{
			lic:         domain.License{ID: licID, StoreID: storeID, DeviceSeats: 1},
			activeSeats: 1,
			heldDevices: map[uuid.UUID]bool{heldDevice: true},
		}
		svc := &authService{repos: repository.Repository{Member: members, Device: devices, License: licRepo}}

		err := svc.ensureDeviceForUser(t.Context(), userID, existingUnseated, AuthInput{})
		if !errors.Is(err, domain.ErrSeatExhausted) {
			t.Fatalf("err = %v, want %v", err, domain.ErrSeatExhausted)
		}
	})

	t.Run("device holding a seat allowed when seats full", func(t *testing.T) {
		devices := &stubAuthDeviceRepo{
			devices: map[uuid.UUID]domain.Device{
				heldDevice: {ID: heldDevice, StoreID: storeID, Name: "Counter 1", Platform: "desktop"},
			},
		}
		licRepo := &stubAuthLicenseRepo{
			lic:         domain.License{ID: licID, StoreID: storeID, DeviceSeats: 1},
			activeSeats: 1,
			heldDevices: map[uuid.UUID]bool{heldDevice: true},
		}
		svc := &authService{repos: repository.Repository{Member: members, Device: devices, License: licRepo}}

		if err := svc.ensureDeviceForUser(t.Context(), userID, heldDevice, AuthInput{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("new device allowed when seat available", func(t *testing.T) {
		devices := &stubAuthDeviceRepo{devices: map[uuid.UUID]domain.Device{}}
		licRepo := &stubAuthLicenseRepo{
			lic:         domain.License{ID: licID, StoreID: storeID, DeviceSeats: 2},
			activeSeats: 1,
			heldDevices: map[uuid.UUID]bool{heldDevice: true},
		}
		svc := &authService{repos: repository.Repository{Member: members, Device: devices, License: licRepo}}

		if err := svc.ensureDeviceForUser(t.Context(), userID, newDevice, AuthInput{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if devices.createCall != 1 {
			t.Errorf("createCall = %d, want 1", devices.createCall)
		}
		if licRepo.upserts != 1 {
			t.Errorf("upserts = %d, want 1 (single-store login must claim seat)", licRepo.upserts)
		}
	})

	t.Run("multi-store owner skips full store and logs into open store", func(t *testing.T) {
		storeFull := uuid.NewV7()
		storeOpen := uuid.NewV7()
		licFull := uuid.NewV7()
		licOpen := uuid.NewV7()
		multiMembers := &stubAuthMemberRepo{
			memberships: []domain.Membership{
				{StoreID: storeFull, Status: "active"},
				{StoreID: storeOpen, Status: "active"},
			},
		}
		devices := &stubAuthDeviceRepo{devices: map[uuid.UUID]domain.Device{}}
		licRepo := &stubAuthLicenseRepo{
			licenses: map[uuid.UUID]domain.License{
				storeFull: {ID: licFull, StoreID: storeFull, DeviceSeats: 1},
				storeOpen: {ID: licOpen, StoreID: storeOpen, DeviceSeats: 2},
			},
			seatsByLic: map[uuid.UUID]int{
				licFull: 1,
				licOpen: 0,
			},
		}
		svc := &authService{repos: repository.Repository{Member: multiMembers, Device: devices, License: licRepo}}

		if err := svc.ensureDeviceForUser(t.Context(), userID, newDevice, AuthInput{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := devices.devices[newDevice].StoreID; got != storeOpen {
			t.Errorf("StoreID = %s, want open store %s", got, storeOpen)
		}
		if licRepo.upserts != 0 {
			t.Errorf("upserts = %d, want 0 (multi-store must not claim seat before store picker)", licRepo.upserts)
		}
	})
}
