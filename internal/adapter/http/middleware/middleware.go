// Package middleware holds gin auth, tenancy, rate-limit, CORS, and logging middleware (§11.2).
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
	"uuid"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/platform/logger"
	"tunaique-cloud/internal/usecase"
)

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

// CORS applies an exact origin allow-list with credentials (§11.2, BR-010).
// Wildcard origins ("*") are never accepted alongside credentials.
func CORS(allowed []string) gin.HandlerFunc {
	allow := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		o = strings.TrimSpace(o)
		if o == "" || o == "*" {
			continue
		}
		allow[o] = true
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && allow[origin] {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Allow-Methods", "GET,POST,PATCH,PUT,DELETE,OPTIONS")
			h.Set("Access-Control-Allow-Headers",
				"Authorization, Content-Type, Idempotency-Key, X-Store-Id, X-Device-Id, X-Request-Id, X-CSRF-Token")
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

func IPKey(c *gin.Context) string {
	ip := net.ParseIP(c.ClientIP())
	if ip == nil {
		return c.ClientIP()
	}
	return ip.String()
}

func UserKey(c *gin.Context) string {
	if actor, ok := Actor(c); ok {
		return actor.UserID.String()
	}
	return ""
}

func itoa(n int) string {
	return strconv.Itoa(max(n, 1))
}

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
			IsSuperAdmin: claims.SuperAdmin,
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

// StoreResolver pins the request to X-Store-Id or the token's store (§8.7).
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
		if target == uuid.Nil() {
			httpx.Fail(c, domain.ErrStoreAccessDenied)
			return
		}
		// Authenticate already verified active membership and refreshed actor.Role for the token's store.
		if target == actor.StoreID && actor.Role.Valid() && !actor.IsSuperAdmin {
			c.Request = c.Request.WithContext(logger.With(c.Request.Context(),
				slog.String("storeId", target.String())))
			c.Next()
			return
		}
		role, err := member.ActiveMembership(c.Request.Context(), target, actor.UserID)
		if err != nil {
			httpx.Fail(c, domain.ErrStoreAccessDenied)
			return
		}
		actor.StoreID = target
		actor.Role = role
		c.Set(httpx.CtxActor, actor)
		c.Request = c.Request.WithContext(logger.With(c.Request.Context(),
			slog.String("storeId", target.String())))
		c.Next()
	}
}

type MemberLookup interface {
	ActiveMembership(ctx context.Context, storeID, userID uuid.UUID) (domain.Role, error)
}

func clientIP(c *gin.Context) netip.Addr {
	ip, err := netip.ParseAddr(c.ClientIP())
	if err != nil {
		return netip.Addr{}
	}
	return ip.Unmap()
}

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

// RequireSuperAdmin gates /admin via users.is_super_admin claim (BR-002..BR-006).
func RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := Actor(c)
		if !ok {
			httpx.Fail(c, domain.ErrUnauthenticated)
			return
		}
		if !actor.IsSuperAdmin {
			httpx.Fail(c, domain.ErrForbidden)
			return
		}
		c.Next()
	}
}

// Actor extracts the request-scoped actor so *gin.Context stays in handlers (§4.1.1).
func Actor(c *gin.Context) (domain.Actor, bool) {
	v, ok := c.Get(httpx.CtxActor)
	if !ok {
		return domain.Actor{}, false
	}
	actor, ok := v.(domain.Actor)
	return actor, ok
}

func MustActor(c *gin.Context) domain.Actor {
	actor, _ := Actor(c)
	return actor
}
