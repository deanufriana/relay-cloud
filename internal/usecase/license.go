package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// LicenseUsecase answers "may this terminal do management work" without ever answering
// "may this terminal sell".
//
// Status is the only call the running app makes, and it is safe to make on every boot: it
// creates the trial a store has never had, hands out a seat if there is room, and returns a
// signed claim the terminal can verify with no network at all.
//
// Signing is Ed25519 and asymmetric on purpose. The server holds the private key and the app
// ships only the public key, so an offline terminal can check a claim is genuine without
// being able to mint one. A symmetric MAC would mean the app holds the secret too, and every
// copy of the app would be a licence-issuing machine.
type LicenseUsecase interface {
	Status(ctx context.Context, actor domain.Actor, deviceID uuid.UUID) (LicenseView, error)
	Activate(ctx context.Context, actor domain.Actor, in ActivateLicenseInput) (LicenseView, error)
	// RedeemKey applies a single-use activation key to the actor's store.
	RedeemKey(ctx context.Context, actor domain.Actor, rawKey string, deviceID uuid.UUID) (LicenseView, error)
	// CreateKey mints a key. Super-admin only: the vendor issues keys, a store redeems one.
	CreateKey(ctx context.Context, actor domain.Actor, in CreateKeyInput) (IssuedKey, error)
	// Grant sets a named store's licence directly. Super-admin only: the vendor back office,
	// applied after a manual transfer, so no key is minted and no terminal is touched.
	Grant(ctx context.Context, actor domain.Actor, in GrantInput) (domain.License, error)
	Revoke(ctx context.Context, actor domain.Actor) error
}

// LicenseSigner signs the claim. It is an interface so the usecase does not depend on
// crypto, and so a dev build can run without a key.
type LicenseSigner interface {
	// PublicKey is the raw 32-byte Ed25519 key, base64url without padding, which is the form
	// the app embeds.
	PublicKey() string
	Sign(payload []byte) (signature string, err error)
}

// LicenseView is what the client receives, and it is what the signed claim carries.
//
// `Claim` is opaque to the client on purpose: it verifies the signature over the payload and
// then reads the payload it just verified. A client that trusted the loose fields while the
// claim sat next to them would be trusting an unsigned duplicate.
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
	// PublicKey travels with the claim so a client provisioned before a key rotation can
	// still fetch the key it should be verifying with.
	PublicKey string `json:"publicKey"`
	// Claim is base64url(payload) + "." + base64url(signature).
	Claim string `json:"claim"`
}

// CanUseManagement is the single gate the client asks. Selling is never gated.
func (v LicenseView) CanUseManagement() bool { return v.State == domain.LicenseActive }

// ActivateLicenseInput buys or renews. Months of zero is read as "one month" so a renewal
// cannot be sent with an empty field and silently expire the next day.
type ActivateLicenseInput struct {
	Plan        domain.Plan
	Mode        domain.LicenseMode
	DeviceSeats int
	Months      int
	DeviceID    uuid.UUID
}

// CreateKeyInput mints an activation key. Empty fields take the same defaults as Activate.
type CreateKeyInput struct {
	Plan        domain.Plan
	Mode        domain.LicenseMode
	Months      int
	DeviceSeats int
}

// GrantInput sets a named store's licence from the vendor back office. Empty fields take the same
// defaults as Activate, and a zero store id is an error rather than a default.
//
// Perpetual is the offline tier's one-time purchase: the licence never expires. It is only valid
// with ModeOffline, because a subscription with no end date is not a thing the vendor sells.
type GrantInput struct {
	StoreID     uuid.UUID
	Plan        domain.Plan
	Mode        domain.LicenseMode
	Months      int
	DeviceSeats int
	Perpetual   bool
}

// IssuedKey carries the raw key exactly once. It is never stored or returned again: only its
// hash is kept, so this value is the vendor's only chance to record it.
type IssuedKey struct {
	RawKey string
	Key    domain.LicenseKey
}

// licensePayload is the signed body. It repeats the loose fields on purpose: the claim has
// to stand on its own, because a terminal reading it offline has nothing to compare it to.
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

// NewLicenseService wires the service.
//
// The aggregate repository is passed rather than three loose repos because the tenant check
// needs Member and Store, and every other usecase here takes the same shape. `now` is
// injected so the 30-day trial and the grace deadline are testable without sleeping.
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

