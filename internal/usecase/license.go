package usecase

import (
	"context"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

// LicenseUsecase gates management features without blocking sales.
// Key/grant/activate mutations live in license_keys.go; audit/hashing live in license_audit.go.
type LicenseUsecase interface {
	Status(ctx context.Context, actor domain.Actor, deviceID uuid.UUID) (LicenseView, error)
	Summary(ctx context.Context, actor domain.Actor) (LicenseSummary, error)
	Activate(ctx context.Context, actor domain.Actor, in ActivateLicenseInput) (LicenseView, error)
	RedeemKey(ctx context.Context, actor domain.Actor, rawKey string, deviceID uuid.UUID) (LicenseView, error)
	CreateKey(ctx context.Context, actor domain.Actor, in CreateKeyInput) (IssuedKey, error)
	Grant(ctx context.Context, actor domain.Actor, in GrantInput) (domain.License, error)
	Revoke(ctx context.Context, actor domain.Actor) error
}

// LicenseSummary is the read-only store-level licence view for the web console (no seat claimed).
type LicenseSummary struct {
	StoreID     uuid.UUID           `json:"storeId"`
	Plan        domain.Plan         `json:"plan"`
	Mode        domain.LicenseMode  `json:"mode"`
	State       domain.LicenseState `json:"state"`
	DeviceSeats int                 `json:"deviceSeats"`
	ActiveSeats int                 `json:"activeSeats"`
	StartsAt    time.Time           `json:"startsAt"`
	ExpiresAt   *time.Time          `json:"expiresAt"`
	GraceUntil  time.Time           `json:"graceUntil"`
}

type LicenseSigner interface {
	PublicKey() string // raw 32-byte Ed25519 key, base64url without padding
	Sign(payload []byte) (signature string, err error)
}

type LicenseView struct {
	StoreID     uuid.UUID           `json:"storeId"`
	DeviceID    uuid.UUID           `json:"deviceId"`
	Plan        domain.Plan         `json:"plan"`
	Mode        domain.LicenseMode  `json:"mode"`
	State       domain.LicenseState `json:"state"`
	Seat        domain.SeatStatus   `json:"seat"`
	DeviceSeats int                 `json:"deviceSeats"`
	ActiveSeats int                 `json:"activeSeats"`
	StartsAt    time.Time           `json:"startsAt"`
	ExpiresAt   *time.Time          `json:"expiresAt"`
	GraceUntil  time.Time           `json:"graceUntil"`
	IssuedAt    time.Time           `json:"issuedAt"`
	PublicKey   string              `json:"publicKey"`
	Claim       string              `json:"claim"` // base64url(payload) + "." + base64url(signature)
}

func (v LicenseView) CanUseManagement() bool { return v.State == domain.LicenseActive }

type ActivateLicenseInput struct {
	Plan        domain.Plan
	Mode        domain.LicenseMode
	DeviceSeats int
	Months      int
	DeviceID    uuid.UUID
}

type CreateKeyInput struct {
	Plan        domain.Plan
	Mode        domain.LicenseMode
	Months      int
	DeviceSeats int
}

type GrantInput struct {
	StoreID     uuid.UUID
	Plan        domain.Plan
	Mode        domain.LicenseMode
	Months      int
	DeviceSeats int
	Perpetual   bool // offline tier only
}

type IssuedKey struct {
	RawKey string
	Key    domain.LicenseKey
}

type licensePayload struct {
	Version     int                 `json:"v"`
	StoreID     uuid.UUID           `json:"storeId"`
	DeviceID    uuid.UUID           `json:"deviceId"`
	Plan        domain.Plan         `json:"plan"`
	Mode        domain.LicenseMode  `json:"mode"`
	State       domain.LicenseState `json:"state"`
	Seat        domain.SeatStatus   `json:"seat"`
	DeviceSeats int                 `json:"deviceSeats"`
	ActiveSeats int                 `json:"activeSeats"`
	StartsAt    time.Time           `json:"startsAt"`
	ExpiresAt   *time.Time          `json:"expiresAt"`
	GraceUntil  time.Time           `json:"graceUntil"`
	IssuedAt    time.Time           `json:"issuedAt"`
}

type licenseService struct {
	repos  repository.Repository
	txm    repository.TxManager
	signer LicenseSigner
	now    func() time.Time
}

func NewLicenseService(
	repos repository.Repository,
	txm repository.TxManager,
	signer LicenseSigner,
	now func() time.Time,
) LicenseUsecase {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &licenseService{repos: repos, txm: txm, signer: signer, now: now}
}

func (s *licenseService) Status(
	ctx context.Context, actor domain.Actor, deviceID uuid.UUID,
) (LicenseView, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return LicenseView{}, err
	}
	now := s.now()

	lic, err := s.liveOrTrial(ctx, actor.StoreID, now)
	if err != nil {
		return LicenseView{}, err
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

func (s *licenseService) Summary(
	ctx context.Context, actor domain.Actor,
) (LicenseSummary, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return LicenseSummary{}, err
	}
	now := s.now()

	lic, err := s.liveOrTrial(ctx, actor.StoreID, now)
	if err != nil {
		return LicenseSummary{}, err
	}
	activeSeats, err := s.repos.License.CountSeats(ctx, lic.ID)
	if err != nil {
		return LicenseSummary{}, err
	}

	state := lic.State(now)
	summary := LicenseSummary{
		StoreID:     lic.StoreID,
		Plan:        lic.Plan,
		Mode:        lic.Mode,
		State:       state,
		DeviceSeats: lic.DeviceSeats,
		ActiveSeats: activeSeats,
		StartsAt:    lic.StartsAt,
		ExpiresAt:   lic.ExpiresAt,
	}
	if state != domain.LicenseActive {
		if deadline := lic.GraceDeadline(); deadline != nil {
			summary.GraceUntil = *deadline
		}
	}
	return summary, nil
}

func (s *licenseService) liveOrTrial(
	ctx context.Context, storeID uuid.UUID, now time.Time,
) (domain.License, error) {
	lic, err := s.repos.License.GetLive(ctx, storeID)
	if err == nil {
		return lic, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.License{}, err
	}

	trial := domain.NewTrialLicense(storeID, now)
	created, err := s.repos.License.Create(ctx, trial)
	if err != nil {
		if errors.Is(err, domain.ErrDuplicate) {
			return s.repos.License.GetLive(ctx, storeID)
		}
		return domain.License{}, err
	}
	return created, nil
}

func (s *licenseService) resolve(
	ctx context.Context, lic domain.License, deviceID uuid.UUID, now time.Time,
) (LicenseView, error) {
	if deviceID == uuid.Nil() {
		return LicenseView{}, domain.NewValidation("deviceId is required",
			domain.FieldError{Field: "deviceId", Message: "the licence is held by a terminal, so its id is required"})
	}

	seat := domain.SeatExhausted
	var activeSeats int
	assign := func(ctx context.Context, repos repository.Repository) error {
		lockedLic := lic
		if s.txm != nil {
			var err error
			lockedLic, err = repos.License.GetLiveForUpdate(ctx, lic.StoreID)
			if err != nil {
				return err
			}
		}
		var err error
		activeSeats, err = repos.License.CountSeats(ctx, lockedLic.ID)
		if err != nil {
			return err
		}
		if _, err := repos.License.GetSeat(ctx, lockedLic.ID, deviceID); err == nil {
			seat = domain.SeatHeld
			return nil
		} else if errors.Is(err, domain.ErrNotFound) {
			// A revoked seat must stay exhausted on status checks so the terminal auto-logs out
			// immediately; only a fresh login re-claims the seat via UpsertSeat.
			if revoked, rErr := repos.License.IsSeatRevoked(ctx, lockedLic.ID, deviceID); rErr != nil {
				return rErr
			} else if revoked {
				return nil
			}
			if !lockedLic.DeviceSeatsExhausted(activeSeats, deviceID, false) {
				if _, err := repos.License.UpsertSeat(ctx, lockedLic.ID, lockedLic.StoreID, deviceID); err != nil {
					return err
				}
				activeSeats++
				seat = domain.SeatAssigned
			}
			return nil
		} else {
			return err
		}
	}
	if s.txm != nil {
		if err := s.txm.InTx(ctx, assign); err != nil {
			return LicenseView{}, err
		}
	} else {
		if err := assign(ctx, s.repos); err != nil {
			return LicenseView{}, err
		}
	}

	state := lic.State(now)
	view := LicenseView{
		StoreID:     lic.StoreID,
		DeviceID:    deviceID,
		Plan:        lic.Plan,
		Mode:        lic.Mode,
		State:       state,
		Seat:        seat,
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

func (s *licenseService) sign(view *LicenseView) error {
	payload := licensePayload{
		Version:     1,
		StoreID:     view.StoreID,
		DeviceID:    view.DeviceID,
		Plan:        view.Plan,
		Mode:        view.Mode,
		State:       view.State,
		Seat:        view.Seat,
		DeviceSeats: view.DeviceSeats,
		ActiveSeats: view.ActiveSeats,
		StartsAt:    view.StartsAt,
		ExpiresAt:   view.ExpiresAt,
		GraceUntil:  view.GraceUntil,
		IssuedAt:    view.IssuedAt,
	}
	body, err := json.Marshal(payload, json.Deterministic(true))
	if err != nil {
		return err
	}
	encoded := base64.RawURLEncoding.EncodeToString(body)
	signature, err := s.signer.Sign([]byte(encoded))
	if err != nil {
		return fmt.Errorf("sign license claim: %w", err)
	}
	view.PublicKey = s.signer.PublicKey()
	view.Claim = encoded + "." + signature
	return nil
}
