package postgres

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"tunaique-cloud/internal/adapter/postgres/dbgen"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type categoryRepo struct {
	q *dbgen.Queries
}

var _ repository.CategoryRepo = (*categoryRepo)(nil)

func (r *categoryRepo) Create(ctx context.Context, c domain.Category) (domain.Category, error) {
	row, err := r.q.CreateCategory(ctx, dbgen.CreateCategoryParams{
		ID:      toUUID(c.ID),
		StoreID: toUUID(c.StoreID),
		Name:    c.Name,
		Slug:    c.Slug,
	})
	if err != nil {
		return domain.Category{}, toDBErr(err)
	}
	return categoryFrom(row), nil
}

func (r *categoryRepo) Get(ctx context.Context, storeID, id uuid.UUID) (domain.Category, error) {
	row, err := r.q.GetCategory(ctx, dbgen.GetCategoryParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.Category{}, toDBErr(err)
	}
	return categoryFrom(row), nil
}

func (r *categoryRepo) GetBySlug(ctx context.Context, storeID uuid.UUID, slug string) (domain.Category, error) {
	row, err := r.q.GetCategoryBySlug(ctx, dbgen.GetCategoryBySlugParams{
		StoreID: toUUID(storeID),
		Slug:    slug,
	})
	if err != nil {
		return domain.Category{}, toDBErr(err)
	}
	return categoryFrom(row), nil
}

func (r *categoryRepo) GetByName(ctx context.Context, storeID uuid.UUID, name string) (domain.Category, error) {
	row, err := r.q.GetCategoryByName(ctx, dbgen.GetCategoryByNameParams{
		StoreID: toUUID(storeID),
		Lower:   name,
	})
	if err != nil {
		return domain.Category{}, toDBErr(err)
	}
	return categoryFrom(row), nil
}

func (r *categoryRepo) List(ctx context.Context, storeID uuid.UUID, f domain.CategoryFilter) (domain.Page[domain.Category], error) {
	limit, offset := offsetBounds(f.Page, f.PerPage)
	rows, err := r.q.ListCategories(ctx, dbgen.ListCategoriesParams{
		StoreID: toUUID(storeID),
		Search:  textOrNil(f.Search),
		Limit:   int32(limit),
		Offset:  int32(offset),
	})
	if err != nil {
		return domain.Page[domain.Category]{}, toDBErr(err)
	}
	total, err := r.q.CountCategories(ctx, dbgen.CountCategoriesParams{
		StoreID: toUUID(storeID),
		Search:  textOrNil(f.Search),
	})
	if err != nil {
		return domain.Page[domain.Category]{}, toDBErr(err)
	}
	items := make([]domain.Category, 0, len(rows))
	for _, row := range rows {
		items = append(items, categoryFrom(row))
	}
	return domain.NewOffsetPage(items, total, f.Page, f.PerPage), nil
}

func (r *categoryRepo) Update(ctx context.Context, storeID, id uuid.UUID, name string) (domain.Category, error) {
	row, err := r.q.UpdateCategory(ctx, dbgen.UpdateCategoryParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
		Name:    name,
	})
	if err != nil {
		return domain.Category{}, toDBErr(err)
	}
	return categoryFrom(row), nil
}

func (r *categoryRepo) SoftDelete(ctx context.Context, storeID, id uuid.UUID) (domain.Category, error) {
	row, err := r.q.SoftDeleteCategory(ctx, dbgen.SoftDeleteCategoryParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.Category{}, toDBErr(err)
	}
	return categoryFrom(row), nil
}

func (r *categoryRepo) CountProductsIn(ctx context.Context, storeID, categoryID uuid.UUID) (int64, error) {
	n, err := r.q.CountProductsInCategory(ctx, dbgen.CountProductsInCategoryParams{
		StoreID:    toUUID(storeID),
		CategoryID: toUUID(categoryID),
	})
	return n, toDBErr(err)
}

type unitRepo struct {
	q *dbgen.Queries
}

var _ repository.UnitRepo = (*unitRepo)(nil)

func (r *unitRepo) Create(ctx context.Context, u domain.Unit) (domain.Unit, error) {
	row, err := r.q.CreateUnit(ctx, dbgen.CreateUnitParams{
		ID:      toUUID(u.ID),
		StoreID: toUUID(u.StoreID),
		Name:    u.Name,
	})
	if err != nil {
		return domain.Unit{}, toDBErr(err)
	}
	return unitFrom(row), nil
}

func (r *unitRepo) Get(ctx context.Context, storeID, id uuid.UUID) (domain.Unit, error) {
	row, err := r.q.GetUnit(ctx, dbgen.GetUnitParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.Unit{}, toDBErr(err)
	}
	return unitFrom(row), nil
}

func (r *unitRepo) GetByName(ctx context.Context, storeID uuid.UUID, name string) (domain.Unit, error) {
	row, err := r.q.GetUnitByName(ctx, dbgen.GetUnitByNameParams{
		StoreID: toUUID(storeID),
		Lower:   name,
	})
	if err != nil {
		return domain.Unit{}, toDBErr(err)
	}
	return unitFrom(row), nil
}

