package usecase

import (
	"context"
	"time"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

const (
	// SyncFeedGrace withholds rows newer than 60s so in-flight uncommitted writes
	// with lower server_seq values cannot be skipped by polling clients (§7.4.1, deviation #7).
	SyncFeedGrace = 60 * time.Second

	DefaultSyncLimit = 500
	MaxSyncLimit     = 1000
)

// SyncUsecase serves the delta sync feed and server clock/sequence status (§7.4, §9.11).
type SyncUsecase interface {
	Status(ctx context.Context, actor domain.Actor) (domain.SyncStatus, error)
	Changes(ctx context.Context, actor domain.Actor, since int64, limit int, full bool) (domain.SyncChanges, error)
}

type syncService struct {
	repos   repository.Repository
	version string
	now     func() time.Time
}

func NewSyncService(repos repository.Repository, version string) *syncService {
	return &syncService{repos: repos, version: version, now: time.Now}
}

func (s *syncService) Status(ctx context.Context, actor domain.Actor) (domain.SyncStatus, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.SyncStatus{}, err
	}
	cutoff := s.now().UTC().Add(-SyncFeedGrace)
	latest, err := s.repos.Sync.LatestSeq(ctx, actor.StoreID, &cutoff)
	if err != nil {
		return domain.SyncStatus{}, err
	}
	return domain.SyncStatus{
		ServerTime:    s.now().UTC(),
		LatestSeq:     latest,
		ServerVersion: s.version,
		Maintenance:   false,
	}, nil
}

func (s *syncService) Changes(ctx context.Context, actor domain.Actor, since int64, limit int, full bool) (domain.SyncChanges, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.SyncChanges{}, err
	}
	if since < 0 {
		since = 0
	}
	if limit <= 0 {
		limit = DefaultSyncLimit
	}
	if limit > MaxSyncLimit {
		limit = MaxSyncLimit
	}
	var cutoff *time.Time
	if !full {
		t := s.now().UTC().Add(-SyncFeedGrace)
		cutoff = &t
	}
	return s.repos.Sync.PullChanges(ctx, actor.StoreID, domain.SyncFilter{
		Since:  since,
		Limit:  limit,
		Full:   full,
		Cutoff: cutoff,
	})
}
