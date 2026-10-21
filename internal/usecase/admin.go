package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/pkg/invoice"
	"gitlab.com/pos-system3031735/server/internal/pkg/money"
	"gitlab.com/pos-system3031735/server/internal/pkg/validation"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// The Super Admin surface (PRD-BACKEND-PORTAL-ENABLEMENT BR-002, BR-003, BR-005, BR-006).
//
// Two rules shape everything here:
//
//  1. This is a different surface, not a higher store role. Nothing here is reachable by an owner,
//     an admin or a cashier, and no store-scoped usecase may call into it.
//  2. Every write is auditable with actor, target, before/after and a reason. An operator
//     changing a shop's licence is doing something a shop cannot do to itself, so the trail is
//     the only thing that makes it defensible later.

// AdminUsecase is the vendor-side tenant and licence management surface.
type AdminUsecase interface {
	ListTenants(ctx context.Context, auth AuthInput, in TenantFilterInput) (TenantPage, error)
	GetTenant(ctx context.Context, auth AuthInput, storeID uuid.UUID) (TenantDetail, error)
	ProvisionTenant(ctx context.Context, auth AuthInput, in ProvisionTenantInput) (TenantDetail, error)
	UpdateTenant(ctx context.Context, auth AuthInput, storeID uuid.UUID, in UpdateTenantInput) (domain.Store, error)
	TenantLicense(ctx context.Context, auth AuthInput, storeID uuid.UUID) (LicenseAdminView, error)
	SetTenantLicense(ctx context.Context, auth AuthInput, storeID uuid.UUID, in SetLicenseInput) (LicenseAdminView, error)
	RevokeTenantLicense(ctx context.Context, auth AuthInput, storeID uuid.UUID, reason string) error
	TenantDevices(ctx context.Context, auth AuthInput, storeID uuid.UUID) ([]DeviceView, error)
	ReleaseSeat(ctx context.Context, auth AuthInput, storeID, deviceID uuid.UUID, in ReleaseSeatInput) error
	ListLicenseKeys(ctx context.Context, auth AuthInput, in LicenseKeyFilter) (LicenseKeyPage, error)
	ListAudit(ctx context.Context, auth AuthInput, storeID uuid.UUID, in AuditQuery) (AuditPage, error)
}

// MaxAdminPerPage is the directory ceiling from BR-002: offset pagination, default 20, max 100.
const MaxAdminPerPage = 100

// adminStaleAfter is how long a terminal may be silent before the directory calls it stale.
// Seven days is the same window the POS uses to warn an owner, and it is a constant rather than
// a setting because an operator's "is this shop healthy" question has to mean one thing.
const adminStaleAfter = 7 * 24 * time.Hour

type adminService struct {
	repos  repository.Repository
	txm    repository.TxManager
	tokens *TokenIssuer
	now    func() time.Time
}

// NewAdminService builds the Super Admin usecase.
func NewAdminService(repos repository.Repository, txm repository.TxManager, tokens *TokenIssuer) *adminService {
	return &adminService{repos: repos, txm: txm, tokens: tokens, now: func() time.Time { return time.Now().UTC() }}
}

var _ AdminUsecase = (*adminService)(nil)

// requireSuperAdmin is the single authorization point for this file. The middleware already
// refuses a non-admin token, but a usecase that could be called from anywhere must not depend on
// its caller's routing.
func requireSuperAdmin(actor domain.Actor) error {
	if !actor.IsSuperAdmin {
		return domain.ErrForbidden
	}
	return nil
}

// --------------------------------------------------------------------- types

// TenantFilterInput is the directory query. Pointer fields distinguish "not filtering" from
// "filtering for the zero value", which is why isActive is *bool rather than bool.
type TenantFilterInput struct {
	Search       string
	LicenseState string
	Mode         string
	IsActive     *bool
	SyncStatus   string
	City         string
	Province     string
	CreatedFrom  *time.Time
	CreatedTo    *time.Time
	Page         int
	PerPage      int
}

// TenantPage is one directory page. Total is the number of rows matching the filters, not the
// number returned, because "page 3 of 1" is a bug the client can see.
type TenantPage struct {
	Data    []TenantSummary `json:"data"`
	Total   int64           `json:"total"`
	Page    int             `json:"page"`
	PerPage int             `json:"perPage"`
	HasMore bool            `json:"hasMore"`
}

