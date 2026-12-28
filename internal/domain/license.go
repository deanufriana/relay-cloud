package domain

// Licensing: one licence per store, counted in terminals.
// Expired gates management features, never sales; the same rules run offline on cached claims.

import (
	"time"
	"uuid"
)

type Plan string

const (
	PlanTrial    Plan = "trial"
	PlanStandard Plan = "standard"
)

// LicenseMode is orthogonal to Plan: offline never pushes business data; online syncs.
type LicenseMode string

const (
	ModeOffline LicenseMode = "offline"
	ModeOnline  LicenseMode = "online"
)

const (
	FreeSeats       = 1
	TrialDays       = 30
	TrialSeats      = 1
	StandardSeats   = 2
	FreeOfflineNote = "free-1-terminal"
)

type LicenseState string

const (
	LicenseActive LicenseState = "active"
	// LicenseGrace covers future starts_at and post-expiry cached claims; selling continues.
	LicenseGrace   LicenseState = "grace"
	LicenseExpired LicenseState = "expired"
	LicenseRevoked LicenseState = "revoked"
)

type License struct {
	ID          uuid.UUID
	StoreID     uuid.UUID
	Plan        Plan
	Mode        LicenseMode
	DeviceSeats int
	StartsAt    time.Time
	ExpiresAt   *time.Time // nil = perpetual (offline tier)
	RevokedAt   *time.Time
	AdminNote   string // super-admin only; never exposed to tenants
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (l License) Expired(now time.Time) bool {
	return l.ExpiresAt != nil && !now.Before(*l.ExpiresAt)
}

func (l License) State(now time.Time) LicenseState {
	switch {
	case l.RevokedAt != nil:
		return LicenseRevoked
	case now.Before(l.StartsAt):
		return LicenseGrace // not yet active; don't grant seats early
	case l.Expired(now):
		return LicenseExpired
	default:
		return LicenseActive
	}
}

// DeviceSeatsExhausted refuses only new terminals; a terminal holding a seat keeps it.
func (l License) DeviceSeatsExhausted(activeSeats int, deviceID uuid.UUID, held bool) bool {
	return !held && activeSeats >= l.DeviceSeats
}

// GraceDays bounds how long a terminal honours a cached claim after expiry.
const GraceDays = 30

func (s LicenseStatus) CanUseManagement() bool { return s.State == LicenseActive }

type SeatStatus string

const (
	SeatHeld      SeatStatus = "held"
	SeatAssigned  SeatStatus = "assigned"
	SeatExhausted SeatStatus = "exhausted"
)

type LicenseStatus struct {
	LicenseID   uuid.UUID
	StoreID     uuid.UUID
	DeviceID    uuid.UUID
	Plan        Plan
	Mode        LicenseMode
	State       LicenseState
	Seat        SeatStatus
	DeviceSeats int
	ActiveSeats int
	StartsAt    time.Time
	ExpiresAt   *time.Time
	GraceUntil  time.Time // zero while active
	IssuedAt    time.Time
}

// NewFreeLicense grants the perpetual free 1-terminal offline tier.
// It uses PlanStandard + ModeOffline + nil ExpiresAt so existing desktop clients
// treat it as a never-expiring offline licence without requiring a schema change.
func NewFreeLicense(storeID uuid.UUID, now time.Time) License {
	return License{
		ID:          uuid.New(),
		StoreID:     storeID,
		Plan:        PlanStandard,
		Mode:        ModeOffline,
		DeviceSeats: FreeSeats,
		StartsAt:    now,
		ExpiresAt:   nil,
		AdminNote:   FreeOfflineNote,
	}
}

func NewTrialLicense(storeID uuid.UUID, now time.Time) License {
	expiresAt := now.Add(TrialDays * 24 * time.Hour)
	return License{
		ID:          uuid.New(),
		StoreID:     storeID,
		Plan:        PlanTrial,
		Mode:        ModeOnline,
		DeviceSeats: TrialSeats,
		StartsAt:    now,
		ExpiresAt:   &expiresAt,
	}
}

func (l License) GraceDeadline() *time.Time {
	if l.ExpiresAt == nil {
		return nil
	}
	deadline := l.ExpiresAt.Add(GraceDays * 24 * time.Hour)
	return &deadline
}