func (r *unitRepo) List(ctx context.Context, storeID uuid.UUID, f domain.UnitFilter) (domain.Page[domain.Unit], error) {
	limit, offset := offsetBounds(f.Page, f.PerPage)
	rows, err := r.q.ListUnits(ctx, dbgen.ListUnitsParams{
		StoreID: toUUID(storeID),
		Search:  textOrNil(f.Search),
		Limit:   int32(limit),
		Offset:  int32(offset),
	})
	if err != nil {
		return domain.Page[domain.Unit]{}, toDBErr(err)
	}
	total, err := r.q.CountUnits(ctx, dbgen.CountUnitsParams{
		StoreID: toUUID(storeID),
		Search:  textOrNil(f.Search),
	})
	if err != nil {
		return domain.Page[domain.Unit]{}, toDBErr(err)
	}
	items := make([]domain.Unit, 0, len(rows))
	for _, row := range rows {
		items = append(items, unitFrom(row))
	}
	return domain.NewOffsetPage(items, total, f.Page, f.PerPage), nil
}

func (r *unitRepo) Update(ctx context.Context, storeID, id uuid.UUID, name string) (domain.Unit, error) {
	row, err := r.q.UpdateUnit(ctx, dbgen.UpdateUnitParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
		Name:    name,
	})
	if err != nil {
		return domain.Unit{}, toDBErr(err)
	}
	return unitFrom(row), nil
}

func (r *unitRepo) SoftDelete(ctx context.Context, storeID, id uuid.UUID) (domain.Unit, error) {
	row, err := r.q.SoftDeleteUnit(ctx, dbgen.SoftDeleteUnitParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.Unit{}, toDBErr(err)
	}
	return unitFrom(row), nil
}

func (r *unitRepo) CountProductsIn(ctx context.Context, storeID, unitID uuid.UUID) (int64, error) {
	n, err := r.q.CountProductsInUnit(ctx, dbgen.CountProductsInUnitParams{
		StoreID: toUUID(storeID),
		UnitID:  toUUID(unitID),
	})
	return n, toDBErr(err)
}

type expenseCategoryRepo struct {
	q *dbgen.Queries
}

var _ repository.ExpenseCategoryRepo = (*expenseCategoryRepo)(nil)

func (r *expenseCategoryRepo) Create(ctx context.Context, c domain.ExpenseCategory) (domain.ExpenseCategory, error) {
	row, err := r.q.CreateExpenseCategory(ctx, dbgen.CreateExpenseCategoryParams{
		ID:      toUUID(c.ID),
		StoreID: toUUID(c.StoreID),
		Name:    c.Name,
		Slug:    c.Slug,
	})
	if err != nil {
		return domain.ExpenseCategory{}, toDBErr(err)
	}
	return expenseCategoryFrom(row), nil
}

func (r *expenseCategoryRepo) Get(ctx context.Context, storeID, id uuid.UUID) (domain.ExpenseCategory, error) {
	row, err := r.q.GetExpenseCategory(ctx, dbgen.GetExpenseCategoryParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.ExpenseCategory{}, toDBErr(err)
	}
	return expenseCategoryFrom(row), nil
}

func (r *expenseCategoryRepo) GetBySlug(ctx context.Context, storeID uuid.UUID, slug string) (domain.ExpenseCategory, error) {
	row, err := r.q.GetExpenseCategoryBySlug(ctx, dbgen.GetExpenseCategoryBySlugParams{
		StoreID: toUUID(storeID),
		Slug:    slug,
	})
	if err != nil {
		return domain.ExpenseCategory{}, toDBErr(err)
	}
	return expenseCategoryFrom(row), nil
}

func (r *expenseCategoryRepo) List(ctx context.Context, storeID uuid.UUID) ([]domain.ExpenseCategory, error) {
	rows, err := r.q.ListExpenseCategories(ctx, toUUID(storeID))
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.ExpenseCategory, 0, len(rows))
	for _, row := range rows {
		out = append(out, expenseCategoryFrom(row))
	}
	return out, nil
}

func (r *expenseCategoryRepo) Update(ctx context.Context, storeID, id uuid.UUID, name string) (domain.ExpenseCategory, error) {
	row, err := r.q.UpdateExpenseCategory(ctx, dbgen.UpdateExpenseCategoryParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
		Name:    name,
	})
	if err != nil {
		return domain.ExpenseCategory{}, toDBErr(err)
	}
	return expenseCategoryFrom(row), nil
}

func (r *expenseCategoryRepo) SoftDelete(ctx context.Context, storeID, id uuid.UUID) (domain.ExpenseCategory, error) {
	row, err := r.q.SoftDeleteExpenseCategory(ctx, dbgen.SoftDeleteExpenseCategoryParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.ExpenseCategory{}, toDBErr(err)
	}
	return expenseCategoryFrom(row), nil
}

