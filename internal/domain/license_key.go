package domain

import (
	"time"
	"uuid"
)

// LicenseKey stores only the SHA-256 hash; redeemed keys are kept so reuse fails clearly.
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

func (k LicenseKey) Used() bool { return k.UsedAt != nil }
