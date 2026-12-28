package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tunaique-cloud/internal/repository"
	"tunaique-cloud/internal/usecase"
)

type stubAuthUsecase struct {
	usecase.AuthUsecase
	registerFn func(ctx context.Context, in usecase.RegisterInput, auth usecase.AuthInput) (*usecase.AuthResult, error)
	loginFn    func(ctx context.Context, in usecase.LoginInput, auth usecase.AuthInput) (*usecase.AuthResult, error)
	refreshFn  func(ctx context.Context, token string, auth usecase.AuthInput) (*usecase.AuthResult, error)
	logoutFn   func(ctx context.Context, token string, auth usecase.AuthInput) error
}

func (s *stubAuthUsecase) Register(ctx context.Context, in usecase.RegisterInput, auth usecase.AuthInput) (*usecase.AuthResult, error) {
	return s.registerFn(ctx, in, auth)
}

func (s *stubAuthUsecase) Login(ctx context.Context, in usecase.LoginInput, auth usecase.AuthInput) (*usecase.AuthResult, error) {
	return s.loginFn(ctx, in, auth)
}

func (s *stubAuthUsecase) Refresh(ctx context.Context, token string, auth usecase.AuthInput) (*usecase.AuthResult, error) {
	return s.refreshFn(ctx, token, auth)
}

func (s *stubAuthUsecase) Logout(ctx context.Context, token string, auth usecase.AuthInput) error {
	return s.logoutFn(ctx, token, auth)
}