func (r *expenseCategoryRepo) CountExpensesIn(ctx context.Context, storeID, categoryID uuid.UUID) (int64, error) {
	n, err := r.q.CountExpensesInCategory(ctx, dbgen.CountExpensesInCategoryParams{
		StoreID:    toUUID(storeID),
		CategoryID: toUUID(categoryID),
	})
	return n, toDBErr(err)
}

func expenseCategoryFrom(row dbgen.ExpenseCategory) domain.ExpenseCategory {
	return domain.ExpenseCategory{
		ID:        mustUUID(row.ID),
		StoreID:   mustUUID(row.StoreID),
		Name:      row.Name,
		Slug:      row.Slug,
		IsActive:  row.IsActive,
		ServerSeq: row.ServerSeq,
		CreatedAt: row.CreatedAt.Time.UTC(),
		UpdatedAt: row.UpdatedAt.Time.UTC(),
		DeletedAt: tsPtr(row.DeletedAt),
	}
}

type idempotencyRepo struct {
	q *dbgen.Queries
}

var _ repository.IdempotencyRepo = (*idempotencyRepo)(nil)

func (r *idempotencyRepo) Get(ctx context.Context, storeID uuid.UUID, key, endpoint string) (repository.IdempotencyRecord, error) {
	scope := pgtype.UUID{}
	if storeID != uuid.Nil() {
		scope = toUUID(storeID)
	}
	row, err := r.q.GetIdempotencyKey(ctx, dbgen.GetIdempotencyKeyParams{
		Key:      key,
		Endpoint: endpoint,
		StoreID:  scope,
	})
	if err != nil {
		return repository.IdempotencyRecord{}, toDBErr(err)
	}
	stored := uuid.Nil()
	if row.StoreID.Valid {
		stored = mustUUID(row.StoreID)
	}
	return repository.IdempotencyRecord{
		Key:          row.Key,
		StoreID:      stored,
		Endpoint:     row.Endpoint,
		RequestHash:  row.RequestHash,
		StatusCode:   int(row.StatusCode),
		ResponseBody: row.ResponseBody,
		CreatedAt:    row.CreatedAt.Time.UTC(),
	}, nil
}

// Create returns ErrDuplicate when the key already exists. That is not a failure: the
// caller is the loser of a race and must re-read the winner's response rather than run
// the work a second time.
// Pre-tenant rows (public signup) store NULL rather than the zero uuid: the column has a
// foreign key to stores, and a signup has no store yet.
func (r *idempotencyRepo) Create(ctx context.Context, rec repository.IdempotencyRecord) (repository.IdempotencyRecord, error) {
	store := pgtype.UUID{}
	if rec.StoreID != uuid.Nil() {
		store = toUUID(rec.StoreID)
	}
	row, err := r.q.CreateIdempotencyKey(ctx, dbgen.CreateIdempotencyKeyParams{
		Key:          rec.Key,
		StoreID:      store,
		Endpoint:     rec.Endpoint,
		RequestHash:  rec.RequestHash,
		StatusCode:   int32(rec.StatusCode),
		ResponseBody: rec.ResponseBody,
	})
	if err != nil {
		return repository.IdempotencyRecord{}, toDBErr(err)
	}
	return repository.IdempotencyRecord{
		Key:          row.Key,
		StoreID:      mustUUID(row.StoreID),
		Endpoint:     row.Endpoint,
		RequestHash:  row.RequestHash,
		StatusCode:   int(row.StatusCode),
		ResponseBody: row.ResponseBody,
		CreatedAt:    row.CreatedAt.Time.UTC(),
	}, nil
}

func (r *idempotencyRepo) Replace(ctx context.Context, rec repository.IdempotencyRecord) error {
	store := pgtype.UUID{}
	if rec.StoreID != uuid.Nil() {
		store = toUUID(rec.StoreID)
	}
	return toDBErr(r.q.ReplaceIdempotencyKey(ctx, dbgen.ReplaceIdempotencyKeyParams{
		Key:          rec.Key,
		StoreID:      store,
		Endpoint:     rec.Endpoint,
		RequestHash:  rec.RequestHash,
		StatusCode:   int32(rec.StatusCode),
		ResponseBody: rec.ResponseBody,
	}))
}

func (r *idempotencyRepo) DeleteBefore(ctx context.Context, before time.Time) (int64, error) {
	n, err := r.q.DeleteIdempotencyKeysBefore(ctx, toTimestamptz(before))
	return n, toDBErr(err)
}

func (r *idempotencyRepo) Count(ctx context.Context, storeID uuid.UUID, endpoint string) (int64, error) {
	n, err := r.q.CountIdempotencyKeys(ctx, dbgen.CountIdempotencyKeysParams{
		StoreID:  toUUID(storeID),
		Endpoint: endpoint,
	})
	return n, toDBErr(err)
}
