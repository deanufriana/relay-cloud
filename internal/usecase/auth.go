package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/pkg/invoice"
	"gitlab.com/pos-system3031735/server/internal/pkg/money"
	"gitlab.com/pos-system3031735/server/internal/pkg/validation"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// AuthInput is the caller context for every auth operation: who is acting, from where.
type AuthInput struct {
	Actor     domain.Actor
	RequestID string
	IP        netip.Addr
	UserAgent string
}

// RegisterInput is the first-run bootstrap body (§9.1): store and owner in one shot.
type RegisterInput struct {
	Store RegisterStoreInput
	Owner RegisterOwnerInput
}

type RegisterStoreInput struct {
	Name     string
	Address  string
	Phone    string
	NPWP     string
	Whatsapp string
	City     string
	Province string
	Timezone string
}

type RegisterOwnerInput struct {
	Username string
	Email    string
	FullName string
	Password string
}

// LoginInput is POST /auth/login.
type LoginInput struct {
	Handle   string // username OR email
	Password string
	// DeviceID links the session to a POS terminal so the refresh token is bound to it.
	DeviceID *uuid.UUID
}

// AuthResult is what login, register and refresh all return.
type AuthResult struct {
	AccessToken  string      `json:"accessToken"`
	RefreshToken string      `json:"refreshToken"`
	ExpiresIn    int         `json:"expiresIn"`
	RefreshTTL   int         `json:"refreshExpiresIn"`
	User         AuthUser    `json:"user"`
	Stores       []AuthStore `json:"stores"`
	// NextStep tells a client what to do next without making it infer one from the store
	// count (BR-001.5). Additive: a client that does not know the field keeps working.
	NextStep string `json:"nextStep"`
}

// NextStep values. Kept as constants so a client can switch on them instead of comparing
// strings, and so a typo cannot reach the wire.
const (
	// NextStepSelectStore means the caller has more than one store and must choose.
	NextStepSelectStore = "select_store"
	// NextStepOpenConsole means the caller has exactly one authorized store.
	NextStepOpenConsole = "open_console"
)

// AuthUser is the user projection. passwordHash is absent by construction, not by
// filtering: the DTO is built field by field (§9.3).
type AuthUser struct {
	ID           uuid.UUID `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	FullName     string    `json:"fullName"`
	Phone        string    `json:"phone"`
	AvatarURL    string    `json:"avatarUrl,omitempty"`
	IsSuperAdmin bool      `json:"isSuperAdmin"`
	// Status is required by the contract's User schema and was missing from
	// /auth/me, so a client could not tell an active account from a disabled one.
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt,omitempty"`
}

// AuthStore is one membership with the role held in that store.
type AuthStore struct {
	ID       uuid.UUID   `json:"id"`
	Name     string      `json:"name"`
	Role     domain.Role `json:"role"`
	Timezone string      `json:"timezone"`
	Currency string      `json:"currency"`
}

// MeResult is GET /auth/me.
type MeResult struct {
	User        AuthUser        `json:"user"`
	Memberships []MembershipDTO `json:"memberships"`
}

// MembershipDTO is one entry of the memberships array.
//
// TaxRate is the exact decimal string ("0.1100"), matching the contract and the
// transaction and store projections. It was a float32, which put a binary float in
// a numeric(5,4) field and disagreed with every other place the same rate appears.
type MembershipDTO struct {
	StoreID       uuid.UUID   `json:"storeId"`
	StoreName     string      `json:"storeName"`
	Role          domain.Role `json:"role"`
	Status        string      `json:"status"`
	Timezone      string      `json:"timezone"`
	Currency      string      `json:"currency"`
	TaxEnabled    bool        `json:"taxEnabled"`
	TaxRate       string      `json:"taxRate"`
	PriceRounding int64       `json:"priceRounding"`
	InvoiceFormat string      `json:"invoiceFormat"`
}

// AuthConfig is the slice of config the auth usecase needs.
type AuthConfig struct {
	AllowRegistration bool
	AllowWhenNoStores bool
	RefreshTTL        time.Duration
	CredentialTTL     time.Duration
}

