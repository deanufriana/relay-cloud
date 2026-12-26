package usecase

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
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
	started := make(chan struct{})
	release := make(chan struct{})

	var wg sync.WaitGroup
	outcomes := make([]Outcome, 2)
	errs := make([]error, 2)

	wg.Add(2)
	go func() {
		defer wg.Done()
		outcomes[0], errs[0] = guard.Do(t.Context(), req, func(_ context.Context) (int, any, error) {
			calls.Add(1)
			close(started)
			<-release
			return 201, map[string]any{"id": "txn-1"}, nil
		})
	}()

	<-started
	go func() {
		defer wg.Done()
		outcomes[1], errs[1] = guard.Do(t.Context(), req, func(_ context.Context) (int, any, error) {
			calls.Add(1)
			return 201, map[string]any{"id": "txn-2"}, nil
		})
	}()

	time.Sleep(25 * time.Millisecond)
	close(release)
	wg.Wait()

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
