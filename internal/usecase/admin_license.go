package usecase

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

func (s *adminService) TenantLicense(
	ctx context.Context, auth AuthInput, storeID uuid.UUID,
) (LicenseAdminView, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return LicenseAdminView{}, err
	}
	if _, err := s.repos.Store.Get(ctx, storeID); err != nil {
		return LicenseAdminView{}, err
	}
	lic, err := s.repos.License.GetLive(ctx, storeID)
	if errors.Is(err, domain.ErrNotFound) {
		// No licence is a normal state, not an error: the vendor needs to see the empty
		// licence to know it has to grant one.
		return LicenseAdminView{StoreID: storeID, State: "none"}, nil
	}
	if err != nil {
		return LicenseAdminView{}, err
	}
	seats, err := s.repos.License.CountSeats(ctx, lic.ID)
	if err != nil {
		return LicenseAdminView{}, err
	}
	view := s.licenseDTO(TenantLicDTO{
		Present: true, Plan: string(lic.Plan), Mode: string(lic.Mode),
		StartsAt: &lic.StartsAt, ExpiresAt: lic.ExpiresAt, AdminNote: lic.AdminNote,
		DeviceSeats: lic.DeviceSeats,
	}, seats)
	return LicenseAdminView{TenantLicDTO: view, StoreID: storeID, LicenseID: lic.ID}, nil
}

func (s *adminService) TenantDevices(
	ctx context.Context, auth AuthInput, storeID uuid.UUID,
) ([]DeviceView, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return nil, err
	}
	if _, err := s.repos.Store.Get(ctx, storeID); err != nil {
		return nil, err
	}
	return s.devicesWithSeats(ctx, storeID)
}

// SetTenantLicense assigns or changes a licence. The audit entry carries the whole before/after
// including the reason-free fields, because a later dispute is about what changed, not why.
func (s *adminService) SetTenantLicense(
	ctx context.Context, auth AuthInput, storeID uuid.UUID, in SetLicenseInput,
) (LicenseAdminView, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return LicenseAdminView{}, err
	}
	if _, err := s.repos.Store.Get(ctx, storeID); err != nil {
		return LicenseAdminView{}, err
	}
	lic, err := buildLicense(storeID, in, s.now())
	if err != nil {
		return LicenseAdminView{}, err
	}
	before, _ := s.repos.License.GetLive(ctx, storeID)
	written, err := s.repos.License.Set(ctx, lic)
	if err != nil {
		return LicenseAdminView{}, err
	}
	seats, err := s.repos.License.CountSeats(ctx, written.ID)
	if err != nil {
		return LicenseAdminView{}, err
	}
	beforeDTO := map[string]any{"present": before.ID != uuid.Nil()}
	if before.ID != uuid.Nil() {
		beforeDTO = licenseDiff(before)
	}
	// No reason here: the administrative note is already part of the after-diff, and copying it
	// into `reason` as well would invent a justification the operator never gave.
	if err := s.auditAdmin(ctx, auth, storeID, "license.set", "license", &written.ID,
		beforeDTO, licenseDiff(written), ""); err != nil {
		return LicenseAdminView{}, err
	}
	view := s.licenseDTO(TenantLicDTO{
		Present: true, Plan: string(written.Plan), Mode: string(written.Mode),
		StartsAt: &written.StartsAt, ExpiresAt: written.ExpiresAt, AdminNote: written.AdminNote,
		DeviceSeats: written.DeviceSeats,
	}, seats)
	return LicenseAdminView{TenantLicDTO: view, StoreID: storeID, LicenseID: written.ID}, nil
}

// RevokeTenantLicense ends a licence. The reason is required: an operator ending a shop's licence
// with no recorded reason is the single most disputable action in this system.
func (s *adminService) RevokeTenantLicense(
	ctx context.Context, auth AuthInput, storeID uuid.UUID, reason string,
) error {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return domain.NewValidation("a reason is required",
			domain.FieldError{Field: "reason", Message: "is required"})
	}
	before, err := s.repos.License.GetLive(ctx, storeID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := s.repos.License.Revoke(ctx, storeID); err != nil {
		return err
	}
	return s.auditAdmin(ctx, auth, storeID, "license.revoke", "license", &before.ID,
		licenseDiff(before), map[string]any{"revoked": true}, reason)
}