// AuthUsecase owns login, registration, token rotation and password management (§9.1).
type AuthUsecase interface {
	Register(ctx context.Context, in RegisterInput, auth AuthInput) (*AuthResult, error)
	Login(ctx context.Context, in LoginInput, auth AuthInput) (*AuthResult, error)
	Refresh(ctx context.Context, refreshToken string, auth AuthInput) (*AuthResult, error)
	Logout(ctx context.Context, refreshToken string, auth AuthInput) error
	Me(ctx context.Context, userID uuid.UUID) (*MeResult, error)
	ForgotPassword(ctx context.Context, email string, auth AuthInput) error
	ResetPassword(ctx context.Context, token, newPassword string, auth AuthInput) error
	ChangePassword(ctx context.Context, userID uuid.UUID, current, next string, auth AuthInput) error
	// Authenticate verifies an access token and returns its claims. Used by middleware.
	Authenticate(ctx context.Context, accessToken string) (*Claims, error)
	IssueResetLink(ctx context.Context, email string) (string, error)
}

type authService struct {
	repos  repository.Repository
	txm    repository.TxManager
	tokens *TokenIssuer
	cfg    AuthConfig
}

// NewAuthService builds the usecase.
func NewAuthService(repos repository.Repository, txm repository.TxManager, tokens *TokenIssuer, cfg AuthConfig) *authService {
	return &authService{
		repos:  repos,
		txm:    txm,
		tokens: tokens,
		cfg:    cfg,
	}
}

// validateRegister checks the first-run bootstrap body. It lives here rather than in
// internal/pkg/validation because it needs the usecase input structs, and that package
// must not depend on this one.
func validateRegister(in RegisterInput) error {
	var fields []domain.FieldError

	if strings.TrimSpace(in.Store.Name) == "" {
		fields = append(fields, domain.FieldError{Field: "store.name", Message: "is required"})
	}
	if strings.TrimSpace(in.Owner.FullName) == "" {
		fields = append(fields, domain.FieldError{Field: "owner.fullName", Message: "is required"})
	}
	if err := validation.ValidateUsername(in.Owner.Username); err != nil {
		fields = append(fields, domain.FieldError{Field: "owner.username", Message: err.Error()})
	}
	if err := validation.ValidateEmail(in.Owner.Email); err != nil {
		fields = append(fields, domain.FieldError{Field: "owner.email", Message: err.Error()})
	}
	if err := validation.ValidatePassword(in.Owner.Password); err != nil {
		fields = append(fields, domain.FieldError{Field: "owner.password", Message: err.Error()})
	}
	if len(fields) > 0 {
		return domain.NewValidation("invalid registration", fields...)
	}
	return nil
}