// liveOrTrial reads the live licence, creating the 30-day trial the first time a store asks.
// A missing row is the normal state of a new store, not an error to report.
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
		// Two terminals booting at the same instant both see no licence and both insert.
		// The unique index turns the loser into a conflict, so the winner's row is read
		// back instead of the trial starting twice with two different clocks.
		if errors.Is(err, domain.ErrDuplicate) {
			return s.repos.License.GetLive(ctx, storeID)
		}
		return domain.License{}, err
	}
	return created, nil
}

// resolve assigns or refuses a seat and builds the status the client reads.
func (s *licenseService) resolve(
	ctx context.Context, lic domain.License, deviceID uuid.UUID, now time.Time,
) (LicenseView, error) {
	if deviceID == uuid.Nil {
		return LicenseView{}, domain.NewValidation("deviceId is required",
			domain.FieldError{Field: "deviceId", Message: "the licence is held by a terminal, so its id is required"})
	}

	activeSeats, err := s.repos.License.CountSeats(ctx, lic.ID)
	if err != nil {
		return LicenseView{}, err
	}

	seat := domain.SeatExhausted
	if _, err := s.repos.License.GetSeat(ctx, lic.ID, deviceID); err == nil {
		seat = domain.SeatHeld
	} else if errors.Is(err, domain.ErrNotFound) {
		if !lic.DeviceSeatsExhausted(activeSeats, deviceID, false) {
			if _, err := s.repos.License.UpsertSeat(ctx, lic.ID, lic.StoreID, deviceID); err != nil {
				return LicenseView{}, err
			}
			activeSeats++
			seat = domain.SeatAssigned
		}
	} else {
		return LicenseView{}, err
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

// sign attaches the public key and the signed claim.
//
// It takes a pointer because it writes back: a value receiver would sign a copy and hand the
// caller an empty claim, which is a failure that looks like success on every layer above it
// and only shows up as "management features closed" on a terminal with no network.
//
// The payload is marshalled once and signed as-is: re-marshalling to verify would depend on
// field order and rounding agreeing twice, which is exactly the class of bug a signature is
// supposed to make impossible.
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
	body, err := json.Marshal(payload)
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

func (s *licenseService) Activate(
	ctx context.Context, actor domain.Actor, in ActivateLicenseInput,
) (LicenseView, error) {
	// Activate has no payment or key check, so only a super-admin may call it.
	// Store owners upgrade with a single-use key via RedeemKey.
	if !actor.IsSuperAdmin {
		return LicenseView{}, domain.ErrForbidden
	}
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return LicenseView{}, err
	}

	plan := in.Plan
	if plan == "" {
		plan = domain.PlanStandard
	}
	if plan != domain.PlanTrial && plan != domain.PlanStandard {
		return LicenseView{}, domain.NewValidation("unknown plan",
			domain.FieldError{Field: "plan", Message: "must be trial or standard"})
	}
	mode := in.Mode
	if mode == "" {
		mode = domain.ModeOnline
	}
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
			// No row to renew means the store never asked for a status, so activation
			// creates rather than fails.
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

	// A purchase is exactly the kind of fact an owner disputes later, so it lands in the
	// audit log beside every other change to the store.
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
	if !actor.Role.AtLeast(domain.RoleOwner) && !actor.IsSuperAdmin {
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

// RedeemKey applies a single-use activation key to the actor's store.
//
// The store is the actor's own, never a body field: a key moves the redeeming store, so letting a
// caller name the store would be a way to spend someone else's key on your own licence.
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
		// The update is the single-use guard: if two redemptions race, the loser gets no rows.
		if _, err := repos.License.RedeemKey(ctx, hash, actor.StoreID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrStateConflict
			}
			return err
		}

		before, _ := repos.License.GetLive(ctx, actor.StoreID)
		expiresAt := now.AddDate(0, key.Months, 0)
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

	view, err := s.resolve(ctx, lic, deviceID, now)
	if err != nil {
		return LicenseView{}, err
	}
	if err := s.sign(&view); err != nil {
		return LicenseView{}, err
	}
	return view, nil
}

// CreateKey mints an activation key. Super-admin only: keys are the vendor's, not a store's.
func (s *licenseService) CreateKey(
	ctx context.Context, actor domain.Actor, in CreateKeyInput,
) (IssuedKey, error) {
	if !actor.IsSuperAdmin {
		return IssuedKey{}, domain.ErrForbidden
	}
	plan := in.Plan
	if plan == "" {
		plan = domain.PlanStandard
	}
	if plan != domain.PlanTrial && plan != domain.PlanStandard {
		return IssuedKey{}, domain.NewValidation("unknown plan",
			domain.FieldError{Field: "plan", Message: "must be trial or standard"})
	}
	mode := in.Mode
	if mode == "" {
		mode = domain.ModeOnline
	}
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

// Grant sets a named store's licence. Super-admin only: this is the vendor's back office, so a
// store owner cannot grant themselves the online tier. No key is minted and no terminal is
// touched; the change is read by the next GET /license/status, which is the owner's login.
func (s *licenseService) Grant(
	ctx context.Context, actor domain.Actor, in GrantInput,
) (domain.License, error) {
	if !actor.IsSuperAdmin {
		return domain.License{}, domain.ErrForbidden
	}
	if in.StoreID == uuid.Nil {
		return domain.License{}, domain.NewValidation("storeId is required",
			domain.FieldError{Field: "storeId", Message: "a grant names the store it applies to"})
	}

	plan := in.Plan
	if plan == "" {
		plan = domain.PlanStandard
	}
	if plan != domain.PlanTrial && plan != domain.PlanStandard {
		return domain.License{}, domain.NewValidation("unknown plan",
			domain.FieldError{Field: "plan", Message: "must be trial or standard"})
	}
	mode := in.Mode
	if mode == "" {
		mode = domain.ModeOnline
	}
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

	// A super admin may name any store; requireStoreAccess confirms it exists so a typo is a
	// not-found rather than a licence row pointing at nothing.
	if err := requireStoreAccess(ctx, s.repos, actor, in.StoreID); err != nil {
		return domain.License{}, err
	}

	now := s.now()
	before, _ := s.repos.License.GetLive(ctx, in.StoreID)

	// A perpetual grant has no end date at all: nil expires_at is what the client reads as
	// "never expires".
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

	// The actor is the vendor, not a store user, so the audit names the target store and carries
	// no actor id: auditLicenseChange omits a nil one.
	if err := s.auditLicenseChange(ctx, domain.Actor{StoreID: in.StoreID}, "license.grant", lic.ID,
		licenseAuditState(before), licenseAuditState(lic)); err != nil {
		return domain.License{}, err
	}
	return lic, nil
}

// newActivationKey mints a raw key and the hash that is stored. Ten random bytes become sixteen
// base32 characters, grouped so a human can read them off a screen and type them.
func newActivationKey() (raw, hash string, err error) {
	buf := make([]byte, 10)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf)
	raw = encoded[0:4] + "-" + encoded[4:8] + "-" + encoded[8:12] + "-" + encoded[12:16]
	return raw, hashActivationKey(raw), nil
}

// hashActivationKey normalises before hashing, so a key typed with or without dashes, in any case,
// still resolves to the same row.
func hashActivationKey(raw string) string {
	normalised := strings.ToUpper(
		strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(raw), "-", ""), " ", ""),
	)
	sum := sha256.Sum256([]byte(normalised))
	return hex.EncodeToString(sum[:])
}

