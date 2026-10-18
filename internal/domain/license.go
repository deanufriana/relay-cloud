package domain

// Licensing: one licence per store, counted in POS terminals, never enforced by refusing a
// sale.
//
// The reason is commercial, not technical. A till that stops taking money at 3am because a
// licence expired costs the shop a customer and earns nothing back; a till that keeps
// selling with the management features closed costs almost nothing and says plainly what is
// unpaid. So Expired gates features, not the register.
//
// Every expiry decision is made here, in the domain, so the API, the CLI and the tests all
// read the same rule. The client caches a signed claim and applies the identical rule
// offline; the claim carries the numbers so an offline terminal never has to trust a server
// it cannot reach.

import (
	"time"

	"github.com/google/uuid"
)

// Plan is the licence kind. Both are the same machinery, so "upgrade" is a row update and
// not a migration; they differ only in what the owner paid for.
type Plan string

const (
	// PlanTrial is the 30 days a store gets before it pays. It is a real licence row rather
	// than a missing one, so the trial and the paid path cannot drift apart.
	PlanTrial Plan = "trial"
	// PlanStandard is a paid licence.
	PlanStandard Plan = "standard"
)

// LicenseMode is the tier: whether this store's terminals sync to the server at all.
//
// Orthogonal to Plan (trial vs paid): a shop can be a paid offline store or a paid online one.
// `offline` never pushes business data; `online` syncs and, when the term lapses, falls to the
// offline floor rather than locking.
type LicenseMode string

const (
	ModeOffline LicenseMode = "offline"
	ModeOnline  LicenseMode = "online"
)

// TrialDays is how long a first licence lasts.
const TrialDays = 30

// TrialSeats is how many terminals a trial covers: one. A trial that let a shop open five
// tills would be a giveaway, and the upgrade path is what the trial is for.
const TrialSeats = 1

// StandardSeats is the default paid allowance. Renewal names the real number.
const StandardSeats = 2

// LicenseState is what a licence means right now, for one store.
//
// Three states, and the ladder is: inside the term, past the term, or deliberately killed.
// A licence that has not started yet reuses `grace`, because "owes nothing" and "owed
// everything and is late" need the same answer to the only question anyone asks of a state,
// may management features be used, while meaning different things to a human reading the
// banner. One bool could not carry both.
type LicenseState string

const (
	// LicenseActive means paid and inside its term.
	LicenseActive LicenseState = "active"
	// LicenseGrace covers the two states that are not "in the term": a licence whose
	// starts_at is still in the future, and a licence past its term that a terminal is still
	// honouring from cache. Selling continues throughout.
	LicenseGrace LicenseState = "grace"
	// LicenseExpired means past expires_at. Selling still works; management features stop.
	LicenseExpired LicenseState = "expired"
	// LicenseRevoked means an owner killed it deliberately.
	LicenseRevoked LicenseState = "revoked"
)

// License is the durable row. The signed claim the terminal caches is a projection of this
// plus the seat count, not a copy of it.
type License struct {
	ID          uuid.UUID
	StoreID     uuid.UUID
	Plan        Plan
	Mode        LicenseMode
	DeviceSeats int
	StartsAt    time.Time
	// ExpiresAt is the end of the term. NULL means the licence never expires, which is the
	// offline tier: a one-time purchase with no end date.
	ExpiresAt *time.Time
	RevokedAt *time.Time
	// AdminNote is the vendor's own record of why this licence is what it is. It is written by
	// the Super Admin licence endpoint and readable nowhere else, because no tenant-facing
	// surface has any business showing a vendor's private note to a shop.
	AdminNote string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Expired reports whether the licence is past its term, ignoring the grace window.
//
// A licence with no ExpiresAt (perpetual, the offline tier) never expires.
//
// The grace is a domain decision rather than a config value on purpose: the number encodes a
// commercial promise about what happens to a shop whose internet is down, and a promise does
// not belong in an environment variable.
func (l License) Expired(now time.Time) bool {
	return l.ExpiresAt != nil && !now.Before(*l.ExpiresAt)
}

// State is the licence's state for a store, and is the single place the ladder is decided.
func (l License) State(now time.Time) LicenseState {
	switch {
	case l.RevokedAt != nil:
		return LicenseRevoked
	case now.Before(l.StartsAt):
		// A licence that has not started is not yet owed anything. Treating it as active
		// would hand out seats before the owner paid for them.
		return LicenseGrace
	case l.Expired(now):
		return LicenseExpired
	default:
		return LicenseActive
	}
}

// DeviceSeatsExhausted reports whether a new terminal would be refused.
//
// A terminal already holding a seat is never refused, even at the cap: the cap limits how
// many *distinct* terminals, and evicting the one asking would be a bug, not a policy.
func (l License) DeviceSeatsExhausted(activeSeats int, deviceID uuid.UUID, held bool) bool {
	return !held && activeSeats >= l.DeviceSeats
}

// GraceDays is how long a terminal keeps honouring a cached claim after the term ends.
//
// Fourteen is chosen against the failure it protects against: a shop whose link is down for a
// week must open on Monday and still be able to trade and print receipts, rather than
// discovering at the counter that its cached licence ran out overnight. It bounds how stale a
// claim may be, nothing more, selling is never gated at all, so this is about how long the
// app trusts its own memory, not about whether it lets anyone sell.
const GraceDays = 30

// CanUseManagement is the one question the UI asks: may this terminal change prices, read
// reports and add products?
//
// Selling, payment and receipts are deliberately absent from the question. That is the whole
// point of this file.
func (s LicenseStatus) CanUseManagement() bool { return s.State == LicenseActive }

// SeatStatus is one terminal's relationship to a licence.
type SeatStatus string

const (
	// SeatHeld means this terminal already counts against the allowance.
	SeatHeld SeatStatus = "held"
	// SeatAssigned means this terminal just took the last free seat.
	SeatAssigned SeatStatus = "assigned"
	// SeatExhausted means the allowance is full and this terminal is a stranger. Selling
	// still works (an unlicensed till that cannot take money helps nobody) but management
	// features close, which is the pressure that is safe to apply.
	SeatExhausted SeatStatus = "exhausted"
)

// LicenseStatus is the whole answer for one store on one terminal, and is what the signed
// claim carries so an offline terminal can reach the same conclusion.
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
	// GraceUntil is how long a terminal may keep honouring this claim from cache, the
	// deadline, not the licence's own end. Zero when the licence is active, since nothing is
	// being cached for later.
	GraceUntil time.Time
	// IssuedAt is when this status was computed, and it is what the claim's signature
	// covers: an old claim is still a true statement about the past, and the terminal
	// compares it against its own clock.
	IssuedAt time.Time
}

// NewTrialLicense is the row a store gets before it pays.
//
// Inserted on first status check rather than at store creation, so a store that never
// launched the app has no licence and the migration stays about schema.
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

// GraceDeadline is when a licence's management features close, or nil for a perpetual licence
// that never closes them.
func (l License) GraceDeadline() *time.Time {
	if l.ExpiresAt == nil {
		return nil
	}
	deadline := l.ExpiresAt.Add(GraceDays * 24 * time.Hour)
	return &deadline
}
