package usecase

import (
	"context"
	"errors"
	"strings"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

// MaxExpenseBackdateDays caps how far back an expense can be dated (§9.8).
const MaxExpenseBackdateDays = 90

// ExpenseUsecase covers expenses and expense categories CRUD (§9.8).
type ExpenseUsecase interface {
	List(ctx context.Context, actor domain.Actor, f domain.ExpenseFilter) (domain.Page[domain.Expense], error)
	Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Expense, error)
	Create(ctx context.Context, actor domain.Actor, in domain.ExpenseInput) (domain.Expense, error)
	Update(ctx context.Context, actor domain.Actor, id uuid.UUID, in domain.ExpenseInput) (domain.Expense, error)
	Delete(ctx context.Context, actor domain.Actor, id uuid.UUID) error

	CreateCategory(ctx context.Context, actor domain.Actor, name string) (domain.ExpenseCategory, error)
	UpdateCategory(ctx context.Context, actor domain.Actor, id uuid.UUID, name string) (domain.ExpenseCategory, error)
	DeleteCategory(ctx context.Context, actor domain.Actor, id uuid.UUID) error
}

type expenseService struct {
	repos repository.Repository
	now   func() time.Time
}

func NewExpenseService(repos repository.Repository) *expenseService {
	return &expenseService{repos: repos, now: time.Now}
}

func (s *expenseService) List(ctx context.Context, actor domain.Actor, f domain.ExpenseFilter) (domain.Page[domain.Expense], error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Page[domain.Expense]{}, err
	}
	// Default to the current store-local month when no range is provided (§9.8).
	if f.From == nil && f.To == nil {
		store, err := s.repos.Store.Get(ctx, actor.StoreID)
		if err != nil {
			return domain.Page[domain.Expense]{}, err
		}
		today := domain.BusinessDateNow(store.Location(), s.now())
		firstOfMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		lastOfMonth := firstOfMonth.AddDate(0, 1, -1)
		f.From = &firstOfMonth
		f.To = &lastOfMonth
	}
	return s.repos.Expense.List(ctx, actor.StoreID, f)
}

func (s *expenseService) Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Expense, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Expense{}, err
	}
	return s.repos.Expense.Get(ctx, actor.StoreID, id)
}

func (s *expenseService) Create(ctx context.Context, actor domain.Actor, in domain.ExpenseInput) (domain.Expense, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Expense{}, err
	}
	if !actor.Role.AtLeast(domain.RoleKasir) && !actor.IsSuperAdmin {
		return domain.Expense{}, domain.ErrForbidden
	}

	store, err := s.repos.Store.Get(ctx, actor.StoreID)
	if err != nil {
		return domain.Expense{}, err
	}
	catID, catName, spentOn, paidFrom, desc, err := s.validateExpenseInput(ctx, actor.StoreID, store.Location(), in)
	if err != nil {
		return domain.Expense{}, err
	}

	createdBy := actor.UserID
	createdByName := ""
	if u, uerr := s.repos.User.Get(ctx, actor.UserID); uerr == nil {
		if u.FullName != "" {
			createdByName = u.FullName
		} else {
			createdByName = u.Username
		}
	}

	created, err := s.repos.Expense.Create(ctx, domain.Expense{
		ID:            uuid.NewV7(),
		StoreID:       actor.StoreID,
		CategoryID:    catID,
		CategoryName:  catName,
		Description:   desc,
		Amount:        in.Amount,
		SpentOn:       spentOn,
		PaidFrom:      paidFrom,
		CreatedBy:     &createdBy,
		CreatedByName: createdByName,
	})
	if err != nil {
		return domain.Expense{}, err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.NewV7(), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "expense.create", EntityType: "expense", EntityID: &created.ID,
		After: jsonRaw(map[string]any{
			"categoryName": created.CategoryName,
			"description":  created.Description,
			"amount":       created.Amount,
			"spentOn":      created.SpentOn.Format("2006-01-02"),
			"paidFrom":     created.PaidFrom,
		}),
	})
	return created, nil
}

func (s *expenseService) Update(ctx context.Context, actor domain.Actor, id uuid.UUID, in domain.ExpenseInput) (domain.Expense, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Expense{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.Expense{}, domain.ErrForbidden
	}

	before, err := s.repos.Expense.Get(ctx, actor.StoreID, id)
	if err != nil {
		return domain.Expense{}, err
	}
	store, err := s.repos.Store.Get(ctx, actor.StoreID)
	if err != nil {
		return domain.Expense{}, err
	}
	catID, catName, spentOn, paidFrom, desc, err := s.validateExpenseInput(ctx, actor.StoreID, store.Location(), in)
	if err != nil {
		return domain.Expense{}, err
	}

	updated, err := s.repos.Expense.Update(ctx, actor.StoreID, id, domain.Expense{
		CategoryID:   catID,
		CategoryName: catName,
		Description:  desc,
		Amount:       in.Amount,
		SpentOn:      spentOn,
		PaidFrom:     paidFrom,
	})
	if err != nil {
		return domain.Expense{}, err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.NewV7(), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "expense.update", EntityType: "expense", EntityID: &id,
		Before: jsonRaw(map[string]any{"description": before.Description, "amount": before.Amount, "paidFrom": before.PaidFrom}),
		After:  jsonRaw(map[string]any{"description": updated.Description, "amount": updated.Amount, "paidFrom": updated.PaidFrom}),
	})
	return updated, nil
}

