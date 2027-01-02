package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
	"tunaique-cloud/internal/usecase"
)

type stubAuthUsecase struct {
	usecase.AuthUsecase
	registerFn           func(ctx context.Context, in usecase.RegisterInput, auth usecase.AuthInput) (*usecase.AuthResult, error)
	loginFn              func(ctx context.Context, in usecase.LoginInput, auth usecase.AuthInput) (*usecase.AuthResult, error)
	refreshFn            func(ctx context.Context, token string, auth usecase.AuthInput) (*usecase.AuthResult, error)
	logoutFn             func(ctx context.Context, token string, auth usecase.AuthInput) error
	forgotPasswordFn     func(ctx context.Context, email, locale string, auth usecase.AuthInput) error
	verifyEmailFn        func(ctx context.Context, token string, auth usecase.AuthInput) error
	resendVerificationFn func(ctx context.Context, email, locale string, auth usecase.AuthInput) error
}

func (s *stubAuthUsecase) VerifyEmail(ctx context.Context, token string, auth usecase.AuthInput) error {
	return s.verifyEmailFn(ctx, token, auth)
}

func (s *stubAuthUsecase) ResendVerification(ctx context.Context, email, locale string, auth usecase.AuthInput) error {
	return s.resendVerificationFn(ctx, email, locale, auth)
}

func (s *stubAuthUsecase) ForgotPassword(ctx context.Context, email, locale string, auth usecase.AuthInput) error {
	return s.forgotPasswordFn(ctx, email, locale, auth)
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

func TestAuthHandlerForgotPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("rejects unsupported locale", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthUsecase{}, nil, 24*time.Hour, false)
		r := gin.New()
		r.POST("/api/v1/auth/forgot-password", h.ForgotPassword)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password",
			bytes.NewBufferString(`{"email":"owner@toko.id","locale":"fr"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("returns localised 202 for en locale", func(t *testing.T) {
		var gotLocale string
		h := NewAuthHandler(&stubAuthUsecase{
			forgotPasswordFn: func(_ context.Context, _, locale string, _ usecase.AuthInput) error {
				gotLocale = locale
				return nil
			},
		}, nil, 24*time.Hour, false)
		r := gin.New()
		r.POST("/api/v1/auth/forgot-password", h.ForgotPassword)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password",
			bytes.NewBufferString(`{"email":"owner@toko.id","locale":"en"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusAccepted, w.Code)
		assert.Equal(t, "en", gotLocale)
		assert.Contains(t, w.Body.String(), "reset link has been sent")
	})

	t.Run("returns 501 when mailer is not configured", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthUsecase{
			forgotPasswordFn: func(_ context.Context, _, _ string, _ usecase.AuthInput) error {
				return domain.ErrNotImplemented
			},
		}, nil, 24*time.Hour, false)
		r := gin.New()
		r.POST("/api/v1/auth/forgot-password", h.ForgotPassword)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password",
			bytes.NewBufferString(`{"email":"owner@toko.id"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotImplemented, w.Code)
	})
}

func TestAuthHandlerEmailVerification(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("verify-email accepts valid token", func(t *testing.T) {
		var got string
		h := NewAuthHandler(&stubAuthUsecase{
			verifyEmailFn: func(_ context.Context, token string, _ usecase.AuthInput) error {
				got = token
				return nil
			},
		}, nil, 24*time.Hour, false)
		r := gin.New()
		r.POST("/api/v1/auth/verify-email", h.VerifyEmail)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify-email",
			bytes.NewBufferString(`{"token":"tok-123"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "tok-123", got)
	})

	t.Run("resend-verification accepts username handle", func(t *testing.T) {
		var gotHandle, gotLocale string
		h := NewAuthHandler(&stubAuthUsecase{
			resendVerificationFn: func(_ context.Context, email, locale string, _ usecase.AuthInput) error {
				gotHandle = email
				gotLocale = locale
				return nil
			},
		}, nil, 24*time.Hour, false)
		r := gin.New()
		r.POST("/api/v1/auth/resend-verification", h.ResendVerification)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/resend-verification",
			bytes.NewBufferString(`{"email":"budisantoso","locale":"en"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusAccepted, w.Code)
		assert.Equal(t, "budisantoso", gotHandle)
		assert.Equal(t, "en", gotLocale)
	})
}

type memIdemRepo struct {
	repository.IdempotencyRepo
	rec *repository.IdempotencyRecord
}

func (m *memIdemRepo) Get(_ context.Context, _ uuid.UUID, _, _ string) (repository.IdempotencyRecord, error) {
	if m.rec == nil {
		return repository.IdempotencyRecord{}, domain.ErrNotFound
	}
	return *m.rec, nil
}

func (m *memIdemRepo) Create(_ context.Context, rec repository.IdempotencyRecord) (repository.IdempotencyRecord, error) {
	rec.CreatedAt = time.Now()
	cp := rec
	m.rec = &cp
	return cp, nil
}

func TestAuthHandlerRegisterIdempotencyRedactsTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)

	idemRepo := &memIdemRepo{}
	calls := 0
	h := NewAuthHandler(&stubAuthUsecase{
		registerFn: func(_ context.Context, _ usecase.RegisterInput, _ usecase.AuthInput) (*usecase.AuthResult, error) {
			calls++
			return &usecase.AuthResult{AccessToken: "secret-at", RefreshToken: "secret-rt"}, nil
		},
	}, usecase.NewIdempotencyGuard(repository.Repository{Idempotency: idemRepo}, time.Hour), 24*time.Hour, false)

	r := gin.New()
	r.POST("/api/v1/auth/register", h.Register)

	payload := `{"store":{"timezone":"Asia/Jakarta"},"owner":{"fullName":"Budi","username":"budi","email":"budi@toko.id","password":"password123"}}`

	// First request returns real tokens and sets the refresh cookie, but stores redacted body.
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(payload))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Idempotency-Key", "reg-key-1")
	r.ServeHTTP(w1, req1)

	require.Equal(t, http.StatusCreated, w1.Code)
	assert.Contains(t, w1.Body.String(), "secret-at")
	assert.NotNil(t, cookieByName(w1.Result().Cookies(), CookieRefreshToken))
	require.NotNil(t, idemRepo.rec)
	assert.NotContains(t, string(idemRepo.rec.ResponseBody), "secret-at")
	assert.NotContains(t, string(idemRepo.rec.ResponseBody), "secret-rt")

	// Replay serves the redacted response without calling Register or setting cookies.
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(payload))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Idempotency-Key", "reg-key-1")
	r.ServeHTTP(w2, req2)

	require.Equal(t, http.StatusCreated, w2.Code)
	assert.Equal(t, 1, calls)
	assert.Equal(t, "true", w2.Header().Get("Idempotency-Replayed"))
	assert.NotContains(t, w2.Body.String(), "secret-at")
	assert.NotContains(t, w2.Body.String(), "secret-rt")
	assert.Nil(t, cookieByName(w2.Result().Cookies(), CookieRefreshToken))
}
