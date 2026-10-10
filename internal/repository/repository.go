// Package repository declares the persistence interfaces consumed by usecases
// (PRD §4.1.2). No implementation lives here.
//
// The tenant-isolation rule is encoded in the signatures: there is deliberately NO
// FindByID(id) without storeID on any store-scoped repo. The exceptions are the global
// user/token lookups, which are listed in tenantExceptions and are each followed by a
// membership check in the usecase or handler.
package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// Repository aggregates every domain repository.
type Repository struct {
	Store   StoreRepo
	User    UserRepo
	Member  MemberRepo
	Device  DeviceRepo
	Token   TokenRepo
	Audit   AuditRepo
	Setting SettingRepo
	License LicenseRepo
	// Catalog holds the seed-time inserts used by store creation (§9.2). The full CRUD
	// lives on Category, Unit and ExpenseCategory.
	Catalog CatalogueRepo

	// Master data (§9.4, §9.5).
	Category        CategoryRepo
	Unit            UnitRepo
	ExpenseCategory ExpenseCategoryRepo
	Product         ProductRepo
	Stock           StockRepo
	Idempotency     IdempotencyRepo
	Txn             TxnRepo
}

// TxManager runs fn against a single database transaction with a Repository bound to
// it. Register needs this: creating a store must also create the owner, the membership
// and the seeded catalogue in ONE transaction (§9.2).
type TxManager interface {
	InTx(ctx context.Context, fn func(ctx context.Context, repos Repository) error) error
}

// StoreRepo manages the tenant root.
type StoreRepo interface {
	Count(ctx context.Context) (int64, error)
	Create(ctx context.Context, s domain.Store) (domain.Store, error)
	Get(ctx context.Context, storeID uuid.UUID) (domain.Store, error)
	ListForUser(ctx context.Context, userID uuid.UUID) ([]domain.StoreWithRole, error)
	ListAll(ctx context.Context) ([]domain.Store, error)
	Update(ctx context.Context, storeID uuid.UUID, p StorePatch) (domain.Store, error)
	// SampleInvoiceNos returns recently issued invoice numbers for the §6.6 shape guard.
	// It returns domain.ErrNotFound when the store has issued none yet.
	SampleInvoiceNos(ctx context.Context, storeID uuid.UUID, limit int) ([]string, error)
}

// StorePatch is a partial store update; nil fields are left untouched.
type StorePatch struct {
	Name            *string
	Address         *string
	Phone           *string
	Whatsapp        *string
	NPWP            *string
	LogoURL         *string
	Timezone        *string
	TaxRateBP       *int64
	PriceRounding   *int64
	InvoiceFormat   *string
	InvoiceSeqWidth *int64
	IsActive        *bool
}