func (s *expenseService) Delete(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.ErrForbidden
	}
	before, err := s.repos.Expense.SoftDelete(ctx, actor.StoreID, id)
	if err != nil {
		return err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.NewV7(), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "expense.delete", EntityType: "expense", EntityID: &id,
		Before: jsonRaw(map[string]any{"description": before.Description, "amount": before.Amount}),
	})
	return nil
}

func (s *expenseService) CreateCategory(ctx context.Context, actor domain.Actor, name string) (domain.ExpenseCategory, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.ExpenseCategory{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.ExpenseCategory{}, domain.ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.ExpenseCategory{}, domain.NewValidation("expense category name is required",
			domain.FieldError{Field: "name", Message: "is required"})
	}
	slug, err := UniqueSlug(Slugify(name), func(candidate string) (bool, error) {
		_, err := s.repos.ExpenseCategory.GetBySlug(ctx, actor.StoreID, candidate)
		if errors.Is(err, domain.ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return true, nil
	})
	if err != nil {
		return domain.ExpenseCategory{}, err
	}
	created, err := s.repos.ExpenseCategory.Create(ctx, domain.ExpenseCategory{
		ID:      uuid.NewV7(),
		StoreID: actor.StoreID,
		Name:    name,
		Slug:    slug,
	})
	if err != nil {
		return domain.ExpenseCategory{}, err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.NewV7(), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "expense_category.create", EntityType: "expense_category", EntityID: &created.ID,
		After: jsonRaw(map[string]any{"name": created.Name, "slug": created.Slug}),
	})
	return created, nil
}

func (s *expenseService) UpdateCategory(ctx context.Context, actor domain.Actor, id uuid.UUID, name string) (domain.ExpenseCategory, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.ExpenseCategory{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.ExpenseCategory{}, domain.ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.ExpenseCategory{}, domain.NewValidation("expense category name is required",
			domain.FieldError{Field: "name", Message: "is required"})
	}
	before, err := s.repos.ExpenseCategory.Get(ctx, actor.StoreID, id)
	if err != nil {
		return domain.ExpenseCategory{}, err
	}
	updated, err := s.repos.ExpenseCategory.Update(ctx, actor.StoreID, id, name)
	if err != nil {
		return domain.ExpenseCategory{}, err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.NewV7(), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "expense_category.update", EntityType: "expense_category", EntityID: &id,
		Before: jsonRaw(map[string]any{"name": before.Name}),
		After:  jsonRaw(map[string]any{"name": updated.Name}),
	})
	return updated, nil
}

func (s *expenseService) DeleteCategory(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.ErrForbidden
	}
	if _, err := s.repos.ExpenseCategory.Get(ctx, actor.StoreID, id); err != nil {
		return err
	}
	n, err := s.repos.ExpenseCategory.CountExpensesIn(ctx, actor.StoreID, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return &domain.StateConflictError{Message: "expense category is still used by active expenses"}
	}
	before, err := s.repos.ExpenseCategory.SoftDelete(ctx, actor.StoreID, id)
	if err != nil {
		return err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.NewV7(), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "expense_category.delete", EntityType: "expense_category", EntityID: &id,
		Before: jsonRaw(map[string]any{"name": before.Name}),
	})
	return nil
}

func (s *expenseService) validateExpenseInput(
	ctx context.Context, storeID uuid.UUID, loc *time.Location, in domain.ExpenseInput,
) (*uuid.UUID, string, time.Time, domain.ExpensePaidFrom, string, error) {
	desc := strings.TrimSpace(in.Description)
	if desc == "" {
		return nil, "", time.Time{}, "", "", domain.NewValidation("description is required",
			domain.FieldError{Field: "description", Message: "is required"})
	}
	if in.Amount <= 0 {
		return nil, "", time.Time{}, "", "", domain.NewValidation("amount must be greater than zero",
			domain.FieldError{Field: "amount", Message: "must be >= 1"})
	}
	spentOn, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(in.SpentOn), loc)
	if err != nil {
		return nil, "", time.Time{}, "", "", domain.NewValidation("spentOn must be YYYY-MM-DD",
			domain.FieldError{Field: "spentOn", Message: "must be YYYY-MM-DD"})
	}
	today := domain.BusinessDateNow(loc, s.now())
	if spentOn.After(today) {
		return nil, "", time.Time{}, "", "", domain.NewValidation("spentOn cannot be in the future",
			domain.FieldError{Field: "spentOn", Message: "cannot be in the future"})
	}
	earliest := today.AddDate(0, 0, -MaxExpenseBackdateDays)
	if spentOn.Before(earliest) {
		return nil, "", time.Time{}, "", "", domain.NewValidation("spentOn cannot be older than 90 days",
			domain.FieldError{Field: "spentOn", Message: "cannot be older than 90 days"})
	}

	paidFrom := in.PaidFrom
	if paidFrom == "" {
		paidFrom = domain.PaidFromExternal
	}
	if !paidFrom.Valid() {
		return nil, "", time.Time{}, "", "", domain.NewValidation("invalid paidFrom value",
			domain.FieldError{Field: "paidFrom", Message: "must be cash, qris, transfer, or external"})
	}

	catName := "Lainnya"
	var catID *uuid.UUID
	if in.CategoryID != nil && *in.CategoryID != uuid.Nil() {
		cat, err := s.repos.ExpenseCategory.Get(ctx, storeID, *in.CategoryID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, "", time.Time{}, "", "", domain.NewValidation("expense category not found",
					domain.FieldError{Field: "categoryId", Message: "not found"})
			}
			return nil, "", time.Time{}, "", "", err
		}
		id := cat.ID
		catID = &id
		catName = cat.Name
	}

	return catID, catName, spentOn, paidFrom, desc, nil
}
