package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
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
		// store_members is UNIQUE (store_id, user_id) over soft-deleted rows too, so adding
		// someone who was removed used to collide forever and a shop could never re-hire the
		// cashier it let go. The collision is either "already an active member", which stays a
		// duplicate error, or "a row to revive".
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

// offsetBounds turns a 1-based page into LIMIT/OFFSET with sane bounds (PRD §8.4).
func offsetBounds(page, perPage int) (limit, offset int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return perPage, (page - 1) * perPage
}
