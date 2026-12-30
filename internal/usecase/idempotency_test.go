package usecase

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type memIdempotencyRepo struct {
	mu   sync.Mutex
	recs map[string]repository.IdempotencyRecord
}

func (m *memIdempotencyRepo) key(storeID uuid.UUID, key, endpoint string) string {
	return storeID.String() + "|" + endpoint + "|" + key
}

func (m *memIdempotencyRepo) Get(_ context.Context, storeID uuid.UUID, key, endpoint string) (repository.IdempotencyRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.recs[m.key(storeID, key, endpoint)]
	if !ok {
		return repository.IdempotencyRecord{}, domain.ErrNotFound
	}
	return rec, nil
}

func (m *memIdempotencyRepo) Create(_ context.Context, rec repository.IdempotencyRecord) (repository.IdempotencyRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := m.key(rec.StoreID, rec.Key, rec.Endpoint)
	if _, exists := m.recs[k]; exists {
		return repository.IdempotencyRecord{}, domain.ErrDuplicate
	}
	rec.CreatedAt = time.Now().UTC()
	m.recs[k] = rec
	return rec, nil
}

func (m *memIdempotencyRepo) Replace(_ context.Context, rec repository.IdempotencyRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec.CreatedAt = time.Now().UTC()
	m.recs[m.key(rec.StoreID, rec.Key, rec.Endpoint)] = rec
	return nil
}

func (m *memIdempotencyRepo) DeleteBefore(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

func (m *memIdempotencyRepo) Count(_ context.Context, _ uuid.UUID, _ string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.recs)), nil
}

func TestIdempotencyGuardSerializesConcurrentRetries(t *testing.T) {
	repo := &memIdempotencyRepo{recs: make(map[string]repository.IdempotencyRecord)}
	guard := NewIdempotencyGuard(repository.Repository{Idempotency: repo}, time.Hour)

	storeID := uuid.NewV7()
	req := Request{
		StoreID:  storeID,
		Endpoint: "POST /transactions/checkout",
		Key:      "same-key",
		Body:     map[string]any{"amount": 10000},
	}

	var calls atomic.Int32
	outcomes := make([]Outcome, 2)
	errs := make([]error, 2)

	synctest.Test(t, func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		var wg sync.WaitGroup

		wg.Go(func() {
			outcomes[0], errs[0] = guard.Do(t.Context(), req, func(_ context.Context) (int, any, error) {
				calls.Add(1)
				close(started)
				<-release
				return 201, map[string]any{"id": "txn-1"}, nil
			})
		})

		<-started
		wg.Go(func() {
			outcomes[1], errs[1] = guard.Do(t.Context(), req, func(_ context.Context) (int, any, error) {
				calls.Add(1)
				return 201, map[string]any{"id": "txn-2"}, nil
			})
		})

		synctest.Wait()
		close(release)
		wg.Wait()
	})

	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("unexpected errors: %v, %v", errs[0], errs[1])
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("fn called %d times, want 1", got)
	}
	if outcomes[0].Replayed {
		t.Fatal("first outcome must not be marked replayed")
	}
	if !outcomes[1].Replayed {
		t.Fatal("second outcome must be marked replayed")
	}
	if string(outcomes[0].Body) != string(outcomes[1].Body) {
		t.Fatalf("bodies differ: %s vs %s", outcomes[0].Body, outcomes[1].Body)
	}
}

func TestIdempotencyGuardRejectsMismatchedBody(t *testing.T) {
	repo := &memIdempotencyRepo{recs: make(map[string]repository.IdempotencyRecord)}
	guard := NewIdempotencyGuard(repository.Repository{Idempotency: repo}, time.Hour)

	storeID := uuid.NewV7()
	_, err := guard.Do(t.Context(), Request{
		StoreID:  storeID,
		Endpoint: "POST /transactions/checkout",
		Key:      "k1",
		Body:     map[string]any{"amount": 10000},
	}, func(_ context.Context) (int, any, error) {
		return 201, map[string]any{"ok": true}, nil
	})
	if err != nil {
		t.Fatalf("first call failed: %v", err)
	}

	_, err = guard.Do(t.Context(), Request{
		StoreID:  storeID,
		Endpoint: "POST /transactions/checkout",
		Key:      "k1",
		Body:     map[string]any{"amount": 20000},
	}, func(_ context.Context) (int, any, error) {
		t.Fatal("fn must not run on mismatched body")
		return 0, nil, nil
	})
	if err != domain.ErrIdempotencyMismatch {
		t.Fatalf("got %v, want ErrIdempotencyMismatch", err)
	}
}

func TestIdempotencyGuardReplacesExpiredRecord(t *testing.T) {
	repo := &memIdempotencyRepo{recs: make(map[string]repository.IdempotencyRecord)}
	guard := NewIdempotencyGuard(repository.Repository{Idempotency: repo}, time.Minute)

	storeID := uuid.NewV7()
	req := Request{
		StoreID:  storeID,
		Endpoint: "POST /transactions/checkout",
		Key:      "expiring-key",
		Body:     map[string]any{"amount": 10000},
	}

	var calls atomic.Int32
	first, err := guard.Do(t.Context(), req, func(_ context.Context) (int, any, error) {
		calls.Add(1)
		return 201, map[string]any{"n": 1}, nil
	})
	if err != nil {
		t.Fatalf("first call failed: %v", err)
	}

	// Age the stored row past the TTL.
	repo.mu.Lock()
	k := repo.key(req.StoreID, req.Key, req.Endpoint)
	rec := repo.recs[k]
	rec.CreatedAt = time.Now().UTC().Add(-2 * time.Minute)
	repo.recs[k] = rec
	repo.mu.Unlock()

	second, err := guard.Do(t.Context(), req, func(_ context.Context) (int, any, error) {
		calls.Add(1)
		return 201, map[string]any{"n": 2}, nil
	})
	if err != nil {
		t.Fatalf("expired retry failed: %v", err)
	}
	if second.Replayed {
		t.Fatal("an expired retry must run fresh work, not replay the old row")
	}
	if string(first.Body) == string(second.Body) || string(second.Body) != `{"n":2}` {
		t.Fatalf("expired retry body = %s, want the fresh response", second.Body)
	}

	third, err := guard.Do(t.Context(), req, func(_ context.Context) (int, any, error) {
		calls.Add(1)
		return 201, map[string]any{"n": 3}, nil
	})
	if err != nil {
		t.Fatalf("replay after replacement failed: %v", err)
	}
	if !third.Replayed || string(third.Body) != `{"n":2}` {
		t.Fatalf("replay after replacement = %+v, want the stored fresh response", third)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("fn called %d times, want 2", got)
	}
}
