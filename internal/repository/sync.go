package repository

import (
	"context"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
)

// SyncRepo serves the delta sync feed (§7.4, §9.11).
type SyncRepo interface {
	LatestSeq(ctx context.Context, storeID uuid.UUID, cutoff *time.Time) (int64, error)
	PullChanges(ctx context.Context, storeID uuid.UUID, f domain.SyncFilter) (domain.SyncChanges, error)
}
