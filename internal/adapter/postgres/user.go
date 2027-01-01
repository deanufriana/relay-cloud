package postgres

import (
	"context"
	"uuid"

	"tunaique-cloud/internal/adapter/postgres/dbgen"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type userRepo struct {
	q *dbgen.Queries
}

var _ repository.UserRepo = (*userRepo)(nil)

func (r *userRepo) Create(ctx context.Context, u domain.User) (domain.User, error) {
	row, err := r.q.CreateUser(ctx, dbgen.CreateUserParams{
		ID:              toUUID(u.ID),
		Username:        u.Username,
		Email:           u.Email,
		FullName:        u.FullName,
		PasswordHash:    u.PasswordHash,
		Phone:           u.Phone,
		AvatarUrl:       u.AvatarURL,
		IsSuperAdmin:    u.IsSuperAdmin,
		Status:          u.Status,
		EmailVerifiedAt: tsOrNil(u.EmailVerifiedAt),
	})
	if err != nil {
		return domain.User{}, toDBErr(err)
	}
	return userFrom(row), nil
}

func (r *userRepo) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	row, err := r.q.GetUserByID(ctx, toUUID(id))
	if err != nil {
		return domain.User{}, toDBErr(err)
	}
	return userFrom(row), nil
}

func (r *userRepo) GetByLogin(ctx context.Context, handle string) (domain.User, error) {
	row, err := r.q.GetUserByLogin(ctx, handle)
	if err != nil {
		// ErrNotFound here is expected: the caller still runs a dummy bcrypt compare so
		// a missing account and a wrong password take the same time (§9.1).
		return domain.User{}, toDBErr(err)
	}
	return userFrom(row), nil
}

func (r *userRepo) GetByGoogleSub(ctx context.Context, sub string) (domain.User, error) {
	row, err := r.q.GetUserByGoogleSub(ctx, textOrNil(&sub))
	if err != nil {
		return domain.User{}, toDBErr(err)
	}
	return userFrom(row), nil
}

func (r *userRepo) LinkGoogleSub(ctx context.Context, id uuid.UUID, sub string) error {
	rows, err := r.q.LinkUserGoogleSub(ctx, dbgen.LinkUserGoogleSubParams{
		ID:        toUUID(id),
		GoogleSub: textOrNil(&sub),
	})
	if err != nil {
		return toDBErr(err)
	}
	if rows == 0 {
		return &domain.StateConflictError{Message: "account is already linked to a different Google account"}
	}
	return nil
}

func (r *userRepo) Update(ctx context.Context, id uuid.UUID, p repository.UserPatch) (domain.User, error) {
	row, err := r.q.UpdateUser(ctx, dbgen.UpdateUserParams{
		Username:     textOrNil(p.Username),
		Email:        textOrNil(p.Email),
		FullName:     textOrNil(p.FullName),
		Phone:        textOrNil(p.Phone),
		AvatarUrl:    textOrNil(p.AvatarURL),
		Status:       textOrNil(p.Status),
		PasswordHash: textOrNil(p.PasswordHash),
		UserID:       toUUID(id),
	})
	if err != nil {
		return domain.User{}, toDBErr(err)
	}
	return userFrom(row), nil
}

func (r *userRepo) SetSuperAdmin(ctx context.Context, id uuid.UUID, isSuperAdmin bool) error {
	return toDBErr(r.q.SetUserSuperAdmin(ctx, dbgen.SetUserSuperAdminParams{
		UserID:       toUUID(id),
		IsSuperAdmin: isSuperAdmin,
	}))
}

func (r *userRepo) MarkEmailVerified(ctx context.Context, id uuid.UUID) error {
	return toDBErr(r.q.MarkUserEmailVerified(ctx, toUUID(id)))
}

func (r *userRepo) TouchLastLogin(ctx context.Context, id uuid.UUID) error {
	return toDBErr(r.q.TouchLastLogin(ctx, toUUID(id)))
}

func (r *userRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return toDBErr(r.q.SoftDeleteUser(ctx, toUUID(id)))
}