// ReleaseSeat frees one terminal's seat. Three things happen together and they are deliberately
// not the same operation (BR-006.3): the seat is freed, the device's offline credential is
// revoked so a stolen terminal cannot keep syncing, and nothing is deleted.
func (s *adminService) ReleaseSeat(
	ctx context.Context, auth AuthInput, storeID, deviceID uuid.UUID, in ReleaseSeatInput,
) error {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return err
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return domain.NewValidation("a reason is required",
			domain.FieldError{Field: "reason", Message: "is required"})
	}
	if !in.ConfirmPendingDataLoss {
		// The operator is the only person who can see that the till still holds unsynced sales.
		return domain.NewValidation("confirm the terminal's unsynced data is stranded",
			domain.FieldError{Field: "confirmPendingDataLoss", Message: "must be true"})
	}
	if _, err := s.repos.Store.Get(ctx, storeID); err != nil {
		return err
	}
	device, err := s.repos.Device.Get(ctx, storeID, deviceID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	applyRelease := func(ctx context.Context, repos repository.Repository) error {
		if err := repos.License.ReleaseSeat(ctx, storeID, deviceID); err != nil {
			return err
		}
		// A released terminal must stop being able to talk to the server at all, not merely lose
		// its seat: the seat is a billing concept, the credential is the security one.
		if err := repos.Token.RevokeOfflineCredentialsForDevice(ctx, deviceID); err != nil {
			return err
		}
		if err := repos.Token.RevokeRefreshTokensForDevice(ctx, deviceID); err != nil {
			return err
		}
		return s.auditAdminWith(ctx, repos, auth, storeID, "license.seat.release", "device", &deviceID,
			map[string]any{"device": device.Name, "heldSeat": true},
			map[string]any{"device": device.Name, "heldSeat": false, "credentialRevoked": true},
			reason)
	}
	if s.txm != nil {
		return s.txm.InTx(ctx, applyRelease)
	}
	return applyRelease(ctx, s.repos)
}

func (s *adminService) ListLicenseKeys(
	ctx context.Context, auth AuthInput, in LicenseKeyFilter,
) (LicenseKeyPage, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return LicenseKeyPage{}, err
	}
	_, perPage := offsetPage(in.Page, in.PerPage)
	offset := (in.Page - 1) * perPage
	if in.Page < 1 {
		offset = 0
	}
	rows, err := s.repos.Admin.ListLicenseKeys(ctx, in.Used, perPage, offset)
	if err != nil {
		return LicenseKeyPage{}, err
	}
	out := make([]LicenseKeyDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, LicenseKeyDTO{
			ID: r.ID, Plan: r.Plan, Mode: r.Mode, Months: r.Months, DeviceSeats: r.DeviceSeats,
			UsedAt: r.UsedAt, UsedStoreID: r.UsedStoreID, UsedStoreName: r.UsedStoreName,
			CreatedAt: r.CreatedAt,
		})
	}
	return LicenseKeyPage{Data: out, Page: in.Page, Limit: perPage}, nil
}

// buildLicense validates an administrative licence request into a domain licence.
//
// The two rules that matter: only the offline tier may be perpetual, and seats may never be cut
// below the number a terminal is actually holding. That second one is why lowering an allowance
// is refused rather than silently applied: it would lock a shop out of terminals it is already
// using, and the operator can release a seat explicitly instead.
func buildLicense(storeID uuid.UUID, in SetLicenseInput, now time.Time) (domain.License, error) {
	var fields []domain.FieldError
	plan := cmp.Or(in.Plan, domain.PlanStandard)
	if plan != domain.PlanTrial && plan != domain.PlanStandard {
		fields = append(fields, domain.FieldError{Field: "plan", Message: "must be trial or standard"})
	}
	mode := cmp.Or(in.Mode, domain.ModeOnline)
	if mode != domain.ModeOffline && mode != domain.ModeOnline {
		fields = append(fields, domain.FieldError{Field: "mode", Message: "must be offline or online"})
	}
	seats := in.DeviceSeats
	if seats <= 0 {
		seats = domain.StandardSeats
	}
	if seats > 500 {
		fields = append(fields, domain.FieldError{Field: "deviceSeats", Message: "must be 500 or fewer"})
	}
	startsAt := now
	if in.StartsAt != nil {
		startsAt = in.StartsAt.UTC()
	}
	expiresAt := in.ExpiresAt
	if expiresAt == nil && in.Months > 0 {
		t := startsAt.AddDate(0, in.Months, 0)
		expiresAt = &t
	}
	if expiresAt == nil && mode != domain.ModeOffline {
		fields = append(fields, domain.FieldError{
			Field: "expiresAt", Message: "only an offline licence may be perpetual; give months or expiresAt",
		})
	}
	if expiresAt != nil && !expiresAt.After(startsAt) {
		fields = append(fields, domain.FieldError{Field: "expiresAt", Message: "must be after startsAt"})
	}
	if in.Months > 120 {
		fields = append(fields, domain.FieldError{Field: "months", Message: "must be 120 or fewer"})
	}
	if len(fields) > 0 {
		return domain.License{}, domain.NewValidation("invalid licence", fields...)
	}
	return domain.License{
		ID: uuid.NewV7(), StoreID: storeID, Plan: plan, Mode: mode,
		DeviceSeats: seats, StartsAt: startsAt, ExpiresAt: expiresAt,
		AdminNote: strings.TrimSpace(in.AdminNote),
	}, nil
}

