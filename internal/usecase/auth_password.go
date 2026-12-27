package usecase

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/pkg/validation"
	"tunaique-cloud/internal/repository"
)

// ForgotPassword returns 501 because v1 has no SMTP transport (§3).
func (s *authService) ForgotPassword(_ context.Context, _ string, _ AuthInput) error {
	return domain.ErrNotImplemented
}

// IssueResetLink is for non-production /auth/dev/reset-link only.
func (s *authService) IssueResetLink(ctx context.Context, email string) (string, error) {
	user, err := s.repos.User.GetByLogin(ctx, normaliseHandle(email))
	if err != nil {
		return "", err
	}
	token, err := s.tokens.IssueResetToken(user.ID, user.PasswordHash)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/reset-password?token=%s", token), nil
}

func (s *authService) ResetPassword(ctx context.Context, token, newPassword string, auth AuthInput) error {
	if err := validation.ValidatePassword(newPassword); err != nil {
		return err
	}
	userID, pwdVersion, err := s.tokens.ParseResetToken(token)
	if err != nil {
		return err
	}
	user, err := s.repos.User.Get(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrUnauthenticated
		}
		return err
	}
	if !user.Active() || pwdVersion != passwordVersion(user.PasswordHash) {
		return domain.ErrUnauthenticated
	}
	hash, err := s.tokens.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if _, err := s.repos.User.Update(ctx, userID, repository.UserPatch{PasswordHash: &hash}); err != nil {
		return err
	}
	if err := s.repos.Token.RevokeOtherRefreshTokens(ctx, userID, nil); err != nil {
		return err
	}
	return audit(ctx, s.repos, auth, repository.AuditEntry{
		ID: uuid.NewV7(), ActorID: &userID, Action: "auth.password_reset",
		EntityType: "user", EntityID: &userID,
	})
}

func (s *authService) ChangePassword(ctx context.Context, userID uuid.UUID, current, next string, auth AuthInput) error {
	if err := validation.ValidatePassword(next); err != nil {
		return err
	}
	user, err := s.repos.User.Get(ctx, userID)
	if err != nil {
		return err
	}
	if !s.tokens.VerifyPassword(user.PasswordHash, current) {
		return domain.ErrInvalidCredentials
	}
	hash, err := s.tokens.HashPassword(next)
	if err != nil {
		return err
	}
	if _, err := s.repos.User.Update(ctx, userID, repository.UserPatch{PasswordHash: &hash}); err != nil {
		return err
	}
	if err := s.repos.Token.RevokeOtherRefreshTokens(ctx, userID, nil); err != nil {
		return err
	}
	return audit(ctx, s.repos, auth, repository.AuditEntry{
		ID: uuid.NewV7(), ActorID: &userID, Action: "auth.password_change",
		EntityType: "user", EntityID: &userID,
	})
}