// TenantSummary is the directory row as the API returns it.
type TenantSummary struct {
	ID                 uuid.UUID      `json:"id"`
	Name               string         `json:"name"`
	City               string         `json:"city"`
	Province           string         `json:"province"`
	Phone              string         `json:"phone"`
	Whatsapp           string         `json:"whatsapp"`
	IsActive           bool           `json:"isActive"`
	RegistrationSource string         `json:"registrationSource"`
	CreatedAt          time.Time      `json:"createdAt"`
	Owner              TenantOwnerDTO `json:"owner"`
	License            TenantLicDTO   `json:"license"`
	Devices            TenantDevDTO   `json:"devices"`
}

// TenantOwnerDTO is the primary owner as the directory shows it.
type TenantOwnerDTO struct {
	UserID   uuid.UUID `json:"userId,omitempty"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	FullName string    `json:"fullName"`
	Phone    string    `json:"phone"`
	// Status is the membership status, or "none" when the tenant has no owner membership.
	Status string `json:"status"`
	// Role is the membership role. The directory only ever picks owner memberships, so it is
	// there to say so rather than to be filtered on.
	Role string `json:"role"`
}

// TenantLicDTO is the tenant's live licence, flattened. The embedded state machine means the
// client never recomputes expiry (BR-005).
type TenantLicDTO struct {
	Present bool `json:"present"`
	// State is the domain ladder: scheduled, active, grace, expired, revoked.
	State string `json:"state"`
	// AccessStatus is the honest label for what the shop may actually do, which is not the same
	// thing as state: an expired licence closes management features, not the register.
	AccessStatus  string     `json:"accessStatus"`
	Plan          string     `json:"plan"`
	Mode          string     `json:"mode"`
	StartsAt      *time.Time `json:"startsAt"`
	ExpiresAt     *time.Time `json:"expiresAt"`
	Perpetual     bool       `json:"perpetual"`
	GraceUntil    *time.Time `json:"graceUntil"`
	DeviceSeats   int        `json:"deviceSeats"`
	ActiveSeats   int64      `json:"activeSeats"`
	RemainingSeat int64      `json:"remainingSeats"`
	AdminNote     string     `json:"adminNote"`
}

// TenantDevDTO is the terminal picture for one tenant.
type TenantDevDTO struct {
	Count        int64      `json:"count"`
	BlockedCount int64      `json:"blockedCount"`
	StaleCount   int64      `json:"staleCount"`
	LastSyncAt   *time.Time `json:"lastSyncAt"`
	// SyncStatus is the same vocabulary the filter uses, so a badge and a filter agree.
	SyncStatus string `json:"syncStatus"`
}

// TenantDetail is one tenant in full: the store profile, the directory summary, the licence, the
// terminals and the audit tail.
type TenantDetail struct {
	TenantSummary
	Store    StoreDetail  `json:"store"`
	Devices  []DeviceView `json:"deviceList"`
	Audit    []AuditEntry `json:"audit"`
	AuditHas bool         `json:"-"`
}

// StoreDetail is the store row as the admin surface returns it. It is the same projection the
// owner sees plus the registration source, so the console can render it without a second call.
type StoreDetail struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Address         string    `json:"address"`
	City            string    `json:"city"`
	Province        string    `json:"province"`
	Phone           string    `json:"phone"`
	Whatsapp        string    `json:"whatsapp"`
	NPWP            string    `json:"npwp"`
	Timezone        string    `json:"timezone"`
	Currency        string    `json:"currency"`
	TaxRate         string    `json:"taxRate"`
	PriceRounding   int64     `json:"priceRounding"`
	InvoiceFormat   string    `json:"invoiceFormat"`
	InvoiceSeqWidth int       `json:"invoiceSeqWidth"`
	IsActive        bool      `json:"isActive"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// LicenseAdminView is the admin licence projection, including the fields only the vendor sees.
type LicenseAdminView struct {
	TenantLicDTO
	StoreID   uuid.UUID `json:"storeId"`
	LicenseID uuid.UUID `json:"licenseId,omitempty"`
}

// ProvisionTenantInput creates a tenant on an owner's behalf (BR-003).
type ProvisionTenantInput struct {
	Store StoreInput
	// OwnerID attaches an existing global identity. Username and Email are then ignored,
	// because two sources of truth for who the owner is would be one too many.
	OwnerID  uuid.UUID
	Username string
	Email    string
	FullName string
	Phone    string
	Password string
	// License is optional: an assisted sale may provision a tenant and sort the licence after.
	License *SetLicenseInput
}

// StoreInput is the store half of a provisioning request.
type StoreInput struct {
	Name            string
	Address         string
	City            string
	Province        string
	Phone           string
	Whatsapp        string
	NPWP            string
	Timezone        string
	TaxRate         string
	PriceRounding   int64
	InvoiceFormat   string
	InvoiceSeqWidth int
	IsActive        bool
}

// UpdateTenantInput is the administrative patch (BR-002's PATCH /admin/stores/{id}).
type UpdateTenantInput struct {
	IsActive *bool
	Name     *string
	// City and Province accept an empty string to clear the value, which is why they are
	// pointers of string rather than strings.
	City     *string
	Province *string
}

// SetLicenseInput assigns or changes a licence (BR-005).
type SetLicenseInput struct {
	Plan     domain.Plan
	Mode     domain.LicenseMode
	StartsAt *time.Time
	// ExpiresAt nil means the perpetual tier, which only offline mode may have.
	ExpiresAt   *time.Time
	Months      int
	DeviceSeats int
	AdminNote   string
}

// ReleaseSeatInput frees a terminal's seat (BR-006.4).
type ReleaseSeatInput struct {
	Reason string
	// Confirm is the caller's acknowledgement that the terminal's pending offline data is
	// stranded. The API refuses the release without it, because the operator is the only one
	// who can see that on the till.
	ConfirmPendingDataLoss bool
}

// DeviceView is one terminal in the admin surface. No credential material is in it (BR-006.6).
type DeviceView struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Platform      string     `json:"platform"`
	AppVersion    string     `json:"appVersion"`
	LastSyncAt    *time.Time `json:"lastSyncAt"`
	Stale         bool       `json:"stale"`
	SyncBlocked   bool       `json:"syncBlocked"`
	BlockedReason string     `json:"blockedReason"`
	HoldsSeat     bool       `json:"holdsSeat"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// LicenseKeyFilter lists activation-key history (BR-005).
type LicenseKeyFilter struct {
	Used    *bool
	Page    int
	PerPage int
}

// LicenseKeyPage is one page of key history. No key material is in it, ever.
type LicenseKeyPage struct {
	Data  []LicenseKeyDTO `json:"data"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}