// Register creates a store, its owner, the membership and the seeded catalogue and
// settings in ONE transaction (§9.1, §9.2).
func (s *authService) Register(ctx context.Context, in RegisterInput, auth AuthInput) (*AuthResult, error) {
	if err := validateRegister(in); err != nil {
		return nil, err
	}
	// Two deployment modes, one of them the default (BR-001.1):
	//
	//	ALLOW_REGISTRATION set   -> public signup, always on
	//	ALLOW_REGISTRATION unset -> bootstrap only: the first store of a fresh install,
	//	                             and nothing once the database has one
	//
	// The previous condition was `count > 0 && !AllowWhenNoStores`, which is true for both
	// the "operator said nothing" and the "operator closed it" cases, so the default ended
	// up permanently open: a deployment that never set the flag accepted tenants from the
	// public internet. Bootstrap is exactly `count == 0 && AllowWhenNoStores`.
	if !s.cfg.AllowRegistration {
		count, err := s.repos.Store.Count(ctx)
		if err != nil {
			return nil, err
		}
		if count != 0 || !s.cfg.AllowWhenNoStores {
			return nil, domain.NewValidation("registration is closed")
		}
	}

	storeID := uuid.Must(uuid.NewV7())
	userID := uuid.Must(uuid.NewV7())
	hash, err := s.tokens.HashPassword(in.Owner.Password)
	if err != nil {
		return nil, err
	}
	tz := in.Store.Timezone
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	store := domain.Store{
		ID:              storeID,
		Name:            strings.TrimSpace(in.Store.Name),
		Address:         strings.TrimSpace(in.Store.Address),
		Phone:           strings.TrimSpace(in.Store.Phone),
		Whatsapp:        strings.TrimSpace(in.Store.Whatsapp),
		NPWP:            strings.TrimSpace(in.Store.NPWP),
		City:            strings.TrimSpace(in.Store.City),
		Province:        strings.TrimSpace(in.Store.Province),
		Timezone:        tz,
		Currency:        "IDR",
		TaxRateBP:       1100, // 0.1100, §5.4 default
		PriceRounding:   0,
		InvoiceFormat:   invoice.DefaultFormat,
		InvoiceSeqWidth: invoice.DefaultSeqWidth,
		IsActive:        true,
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return nil, domain.NewValidation("unknown timezone", domain.FieldError{Field: "store.timezone", Message: tz})
	}

	err = s.txm.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		if _, err := repos.Store.Create(ctx, store); err != nil {
			return err
		}
		owner := domain.User{
			ID:           userID,
			Username:     strings.ToLower(strings.TrimSpace(in.Owner.Username)),
			Email:        strings.ToLower(strings.TrimSpace(in.Owner.Email)),
			FullName:     strings.TrimSpace(in.Owner.FullName),
			PasswordHash: hash,
			Status:       "active",
		}
		if _, err := repos.User.Create(ctx, owner); err != nil {
			return err
		}
		if _, err := repos.Member.Create(ctx, domain.StoreMember{
			ID: uuid.Must(uuid.NewV7()), StoreID: storeID, UserID: userID,
			Role: domain.RoleOwner, Status: "active",
		}); err != nil {
			return err
		}
		if err := seedStore(ctx, repos, storeID); err != nil {
			return err
		}
		// The trial is written here rather than lazily on the first /license/status read:
		// a registered store must never exist without the entitlement it was promised, and a
		// transaction is the only place where "either both or neither" is actually true.
		trial := domain.NewTrialLicense(storeID, time.Now().UTC())
		if _, err := repos.License.Create(ctx, trial); err != nil {
			return fmt.Errorf("create trial licence: %w", err)
		}
		if err := audit(ctx, repos, auth, repository.AuditEntry{
			ID: uuid.Must(uuid.NewV7()), StoreID: &storeID, ActorID: &userID,
			Action: "store.create", EntityType: "store", EntityID: &storeID,
			After: jsonRaw(map[string]any{"name": store.Name, "owner": owner.Username}),
		}); err != nil {
			return err
		}
		return audit(ctx, repos, auth, repository.AuditEntry{
			ID: uuid.Must(uuid.NewV7()), StoreID: &storeID, ActorID: &userID,
			Action: "license.grant", EntityType: "license", EntityID: &trial.ID,
			After: jsonRaw(map[string]any{
				"plan": string(trial.Plan), "mode": string(trial.Mode),
				"deviceSeats": trial.DeviceSeats, "trialDays": domain.TrialDays,
			}),
		})
	})
	if err != nil {
		return nil, err
	}

	return s.issue(ctx, userID, auth)
}

