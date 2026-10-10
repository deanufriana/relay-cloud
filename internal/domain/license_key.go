package domain

import (
	"time"

	"github.com/google/uuid"
)

// LicenseKey is a single-use activation code that moves a store onto a tier.
//
// The raw key is never stored, only its SHA-256 hash, so a database leak does not hand out
// upgrades. A redeemed key is kept rather than deleted, so a second attempt is a clear refusal
// instead of a "not found" that reads like a typo.
type LicenseKey struct {
	ID          uuid.UUID
	KeyHash     string
	Plan        Plan
	Mode        LicenseMode
	Months      int
	DeviceSeats int
	UsedAt      *time.Time
	UsedStoreID *uuid.UUID
	CreatedAt   time.Time
}

// Used reports whether the key has already been redeemed.
func (k LicenseKey) Used() bool { return k.UsedAt != nil }