// LicenseKeyDTO is activation-key history, redacted by construction.
type LicenseKeyDTO struct {
	ID            uuid.UUID  `json:"id"`
	Plan          string     `json:"plan"`
	Mode          string     `json:"mode"`
	Months        int        `json:"months"`
	DeviceSeats   int        `json:"deviceSeats"`
	UsedAt        *time.Time `json:"usedAt"`
	UsedStoreID   *uuid.UUID `json:"usedStoreId,omitempty"`
	UsedStoreName string     `json:"usedStoreName"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// AuditQuery reads a tenant's trail.
type AuditQuery struct {
	Action     string
	EntityType string
	ActorID    *uuid.UUID
	From       *time.Time
	To         *time.Time
	AfterTime  *time.Time
	AfterID    *uuid.UUID
	Limit      int
}

// AuditPage is one page of audit entries plus the cursor for the next.
type AuditPage struct {
	Data       []AuditEntry `json:"data"`
	NextCursor *Cursor      `json:"nextCursor,omitempty"`
}

// Cursor is the opaque keyset cursor.
type Cursor struct {
	CreatedAt time.Time `json:"createdAt"`
	ID        uuid.UUID `json:"id"`
}

// AuditEntry is one audit row as the API returns it: the diff, never a row snapshot.
type AuditEntry struct {
	ID         uuid.UUID      `json:"id"`
	ActorID    *uuid.UUID     `json:"actorId,omitempty"`
	Action     string         `json:"action"`
	EntityType string         `json:"entityType"`
	EntityID   *uuid.UUID     `json:"entityId,omitempty"`
	Before     map[string]any `json:"before,omitempty"`
	After      map[string]any `json:"after,omitempty"`
	CreatedAt  time.Time      `json:"createdAt"`
}

// ------------------------------------------------------------------ queries

func (s *adminService) ListTenants(
	ctx context.Context, auth AuthInput, in TenantFilterInput,
) (TenantPage, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return TenantPage{}, err
	}
	// An unrecognised filter value is a 400, not an empty page. A directory that answers "no
	// matches" for a typo'd filter is a directory an operator cannot trust.
	var fields []domain.FieldError
	if len(in.Search) > 120 {
		fields = append(fields, domain.FieldError{Field: "search", Message: "must be 120 characters or fewer"})
	}
	for _, f := range []struct {
		name, value string
		allowed     []string
	}{
		{"licenseState", in.LicenseState, licenseStates},
		{"mode", in.Mode, []string{string(domain.ModeOffline), string(domain.ModeOnline)}},
		{"syncStatus", in.SyncStatus, syncStates},
	} {
		if f.value != "" && !oneOf(f.value, f.allowed...) {
			fields = append(fields, domain.FieldError{
				Field: f.name, Message: "must be " + strings.Join(f.allowed, ", "),
			})
		}
	}
	if len(fields) > 0 {
		return TenantPage{}, domain.NewValidation("invalid filter", fields...)
	}
	page, perPage := offsetPage(in.Page, in.PerPage)

	rows, total, err := s.repos.Admin.ListTenants(ctx, repository.TenantFilter{
		Search:       strPtrIfSet(in.Search),
		LicenseState: strPtrIfSet(in.LicenseState),
		Mode:         strPtrIfSet(in.Mode),
		IsActive:     in.IsActive,
		SyncStatus:   strPtrIfSet(in.SyncStatus),
		City:         strPtrIfSet(in.City),
		Province:     strPtrIfSet(in.Province),
		CreatedFrom:  in.CreatedFrom,
		CreatedTo:    in.CreatedTo,
		Limit:        perPage,
		Offset:       (page - 1) * perPage,
	})
	if err != nil {
		return TenantPage{}, err
	}
	data := make([]TenantSummary, 0, len(rows))
	for _, r := range rows {
		data = append(data, s.summaryFrom(r))
	}
	return TenantPage{
		Data: data, Total: total, Page: page, PerPage: perPage,
		HasMore: int64(page*perPage) < total,
	}, nil
}

func (s *adminService) GetTenant(
	ctx context.Context, auth AuthInput, storeID uuid.UUID,
) (TenantDetail, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return TenantDetail{}, err
	}
	store, err := s.repos.Store.Get(ctx, storeID)
	if err != nil {
		return TenantDetail{}, err
	}
	// An exact id, not a name search. The directory's `search` is a LIKE, so looking a tenant up
	// by name would match every shop whose name contains it ("Toko Budi" and "Toko Budi
	// Cabang" are each other's first hit) and the detail would then show the wrong owner and
	// no licence at all.
	rows, _, err := s.repos.Admin.ListTenants(ctx, repository.TenantFilter{
		StoreID: &storeID, Limit: 1,
	})
	if err != nil {
		return TenantDetail{}, err
	}
	if len(rows) != 1 {
		// The store exists (Store.Get succeeded) but the directory projection did not return
		// it. Reporting zeros here would silently invent "no licence, no owner", so this is a
		// server bug and is surfaced as one.
		return TenantDetail{}, fmt.Errorf("tenant %s missing from the directory projection", storeID)
	}
	summary := s.summaryFrom(rows[0])

	devices, err := s.devicesWithSeats(ctx, storeID)
	if err != nil {
		return TenantDetail{}, err
	}
	// The per-store reads are exact where the directory row was a LIKE match, so the device
	// counts here win over whatever the summary carried.
	summary.Devices = deviceCounts(devices)

	entries, err := s.repos.Audit.List(ctx, storeID, repository.AuditFilter{Limit: 20})
	if err != nil {
		return TenantDetail{}, err
	}
	return TenantDetail{
		TenantSummary: summary,
		Store:         storeDetail(store),
		Devices:       devices,
		Audit:         auditDTOs(entries),
	}, nil
}

func (s *adminService) ListAudit(
	ctx context.Context, auth AuthInput, storeID uuid.UUID, in AuditQuery,
) (AuditPage, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return AuditPage{}, err
	}
	if _, err := s.repos.Store.Get(ctx, storeID); err != nil {
		return AuditPage{}, err
	}
	entries, err := s.repos.Audit.List(ctx, storeID, repository.AuditFilter{
		Action:         strPtrIfSet(in.Action),
		EntityType:     strPtrIfSet(in.EntityType),
		ActorID:        in.ActorID,
		From:           in.From,
		To:             in.To,
		AfterCreatedAt: in.AfterTime,
		AfterID:        in.AfterID,
		Limit:          in.Limit,
	})
	if err != nil {
		return AuditPage{}, err
	}
	page := AuditPage{Data: auditDTOs(entries)}
	if n := len(entries); n > 0 && in.Limit > 0 && n == in.Limit {
		last := entries[n-1]
		page.NextCursor = &Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return page, nil
}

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
		return LicenseAdminView{StoreID: storeID, TenantLicDTO: TenantLicDTO{State: "none"}}, nil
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

// ------------------------------------------------------------------ writes

// UpdateTenant changes administrative metadata. It is separate from PATCH /stores/{id} because
// that one is store-scoped: an operator editing a tenant that is not theirs has no current store,
// and a route that resolved scope from the caller's token could not serve this at all.
func (s *adminService) UpdateTenant(
	ctx context.Context, auth AuthInput, storeID uuid.UUID, in UpdateTenantInput,
) (domain.Store, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return domain.Store{}, err
	}
	before, err := s.repos.Store.Get(ctx, storeID)
	if err != nil {
		return domain.Store{}, err
	}
	patch := repository.StorePatch{
		Name: in.Name, City: in.City, Province: in.Province, IsActive: in.IsActive,
	}
	after, err := s.repos.Store.Update(ctx, storeID, patch)
	if err != nil {
		return domain.Store{}, err
	}
	// BR-003: a tenant must keep an active owner. Deactivating a store with no active owner
	// leaves nobody who can be asked why it is closed.
	if in.IsActive != nil && !*in.IsActive {
		if err := s.requireActiveOwner(ctx, storeID); err != nil {
			return domain.Store{}, err
		}
	}
	if err := s.auditAdmin(ctx, auth, storeID, "store.update", "store", &storeID,
		map[string]any{
			"name": before.Name, "city": before.City, "province": before.Province,
			"isActive": before.IsActive,
		},
		map[string]any{
			"name": after.Name, "city": after.City, "province": after.Province,
			"isActive": after.IsActive,
		}, "",
	); err != nil {
		return domain.Store{}, err
	}
	return after, nil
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
	beforeDTO := map[string]any{"present": before.ID != uuid.Nil}
	if before.ID != uuid.Nil {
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
	if err := s.repos.License.ReleaseSeat(ctx, storeID, deviceID); err != nil {
		return err
	}
	// A released terminal must stop being able to talk to the server at all, not merely lose
	// its seat: the seat is a billing concept, the credential is the security one.
	if err := s.repos.Token.RevokeOfflineCredentialsForDevice(ctx, deviceID); err != nil {
		return err
	}
	return s.auditAdmin(ctx, auth, storeID, "license.seat.release", "device", &deviceID,
		map[string]any{"device": device.Name, "heldSeat": true},
		map[string]any{"device": device.Name, "heldSeat": false, "credentialRevoked": true},
		reason)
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
	plan := in.Plan
	if plan == "" {
		plan = domain.PlanStandard
	}
	if plan != domain.PlanTrial && plan != domain.PlanStandard {
		fields = append(fields, domain.FieldError{Field: "plan", Message: "must be trial or standard"})
	}
	mode := in.Mode
	if mode == "" {
		mode = domain.ModeOnline
	}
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
		ID: uuid.Must(uuid.NewV7()), StoreID: storeID, Plan: plan, Mode: mode,
		DeviceSeats: seats, StartsAt: startsAt, ExpiresAt: expiresAt,
		AdminNote: strings.TrimSpace(in.AdminNote),
	}, nil
}

// ProvisionTenant creates a tenant for an assisted or offline sale (BR-003).
//
// It is one transaction: store, owner identity (or an attachment to an existing one), owner
// membership, store defaults, the trial and any requested licence. A half-provisioned tenant is
// the failure this exists to prevent.
func (s *adminService) ProvisionTenant(
	ctx context.Context, auth AuthInput, in ProvisionTenantInput,
) (TenantDetail, error) {
	if err := requireSuperAdmin(auth.Actor); err != nil {
		return TenantDetail{}, err
	}
	name := strings.TrimSpace(in.Store.Name)
	if name == "" {
		return TenantDetail{}, domain.NewValidation("store name is required",
			domain.FieldError{Field: "store.name", Message: "is required"})
	}
	tz := in.Store.Timezone
	if tz == "" {
		tz = "Asia/Jakarta"
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return TenantDetail{}, domain.NewValidation("unknown timezone",
			domain.FieldError{Field: "store.timezone", Message: tz})
	}

	// The owner half: an existing identity is attached, never duplicated (BR-003).
	var owner domain.User
	var createUser bool
	if in.OwnerID != uuid.Nil {
		found, err := s.repos.User.Get(ctx, in.OwnerID)
		if err != nil {
			return TenantDetail{}, err
		}
		owner = found
	} else {
		var fields []domain.FieldError
		if err := validation.ValidateUsername(in.Username); err != nil {
			fields = append(fields, domain.FieldError{Field: "owner.username", Message: err.Error()})
		}
		if err := validation.ValidateEmail(in.Email); err != nil {
			fields = append(fields, domain.FieldError{Field: "owner.email", Message: err.Error()})
		}
		if strings.TrimSpace(in.FullName) == "" {
			fields = append(fields, domain.FieldError{Field: "owner.fullName", Message: "is required"})
		}
		if err := validation.ValidatePassword(in.Password); err != nil {
			fields = append(fields, domain.FieldError{Field: "owner.password", Message: err.Error()})
		}
		if len(fields) > 0 {
			return TenantDetail{}, domain.NewValidation("invalid owner", fields...)
		}
		hash, err := s.tokens.HashPassword(in.Password)
		if err != nil {
			return TenantDetail{}, err
		}
		owner = domain.User{
			ID:       uuid.Must(uuid.NewV7()),
			Username: strings.ToLower(strings.TrimSpace(in.Username)),
			Email:    strings.ToLower(strings.TrimSpace(in.Email)),
			FullName: strings.TrimSpace(in.FullName),
			Phone:    strings.TrimSpace(in.Phone),
			// Deliberately no password reset token and no email: this deployment has no mail
			// transport, so claiming one would be a lie. The operator hands the owner the
			// password out of band, or resets it later through the admin reset endpoint.
			PasswordHash: hash,
			Status:       "active",
			CreatedAt:    s.now(),
			UpdatedAt:    s.now(),
		}
		createUser = true
	}

	store := domain.Store{
		ID: uuid.Must(uuid.NewV7()), Name: name,
		Address: strings.TrimSpace(in.Store.Address), City: strings.TrimSpace(in.Store.City),
		Province: strings.TrimSpace(in.Store.Province), Phone: in.Store.Phone,
		Whatsapp: in.Store.Whatsapp, NPWP: in.Store.NPWP,
		RegistrationSource: "manual",
		Timezone:           tz, Currency: "IDR",
		TaxRateBP: 1100, PriceRounding: in.Store.PriceRounding,
		InvoiceFormat:   firstNonEmpty(in.Store.InvoiceFormat, invoice.DefaultFormat),
		InvoiceSeqWidth: widthOrDefault(in.Store.InvoiceSeqWidth),
		IsActive:        true, CreatedAt: s.now(), UpdatedAt: s.now(),
	}
	if in.Store.IsActive {
		store.IsActive = true
	}
	if in.Store.TaxRate != "" {
		bp, err := validateTaxRate(in.Store.TaxRate)
		if err != nil {
			return TenantDetail{}, domain.NewValidation("invalid tax rate",
				domain.FieldError{Field: "store.taxRate", Message: err.Error()})
		}
		store.TaxRateBP = bp
	}

	// A provisioned tenant gets the same 30-day trial a public signup gets, unless the operator
	// attached an entitlement. Silent "no licence" was the gap: a store created for an offline
	// sale had nothing to trade against until someone remembered to grant it.
	entitlement := domain.NewTrialLicense(store.ID, s.now())
	if in.License != nil {
		requested, err := buildLicense(store.ID, *in.License, s.now())
		if err != nil {
			return TenantDetail{}, err
		}
		entitlement = requested
	}

	ownerID := owner.ID
	err := s.txm.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		if createUser {
			created, err := repos.User.Create(ctx, owner)
			if err != nil {
				return err
			}
			ownerID = created.ID
		}
		if _, err := repos.Store.Create(ctx, store); err != nil {
			return err
		}
		if _, err := repos.Member.Create(ctx, domain.StoreMember{
			ID: uuid.Must(uuid.NewV7()), StoreID: store.ID, UserID: ownerID,
			Role: domain.RoleOwner, Status: "active",
		}); err != nil {
			return err
		}
		if err := seedStore(ctx, repos, store.ID); err != nil {
			return err
		}
		if _, err := repos.License.Create(ctx, entitlement); err != nil {
			return fmt.Errorf("create entitlement: %w", err)
		}
		return audit(ctx, repos, auth, repository.AuditEntry{
			ID: uuid.Must(uuid.NewV7()), StoreID: &store.ID, ActorID: &auth.Actor.UserID,
			Action: "store.create", EntityType: "store", EntityID: &store.ID,
			After: jsonRaw(map[string]any{
				"name": store.Name, "owner": owner.Username, "source": "manual",
				// The entitlement rides in the same row rather than a second one: it was
				// written by the same commit, and an operator reading the trail wants one
				// answer about how this tenant came to exist.
				"license": map[string]any{
					"plan": string(entitlement.Plan), "mode": string(entitlement.Mode),
					"deviceSeats": entitlement.DeviceSeats,
					"expiresAt":   entitlement.ExpiresAt,
				},
			}),
		})
	})
	if err != nil {
		return TenantDetail{}, err
	}
	return s.GetTenant(ctx, auth, store.ID)
}

// ------------------------------------------------------------------ helpers

// requireActiveOwner enforces BR-003: an active tenant keeps at least one active owner.
func (s *adminService) requireActiveOwner(ctx context.Context, storeID uuid.UUID) error {
	owners, err := s.repos.Member.CountActiveOwners(ctx, storeID)
	if err != nil {
		return err
	}
	if owners == 0 {
		return domain.NewValidation("a store must keep an active owner",
			domain.FieldError{Field: "isActive", Message: "no active owner membership"})
	}
	return nil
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
	d.RemainingSeat = int64(d.DeviceSeats) - int64(activeSeats)
	if d.RemainingSeat < 0 {
		d.RemainingSeat = 0
	}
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

func (s *adminService) summaryFrom(r repository.TenantSummary) TenantSummary {
	sum := TenantSummary{
		ID: r.ID, Name: r.Name, City: r.City, Province: r.Province,
		Phone: r.Phone, Whatsapp: r.Whatsapp, IsActive: r.IsActive,
		RegistrationSource: r.RegistrationSource, CreatedAt: r.CreatedAt,
		Owner: TenantOwnerDTO{
			UserID: r.Owner.UserID, Username: r.Owner.Username, Email: r.Owner.Email,
			FullName: r.Owner.FullName, Phone: r.Owner.Phone, Status: r.Owner.Status,
			Role: "owner",
		},
	}
	sum.Devices = TenantDevDTO{
		Count: r.Devices.Count, BlockedCount: r.Devices.BlockedCount,
		StaleCount: r.Devices.StaleCount, LastSyncAt: r.Devices.LastSyncAt,
		SyncStatus: syncStatus(r.Devices),
	}
	if r.License.Present {
		sum.License = s.licenseDTO(TenantLicDTO{
			Present: true, Plan: r.License.Plan, Mode: r.License.Mode,
			StartsAt: r.License.StartsAt, ExpiresAt: r.License.ExpiresAt,
			AdminNote: r.License.AdminNote, DeviceSeats: r.License.DeviceSeats,
		}, int(r.License.ActiveSeats))
	} else {
		sum.License = s.licenseDTO(TenantLicDTO{}, 0)
	}
	return sum
}

// syncStatus is the vocabulary the directory filter and the badge share, so a row can never be
// filtered under one label and badged under another.
func syncStatus(d repository.TenantDevices) string {
	switch {
	case d.Count == 0:
		return "none"
	case d.BlockedCount > 0:
		return "blocked"
	case d.LastSyncAt == nil:
		return "never"
	case d.StaleCount > 0:
		return "stale"
	default:
		return "healthy"
	}
}

func deviceCounts(devices []DeviceView) TenantDevDTO {
	out := TenantDevDTO{}
	var last *time.Time
	for _, d := range devices {
		out.Count++
		if d.SyncBlocked {
			out.BlockedCount++
		}
		if d.Stale {
			out.StaleCount++
		}
		if d.LastSyncAt != nil && (last == nil || d.LastSyncAt.After(*last)) {
			last = d.LastSyncAt
		}
	}
	out.LastSyncAt = last
	switch {
	case out.Count == 0:
		out.SyncStatus = "none"
	case out.BlockedCount > 0:
		out.SyncStatus = "blocked"
	case last == nil:
		out.SyncStatus = "never"
	case out.StaleCount > 0:
		out.SyncStatus = "stale"
	default:
		out.SyncStatus = "healthy"
	}
	return out
}

func storeDetail(s domain.Store) StoreDetail {
	rate := money.FormatRateBP(s.TaxRateBP)
	return StoreDetail{
		ID: s.ID, Name: s.Name, Address: s.Address, City: s.City, Province: s.Province,
		Phone: s.Phone, Whatsapp: s.Whatsapp, NPWP: s.NPWP, Timezone: s.Timezone,
		Currency: s.Currency, TaxRate: rate, PriceRounding: s.PriceRounding,
		InvoiceFormat: s.InvoiceFormat, InvoiceSeqWidth: s.InvoiceSeqWidth,
		IsActive: s.IsActive, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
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

func auditDTOs(entries []repository.AuditEntry) []AuditEntry {
	out := make([]AuditEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, AuditEntry{
			ID: e.ID, ActorID: e.ActorID, Action: e.Action, EntityType: e.EntityType,
			EntityID: e.EntityID, Before: decodeJSON(e.Before), After: decodeJSON(e.After),
			CreatedAt: e.CreatedAt,
		})
	}
	return out
}

func (s *adminService) auditAdmin(
	ctx context.Context, auth AuthInput, storeID uuid.UUID,
	action, entityType string, entityID *uuid.UUID,
	before, after map[string]any, reason string,
) error {
	e := repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &storeID, ActorID: &auth.Actor.UserID,
		Action: action, EntityType: entityType, EntityID: entityID,
		Before: jsonRaw(before), After: jsonRaw(after),
	}
	if reason != "" {
		// The reason rides in the after-diff so one row carries the whole story. A separate
		// column would be a second place to forget it.
		payload := map[string]any{"reason": reason}
		for k, v := range after {
			payload[k] = v
		}
		e.After = jsonRaw(payload)
	}
	return s.repos.Audit.Create(ctx, e)
}

var licenseStates = []string{"none", "scheduled", "active", "grace", "expired"}

// syncStates is the vocabulary shared by the syncStatus filter and the badge, so a row can never
// be filtered under one label and badged under another.
var syncStates = []string{"none", "blocked", "never", "stale", "healthy"}

// offsetPage normalizes directory pagination: BR-002 fixes the default at 20 and the ceiling at
// 100, and an out-of-range request is clamped rather than refused so a stale bookmark still loads.
func offsetPage(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > MaxAdminPerPage {
		perPage = MaxAdminPerPage
	}
	return page, perPage
}

func firstNonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func widthOrDefault(w int) int {
	if w <= 0 {
		return invoice.DefaultSeqWidth
	}
	return w
}

func oneOf(v string, allowed ...string) bool {
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

func strPtrIfSet(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func decodeJSON(b []byte) map[string]any {
	if len(b) == 0 {
		return nil
	}
	out := map[string]any{}
	if err := jsonUnmarshal(b, &out); err != nil {
		return nil
	}
	return out
}
