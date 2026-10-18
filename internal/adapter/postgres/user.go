package postgres

import (
	"context"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

type userRepo struct {
	q *dbgen.Queries
}

var _ repository.UserRepo = (*userRepo)(nil)

func (r *userRepo) Create(ctx context.Context, u domain.User) (domain.User, error) {
	row, err := r.q.CreateUser(ctx, dbgen.CreateUserParams{
		ID:           toUUID(u.ID),
		Username:     u.Username,
		Email:        u.Email,
		FullName:     u.FullName,
		PasswordHash: u.PasswordHash,
		Phone:        u.Phone,
		AvatarUrl:    u.AvatarURL,
		IsSuperAdmin: u.IsSuperAdmin,
		Status:       u.Status,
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

func (r *userRepo) TouchLastLogin(ctx context.Context, id uuid.UUID) error {
	return toDBErr(r.q.TouchLastLogin(ctx, toUUID(id)))
}

func (r *userRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return toDBErr(r.q.SoftDeleteUser(ctx, toUUID(id)))
}
