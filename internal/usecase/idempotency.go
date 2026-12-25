package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// IdempotencyGuard implements §8.5.1.
//
// Two mechanisms exist and they deliberately share NO key space (§8.5.2):
//
//	this one      the `Idempotency-Key` header, scoped to one HTTP request
//	sync op_id    deduplicated inside the /sync/push handler
//
// Conflating them is a silent data-loss bug: /sync/push is a single endpoint, so reusing a
// per-op id as the header key would match a stored row and return the FIRST batch's entire
// response - reporting `duplicate` for operations the server had never seen.
//
// The guard is a usecase concern, not a repository one (§4.1.2): it needs to run the work,
// capture the response, and store it atomically enough to be useful.
type IdempotencyGuard struct {
	repos repository.Repository
	// ttl bounds how long a key is honoured. §8.5.1 sweeps after 7 days.
	ttl time.Duration
}

// NewIdempotencyGuard builds the guard.
func NewIdempotencyGuard(repos repository.Repository, ttl time.Duration) *IdempotencyGuard {
	return &IdempotencyGuard{repos: repos, ttl: ttl}
}

// Request is one guarded call.
type Request struct {
	StoreID uuid.UUID
	// Endpoint must be the ROUTE TEMPLATE, e.g. "POST /transactions/checkout", never a
	// concrete path with an id in it. Using a concrete path would let the same key be
	// reused for a different resource.
	Endpoint string
	// Key is the Idempotency-Key header value. Empty means "not supplied", which disables
	// the guard entirely rather than failing.
	Key string
	// Body is the request payload, hashed canonically so key order does not matter.
	Body any
	// HashBody, when set, is used instead of hashing Body. A multipart upload has no
	// struct to canonicalise, so its raw bytes are hashed instead.
	HashBody string
}

// Outcome is what the guard returns.
type Outcome struct {
	Status int
	Body   json.RawMessage
	// Replayed is true when the response came from storage rather than from running the
	// work. The handler sets the Idempotency-Replayed header from it.
	Replayed bool
}

// Do runs fn at most once per (key, endpoint).
//
// The sequence is deliberate:
//
//  1. Read any existing record. Same hash -> return the stored response.
//  2. Different hash -> 409, because the client reused a key for a different request.
//  3. No record -> run the work, then store the response.
//
// Step 3 is not atomic with the work, which is why a crash between them leaves the work
// done but unrecorded. That window is unavoidable without sharing a transaction with the
// business operation, and the consequences are bounded: a retry would re-run an operation
// that either succeeded (and whose own guards, like the stock ledger, make it safe) or
// failed cleanly.
func (g *IdempotencyGuard) Do(ctx context.Context, req Request, fn func(ctx context.Context) (int, any, error)) (Outcome, error) {
	if req.Key == "" {
		status, body, err := fn(ctx)
		if err != nil {
			return Outcome{}, err
		}
		return Outcome{Status: status, Body: mustJSON(body)}, nil
	}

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
		// A failed operation is NOT recorded: the client is entitled to retry the same key
		// with the same body and get a fresh attempt.
		return Outcome{}, err
	}
	raw := mustJSON(body)

	// If an expired row already exists, do not fall back to returning that stale response
	// on ErrDuplicate; return the fresh result from this execution instead.
	if expired {
		return Outcome{Status: status, Body: raw}, nil
	}

	_, err = g.repos.Idempotency.Create(ctx, repository.IdempotencyRecord{
		Key:          req.Key,
		StoreID:      req.StoreID,
		Endpoint:     req.Endpoint,
		RequestHash:  hash,
		StatusCode:   status,
		ResponseBody: raw,
	})
	if err != nil {
		if !errors.Is(err, domain.ErrDuplicate) {
			// Losing the record is bad but not fatal: the work already succeeded, so returning
			// it is strictly better than failing a completed operation.
			return Outcome{Status: status, Body: raw}, nil
		}
		// Lost the race: the winner stored their response, so return that instead of ours.
		winner, readErr := g.repos.Idempotency.Get(ctx, req.StoreID, req.Key, req.Endpoint)
		if readErr == nil && winner.RequestHash == hash {
			return Outcome{Status: winner.StatusCode, Body: winner.ResponseBody, Replayed: true}, nil
		}
		return Outcome{Status: status, Body: raw}, nil
	}
	return Outcome{Status: status, Body: raw}, nil
}

// lookup returns the stored record when it is a valid replay of this request.
// expired is true when a row existed for this key but had passed its TTL.
func (g *IdempotencyGuard) lookup(ctx context.Context, req Request, hash string) (*repository.IdempotencyRecord, bool, error) {
	rec, err := g.repos.Idempotency.Get(ctx, req.StoreID, req.Key, req.Endpoint)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if rec.RequestHash != hash {
		// Same key, different body. §8.5.1: 409 IDEMPOTENCY_KEY_REUSED.
		return nil, false, domain.ErrIdempotencyMismatch
	}
	// Past the TTL the key is treated as fresh; the sweeper will remove it shortly.
	if g.ttl > 0 && time.Since(rec.CreatedAt) > g.ttl {
		return nil, true, nil
	}
	return &rec, false, nil
}

// hashBody hashes a payload canonically, so two requests that differ only in JSON key
// order or in map iteration order are recognised as the same request.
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

func mustJSON(v any) json.RawMessage {
	if v == nil {
		return json.RawMessage(`null`)
	}
	if raw, ok := v.(json.RawMessage); ok {
		return raw
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`null`)
	}
	return raw
}

// Replay writes a stored outcome straight to the response. The handler calls this when
// Outcome.Replayed is true.
type ReplayWriter interface {
	Data(status int, contentType string, data []byte)
}