// auditLicenseChange writes one row to the existing audit log.
//
// It goes through AuditRepo.Create like every other change in the system, so a licence
// purchase shows up in the same place an owner already looks for a price change. A separate
// licence-only log would be one more place to remember to read.
func (s *licenseService) auditLicenseChange(
	ctx context.Context, actor domain.Actor, action string, entityID uuid.UUID,
	before, after string,
) error {
	return auditWith(ctx, s.repos, actor, action, entityID, before, after)
}

func auditWith(
	ctx context.Context, repos repository.Repository, actor domain.Actor, action string,
	entityID uuid.UUID, before, after string,
) error {
	storeID := actor.StoreID
	entry := repository.AuditEntry{
		ID:         uuid.New(),
		StoreID:    &storeID,
		Action:     action,
		EntityType: "license",
		EntityID:   &entityID,
		Before:     []byte(before),
		After:      []byte(after),
	}
	// The vendor back office (Grant) has no user behind it and audit_logs.actor_id is nullable,
	// so an absent actor is written as NULL rather than a uuid that references nothing.
	if actor.UserID != uuid.Nil {
		actorID := actor.UserID
		entry.ActorID = &actorID
	}
	return repos.Audit.Create(ctx, entry)
}

// licenseAuditState is the audit's before/after value: the numbers a shop argues about.
func licenseAuditState(l domain.License) string {
	if l.ID == uuid.Nil {
		return "{}"
	}
	state, _ := json.Marshal(map[string]any{
		"plan":        string(l.Plan),
		"deviceSeats": l.DeviceSeats,
		"expiresAt":   l.ExpiresAt,
		"revokedAt":   l.RevokedAt,
	})
	return string(state)
}
