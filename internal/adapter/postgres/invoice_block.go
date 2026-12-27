package postgres

import (
	"context"
	"uuid"

	"tunaique-cloud/internal/adapter/postgres/dbgen"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type numberBlockRepo struct {
	q *dbgen.Queries
}

func (r *numberBlockRepo) Create(ctx context.Context, b domain.NumberBlock) (domain.NumberBlock, error) {
	row, err := r.q.CreateNumberBlock(ctx, dbgen.CreateNumberBlockParams{
		ID:        toUUID(b.ID),
		StoreID:   toUUID(b.StoreID),
		DeviceID:  toUUID(b.DeviceID),
		PeriodKey: b.PeriodKey,
		Prefix:    b.Prefix,
		StartNo:   b.StartNo,
		EndNo:     b.EndNo,
		BlockSize: int32(b.BlockSize),
		UsedCount: b.UsedCount,
	})
	if err != nil {
		return domain.NumberBlock{}, toDBErr(err)
	}
	return numberBlockFrom(row), nil
}

func (r *numberBlockRepo) Get(ctx context.Context, storeID, id uuid.UUID) (domain.NumberBlock, error) {
	row, err := r.q.GetNumberBlock(ctx, dbgen.GetNumberBlockParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.NumberBlock{}, toDBErr(err)
	}
	return numberBlockFrom(row), nil
}

func (r *numberBlockRepo) GetForUpdate(ctx context.Context, storeID, id uuid.UUID) (domain.NumberBlock, error) {
	row, err := r.q.GetNumberBlockForUpdate(ctx, dbgen.GetNumberBlockForUpdateParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.NumberBlock{}, toDBErr(err)
	}
	return numberBlockFrom(row), nil
}

func (r *numberBlockRepo) Commit(ctx context.Context, storeID, id uuid.UUID, usedCount int64) (domain.NumberBlock, error) {
	row, err := r.q.CommitNumberBlock(ctx, dbgen.CommitNumberBlockParams{
		StoreID:   toUUID(storeID),
		ID:        toUUID(id),
		UsedCount: usedCount,
	})
	if err != nil {
		return domain.NumberBlock{}, toDBErr(err)
	}
	return numberBlockFrom(row), nil
}

func (r *numberBlockRepo) ReclaimTail(ctx context.Context, storeID uuid.UUID, periodKey, prefix string, newLast, expectedLast int64) error {
	return toDBErr(r.q.ReclaimInvoiceCounterTail(ctx, dbgen.ReclaimInvoiceCounterTailParams{
		StoreID:      toUUID(storeID),
		PeriodKey:    periodKey,
		Prefix:       prefix,
		NewLast:      newLast,
		ExpectedLast: expectedLast,
	}))
}

func numberBlockFrom(row dbgen.NumberBlock) domain.NumberBlock {
	return domain.NumberBlock{
		ID:          mustUUID(row.ID),
		StoreID:     mustUUID(row.StoreID),
		DeviceID:    mustUUID(row.DeviceID),
		PeriodKey:   row.PeriodKey,
		Prefix:      row.Prefix,
		StartNo:     row.StartNo,
		EndNo:       row.EndNo,
		BlockSize:   int(row.BlockSize),
		UsedCount:   row.UsedCount,
		CreatedAt:   row.CreatedAt.Time.UTC(),
		CommittedAt: tsPtr(row.CommittedAt),
	}
}

var _ repository.NumberBlockRepo = (*numberBlockRepo)(nil)
