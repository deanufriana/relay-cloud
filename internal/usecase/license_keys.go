package usecase

import (
	"cmp"
	"context"
	"errors"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

func (s *licenseService) Activate(
	ctx context.Context, actor domain.Actor, in ActivateLicenseInput,
) (LicenseView, error) {
	// Super-admin only: no payment/key check here (owners use RedeemKey).
	if !actor.IsSuperAdmin {
		return LicenseView{}, domain.ErrForbidden
	}
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return LicenseView{}, err
	}

	plan := cmp.Or(in.Plan, domain.PlanStandard)
	if plan != domain.PlanTrial && plan != domain.PlanStandard {
		return LicenseView{}, domain.NewValidation("unknown plan",
			domain.FieldError{Field: "plan", Message: "must be trial or standard"})
	}
	mode := cmp.Or(in.Mode, domain.ModeOnline)
	if mode != domain.ModeOffline && mode != domain.ModeOnline {
		return LicenseView{}, domain.NewValidation("unknown mode",
			domain.FieldError{Field: "mode", Message: "must be offline or online"})
	}
	seats := in.DeviceSeats
	if seats <= 0 {
		seats = domain.StandardSeats
	}
	if seats > 500 {
		return LicenseView{}, domain.NewValidation("too many seats",
			domain.FieldError{Field: "deviceSeats", Message: "must be 500 or fewer"})
	}
	months := in.Months
	if months <= 0 {
		months = 1
	}
	if months > 120 {
		return LicenseView{}, domain.NewValidation("term too long",
			domain.FieldError{Field: "months", Message: "must be 120 or fewer"})
	}

	now := s.now()
	before, _ := s.repos.License.GetLive(ctx, actor.StoreID)

	expiresAt := now.AddDate(0, months, 0)
	lic, err := s.repos.License.Renew(ctx, actor.StoreID, plan, mode, seats, &expiresAt)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			lic, err = s.repos.License.Create(ctx, domain.License{
				ID:          uuid.New(),
				StoreID:     actor.StoreID,
				Plan:        plan,
				Mode:        mode,
				DeviceSeats: seats,
				StartsAt:    now,
				ExpiresAt:   &expiresAt,
			})
		}
		if err != nil {
			return LicenseView{}, err
		}
	}

	if err := s.auditLicenseChange(ctx, actor, "license.activate", lic.ID,
		licenseAuditState(before), licenseAuditState(lic)); err != nil {
		return LicenseView{}, err
	}

	view, err := s.resolve(ctx, lic, in.DeviceID, now)
	if err != nil {
		return LicenseView{}, err
	}
	if err := s.sign(&view); err != nil {
		return LicenseView{}, err
	}
	return view, nil
}

func (s *licenseService) Revoke(ctx context.Context, actor domain.Actor) error {
	if !actor.IsSuperAdmin {
		return domain.ErrForbidden
	}
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return err
	}
	before, err := s.repos.License.GetLive(ctx, actor.StoreID)
	if err != nil {
		return err
	}
	if err := s.repos.License.Revoke(ctx, actor.StoreID); err != nil {
		return err
	}
	return s.auditLicenseChange(ctx, actor, "license.revoke", before.ID,
		licenseAuditState(before), "{}")
}

func (s *licenseService) RedeemKey(
	ctx context.Context, actor domain.Actor, rawKey string, deviceID uuid.UUID,
) (LicenseView, error) {
	if !actor.Role.AtLeast(domain.RoleOwner) && !actor.IsSuperAdmin {
		return LicenseView{}, domain.ErrForbidden
	}
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return LicenseView{}, err
	}
	hash := hashActivationKey(rawKey)

	key, err := s.repos.License.GetKeyByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return LicenseView{}, domain.NewValidation("kunci tidak dikenal",
				domain.FieldError{Field: "key", Message: "kunci aktivasi tidak ditemukan"})
		}
		return LicenseView{}, err
	}
	if key.Used() {
		return LicenseView{}, domain.ErrStateConflict
	}

	now := s.now()
	var lic domain.License
	applyRedeem := func(ctx context.Context, repos repository.Repository) error {
		if _, err := repos.License.RedeemKey(ctx, hash, actor.StoreID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrStateConflict
			}
			return err
		}

		before, _ := repos.License.GetLive(ctx, actor.StoreID)
		base := now
		if key.Mode == domain.ModeOnline && before.Mode == domain.ModeOnline &&
			before.ExpiresAt != nil && before.ExpiresAt.After(now) {
			base = *before.ExpiresAt
		}
		expiresAt := base.AddDate(0, key.Months, 0)
		updated, err := repos.License.Renew(
			ctx, actor.StoreID, key.Plan, key.Mode, key.DeviceSeats, &expiresAt,
		)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				updated, err = repos.License.Create(ctx, domain.License{
					ID:          uuid.New(),
					StoreID:     actor.StoreID,
					Plan:        key.Plan,
					Mode:        key.Mode,
					DeviceSeats: key.DeviceSeats,
					StartsAt:    now,
					ExpiresAt:   &expiresAt,
				})
			}
			if err != nil {
				return err
			}
		}
		lic = updated

		return auditWith(ctx, repos, actor, "license.redeem", lic.ID,
			licenseAuditState(before), licenseAuditState(lic))
	}

	if s.txm != nil {
		if err := s.txm.InTx(ctx, applyRedeem); err != nil {
			return LicenseView{}, err
		}
	} else if err := applyRedeem(ctx, s.repos); err != nil {
		return LicenseView{}, err
	}

	if deviceID == uuid.Nil() {
		activeSeats, err := s.repos.License.CountSeats(ctx, lic.ID)
		if err != nil {
			return LicenseView{}, err
		}
		state := lic.State(now)
		view := LicenseView{
			StoreID:     lic.StoreID,
			Plan:        lic.Plan,
			Mode:        lic.Mode,
			State:       state,
			DeviceSeats: lic.DeviceSeats,
			ActiveSeats: activeSeats,
			StartsAt:    lic.StartsAt,
			ExpiresAt:   lic.ExpiresAt,
			IssuedAt:    now,
		}
		if state != domain.LicenseActive {
			if deadline := lic.GraceDeadline(); deadline != nil {
				view.GraceUntil = *deadline
			}
		}
		return view, nil
	}

	view, err := s.resolve(ctx, lic, deviceID, now)
	if err != nil {
		return LicenseView{}, err
	}
	if err := s.sign(&view); err != nil {
		return LicenseView{}, err
	}
	return view, nil
}

