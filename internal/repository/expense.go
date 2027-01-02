package repository

import (
	"context"
	"uuid"

	"tunaique-cloud/internal/domain"
)

// ExpenseRepo is the full CRUD for expenses (§9.8).
type ExpenseRepo interface {
	Create(ctx context.Context, e domain.Expense) (domain.Expense, error)
	Get(ctx context.Context, storeID, id uuid.UUID) (domain.Expense, error)
	List(ctx context.Context, storeID uuid.UUID, f domain.ExpenseFilter) (domain.Page[domain.Expense], error)
	Update(ctx context.Context, storeID, id uuid.UUID, e domain.Expense) (domain.Expense, error)
	SoftDelete(ctx context.Context, storeID, id uuid.UUID) (domain.Expense, error)
}
