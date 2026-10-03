// Package middleware holds the hand-written gin middleware chain.
//
// Auth, tenancy and rate limiting MUST be hand-written (§11.2): §3 mandates stateless
// JWT with Postgres-backed rotating refresh tokens, which no off-the-shelf gin
// middleware implements correctly. Recovery, CORS and metrics may use the built-ins.
package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// RequestID echoes or generates X-Request-Id and puts it on the context.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(httpx.HeaderRequestID)
		if id == "" || len(id) > 64 {
			id = httpx.NewRequestID()
		}
		c.Set(httpx.CtxRequestID, id)
		c.Writer.Header().Set(httpx.HeaderRequestID, id)
		c.Request = c.Request.WithContext(logger.With(c.Request.Context(),
			slog.String("requestId", id)))
		c.Next()
	}
}

// Logger emits one structured line per request (§11.3).
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		attrs := []any{
			slog.String("method", c.Request.Method),
			slog.String("route", c.FullPath()),
			slog.Int("status", status),
			slog.Float64("durationMs", float64(time.Since(start).Microseconds())/1000),
			slog.String("ip", c.ClientIP()),
		}
		if actor, ok := Actor(c); ok {
			attrs = append(attrs,
				slog.String("userId", actor.UserID.String()),
				slog.String("storeId", actor.StoreID.String()))
			if actor.DeviceID != nil {
				attrs = append(attrs, slog.String("deviceId", actor.DeviceID.String()))
			}
		}
		// A 5xx with no error in the log is unactionable: the response is masked for the
		// client, so the log is the only place the cause can be recovered from.
		if errs := c.Errors.ByType(gin.ErrorTypeAny); len(errs) > 0 {
			attrs = append(attrs, slog.String("error", fmt.Sprintf("%+v", errs[0].Err)))
		}
		l := logger.From(c.Request.Context())
		switch {
		case status >= 500:
			l.Error("request", attrs...)
		case status >= 400:
			l.Warn("request", attrs...)
		default:
			l.Info("request", attrs...)
		}
	}
}

// CORS applies an origin allow-list. Credentials stay off: the API is bearer-token based
// (§11.2).
func CORS(allowed []string) gin.HandlerFunc {
	allow := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		allow[strings.TrimSpace(o)] = true
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && allow[origin] {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", "GET,POST,PATCH,PUT,DELETE,OPTIONS")
			h.Set("Access-Control-Allow-Headers",
				"Authorization, Content-Type, Idempotency-Key, X-Store-Id, X-Device-Id, X-Request-Id")
			h.Set("Access-Control-Expose-Headers",
				"X-Request-Id, Idempotency-Replayed, Retry-After")
			h.Set("Access-Control-Max-Age", "600")
			h.Add("Vary", "Origin")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RateLimit applies a fixed-window limit keyed by keyFn.
func RateLimit(limiter *httpx.RateLimiter, keyFn func(*gin.Context) string) gin.HandlerFunc {
	if limiter == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		key := keyFn(c)
		if key == "" {
			c.Next()
			return
		}
		ok, retryAfter := limiter.Allow(key)
		if !ok {
			c.Header(httpx.HeaderRetryAfter, itoa(retryAfter))
			httpx.Fail(c, domain.ErrRateLimited)
			return
		}
		c.Next()
	}
}

// IPKey keys a limiter by client IP (used for login).
func IPKey(c *gin.Context) string {
	ip := net.ParseIP(c.ClientIP())
	if ip == nil {
		return c.ClientIP()
	}
	return ip.String()
}

// UserKey keys a limiter by the authenticated user id.
func UserKey(c *gin.Context) string {
	if actor, ok := Actor(c); ok {
		return actor.UserID.String()
	}
	return ""
}

// DeviceKey keys a limiter by terminal (§11.2: sync 120/min/device).
func DeviceKey(c *gin.Context) string {
	if v := c.GetHeader(httpx.HeaderDeviceID); v != "" {
		return v
	}
	if actor, ok := Actor(c); ok && actor.DeviceID != nil {
		return actor.DeviceID.String()
	}
	return ""
}

func itoa(n int) string {
	if n < 1 {
		n = 1
	}
	return strconv.Itoa(n)
}

// Authenticator verifies the bearer token and stores the actor on the context.
func Authenticator(auth usecase.AuthUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := bearerToken(c)
		if raw == "" {
			httpx.Fail(c, domain.ErrUnauthenticated)
			return
		}
		claims, err := auth.Authenticate(c.Request.Context(), raw)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			httpx.Fail(c, domain.ErrUnauthenticated)
			return
		}

		actor := domain.Actor{
			UserID:       userID,
			Role:         claims.Role,
			IsSuperAdmin: false,
			RequestID:    httpx.RequestID(c),
			IP:           clientIP(c),
			UserAgent:    c.Request.UserAgent(),
		}
		if claims.StoreID != "" {
			if id, err := uuid.Parse(claims.StoreID); err == nil {
				actor.StoreID = id
			}
		}
		if dev := c.GetHeader(httpx.HeaderDeviceID); dev != "" {
			if id, err := uuid.Parse(dev); err == nil {
				actor.DeviceID = &id
			}
		}

		c.Set(httpx.CtxActor, actor)
		c.Request = c.Request.WithContext(logger.With(c.Request.Context(),
			slog.String("userId", actor.UserID.String())))
		c.Next()
	}
}

func bearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	const prefix = "Bearer "
	if len(h) > len(prefix) && strings.EqualFold(h[:len(prefix)], prefix) {
		return strings.TrimSpace(h[len(prefix):])
	}
	return ""
}

// StoreResolver pins the request to a store: X-Store-Id when present, otherwise the
// store carried in the token (§8.7).
func StoreResolver(member MemberLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := Actor(c)
		if !ok {
			httpx.Fail(c, domain.ErrUnauthenticated)
			return
		}
		target := actor.StoreID
		if header := c.GetHeader(httpx.HeaderStoreID); header != "" {
			id, err := uuid.Parse(header)
			if err != nil {
				httpx.Fail(c, domain.NewValidation("invalid store id",
					domain.FieldError{Field: "X-Store-Id", Message: "must be a uuid"}))
				return
			}
			target = id
		}
		if target == uuid.Nil {
			httpx.Fail(c, domain.ErrStoreAccessDenied)
			return
		}
		if _, err := member.ActiveMembership(c.Request.Context(), target, actor.UserID); err != nil {
			httpx.Fail(c, domain.ErrStoreAccessDenied)
			return
		}
		actor.StoreID = target
		c.Set(httpx.CtxActor, actor)
		c.Request = c.Request.WithContext(logger.With(c.Request.Context(),
			slog.String("storeId", target.String())))
		c.Next()
	}
}

// MemberLookup is the narrow slice of the member repository the middleware needs.
type MemberLookup interface {
	ActiveMembership(ctx context.Context, storeID, userID uuid.UUID) (domain.Role, error)
}

// clientIP normalises the peer address, tolerating an unparseable value (a unix socket
// or a misconfigured proxy) instead of panicking on a nil net.IP.
func clientIP(c *gin.Context) netip.Addr {
	ip, err := netip.ParseAddr(c.ClientIP())
	if err != nil {
		return netip.Addr{}
	}
	return ip.Unmap()
}

// RequireRole enforces owner > admin > kasir. It runs after StoreResolver so the role is
// already known.
func RequireRole(min domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := Actor(c)
		if !ok {
			httpx.Fail(c, domain.ErrUnauthenticated)
			return
		}
		if !actor.Role.AtLeast(min) {
			httpx.Fail(c, domain.ErrForbidden)
			return
		}
		c.Next()
	}
}

// RequireRoleAny allows an explicit set of roles.
func RequireRoleAny(roles ...domain.Role) gin.HandlerFunc {
	allowed := make(map[domain.Role]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		actor, ok := Actor(c)
		if !ok {
			httpx.Fail(c, domain.ErrUnauthenticated)
			return
		}
		if !allowed[actor.Role] {
			httpx.Fail(c, domain.ErrForbidden)
			return
		}
		c.Next()
	}
}

// Actor returns the request-scoped actor.
//
// This accessor is the reason no *gin.Context ever reaches a usecase (§4.1.1): the
// handler copies the value out and works with the stdlib context from then on.
func Actor(c *gin.Context) (domain.Actor, bool) {
	v, ok := c.Get(httpx.CtxActor)
	if !ok {
		return domain.Actor{}, false
	}
	actor, ok := v.(domain.Actor)
	return actor, ok
}

// MustActor is Actor for handlers that run behind Authenticate.
func MustActor(c *gin.Context) domain.Actor {
	actor, _ := Actor(c)
	return actor
}