// Login verifies credentials and issues tokens. Failures are deliberately
// indistinguishable: wrong handle and wrong password both return INVALID_CREDENTIALS.
func (s *authService) Login(ctx context.Context, in LoginInput, auth AuthInput) (*AuthResult, error) {
	handle := normaliseHandle(in.Handle)
	user, err := s.repos.User.GetByLogin(ctx, handle)
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) {
			return nil, err
		}
		// Spend the same time as a real compare so a missing account cannot be
		// distinguished by response latency (§9.1).
		s.tokens.DummyVerify()
		_ = audit(ctx, s.repos, auth, repository.AuditEntry{
			ID: uuid.Must(uuid.NewV7()), Action: "auth.login_failed",
			EntityType: "user", After: jsonRaw(map[string]any{"handle": handle}),
		})
		return nil, domain.ErrInvalidCredentials
	}
	if !s.tokens.VerifyPassword(user.PasswordHash, in.Password) {
		_ = audit(ctx, s.repos, auth, repository.AuditEntry{
			ID: uuid.Must(uuid.NewV7()), Action: "auth.login_failed",
			EntityType: "user", EntityID: &user.ID,
			After: jsonRaw(map[string]any{"handle": handle}),
		})
		return nil, domain.ErrInvalidCredentials
	}
	if !user.Active() {
		return nil, domain.ErrInvalidCredentials
	}

	if in.DeviceID != nil {
		// A device outside the user's stores would let a valid token act on another
		// tenant's terminal, so it is rejected rather than trusted.
		if err := s.ensureDeviceForUser(ctx, user.ID, *in.DeviceID); err != nil {
			return nil, err
		}
		auth.Actor.DeviceID = in.DeviceID
	}
	_ = s.repos.User.TouchLastLogin(ctx, user.ID)
	_ = audit(ctx, s.repos, auth, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), ActorID: &user.ID, Action: "auth.login",
		EntityType: "user", EntityID: &user.ID,
	})
	return s.issue(ctx, user.ID, auth)
}

// Refresh rotates the refresh token: the presented one is revoked and a new pair issued.
func (s *authService) Refresh(ctx context.Context, refreshToken string, auth AuthInput) (*AuthResult, error) {
	hash := HashToken(refreshToken)
	var stored repository.RefreshToken
	err := s.txm.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		var err error
		stored, err = repos.Token.GetRefreshTokenByHash(ctx, hash)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrUnauthenticated
			}
			return err
		}
		if stored.RevokedAt != nil || stored.ExpiresAt.Before(time.Now().UTC()) {
			return domain.ErrUnauthenticated
		}
		user, err := repos.User.Get(ctx, stored.UserID)
		if err != nil {
			return err
		}
		if !user.Active() {
			return domain.ErrUnauthenticated
		}
		return repos.Token.RevokeRefreshToken(ctx, stored.ID)
	})
	if err != nil {
		return nil, err
	}
	if auth.Actor.DeviceID == nil && stored.DeviceID != nil {
		auth.Actor.DeviceID = stored.DeviceID
	}
	return s.issue(ctx, stored.UserID, auth)
}

// Logout revokes the presented refresh token. Idempotent (§9.1).
func (s *authService) Logout(ctx context.Context, refreshToken string, _ AuthInput) error {
	if strings.TrimSpace(refreshToken) == "" {
		return nil
	}
	stored, err := s.repos.Token.GetRefreshTokenByHash(ctx, HashToken(refreshToken))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil // already gone: still a successful logout
		}
		return err
	}
	return s.repos.Token.RevokeRefreshToken(ctx, stored.ID)
}

// Me returns the caller plus every store they belong to, with each store's role.
func (s *authService) Me(ctx context.Context, userID uuid.UUID) (*MeResult, error) {
	user, err := s.repos.User.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	memberships, err := s.repos.Member.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]MembershipDTO, 0, len(memberships))
	for _, m := range memberships {
		out = append(out, MembershipDTO{
			StoreID:       m.StoreID,
			StoreName:     m.StoreName,
			Role:          m.Role,
			Status:        m.Status,
			Timezone:      m.Timezone,
			Currency:      m.Currency,
			TaxEnabled:    m.TaxRateBP > 0,
			TaxRate:       money.FormatRateBP(m.TaxRateBP),
			PriceRounding: m.PriceRounding,
			InvoiceFormat: m.InvoiceFmt,
		})
	}
	return &MeResult{User: authUserFrom(user), Memberships: out}, nil
}

// ForgotPassword is not implemented: v1 has no mail transport in the mandated stack (§3),
// so there is nowhere to send a reset token.
//
// It answers 501 rather than a cheerful 202. A 202 that silently discards the token would
// leave a cashier locked out with no idea why, and a token logged to the server is not
// delivery. Recovery is /auth/dev/reset-link in non-production, and an admin resetting a
// password in production until SMTP exists.
func (s *authService) ForgotPassword(ctx context.Context, _ string, _ AuthInput) error {
	return domain.ErrNotImplemented
}

