package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

type stubAuth struct {
	usecase.AuthUsecase
	claims *usecase.Claims
	err    error
}

func (s stubAuth) Authenticate(_ context.Context, _ string) (*usecase.Claims, error) {
	return s.claims, s.err
}

type stubMember struct {
	role domain.Role
	err  error
}

func (s stubMember) ActiveMembership(_ context.Context, _, _ uuid.UUID) (domain.Role, error) {
	return s.role, s.err
}

func init() {
	gin.SetMode(gin.TestMode)
}

func TestRequestID(t *testing.T) {
	r := gin.New()
	r.Use(RequestID())
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, httpx.RequestID(c))
	})

	t.Run("echoes valid header", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set(httpx.HeaderRequestID, "req-abc")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK || w.Body.String() != "req-abc" || w.Header().Get(httpx.HeaderRequestID) != "req-abc" {
			t.Fatalf("got code=%d body=%q header=%q", w.Code, w.Body.String(), w.Header().Get(httpx.HeaderRequestID))
		}
	})

	t.Run("generates when missing or too long", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set(httpx.HeaderRequestID, string(make([]byte, 65)))
		r.ServeHTTP(w, req)

		if got := w.Header().Get(httpx.HeaderRequestID); got == "" || len(got) > 64 {
			t.Fatalf("expected generated request id, got %q", got)
		}
	})
}

func TestCORS(t *testing.T) {
	r := gin.New()
	r.Use(CORS([]string{"https://app.example.com"}))
	r.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })

	t.Run("allows configured origin with credentials and CSRF header", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ok", nil)
		req.Header.Set("Origin", "https://app.example.com")
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
			t.Fatalf("got ACAO=%q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Fatalf("got ACAC=%q, want true", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "X-CSRF-Token") {
			t.Fatalf("expected X-CSRF-Token in ACAH, got %q", got)
		}
	})

	t.Run("rejects wildcard origin when credentials are enabled", func(t *testing.T) {
		rw := gin.New()
		rw.Use(CORS([]string{"*"}))
		rw.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ok", nil)
		req.Header.Set("Origin", "https://evil.example.com")
		rw.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("expected empty ACAO for wildcard allowlist, got %q", got)
		}
	})

	t.Run("omits header for unknown origin", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ok", nil)
		req.Header.Set("Origin", "https://evil.example.com")
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("expected empty ACAO, got %q", got)
		}
	})

	t.Run("handles options preflight", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/ok", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Fatalf("got status %d, want 204", w.Code)
		}
	})
}

func TestRateLimit(t *testing.T) {
	limiter := httpx.NewRateLimiter(1, time.Minute)
	r := gin.New()
	r.Use(RateLimit(limiter, func(_ *gin.Context) string { return "k1" }))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/x", nil))
	if w1.Code != http.StatusOK {
		t.Fatalf("first request = %d, want 200", w1.Code)
	}

	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/x", nil))
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request = %d, want 429", w2.Code)
	}
	if w2.Header().Get(httpx.HeaderRetryAfter) == "" {
		t.Fatal("expected Retry-After header")
	}
}

func TestAuthenticator(t *testing.T) {
	userID := uuid.NewV7()
	storeID := uuid.NewV7()
	devID := uuid.NewV7()

	t.Run("rejects missing bearer token", func(t *testing.T) {
		r := gin.New()
		r.Use(Authenticator(stubAuth{}))
		r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want 401", w.Code)
		}
	})

	t.Run("rejects auth error", func(t *testing.T) {
		r := gin.New()
		r.Use(Authenticator(stubAuth{err: domain.ErrUnauthenticated}))
		r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set("Authorization", "Bearer bad")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want 401", w.Code)
		}
	})

	t.Run("populates actor from claims and headers", func(t *testing.T) {
		claims := &usecase.Claims{
			StoreID:    storeID.String(),
			Role:       domain.RoleAdmin,
			SuperAdmin: true,
		}
		claims.Subject = userID.String()

		var got domain.Actor
		r := gin.New()
		r.Use(Authenticator(stubAuth{claims: claims}))
		r.GET("/x", func(c *gin.Context) {
			got = MustActor(c)
			c.Status(http.StatusOK)
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set("Authorization", "bearer token")
		req.Header.Set(httpx.HeaderDeviceID, devID.String())
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("got %d, want 200", w.Code)
		}
		if got.UserID != userID || got.StoreID != storeID || got.DeviceID == nil || *got.DeviceID != devID || !got.IsSuperAdmin {
			t.Fatalf("unexpected actor: %+v", got)
		}
	})
}

func TestStoreResolver(t *testing.T) {
	userID := uuid.NewV7()
	storeID := uuid.NewV7()
	headerStoreID := uuid.NewV7()

	withActor := func(actor domain.Actor) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(httpx.CtxActor, actor)
			c.Next()
		}
	}

	t.Run("rejects invalid X-Store-Id", func(t *testing.T) {
		r := gin.New()
		r.Use(withActor(domain.Actor{UserID: userID}), StoreResolver(stubMember{role: domain.RoleOwner}))
		r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set(httpx.HeaderStoreID, "not-a-uuid")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("got %d, want 400", w.Code)
		}
	})

	t.Run("denies when no store selected", func(t *testing.T) {
		r := gin.New()
		r.Use(withActor(domain.Actor{UserID: userID}), StoreResolver(stubMember{role: domain.RoleOwner}))
		r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
		if w.Code != http.StatusForbidden {
			t.Fatalf("got %d, want 403", w.Code)
		}
	})

	t.Run("overrides store from header and updates role", func(t *testing.T) {
		var got domain.Actor
		r := gin.New()
		r.Use(withActor(domain.Actor{UserID: userID, StoreID: storeID, Role: domain.RoleKasir}),
			StoreResolver(stubMember{role: domain.RoleAdmin}))
		r.GET("/x", func(c *gin.Context) {
			got = MustActor(c)
			c.Status(http.StatusOK)
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set(httpx.HeaderStoreID, headerStoreID.String())
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK || got.StoreID != headerStoreID || got.Role != domain.RoleAdmin {
			t.Fatalf("got status=%d actor=%+v", w.Code, got)
		}
	})
}

func TestRoleAndSuperAdminGuards(t *testing.T) {
	run := func(actor domain.Actor, guard gin.HandlerFunc) int {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set(httpx.CtxActor, actor)
			c.Next()
		}, guard)
		r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
		return w.Code
	}

	if code := run(domain.Actor{Role: domain.RoleKasir}, RequireRole(domain.RoleAdmin)); code != http.StatusForbidden {
		t.Fatalf("kasir RequireRole(admin) = %d, want 403", code)
	}
	if code := run(domain.Actor{Role: domain.RoleOwner}, RequireRole(domain.RoleAdmin)); code != http.StatusOK {
		t.Fatalf("owner RequireRole(admin) = %d, want 200", code)
	}
	if code := run(domain.Actor{Role: domain.RoleOwner}, RequireSuperAdmin()); code != http.StatusForbidden {
		t.Fatalf("owner RequireSuperAdmin = %d, want 403", code)
	}
	if code := run(domain.Actor{IsSuperAdmin: true}, RequireSuperAdmin()); code != http.StatusOK {
		t.Fatalf("superadmin RequireSuperAdmin = %d, want 200", code)
	}
}
