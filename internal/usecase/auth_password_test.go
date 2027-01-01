package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type forgotUserRepo struct {
	repository.UserRepo
	user     domain.User
	err      error
	verified bool
}

func (s *forgotUserRepo) Get(_ context.Context, _ uuid.UUID) (domain.User, error) {
	return s.user, s.err
}

func (s *forgotUserRepo) GetByLogin(_ context.Context, _ string) (domain.User, error) {
	return s.user, s.err
}

func (s *forgotUserRepo) MarkEmailVerified(_ context.Context, _ uuid.UUID) error {
	s.verified = true
	return nil
}

type forgotAuditRepo struct {
	repository.AuditRepo
	entries []repository.AuditEntry
}

func (s *forgotAuditRepo) Create(_ context.Context, e repository.AuditEntry) error {
	s.entries = append(s.entries, e)
	return nil
}

type captureMailer struct {
	calls int
	to    string
	name  string
	url   string
	lang  string
	ttl   time.Duration
	err   error
}

func (m *captureMailer) SendPasswordReset(_ context.Context, to, fullName, resetURL, locale string, ttl time.Duration) error {
	m.calls++
	m.to = to
	m.name = fullName
	m.url = resetURL
	m.lang = locale
	m.ttl = ttl
	return m.err
}

func (m *captureMailer) SendEmailVerification(_ context.Context, to, fullName, verifyURL, locale string, ttl time.Duration) error {
	m.calls++
	m.to = to
	m.name = fullName
	m.url = verifyURL
	m.lang = locale
	m.ttl = ttl
	return m.err
}

