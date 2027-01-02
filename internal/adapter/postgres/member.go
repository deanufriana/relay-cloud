package postgres

import (
	"context"
	"errors"
	"uuid"

	"tunaique-cloud/internal/adapter/postgres/dbgen"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type memberRepo struct {
	q *dbgen.Queries
}

var _ repository.MemberRepo = (*memberRepo)(nil)

func (r *memberRepo) Create(ctx context.Context, m domain.StoreMember) (domain.StoreMember, error) {
	row, err := r.q.CreateStoreMember(ctx, dbgen.CreateStoreMemberParams{
		ID:      toUUID(m.ID),
		StoreID: toUUID(m.StoreID),
		UserID:  toUUID(m.UserID),
		Role:    string(m.Role),
		Status:  m.Status,
	})
	if err != nil {
		// Revive soft-deleted membership if UNIQUE(store_id, user_id) collides.
		if errors.Is(toDBErr(err), domain.ErrDuplicate) {
			if revived, reviveErr := r.q.ReviveStoreMember(ctx, dbgen.ReviveStoreMemberParams{
				StoreID: toUUID(m.StoreID), UserID: toUUID(m.UserID),
				Role: string(m.Role), Status: m.Status,
			}); reviveErr == nil {
				return memberFrom(revived), nil
			}
		}
		return domain.StoreMember{}, toDBErr(err)
	}
	return memberFrom(row), nil
}

func (r *memberRepo) Get(ctx context.Context, storeID, userID uuid.UUID) (domain.StoreMember, error) {
	row, err := r.q.GetStoreMember(ctx, dbgen.GetStoreMemberParams{
		StoreID: toUUID(storeID),
		UserID:  toUUID(userID),
	})
	if err != nil {
		return domain.StoreMember{}, toDBErr(err)
	}
	return memberFrom(row), nil
}

func (r *memberRepo) GetActive(ctx context.Context, storeID, userID uuid.UUID) (domain.StoreMember, error) {
	row, err := r.q.GetActiveMembership(ctx, dbgen.GetActiveMembershipParams{
		StoreID: toUUID(storeID),
		UserID:  toUUID(userID),
	})
	if err != nil {
		return domain.StoreMember{}, toDBErr(err)
	}
	return memberFrom(row), nil
}

func (r *memberRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Membership, error) {
	rows, err := r.q.ListMembershipsByUser(ctx, toUUID(userID))
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.Membership, 0, len(rows))
	for _, row := range rows {
		bp, convErr := numericToBPErr(row.TaxRate)
		if convErr != nil {
			return nil, convErr
		}
		out = append(out, domain.Membership{
			StoreID:       mustUUID(row.StoreID),
			StoreName:     row.StoreName,
			Role:          domain.Role(row.Role),
			Status:        row.Status,
			Timezone:      row.Timezone,
			Currency:      row.Currency,
			TaxRateBP:     bp,
			PriceRounding: int64(row.PriceRounding),
			InvoiceFmt:    row.InvoiceFormat,
			InvoiceWidth:  int(row.InvoiceSeqWidth),
			LogoURL:       row.LogoUrl,
			Address:       row.Address,
			Phone:         row.Phone,
		})
	}
	return out, nil
}

func (r *memberRepo) ListStoreIDsByUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.q.ListMemberStoreIDsByUser(ctx, toUUID(userID))
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		out = append(out, mustUUID(row))
	}
	return out, nil
}

func (r *memberRepo) ListByStore(ctx context.Context, storeID uuid.UUID, f repository.MemberFilter) (domain.Page[domain.MemberUser], error) {
	limit, offset := offsetBounds(f.Page, f.PerPage)
	rows, err := r.q.ListMembersByStore(ctx, dbgen.ListMembersByStoreParams{
		StoreID: toUUID(storeID),
		Role:    roleOrNil(f.Role),
		Status:  textOrNil(f.Status),
		Search:  textOrNil(f.Search),
		Limit:   int32(limit),
		Offset:  int32(offset),
	})
	if err != nil {
		return domain.Page[domain.MemberUser]{}, toDBErr(err)
	}
	total, err := r.q.CountMembersByStore(ctx, dbgen.CountMembersByStoreParams{
		StoreID: toUUID(storeID),
		Role:    roleOrNil(f.Role),
		Status:  textOrNil(f.Status),
		Search:  textOrNil(f.Search),
	})
	if err != nil {
		return domain.Page[domain.MemberUser]{}, toDBErr(err)
	}
	items := make([]domain.MemberUser, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.MemberUser{
			UserID:       mustUUID(row.UserID),
			Username:     row.Username,
			Email:        row.Email,
			FullName:     row.FullName,
			Phone:        row.Phone,
			AvatarURL:    row.AvatarUrl,
			UserStatus:   row.UserStatus,
			LastLoginAt:  tsPtr(row.LastLoginAt),
			CreatedAt:    row.CreatedAt.Time.UTC(),
			MembershipID: mustUUID(row.MembershipID),
			Role:         domain.Role(row.Role),
			MemberStatus: row.MemberStatus,
		})
	}
	return domain.NewOffsetPage(items, total, f.Page, f.PerPage), nil
}

func (r *memberRepo) Update(ctx context.Context, storeID, userID uuid.UUID, p repository.MemberPatch) (domain.StoreMember, error) {
	row, err := r.q.UpdateStoreMember(ctx, dbgen.UpdateStoreMemberParams{
		Role:    roleOrNil(p.Role),
		Status:  textOrNil(p.Status),
		StoreID: toUUID(storeID),
		UserID:  toUUID(userID),
	})
	if err != nil {
		return domain.StoreMember{}, toDBErr(err)
	}
	return memberFrom(row), nil
}

func (r *memberRepo) SoftDelete(ctx context.Context, storeID, userID uuid.UUID) error {
	return toDBErr(r.q.SoftDeleteStoreMember(ctx, dbgen.SoftDeleteStoreMemberParams{
		StoreID: toUUID(storeID),
		UserID:  toUUID(userID),
	}))
}

func (r *memberRepo) CountActiveOwners(ctx context.Context, storeID uuid.UUID) (int64, error) {
	n, err := r.q.CountActiveOwners(ctx, toUUID(storeID))
	return n, toDBErr(err)
}

func (r *memberRepo) ListSupervisorsWithPIN(ctx context.Context, storeID uuid.UUID) ([]repository.SupervisorPIN, error) {
	rows, err := r.q.ListStoreSupervisorsWithPIN(ctx, toUUID(storeID))
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]repository.SupervisorPIN, 0, len(rows))
	for _, row := range rows {
		out = append(out, repository.SupervisorPIN{
			UserID:   mustUUID(row.UserID),
			FullName: row.FullName,
			PINHash:  row.SupervisorPinHash.String,
		})
	}
	return out, nil
}

// offsetBounds clamps 1-based page params to LIMIT/OFFSET (§8.4).
func offsetBounds(page, perPage int) (limit, offset int) {
	page = max(page, 1)
	if perPage < 1 {
		perPage = 20
	}
	perPage = min(perPage, 100)
	return perPage, (page - 1) * perPage
}
