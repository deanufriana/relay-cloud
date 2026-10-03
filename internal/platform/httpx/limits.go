package httpx

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Header and context keys shared by the middleware chain (§8.7).
const (
	HeaderRequestID    = "X-Request-Id"
	HeaderIdempotency  = "Idempotency-Key"
	HeaderIdemReplayed = "Idempotency-Replayed"
	HeaderStoreID      = "X-Store-Id"
	HeaderDeviceID     = "X-Device-Id"
	HeaderRetryAfter   = "Retry-After"
	CtxRequestID       = "requestID"
	CtxActor           = "actor"
	CtxStoreID         = "storeID"
	CtxDeviceID        = "deviceID"
	CtxIdempotencyKey  = "idempotencyKey"
)

// RequestID returns the current request id, or "" outside the middleware chain.
func RequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get(CtxRequestID); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// NewRequestID mints a UUIDv7 request id. UUIDv7 keeps ids roughly ordered by time,
// which makes log searching far easier than a random v4.
func NewRequestID() string {
	if v, err := uuid.NewV7(); err == nil {
		return v.String()
	}
	return uuid.NewString()
}

// RateLimiter is an in-process fixed-window limiter.
//
// It is deliberately not Redis: v1 runs a single API instance, and adding a network
// dependency to enforce "5 logins per minute" would be the wrong trade. If the API is
// ever scaled horizontally, swap this implementation; the middleware signature stays.
type RateLimiter struct {
	mu      sync.Mutex
	windows map[string]*window
	limit   int
	ttl     time.Duration
	// now is injectable so tests do not sleep.
	now func() time.Time
}

type window struct {
	count int
	reset time.Time
}

// NewRateLimiter builds a limiter allowing limit events per ttl.
func NewRateLimiter(limit int, ttl time.Duration) *RateLimiter {
	return &RateLimiter{
		windows: make(map[string]*window),
		limit:   limit,
		ttl:     ttl,
		now:     time.Now,
	}
}

// Allow reports whether the key may proceed, and how long to wait if not.
func (r *RateLimiter) Allow(key string) (bool, int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	w, ok := r.windows[key]
	if !ok || now.After(w.reset) {
		r.windows[key] = &window{count: 1, reset: now.Add(r.ttl)}
		// Opportunistic sweep keeps the map from growing without bound.
		if len(r.windows) > 10_000 {
			for k, v := range r.windows {
				if now.After(v.reset) {
					delete(r.windows, k)
				}
			}
		}
		return true, 0
	}
	if w.count >= r.limit {
		return false, int(time.Until(w.reset).Seconds()) + 1
	}
	w.count++
	return true, 0
}