func cookieByName(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestAuthHandlerCookiesAndCSRF(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("login sets HttpOnly refresh cookie and readable CSRF cookie", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthUsecase{
			loginFn: func(_ context.Context, _ usecase.LoginInput, _ usecase.AuthInput) (*usecase.AuthResult, error) {
				return &usecase.AuthResult{AccessToken: "at-1", RefreshToken: "rt-1"}, nil
			},
		}, nil, 24*time.Hour, true)

		r := gin.New()
		r.POST("/api/v1/auth/login", h.Login)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			bytes.NewBufferString(`{"username":"owner","password":"password"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		refresh := cookieByName(w.Result().Cookies(), CookieRefreshToken)
		require.NotNil(t, refresh)
		assert.Equal(t, "rt-1", refresh.Value)
		assert.True(t, refresh.HttpOnly)
		assert.True(t, refresh.Secure)
		assert.Equal(t, http.SameSiteLaxMode, refresh.SameSite)
		assert.Equal(t, "/api/v1/auth", refresh.Path)

		csrf := cookieByName(w.Result().Cookies(), CookieCSRFToken)
		require.NotNil(t, csrf)
		assert.NotEmpty(t, csrf.Value)
		assert.False(t, csrf.HttpOnly)
		assert.True(t, csrf.Secure)
		assert.Equal(t, "/", csrf.Path)
	})

	t.Run("cookie refresh succeeds with matching CSRF header and rotates cookies", func(t *testing.T) {
		var seen string
		h := NewAuthHandler(&stubAuthUsecase{
			refreshFn: func(_ context.Context, token string, _ usecase.AuthInput) (*usecase.AuthResult, error) {
				seen = token
				return &usecase.AuthResult{AccessToken: "at-2", RefreshToken: "rt-2"}, nil
			},
		}, nil, 24*time.Hour, false)

		r := gin.New()
		r.POST("/api/v1/auth/refresh", h.Refresh)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: CookieRefreshToken, Value: "rt-1"})
		req.AddCookie(&http.Cookie{Name: CookieCSRFToken, Value: "csrf-123"})
		req.Header.Set(HeaderCSRFToken, "csrf-123")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "rt-1", seen)
		refresh := cookieByName(w.Result().Cookies(), CookieRefreshToken)
		require.NotNil(t, refresh)
		assert.Equal(t, "rt-2", refresh.Value)
	})

	t.Run("cookie refresh rejects missing or mismatched CSRF header with 403", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthUsecase{
			refreshFn: func(_ context.Context, _ string, _ usecase.AuthInput) (*usecase.AuthResult, error) {
				t.Fatal("usecase must not be called without valid CSRF")
				return nil, nil
			},
		}, nil, 24*time.Hour, false)

		r := gin.New()
		r.POST("/api/v1/auth/refresh", h.Refresh)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: CookieRefreshToken, Value: "rt-1"})
		req.AddCookie(&http.Cookie{Name: CookieCSRFToken, Value: "csrf-123"})
		req.Header.Set(HeaderCSRFToken, "wrong")
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("body refresh remains compatible with desktop clients without cookies or CSRF", func(t *testing.T) {
		var seen string
		h := NewAuthHandler(&stubAuthUsecase{
			refreshFn: func(_ context.Context, token string, _ usecase.AuthInput) (*usecase.AuthResult, error) {
				seen = token
				return &usecase.AuthResult{AccessToken: "at-2", RefreshToken: "rt-2"}, nil
			},
		}, nil, 24*time.Hour, false)

		r := gin.New()
		r.POST("/api/v1/auth/refresh", h.Refresh)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh",
			bytes.NewBufferString(`{"refreshToken":"desktop-rt"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "desktop-rt", seen)
	})

	t.Run("logout falls back to refresh cookie and clears auth cookies", func(t *testing.T) {
		var seen string
		h := NewAuthHandler(&stubAuthUsecase{
			logoutFn: func(_ context.Context, token string, _ usecase.AuthInput) error {
				seen = token
				return nil
			},
		}, nil, 24*time.Hour, false)

		r := gin.New()
		r.POST("/api/v1/auth/logout", h.Logout)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: CookieRefreshToken, Value: "rt-cookie"})
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "rt-cookie", seen)

		refresh := cookieByName(w.Result().Cookies(), CookieRefreshToken)
		require.NotNil(t, refresh)
		assert.Equal(t, -1, refresh.MaxAge)

		csrf := cookieByName(w.Result().Cookies(), CookieCSRFToken)
		require.NotNil(t, csrf)
		assert.Equal(t, -1, csrf.MaxAge)
	})

	t.Run("authInput captures client IP on unauthenticated login", func(t *testing.T) {
		var got usecase.AuthInput
		h := NewAuthHandler(&stubAuthUsecase{
			loginFn: func(_ context.Context, _ usecase.LoginInput, auth usecase.AuthInput) (*usecase.AuthResult, error) {
				got = auth
				return &usecase.AuthResult{AccessToken: "at-1", RefreshToken: "rt-1"}, nil
			},
		}, nil, 24*time.Hour, false)

		r := gin.New()
		r.POST("/api/v1/auth/login", h.Login)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			bytes.NewBufferString(`{"username":"owner","password":"password"}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "198.51.100.42:54321"
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		assert.True(t, got.IP.IsValid())
		assert.Equal(t, "198.51.100.42", got.IP.String())
	})

	t.Run("register accepts omitted store name", func(t *testing.T) {
		var got usecase.RegisterInput
		h := NewAuthHandler(&stubAuthUsecase{
			registerFn: func(_ context.Context, in usecase.RegisterInput, _ usecase.AuthInput) (*usecase.AuthResult, error) {
				got = in
				return &usecase.AuthResult{AccessToken: "at-1", RefreshToken: "rt-1"}, nil
			},
		}, usecase.NewIdempotencyGuard(repository.Repository{}, time.Hour), 24*time.Hour, false)

		r := gin.New()
		r.POST("/api/v1/auth/register", h.Register)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register",
			bytes.NewBufferString(`{"store":{"timezone":"Asia/Jakarta"},"owner":{"fullName":"Budi","username":"budi","email":"budi@toko.id","password":"password123"}}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		assert.Equal(t, "", got.Store.Name)
		assert.Equal(t, "budi", got.Owner.Username)
	})
}