// IssueResetLink mints a reset token and RETURNS the link. It exists for the non-production
// /auth/dev/reset-link route, where the caller is a developer who can read it; it is not a
// delivery mechanism and must never be exposed in production.
func (s *authService) IssueResetLink(ctx context.Context, email string) (string, error) {
	user, err := s.repos.User.GetByLogin(ctx, normaliseHandle(email))
	if err != nil {
		return "", err
	}
	token, err := s.tokens.IssueResetToken(user.ID)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/reset-password?token=%s", token), nil
}

// ResetPassword consumes a reset token and revokes every existing session (§9.1).
func (s *authService) ResetPassword(ctx context.Context, token, newPassword string, auth AuthInput) error {
	if err := validation.ValidatePassword(newPassword); err != nil {
		return err
	}
	userID, err := s.tokens.ParseResetToken(token)
	if err != nil {
		return err
	}
	hash, err := s.tokens.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if _, err := s.repos.User.Update(ctx, userID, repository.UserPatch{PasswordHash: &hash}); err != nil {
		return err
	}
	if err := s.repos.Token.RevokeOtherRefreshTokens(ctx, userID, nil); err != nil {
		return err
	}
	return audit(ctx, s.repos, auth, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), ActorID: &userID, Action: "auth.password_reset",
		EntityType: "user", EntityID: &userID,
	})
}

// ChangePassword requires the current password and revokes all other sessions.
func (s *authService) ChangePassword(ctx context.Context, userID uuid.UUID, current, next string, auth AuthInput) error {
	if err := validation.ValidatePassword(next); err != nil {
		return err
	}
	user, err := s.repos.User.Get(ctx, userID)
	if err != nil {
		return err
	}
	if !s.tokens.VerifyPassword(user.PasswordHash, current) {
		return domain.ErrInvalidCredentials
	}
	hash, err := s.tokens.HashPassword(next)
	if err != nil {
		return err
	}
	if _, err := s.repos.User.Update(ctx, userID, repository.UserPatch{PasswordHash: &hash}); err != nil {
		return err
	}
	if err := s.repos.Token.RevokeOtherRefreshTokens(ctx, userID, nil); err != nil {
		return err
	}
	return audit(ctx, s.repos, auth, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), ActorID: &userID, Action: "auth.password_change",
		EntityType: "user", EntityID: &userID,
	})
}

// Authenticate verifies a bearer token.
func (s *authService) Authenticate(_ context.Context, accessToken string) (*Claims, error) {
	return s.tokens.ParseAccessToken(accessToken)
}

// issue mints the access/refresh pair and assembles the response body.
func (s *authService) issue(ctx context.Context, userID uuid.UUID, auth AuthInput) (*AuthResult, error) {
	user, err := s.repos.User.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	memberships, err := s.repos.Member.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Scope the access token to the caller's active store when there is exactly one, so
	// a single-store terminal does not need X-Store-Id on every call.
	var storeID uuid.UUID
	var role domain.Role
	if len(memberships) == 1 {
		storeID, role = memberships[0].StoreID, memberships[0].Role
	} else {
		for _, m := range memberships {
			if m.Status == "active" {
				storeID, role = m.StoreID, m.Role
				break
			}
		}
	}

	access, exp, err := s.tokens.IssueAccessToken(userID, storeID, role, user.IsSuperAdmin)
	if err != nil {
		return nil, err
	}
	rawRefresh, refreshHash, err := NewOpaqueToken()
	if err != nil {
		return nil, err
	}
	rt := repository.RefreshToken{
		ID: uuid.Must(uuid.NewV7()), UserID: userID, TokenHash: refreshHash,
		ExpiresAt: time.Now().UTC().Add(s.cfg.RefreshTTL),
	}
	if storeID != uuid.Nil {
		rt.StoreID = &storeID
	}
	if auth.Actor.DeviceID != nil {
		rt.DeviceID = auth.Actor.DeviceID
	}
	if err := s.repos.Token.CreateRefreshToken(ctx, rt); err != nil {
		return nil, err
	}

	stores := make([]AuthStore, 0, len(memberships))
	for _, m := range memberships {
		stores = append(stores, AuthStore{
			ID: m.StoreID, Name: m.StoreName, Role: m.Role,
			Timezone: m.Timezone, Currency: m.Currency,
		})
	}

	next := NextStepOpenConsole
	if activeStores(memberships) > 1 {
		next = NextStepSelectStore
	}

	return &AuthResult{
		AccessToken:  access,
		RefreshToken: rawRefresh,
		ExpiresIn:    int(time.Until(exp).Seconds()),
		RefreshTTL:   int(s.cfg.RefreshTTL.Seconds()),
		User:         authUserFrom(user),
		Stores:       stores,
		NextStep:     next,
	}, nil
}

