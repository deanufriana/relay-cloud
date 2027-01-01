package domain

import (
	"encoding/base64"
	"net/netip"
	"strings"
	"time"
	"uuid"
)

// Role is the per-store role on store_members (§1.2).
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

// AtLeast reports whether r >= min. Unknown roles fail closed.
func (r Role) AtLeast(min Role) bool { return r.rank() >= min.rank() }

func (r Role) Valid() bool { return r.rank() > 0 }

func ParseRole(s string) (Role, bool) {
	r := Role(s)
	return r, r.Valid()
}

// Actor is the request-scoped identity resolved by middleware (§4.1.2).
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

// FullName returns "" because the JWT omits the display name; the authoritative name is
// snapshotted on the transaction row.
func (a Actor) FullName() string { return "" }

// Audit returns userID and a nullable storeID (nil for store-less super-admin actions).
func (a Actor) Audit() (userID *uuid.UUID, storeID *uuid.UUID) {
	u := a.UserID
	s := a.StoreID
	if a.IsSuperAdmin && s == uuid.Nil() {
		return &u, nil
	}
	return &u, &s
}

// User is a global identity (§5.4). Never copy PasswordHash into DTOs.
type User struct {
	ID              uuid.UUID
	Username        string
	Email           string
	FullName        string
	PasswordHash    string
	GoogleSub       string
	Phone           string
	AvatarURL       string
	IsSuperAdmin    bool
	Status          string
	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (u User) Active() bool        { return u.Status == "active" }
func (u User) EmailVerified() bool { return u.EmailVerifiedAt != nil }

// Store is the tenant root (§5.4). Tax, rounding, and invoice formatting live here for checkout.
type Store struct {
	ID                 uuid.UUID
	Name               string
	Address            string
	Phone              string
	Whatsapp           string
	NPWP               string
	City               string
	Province           string
	RegistrationSource string // "self_service" | "manual"
	LogoURL            string
	Timezone           string
	Slug               string
	Currency           string
	TaxRateBP          int64 // numeric(5,4) carried as basis points: 0.1100 -> 1100
	PriceRounding      int64 // 0 = none, else 10/50/100/1000
	InvoiceFormat      string
	InvoiceSeqWidth    int
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Location returns the store timezone, falling back to WIB (UTC+7) if missing or invalid.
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

type StoreMember struct {
	ID        uuid.UUID
	StoreID   uuid.UUID
	UserID    uuid.UUID
	Role      Role
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type StoreWithRole struct {
	Store
	Role         Role
	MemberStatus string
}

// MemberUser joins a global user with their per-store membership (§9.3).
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

// Membership is returned by GET /auth/me.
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

// Page carries either offset or keyset pagination results (§4.1.2, §8.4).
type Page[T any] struct {
	Items      []T
	Total      int64 // offset only
	Page       int
	PerPage    int
	TotalPages int
	HasMore    bool // keyset only
	NextCursor string
}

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

func NewCursorPage[T any](items []T, hasMore bool, nextCursor string) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, HasMore: hasMore, NextCursor: nextCursor}
}

// EncodeCursor encodes a keyset cursor shared by repositories and HTTP handlers.
func EncodeCursor(day time.Time, id uuid.UUID) string {
	blob := day.Format(time.DateOnly) + "|" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(blob))
}

// DecodeCursor rejects malformed cursors instead of restarting the scan.
func DecodeCursor(raw string) (time.Time, uuid.UUID, error) {
	blob, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return time.Time{}, uuid.Nil(), NewValidation("invalid cursor",
			FieldError{Field: "cursor", Message: "malformed"})
	}
	day, id, ok := strings.Cut(string(blob), "|")
	if !ok {
		return time.Time{}, uuid.Nil(), NewValidation("invalid cursor",
			FieldError{Field: "cursor", Message: "malformed"})
	}
	parsed, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return time.Time{}, uuid.Nil(), NewValidation("invalid cursor",
			FieldError{Field: "cursor", Message: "malformed"})
	}
	uid, err := uuid.Parse(id)
	if err != nil {
		return time.Time{}, uuid.Nil(), NewValidation("invalid cursor",
			FieldError{Field: "cursor", Message: "malformed"})
	}
	return parsed, uid, nil
}
