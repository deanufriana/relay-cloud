package postgres

import (
	"context"
	"time"
	"uuid"

	"tunaique-cloud/internal/adapter/postgres/dbgen"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type tokenRepo struct {
	q *dbgen.Queries
}

var _ repository.TokenRepo = (*tokenRepo)(nil)

func (r *tokenRepo) CreateRefreshToken(ctx context.Context, t repository.RefreshToken) error {
	_, err := r.q.CreateRefreshToken(ctx, dbgen.CreateRefreshTokenParams{
		ID:        toUUID(t.ID),
		UserID:    toUUID(t.UserID),
		StoreID:   uuidOrNil(deref(t.StoreID)),
		DeviceID:  uuidOrNil(deref(t.DeviceID)),
		TokenHash: t.TokenHash,
		ExpiresAt: toTimestamptz(t.ExpiresAt),
	})
	return toDBErr(err)
}

func (r *tokenRepo) GetRefreshTokenByHash(ctx context.Context, hash string) (repository.RefreshToken, error) {
	row, err := r.q.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		return repository.RefreshToken{}, toDBErr(err)
	}
	return repository.RefreshToken{
		ID:        mustUUID(row.ID),
		UserID:    mustUUID(row.UserID),
		StoreID:   uuidPtr(row.StoreID),
		DeviceID:  uuidPtr(row.DeviceID),
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt.Time.UTC(),
		RevokedAt: tsPtr(row.RevokedAt),
	}, nil
}

func (r *tokenRepo) RevokeRefreshToken(ctx context.Context, id uuid.UUID) error {
	n, err := r.q.RevokeRefreshToken(ctx, toUUID(id))
	if err != nil {
		return toDBErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *tokenRepo) RevokeRefreshTokensForDevice(ctx context.Context, deviceID uuid.UUID) error {
	return toDBErr(r.q.RevokeRefreshTokensForDevice(ctx, toUUID(deviceID)))
}

func (r *tokenRepo) RevokeOtherRefreshTokens(ctx context.Context, userID uuid.UUID, keep *uuid.UUID) error {
	return toDBErr(r.q.RevokeOtherRefreshTokens(ctx, dbgen.RevokeOtherRefreshTokensParams{
		UserID: toUUID(userID),
		KeepID: uuidOrNil(deref(keep)),
	}))
}

func (r *tokenRepo) DeleteExpiredRefreshTokens(ctx context.Context) (int64, error) {
	n, err := r.q.DeleteExpiredRefreshTokens(ctx)
	return n, toDBErr(err)
}

func (r *tokenRepo) CreateOfflineCredential(ctx context.Context, c repository.OfflineCredential) error {
	_, err := r.q.CreateOfflineCredential(ctx, dbgen.CreateOfflineCredentialParams{
		ID:        toUUID(c.ID),
		StoreID:   toUUID(c.StoreID),
		DeviceID:  toUUID(c.DeviceID),
		TokenHash: c.TokenHash,
		ExpiresAt: toTimestamptz(c.ExpiresAt),
	})
	return toDBErr(err)
}

func (r *tokenRepo) GetOfflineCredentialByHash(ctx context.Context, hash string) (repository.OfflineCredential, error) {
	row, err := r.q.GetOfflineCredentialByHash(ctx, hash)
	if err != nil {
		return repository.OfflineCredential{}, toDBErr(err)
	}
	return repository.OfflineCredential{
		ID:        mustUUID(row.ID),
		StoreID:   mustUUID(row.StoreID),
		DeviceID:  mustUUID(row.DeviceID),
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt.Time.UTC(),
		RevokedAt: tsPtr(row.RevokedAt),
	}, nil
}

func (r *tokenRepo) RevokeOfflineCredentialsForDevice(ctx context.Context, deviceID uuid.UUID) error {
	return toDBErr(r.q.RevokeOfflineCredentialsForDevice(ctx, toUUID(deviceID)))
}

func (r *tokenRepo) TouchOfflineCredential(ctx context.Context, id uuid.UUID) error {
	return toDBErr(r.q.TouchOfflineCredential(ctx, toUUID(id)))
}

// deref turns a *uuid.UUID into a value, mapping nil to the zero uuid.
func deref(u *uuid.UUID) uuid.UUID {
	if u == nil {
		return uuid.Nil()
	}
	return *u
}

// compile-time reminder that expiry is compared in UTC.
var _ = time.Time{}.UTC