// activeStores counts the memberships a client may actually open.
func activeStores(memberships []domain.Membership) int {
	n := 0
	for _, m := range memberships {
		if m.Status == "active" {
			n++
		}
	}
	return n
}

// ensureDeviceForUser verifies the terminal exists and belongs to a store the user is an
// active member of.
func (s *authService) ensureDeviceForUser(ctx context.Context, userID, deviceID uuid.UUID) error {
	memberships, err := s.repos.Member.ListByUser(ctx, userID)
	if err != nil {
		return err
	}
	for _, m := range memberships {
		if m.Status != "active" {
			continue
		}
		if _, err := s.repos.Device.Get(ctx, m.StoreID, deviceID); err == nil {
			return nil
		} else if !errors.Is(err, domain.ErrNotFound) {
			return err
		}
	}
	return domain.ErrStoreAccessDenied
}

func authUserFrom(u domain.User) AuthUser {
	return AuthUser{
		ID: u.ID, Username: u.Username, Email: u.Email, FullName: u.FullName,
		Phone: u.Phone, AvatarURL: u.AvatarURL, IsSuperAdmin: u.IsSuperAdmin,
		Status: u.Status, LastLoginAt: u.LastLoginAt,
	}
}

// seedStore applies the catalogue and settings defaults in the caller's transaction.
func seedStore(ctx context.Context, repos repository.Repository, storeID uuid.UUID) error {
	for _, c := range domain.SeedCategories {
		if err := repos.Catalog.CreateCategory(ctx, storeID, uuid.Must(uuid.NewV7()), c.Name, c.Slug); err != nil {
			return fmt.Errorf("seed category %s: %w", c.Slug, err)
		}
	}
	for _, u := range domain.SeedUnits {
		if err := repos.Catalog.CreateUnit(ctx, storeID, uuid.Must(uuid.NewV7()), u); err != nil {
			return fmt.Errorf("seed unit %s: %w", u, err)
		}
	}
	for _, e := range domain.SeedExpenseCategories {
		if err := repos.Catalog.CreateExpenseCategory(ctx, storeID, uuid.Must(uuid.NewV7()), e.Name, e.Slug); err != nil {
			return fmt.Errorf("seed expense category %s: %w", e.Slug, err)
		}
	}
	rows := make([]repository.SettingRow, 0, len(domain.SettingDefaults))
	for _, d := range domain.SettingDefaults {
		rows = append(rows, repository.SettingRow{
			ID: uuid.Must(uuid.NewV7()), StoreID: storeID,
			GroupName: d.Group, Key: d.Key, Value: []byte(d.Default),
		})
	}
	return repos.Setting.UpsertMany(ctx, storeID, rows)
}

// audit writes an audit row. Audit failures are logged by the caller and never abort the
// business operation that already succeeded.
func audit(ctx context.Context, repos repository.Repository, auth AuthInput, e repository.AuditEntry) error {
	e.IPAddress = ipString(auth.IP)
	e.UserAgent = auth.UserAgent
	if e.StoreID == nil && auth.Actor.StoreID != uuid.Nil {
		id := auth.Actor.StoreID
		e.StoreID = &id
	}
	if e.ActorID == nil && auth.Actor.UserID != uuid.Nil {
		id := auth.Actor.UserID
		e.ActorID = &id
	}
	return repos.Audit.Create(ctx, e)
}

func ipString(ip netip.Addr) *string {
	if !ip.IsValid() {
		return nil
	}
	s := ip.String()
	return &s
}

func jsonRaw(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}