func (s *licenseService) CreateKey(
	ctx context.Context, actor domain.Actor, in CreateKeyInput,
) (IssuedKey, error) {
	if !actor.IsSuperAdmin {
		return IssuedKey{}, domain.ErrForbidden
	}
	plan := cmp.Or(in.Plan, domain.PlanStandard)
	if plan != domain.PlanTrial && plan != domain.PlanStandard {
		return IssuedKey{}, domain.NewValidation("unknown plan",
			domain.FieldError{Field: "plan", Message: "must be trial or standard"})
	}
	mode := cmp.Or(in.Mode, domain.ModeOnline)
	if mode != domain.ModeOffline && mode != domain.ModeOnline {
		return IssuedKey{}, domain.NewValidation("unknown mode",
			domain.FieldError{Field: "mode", Message: "must be offline or online"})
	}
	months := in.Months
	if months <= 0 {
		months = 1
	}
	seats := in.DeviceSeats
	if seats <= 0 {
		seats = domain.StandardSeats
	}

	raw, hash, err := newActivationKey()
	if err != nil {
		return IssuedKey{}, err
	}
	key, err := s.repos.License.CreateKey(ctx, domain.LicenseKey{
		ID:          uuid.New(),
		KeyHash:     hash,
		Plan:        plan,
		Mode:        mode,
		Months:      months,
		DeviceSeats: seats,
	})
	if err != nil {
		return IssuedKey{}, err
	}
	return IssuedKey{RawKey: raw, Key: key}, nil
}

func (s *licenseService) Grant(
	ctx context.Context, actor domain.Actor, in GrantInput,
) (domain.License, error) {
	if !actor.IsSuperAdmin {
		return domain.License{}, domain.ErrForbidden
	}
	if in.StoreID == uuid.Nil() {
		return domain.License{}, domain.NewValidation("storeId is required",
			domain.FieldError{Field: "storeId", Message: "a grant names the store it applies to"})
	}

	plan := cmp.Or(in.Plan, domain.PlanStandard)
	if plan != domain.PlanTrial && plan != domain.PlanStandard {
		return domain.License{}, domain.NewValidation("unknown plan",
			domain.FieldError{Field: "plan", Message: "must be trial or standard"})
	}
	mode := cmp.Or(in.Mode, domain.ModeOnline)
	if mode != domain.ModeOffline && mode != domain.ModeOnline {
		return domain.License{}, domain.NewValidation("unknown mode",
			domain.FieldError{Field: "mode", Message: "must be offline or online"})
	}
	seats := in.DeviceSeats
	if seats <= 0 {
		seats = domain.StandardSeats
	}
	if seats > 500 {
		return domain.License{}, domain.NewValidation("too many seats",
			domain.FieldError{Field: "deviceSeats", Message: "must be 500 or fewer"})
	}
	months := in.Months
	if in.Perpetual && mode != domain.ModeOffline {
		return domain.License{}, domain.NewValidation("perpetual needs the offline tier",
			domain.FieldError{Field: "perpetual", Message: "a perpetual licence is offline only"})
	}
	if !in.Perpetual {
		if months <= 0 {
			months = 1
		}
		if months > 120 {
			return domain.License{}, domain.NewValidation("term too long",
				domain.FieldError{Field: "months", Message: "must be 120 or fewer"})
		}
	}

	if err := requireStoreAccess(ctx, s.repos, actor, in.StoreID); err != nil {
		return domain.License{}, err
	}

	now := s.now()
	before, _ := s.repos.License.GetLive(ctx, in.StoreID)

	var expiresAt *time.Time
	if !in.Perpetual {
		end := now.AddDate(0, months, 0)
		expiresAt = &end
	}

	lic, err := s.repos.License.Renew(ctx, in.StoreID, plan, mode, seats, expiresAt)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			lic, err = s.repos.License.Create(ctx, domain.License{
				ID:          uuid.New(),
				StoreID:     in.StoreID,
				Plan:        plan,
				Mode:        mode,
				DeviceSeats: seats,
				StartsAt:    now,
				ExpiresAt:   expiresAt,
			})
		}
		if err != nil {
			return domain.License{}, err
		}
	}

	if err := s.auditLicenseChange(ctx, domain.Actor{StoreID: in.StoreID}, "license.grant", lic.ID,
		licenseAuditState(before), licenseAuditState(lic)); err != nil {
		return domain.License{}, err
	}
	return lic, nil
}
