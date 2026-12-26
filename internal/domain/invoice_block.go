package domain

import (
	"time"
	"uuid"
)

// NumberBlock represents a range of invoice numbers allocated to one terminal (§7.3).
type NumberBlock struct {
	ID          uuid.UUID
	StoreID     uuid.UUID
	DeviceID    uuid.UUID
	PeriodKey   string
	Prefix      string
	StartNo     int64
	EndNo       int64
	BlockSize   int
	UsedCount   int64
	CreatedAt   time.Time
	CommittedAt *time.Time
}