func (s *adminService) devicesWithSeats(ctx context.Context, storeID uuid.UUID) ([]DeviceView, error) {
	devices, err := s.repos.Device.List(ctx, storeID)
	if err != nil {
		return nil, err
	}
	lic, err := s.repos.License.GetLive(ctx, storeID)
	now := s.now()
	out := make([]DeviceView, 0, len(devices))
	for _, d := range devices {
		holds := false
		if err == nil {
			if _, seatErr := s.repos.License.GetSeat(ctx, lic.ID, d.ID); seatErr == nil {
				holds = true
			} else if !errors.Is(seatErr, domain.ErrNotFound) {
				return nil, seatErr
			}
		}
		out = append(out, DeviceView{
			ID: d.ID, Name: d.Name, Platform: d.Platform, AppVersion: d.AppVersion,
			LastSyncAt:    d.LastSyncAt,
			Stale:         d.LastSyncAt == nil || now.Sub(*d.LastSyncAt) > adminStaleAfter,
			SyncBlocked:   d.SyncBlocked,
			BlockedReason: d.BlockedReason,
			HoldsSeat:     holds,
			CreatedAt:     d.CreatedAt,
		})
	}
	return out, nil
}

// licenseDTO fills the derived numbers so no client recomputes them. state comes from the domain
// ladder; accessStatus is the separate answer BR-005 asks for, because "expired" and "the shop
// cannot trade" are different statements.
func (s *adminService) licenseDTO(d TenantLicDTO, activeSeats int) TenantLicDTO {
	if !d.Present {
		d.State = "none"
		d.AccessStatus = "none"
		return d
	}
	lic := domain.License{
		Plan: domain.Plan(d.Plan), Mode: domain.LicenseMode(d.Mode),
		DeviceSeats: d.DeviceSeats, StartsAt: derefTime(d.StartsAt), ExpiresAt: d.ExpiresAt,
	}
	now := s.now()
	d.State = string(lic.State(now))
	d.Perpetual = lic.ExpiresAt == nil
	d.ActiveSeats = int64(activeSeats)
	d.RemainingSeat = max(int64(d.DeviceSeats)-int64(activeSeats), 0)
	if lic.ExpiresAt == nil {
		d.GraceUntil = nil
	} else {
		d.GraceUntil = lic.GraceDeadline()
	}
	// The legacy `state` value for a not-yet-started licence is "grace", which reads as a
	// post-expiry window and is not one (BR-005 keeps it for compatibility). accessStatus is
	// the honest label, and the two together are the point of having both.
	switch {
	case d.State == string(domain.LicenseActive):
		d.AccessStatus = "full"
	case d.State == string(domain.LicenseGrace):
		d.AccessStatus = "scheduled"
	case d.State == string(domain.LicenseExpired):
		// The register keeps working: a licence gates management features, not the sale.
		d.AccessStatus = "register_only"
	case d.State == string(domain.LicenseRevoked):
		d.AccessStatus = "revoked"
	default:
		d.AccessStatus = "pending"
	}
	return d
}

func licenseDiff(l domain.License) map[string]any {
	d := map[string]any{
		"plan": string(l.Plan), "mode": string(l.Mode), "deviceSeats": l.DeviceSeats,
		"startsAt": l.StartsAt, "expiresAt": l.ExpiresAt, "adminNote": l.AdminNote,
	}
	if l.RevokedAt != nil {
		d["revokedAt"] = *l.RevokedAt
	}
	return d
}
