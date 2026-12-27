package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"sync"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/repository"
)

// IdempotencyGuard enforces HTTP Idempotency-Key (§8.5.1), separate from sync op_id (§8.5.2).
type IdempotencyGuard struct {
	repos    repository.Repository
	ttl      time.Duration
	mu       sync.Mutex
	inflight map[string]chan struct{}
}

func NewIdempotencyGuard(repos repository.Repository, ttl time.Duration) *IdempotencyGuard {
	return &IdempotencyGuard{
		repos:    repos,
		ttl:      ttl,
		inflight: make(map[string]chan struct{}),
	}
}

type Request struct {
	StoreID  uuid.UUID
	Endpoint string // route template (e.g. "POST /transactions/checkout"), never a concrete path
	Key      string // empty disables the guard
	Body     any
	HashBody string // optional pre-computed hash (e.g. multipart uploads)
}

type Outcome struct {
	Status   int
	Body     jsontext.Value
	Replayed bool
}

// Do runs fn at most once per (store, key, endpoint). Failed calls are not recorded.
func (g *IdempotencyGuard) Do(ctx context.Context, req Request, fn func(ctx context.Context) (int, any, error)) (Outcome, error) {
	if req.Key == "" {
		status, body, err := fn(ctx)
		if err != nil {
			return Outcome{}, err
		}
		return Outcome{Status: status, Body: mustJSON(body)}, nil
	}

	lockKey := req.StoreID.String() + "|" + req.Endpoint + "|" + req.Key
	for {
		g.mu.Lock()
		ch, busy := g.inflight[lockKey]
		if !busy {
			ch = make(chan struct{})
			g.inflight[lockKey] = ch
			g.mu.Unlock()
			break
		}
		g.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return Outcome{}, ctx.Err()
		}
	}
	defer func() {
		g.mu.Lock()
		ch := g.inflight[lockKey]
		delete(g.inflight, lockKey)
		g.mu.Unlock()
		if ch != nil {
			close(ch)
		}
	}()

	hash := req.HashBody
	if hash == "" {
		var err error
		hash, err = hashBody(req.Body)
		if err != nil {
			return Outcome{}, err
		}
	}

	existing, expired, err := g.lookup(ctx, req, hash)
	if err != nil {
		return Outcome{}, err
	}
	if existing != nil {
		return Outcome{Status: existing.StatusCode, Body: existing.ResponseBody, Replayed: true}, nil
	}

	status, body, err := fn(ctx)
	if err != nil {
		return Outcome{}, err // failed calls are retryable
	}
	raw := mustJSON(body)

	rec := repository.IdempotencyRecord{
		Key:          req.Key,
		StoreID:      req.StoreID,
		Endpoint:     req.Endpoint,
		RequestHash:  hash,
		StatusCode:   status,
		ResponseBody: raw,
	}
	if expired {
		_ = g.repos.Idempotency.Replace(ctx, rec) // work succeeded; don't fail it on storage
		return Outcome{Status: status, Body: raw}, nil
	}

	_, err = g.repos.Idempotency.Create(ctx, rec)
	if err != nil {
		if !errors.Is(err, domain.ErrDuplicate) {
			return Outcome{Status: status, Body: raw}, nil // work succeeded; don't fail it
		}
		winner, readErr := g.repos.Idempotency.Get(ctx, req.StoreID, req.Key, req.Endpoint)
		if readErr == nil && winner.RequestHash == hash {
			return Outcome{Status: winner.StatusCode, Body: winner.ResponseBody, Replayed: true}, nil
		}
		return Outcome{Status: status, Body: raw}, nil
	}
	return Outcome{Status: status, Body: raw}, nil
}

func (g *IdempotencyGuard) lookup(ctx context.Context, req Request, hash string) (*repository.IdempotencyRecord, bool, error) {
	rec, err := g.repos.Idempotency.Get(ctx, req.StoreID, req.Key, req.Endpoint)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if g.ttl > 0 && time.Since(rec.CreatedAt) > g.ttl {
		return nil, true, nil
	}
	if rec.RequestHash != hash {
		return nil, false, domain.ErrIdempotencyMismatch
	}
	return &rec, false, nil
}

func hashBody(body any) (string, error) {
	if body == nil {
		sum := sha256.Sum256(nil)
		return hex.EncodeToString(sum[:]), nil
	}
	raw, err := httpx.CanonicalJSON(body)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// HashBody is exported for handlers that need to hash a multipart request, which has no
// struct to canonicalise.
func HashBody(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func mustJSON(v any) jsontext.Value {
	if v == nil {
		return jsontext.Value(`null`)
	}
	if raw, ok := v.(jsontext.Value); ok {
		return raw
	}
	raw, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return jsontext.Value(`null`)
	}
	return raw
}