// UserRepo manages the global user identity. Methods without a storeID are the documented
// exceptions: a user exists independently of any store (§1.2).
type UserRepo interface {
	Create(ctx context.Context, u domain.User) (domain.User, error)
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	// GetByLogin accepts either handle, per §5.4. The hash is always returned so the
	// caller can run a dummy compare when the row is absent (timing-leak defence).
	GetByLogin(ctx context.Context, handle string) (domain.User, error)
	Update(ctx context.Context, id uuid.UUID, p UserPatch) (domain.User, error)
	TouchLastLogin(ctx context.Context, id uuid.UUID) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

// UserPatch is a partial user update.
type UserPatch struct {
	Username     *string
	Email        *string
	FullName     *string
	Phone        *string
	AvatarURL    *string
	Status       *string
	PasswordHash *string
}

// MemberRepo manages store_members, which carries the per-store role.
type MemberRepo interface {
	Create(ctx context.Context, m domain.StoreMember) (domain.StoreMember, error)
	Get(ctx context.Context, storeID, userID uuid.UUID) (domain.StoreMember, error)
	// GetActive is the check behind RequireStore middleware: a valid user who is not
	// an active member of the target store gets 403 STORE_ACCESS_DENIED.
	GetActive(ctx context.Context, storeID, userID uuid.UUID) (domain.StoreMember, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Membership, error)
	ListByStore(ctx context.Context, storeID uuid.UUID, f MemberFilter) (domain.Page[domain.MemberUser], error)
	Update(ctx context.Context, storeID, userID uuid.UUID, p MemberPatch) (domain.StoreMember, error)
	SoftDelete(ctx context.Context, storeID, userID uuid.UUID) error
	// CountActiveOwners backs the last-owner guard on DELETE /users/:id (§9.3).
	CountActiveOwners(ctx context.Context, storeID uuid.UUID) (int64, error)
}

// MemberFilter drives the offset-paginated member list (§8.4).
type MemberFilter struct {
	Role    *domain.Role
	Status  *string
	Search  *string
	Page    int
	PerPage int
}

// MemberPatch is a partial membership update.
type MemberPatch struct {
	Role   *domain.Role
	Status *string
}

// DeviceRepo manages POS terminals.
type DeviceRepo interface {
	GetByName(ctx context.Context, storeID uuid.UUID, name string) (domain.Device, error)
	Get(ctx context.Context, storeID, id uuid.UUID) (domain.Device, error)
	Create(ctx context.Context, d domain.Device) (domain.Device, error)
	Update(ctx context.Context, storeID uuid.UUID, id uuid.UUID, p DevicePatch) (domain.Device, error)
	List(ctx context.Context, storeID uuid.UUID) ([]domain.Device, error)
}

// DevicePatch is a partial device update.
type DevicePatch struct {
	Name          *string
	Platform      *string
	AppVersion    *string
	SyncBlocked   *bool
	BlockedReason *string
}

// LicenseRepo is the per-store licence and the terminals holding its seats.
//
// Every method takes storeID explicitly, even the seat reads where the licence id would do:
// the licence id is opaque to a caller and must never stand in for the tenant boundary
// (§11.2). A seat lookup that trusted a licence id would let a store read another store's
// terminals.
type LicenseRepo interface {
	// GetLive returns the one live licence for the store, or ErrNotFound. "Never had one" is
	// a normal answer, and it is what makes the trial an insert rather than a special case.
	GetLive(ctx context.Context, storeID uuid.UUID) (domain.License, error)
	Create(ctx context.Context, l domain.License) (domain.License, error)
	Renew(ctx context.Context, storeID uuid.UUID, plan domain.Plan, mode domain.LicenseMode, seats int, expiresAt *time.Time) (domain.License, error)
	Revoke(ctx context.Context, storeID uuid.UUID) error
	CountSeats(ctx context.Context, licenseID uuid.UUID) (int, error)
	GetSeat(ctx context.Context, licenseID, deviceID uuid.UUID) (domain.LicenseSeat, error)
	// UpsertSeat is idempotent on (license_id, device_id): checking a licence fifty times a
	// day must not spend fifty seats.
	UpsertSeat(ctx context.Context, licenseID, storeID, deviceID uuid.UUID) (domain.LicenseSeat, error)

	// Activation keys are global, not store-scoped: a key is minted by the vendor and redeemed
	// by whichever store bought it. RedeemKey is the one store-scoped write, and it takes the
	// store explicitly so the boundary is the caller's, not the key's.
	CreateKey(ctx context.Context, k domain.LicenseKey) (domain.LicenseKey, error)
	GetKeyByHash(ctx context.Context, hash string) (domain.LicenseKey, error)
	RedeemKey(ctx context.Context, hash string, storeID uuid.UUID) (domain.LicenseKey, error)
}

// TokenRepo covers both long-lived credentials of §7.8.
type TokenRepo interface {
	CreateRefreshToken(ctx context.Context, t RefreshToken) error
	GetRefreshTokenByHash(ctx context.Context, hash string) (RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id uuid.UUID) error
	RevokeOtherRefreshTokens(ctx context.Context, userID uuid.UUID, keep *uuid.UUID) error
	DeleteExpiredRefreshTokens(ctx context.Context) (int64, error)

	CreateOfflineCredential(ctx context.Context, c OfflineCredential) error
	GetOfflineCredentialByHash(ctx context.Context, hash string) (OfflineCredential, error)
	RevokeOfflineCredentialsForDevice(ctx context.Context, deviceID uuid.UUID) error
	TouchOfflineCredential(ctx context.Context, id uuid.UUID) error
}

// RefreshToken is a hashed opaque token. The raw token is returned to the client once
// and never stored.
type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	StoreID   *uuid.UUID
	DeviceID  *uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// OfflineCredential is a device-bound 365-day credential accepted only on /sync/*.
type OfflineCredential struct {
	ID        uuid.UUID
	StoreID   uuid.UUID
	DeviceID  uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// AuditRepo writes audit entries. GET requests are never audited (§5.4).
type AuditRepo interface {
	Create(ctx context.Context, e AuditEntry) error
}

// AuditEntry stores DIFFS of changed fields, never full row snapshots.
type AuditEntry struct {
	ID         uuid.UUID
	StoreID    *uuid.UUID
	ActorID    *uuid.UUID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	Before     []byte // JSON diff
	After      []byte // JSON diff
	IPAddress  *string
	UserAgent  string
}

// SettingRepo stores the non-hot-path settings. Tax, rounding, invoice format and store
// identity are NOT here: they live on the stores row (§5.4).
type SettingRepo interface {
	Upsert(ctx context.Context, storeID uuid.UUID, group, key string, value []byte) error
	UpsertMany(ctx context.Context, storeID uuid.UUID, rows []SettingRow) error
	Get(ctx context.Context, storeID uuid.UUID, group, key string) ([]byte, error)
	ListGroup(ctx context.Context, storeID uuid.UUID, group string) ([]SettingRow, error)
}

// SettingRow is one key/value setting.
type SettingRow struct {
	ID        uuid.UUID
	StoreID   uuid.UUID
	GroupName string
	Key       string
	Value     []byte
}

// CatalogueRepo covers the reference data seeded on store creation. It is extended in
// later phases with the full CRUD for products, categories and units.
type CatalogueRepo interface {
	CreateCategory(ctx context.Context, storeID uuid.UUID, id uuid.UUID, name, slug string) error
	GetCategoryBySlug(ctx context.Context, storeID uuid.UUID, slug string) (domain.Category, error)
	CreateUnit(ctx context.Context, storeID uuid.UUID, id uuid.UUID, name string) error
	CreateExpenseCategory(ctx context.Context, storeID uuid.UUID, id uuid.UUID, name, slug string) error
}
