package domain

import (
	"encoding/base64"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Role is the per-store role carried by a store_members row (§1.2). A user is a global
// identity; the role is per store.
type Role string

const (
	RoleOwner Role = "owner"
	RoleAdmin Role = "admin"
	RoleKasir Role = "kasir"
)

// ValidRoles is the CHECK constraint set from §5.4.
var ValidRoles = []Role{RoleOwner, RoleAdmin, RoleKasir}

// rank gives the total order owner > admin > kasir used by every RequireRole check.
func (r Role) rank() int {
	switch r {
	case RoleOwner:
		return 3
	case RoleAdmin:
		return 2
	case RoleKasir:
		return 1
	default:
		return 0
	}
}

// AtLeast reports whether r satisfies a requirement of min. An unknown role satisfies
// nothing, so a corrupt row fails closed instead of open.
func (r Role) AtLeast(min Role) bool { return r.rank() >= min.rank() }

// Valid reports whether r is one of the three allowed values.
func (r Role) Valid() bool { return r.rank() > 0 }

// ParseRole validates a role string from the wire.
func ParseRole(s string) (Role, bool) {
	r := Role(s)
	return r, r.Valid()
}

// Actor is the request-scoped identity resolved once by middleware and passed down as a
// value (§4.1.2). Handlers never pass *gin.Context past their own frame.
type Actor struct {
	UserID       uuid.UUID
	StoreID      uuid.UUID
	Role         Role
	DeviceID     *uuid.UUID
	IsSuperAdmin bool

	// Attribution for audit_logs. Not part of authorisation.
	RequestID string
	IP        netip.Addr
	UserAgent string
}

// FullName is a best-effort display name for audit and refund rows. The JWT carries only the
// role, so the cashier's name is not available here without a lookup; the authoritative name
// is snapshotted on the transaction row itself.
func (a Actor) FullName() string { return "" }

// Audit records the actor's id with a nullable store, for actions that happen outside
// any store scope (login, for example).
func (a Actor) Audit() (userID *uuid.UUID, storeID *uuid.UUID) {
	u := a.UserID
	s := a.StoreID
	if a.IsSuperAdmin && s == uuid.Nil {
		return &u, nil
	}
	return &u, &s
}

// User is a global identity (§5.4 users). PasswordHash never leaves this package: DTOs
// are built from the fields below, never from the whole struct.
type User struct {
	ID           uuid.UUID
	Username     string
	Email        string
	FullName     string
	PasswordHash string
	Phone        string
	AvatarURL    string
	IsSuperAdmin bool
	Status       string
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Active reports whether the account may authenticate.
func (u User) Active() bool { return u.Status == "active" }

// Store is the tenant root. Tax, rounding and invoice formatting live here rather than
// in settings because checkout reads them on the hot path (§5.4).
type Store struct {
	ID       uuid.UUID
	Name     string
	Address  string
	Phone    string
	Whatsapp string
	NPWP     string
	// City and Province are collected at public registration and shown in the admin
	// tenant directory. Empty for a store created before the fields existed; nothing
	// backfills them, because inventing a location is worse than an empty cell.
	City     string
	Province string
	// RegistrationSource is self_service or manual. Set explicitly on every write path; it is
	// what the back office filters on to tell a walk-in tenant from one we created for them.
	RegistrationSource string
	LogoURL            string
	Timezone           string
	Currency           string
	TaxRateBP          int64 // numeric(5,4) carried as basis points: 0.1100 -> 1100
	PriceRounding      int64 // 0 = none, else 10/50/100/1000
	InvoiceFormat      string
	InvoiceSeqWidth    int
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Location returns the store's timezone, falling back to Asia/Jakarta when the value is
// unusable, so a bad setting can never break date bucketing.
func (s Store) Location() *time.Location {
	if s.Timezone == "" {
		return time.FixedZone("WIB", 7*60*60)
	}
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}

// StoreMember is the membership join that carries the role.
type StoreMember struct {
	ID        uuid.UUID
	StoreID   uuid.UUID
	UserID    uuid.UUID
	Role      Role
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// StoreWithRole is a store plus the caller's membership in it.
type StoreWithRole struct {
	Store
	Role         Role
	MemberStatus string
}

// MemberUser is one row of the store member list (§9.3), joining the global user with
// the per-store membership.
type MemberUser struct {
	UserID       uuid.UUID
	Username     string
	Email        string
	FullName     string
	Phone        string
	AvatarURL    string
	UserStatus   string
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	MembershipID uuid.UUID
	Role         Role
	MemberStatus string
}

// Membership pairs a store with the caller's role, as returned by GET /auth/me.
type Membership struct {
	StoreID       uuid.UUID
	StoreName     string
	Role          Role
	Status        string
	Timezone      string
	Currency      string
	TaxRateBP     int64
	PriceRounding int64
	InvoiceFmt    string
	InvoiceWidth  int
	LogoURL       string
	Address       string
	Phone         string
}

// Device is one POS terminal (§5.4).
type Device struct {
	ID            uuid.UUID
	StoreID       uuid.UUID
	Name          string
	Platform      string
	AppVersion    string
	LastSyncAt    *time.Time
	SyncBlocked   bool
	BlockedReason string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Page is the generic collection result, so offset and keyset strategies can both
// return it (§4.1.2).
type Page[T any] struct {
	Items []T
	// Offset strategy only. An exact COUNT over an append-only table is itself a
	// performance problem, so keyset responses leave these zero (§8.4).
	Total      int64
	Page       int
	PerPage    int
	TotalPages int
	// Keyset strategy only.
	HasMore    bool
	NextCursor string
}

// NewOffsetPage builds a page for offset pagination.
func NewOffsetPage[T any](items []T, total int64, page, perPage int) Page[T] {
	pages := 0
	if perPage > 0 {
		pages = int((total + int64(perPage) - 1) / int64(perPage))
	}
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, Total: total, Page: page, PerPage: perPage, TotalPages: pages}
}

// NewCursorPage builds a page for keyset pagination.
func NewCursorPage[T any](items []T, hasMore bool, nextCursor string) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, HasMore: hasMore, NextCursor: nextCursor}
}

// EncodeCursor packs a keyset cursor into an opaque string.
//
// The cursor lives here rather than in the transport because both ends must agree on it and
// they are in different packages: the repository writes Page.NextCursor and the HTTP handler
// reads it back. Two implementations of the same format is how a cursor ends up unparseable.
//
// The encoding is base64url so the value survives a query string unmodified and reveals
// nothing about the sort order to a client that does not decode it.
func EncodeCursor(day time.Time, id uuid.UUID) string {
	blob := day.Format(time.DateOnly) + "|" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(blob))
}

// DecodeCursor is the inverse of EncodeCursor. A malformed cursor is a client error, not a
// silently ignored filter: dropping it would restart the scan from the beginning and return
// rows the client has already seen.
func DecodeCursor(raw string) (time.Time, uuid.UUID, error) {
	blob, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return time.Time{}, uuid.Nil, NewValidation("invalid cursor",
			FieldError{Field: "cursor", Message: "malformed"})
	}
	day, id, ok := strings.Cut(string(blob), "|")
	if !ok {
		return time.Time{}, uuid.Nil, NewValidation("invalid cursor",
			FieldError{Field: "cursor", Message: "malformed"})
	}
	parsed, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return time.Time{}, uuid.Nil, NewValidation("invalid cursor",
			FieldError{Field: "cursor", Message: "malformed"})
	}
	uid, err := uuid.Parse(id)
	if err != nil {
		return time.Time{}, uuid.Nil, NewValidation("invalid cursor",
			FieldError{Field: "cursor", Message: "malformed"})
	}
	return parsed, uid, nil
}
