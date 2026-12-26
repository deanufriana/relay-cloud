package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

type stubRouterAuth struct {
	usecase.AuthUsecase
	claims *usecase.Claims
}

func (s stubRouterAuth) Authenticate(_ context.Context, _ string) (*usecase.Claims, error) {
	return s.claims, nil
}

func (s stubRouterAuth) Login(_ context.Context, _ usecase.LoginInput, _ usecase.AuthInput) (*usecase.AuthResult, error) {
	return nil, domain.ErrInvalidCredentials
}

type stubRouterMember struct{}

func (stubRouterMember) ActiveMembership(_ context.Context, _, _ uuid.UUID) (domain.Role, error) {
	return domain.RoleOwner, nil
}

func TestRouterIgnoresUntrustedXForwardedFor(t *testing.T) {
	cfg := config.Config{
		Auth: config.Auth{
			LoginRateLimit:    1,
			LoginRateWindow:   time.Minute,
			CheckoutRateLimit: 60,
			RateWindow:        time.Minute,
		},
	}
	r := New(Deps{
		Config:   cfg,
		Auth:     stubRouterAuth{},
		Member:   stubRouterMember{},
		MetricsR: httpx.NewMetrics(),
	})

	doLogin := func(xff string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"u","password":"p"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", xff)
		req.RemoteAddr = "198.51.100.10:12345"
		r.ServeHTTP(w, req)
		return w.Code
	}

	if code := doLogin("203.0.113.1"); code == http.StatusTooManyRequests {
		t.Fatalf("first login unexpectedly rate-limited: %d", code)
	}
	if code := doLogin("203.0.113.2"); code != http.StatusTooManyRequests {
		t.Fatalf("second login with spoofed X-Forwarded-For = %d, want 429", code)
	}
}

func TestRouterAppliesUserRateLimitToBusinessRoutes(t *testing.T) {
	userID := uuid.NewV7()
	storeID := uuid.NewV7()
	claims := &usecase.Claims{
		StoreID: storeID.String(),
		Role:    domain.RoleOwner,
	}
	claims.Subject = userID.String()

	cfg := config.Config{
		Auth: config.Auth{
			LoginRateLimit:    5,
			LoginRateWindow:   time.Minute,
			CheckoutRateLimit: 1,
			RateWindow:        time.Minute,
		},
	}
	r := New(Deps{
		Config:   cfg,
		Auth:     stubRouterAuth{claims: claims},
		Member:   stubRouterMember{},
		MetricsR: httpx.NewMetrics(),
	})

	doCheckout := func() int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/transactions/checkout", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer valid")
		r.ServeHTTP(w, req)
		return w.Code
	}

	if code := doCheckout(); code == http.StatusTooManyRequests {
		t.Fatalf("first checkout unexpectedly rate-limited: %d", code)
	}
	if code := doCheckout(); code != http.StatusTooManyRequests {
		t.Fatalf("second checkout = %d, want 429", code)
	}
}