func TestForgotPassword(t *testing.T) {
	tokens := NewTokenIssuer(strings.Repeat("k", 32), "tunaique", 24*time.Hour, 30*time.Minute, 10)
	hash, err := tokens.HashPassword("secret123")
	if err != nil {
		t.Fatal(err)
	}
	user := domain.User{
		ID:           uuid.NewV7(),
		Email:        "owner@example.com",
		FullName:     "Owner One",
		PasswordHash: hash,
		Status:       "active",
	}

	t.Run("returns ErrNotImplemented without mailer", func(t *testing.T) {
		svc := NewAuthService(repository.Repository{User: &forgotUserRepo{user: user}, Audit: &forgotAuditRepo{}}, nil, tokens, AuthConfig{})
		if err := svc.ForgotPassword(context.Background(), user.Email, "id", AuthInput{}); !errors.Is(err, domain.ErrNotImplemented) {
			t.Fatalf("expected ErrNotImplemented, got %v", err)
		}
	})

	t.Run("unknown email succeeds silently", func(t *testing.T) {
		mailer := &captureMailer{}
		svc := NewAuthService(repository.Repository{User: &forgotUserRepo{err: domain.ErrNotFound}}, nil, tokens, AuthConfig{
			Mailer:       mailer,
			AppPublicURL: "https://tunaique.app",
			ResetTTL:     30 * time.Minute,
		})
		if err := svc.ForgotPassword(context.Background(), "missing@example.com", "en", AuthInput{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if mailer.calls != 0 {
			t.Fatalf("expected 0 mail calls, got %d", mailer.calls)
		}
	})

	t.Run("active user sends localised reset link", func(t *testing.T) {
		mailer := &captureMailer{}
		auditRepo := &forgotAuditRepo{}
		svc := NewAuthService(repository.Repository{User: &forgotUserRepo{user: user}, Audit: auditRepo}, nil, tokens, AuthConfig{
			Mailer:       mailer,
			AppPublicURL: "https://tunaique.app/",
			ResetTTL:     30 * time.Minute,
		})
		if err := svc.ForgotPassword(context.Background(), user.Email, "en", AuthInput{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if mailer.calls != 1 {
			t.Fatalf("expected 1 mail call, got %d", mailer.calls)
		}
		if mailer.lang != "en" || mailer.to != user.Email || !strings.HasPrefix(mailer.url, "https://tunaique.app/en/reset-password?token=") {
			t.Fatalf("unexpected mail args: %+v", mailer)
		}
		if len(auditRepo.entries) != 1 || auditRepo.entries[0].Action != "auth.password_reset_requested" {
			t.Fatalf("expected audit entry, got %+v", auditRepo.entries)
		}
	})

	t.Run("throttles repeat requests for same email", func(t *testing.T) {
		mailer := &captureMailer{}
		svc := NewAuthService(repository.Repository{User: &forgotUserRepo{user: user}, Audit: &forgotAuditRepo{}}, nil, tokens, AuthConfig{
			Mailer:       mailer,
			AppPublicURL: "https://tunaique.app",
			ResetTTL:     30 * time.Minute,
		})
		if err := svc.ForgotPassword(context.Background(), user.Email, "id", AuthInput{}); err != nil {
			t.Fatalf("first call error: %v", err)
		}
		if err := svc.ForgotPassword(context.Background(), user.Email, "id", AuthInput{}); err != nil {
			t.Fatalf("second call error: %v", err)
		}
		if mailer.calls != 1 {
			t.Fatalf("expected 1 mail call due to cooldown, got %d", mailer.calls)
		}
	})

	t.Run("mailer error returns nil to avoid enumeration", func(t *testing.T) {
		mailer := &captureMailer{err: errors.New("resend 403")}
		svc := NewAuthService(repository.Repository{User: &forgotUserRepo{user: user}, Audit: &forgotAuditRepo{}}, nil, tokens, AuthConfig{
			Mailer:       mailer,
			AppPublicURL: "https://tunaique.app",
			ResetTTL:     30 * time.Minute,
		})
		if err := svc.ForgotPassword(context.Background(), user.Email, "id", AuthInput{}); err != nil {
			t.Fatalf("expected nil on mailer error, got %v", err)
		}
	})

	t.Run("blank email skips sending silently", func(t *testing.T) {
		mailer := &captureMailer{}
		noEmail := user
		noEmail.Email = "   "
		svc := NewAuthService(repository.Repository{User: &forgotUserRepo{user: noEmail}}, nil, tokens, AuthConfig{
			Mailer:       mailer,
			AppPublicURL: "https://tunaique.app",
			ResetTTL:     30 * time.Minute,
		})
		if err := svc.ForgotPassword(context.Background(), "owner-handle", "id", AuthInput{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if mailer.calls != 0 {
			t.Fatalf("expected 0 mail calls for blank email, got %d", mailer.calls)
		}
	})
}

func TestEmailVerification(t *testing.T) {
	tokens := NewTokenIssuer(strings.Repeat("k", 32), "tunaique", 24*time.Hour, 30*time.Minute, 10)
	hash, err := tokens.HashPassword("secret123")
	if err != nil {
		t.Fatal(err)
	}
	user := domain.User{
		ID:           uuid.NewV7(),
		Username:     "owner",
		Email:        "owner@example.com",
		FullName:     "Owner One",
		PasswordHash: hash,
		Status:       "active",
	}

	t.Run("login blocks unverified email and sends link once", func(t *testing.T) {
		mailer := &captureMailer{}
		repo := &forgotUserRepo{user: user}
		svc := NewAuthService(repository.Repository{User: repo, Audit: &forgotAuditRepo{}}, nil, tokens, AuthConfig{
			Mailer:       mailer,
			AppPublicURL: "https://tunaique.app",
		})
		_, err := svc.Login(context.Background(), LoginInput{Handle: user.Email, Password: "secret123"}, AuthInput{})
		if !errors.Is(err, domain.ErrEmailNotVerified) {
			t.Fatalf("expected ErrEmailNotVerified, got %v", err)
		}
		if mailer.calls != 1 || !strings.HasPrefix(mailer.url, "https://tunaique.app/verify-email?token=") {
			t.Fatalf("expected verify email sent, got %+v", mailer)
		}
		_, err = svc.Login(context.Background(), LoginInput{Handle: user.Email, Password: "secret123"}, AuthInput{})
		if !errors.Is(err, domain.ErrEmailNotVerified) {
			t.Fatalf("expected ErrEmailNotVerified on retry, got %v", err)
		}
		if mailer.calls != 1 {
			t.Fatalf("expected cooldown to suppress second email, got %d", mailer.calls)
		}
	})

	t.Run("verify token marks user verified", func(t *testing.T) {
		repo := &forgotUserRepo{user: user}
		svc := NewAuthService(repository.Repository{User: repo, Audit: &forgotAuditRepo{}}, nil, tokens, AuthConfig{})
		tok, err := tokens.IssueVerifyEmailToken(user.ID, user.Email)
		if err != nil {
			t.Fatal(err)
		}
		if err := svc.VerifyEmail(context.Background(), tok, AuthInput{}); err != nil {
			t.Fatalf("VerifyEmail: %v", err)
		}
		if !repo.verified {
			t.Fatalf("expected MarkEmailVerified to be called")
		}
	})
}
