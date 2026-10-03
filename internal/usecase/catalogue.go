package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// CatalogueUsecase covers categories and units (§9.4).
type CatalogueUsecase interface {
	ListCategories(ctx context.Context, actor domain.Actor, f domain.CategoryFilter) (domain.Page[domain.Category], error)
	CreateCategory(ctx context.Context, actor domain.Actor, name string) (domain.Category, error)
	UpdateCategory(ctx context.Context, actor domain.Actor, id uuid.UUID, name string) (domain.Category, error)
	DeleteCategory(ctx context.Context, actor domain.Actor, id uuid.UUID) error

	ListUnits(ctx context.Context, actor domain.Actor, f domain.UnitFilter) (domain.Page[domain.Unit], error)
	CreateUnit(ctx context.Context, actor domain.Actor, name string) (domain.Unit, error)
	UpdateUnit(ctx context.Context, actor domain.Actor, id uuid.UUID, name string) (domain.Unit, error)
	DeleteUnit(ctx context.Context, actor domain.Actor, id uuid.UUID) error

	ListExpenseCategories(ctx context.Context, actor domain.Actor) ([]domain.ExpenseCategory, error)
}

type catalogueService struct {
	repos repository.Repository
}

func NewCatalogueService(repos repository.Repository) *catalogueService {
	return &catalogueService{repos: repos}
}

func (s *catalogueService) ListCategories(ctx context.Context, actor domain.Actor, f domain.CategoryFilter) (domain.Page[domain.Category], error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Page[domain.Category]{}, err
	}
	return s.repos.Category.List(ctx, actor.StoreID, f)
}

func (s *catalogueService) CreateCategory(ctx context.Context, actor domain.Actor, name string) (domain.Category, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Category{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.Category{}, domain.ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Category{}, domain.NewValidation("category name is required",
			domain.FieldError{Field: "name", Message: "is required"})
	}

	slug, err := UniqueSlug(Slugify(name), func(candidate string) (bool, error) {
		_, err := s.repos.Category.GetBySlug(ctx, actor.StoreID, candidate)
		if errors.Is(err, domain.ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return true, nil
	})
	if err != nil {
		return domain.Category{}, err
	}

	created, err := s.repos.Category.Create(ctx, domain.Category{
		ID:      uuid.Must(uuid.NewV7()),
		StoreID: actor.StoreID,
		Name:    name,
		Slug:    slug,
	})
	if err != nil {
		return domain.Category{}, err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "category.create", EntityType: "category", EntityID: &created.ID,
		After: jsonRaw(map[string]any{"name": created.Name, "slug": created.Slug}),
	})
	return created, nil
}

func (s *catalogueService) UpdateCategory(ctx context.Context, actor domain.Actor, id uuid.UUID, name string) (domain.Category, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Category{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.Category{}, domain.ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Category{}, domain.NewValidation("category name is required",
			domain.FieldError{Field: "name", Message: "is required"})
	}
	before, err := s.repos.Category.Get(ctx, actor.StoreID, id)
	if err != nil {
		return domain.Category{}, err
	}
	updated, err := s.repos.Category.Update(ctx, actor.StoreID, id, name)
	if err != nil {
		return domain.Category{}, err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "category.update", EntityType: "category", EntityID: &id,
		Before: jsonRaw(map[string]any{"name": before.Name}),
		After:  jsonRaw(map[string]any{"name": updated.Name}),
	})
	return updated, nil
}

// DeleteCategory is a SOFT delete that publishes a tombstone, and it refuses while
// products still reference the category (§9.4).
func (s *catalogueService) DeleteCategory(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.ErrForbidden
	}
	if _, err := s.repos.Category.Get(ctx, actor.StoreID, id); err != nil {
		return err
	}
	count, err := s.repos.Category.CountProductsIn(ctx, actor.StoreID, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return &domain.StateConflictError{
			Message: "kategori masih dipakai produk",
			Current: "in_use",
		}
	}
	if _, err := s.repos.Category.SoftDelete(ctx, actor.StoreID, id); err != nil {
		return err
	}
	return audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "category.delete", EntityType: "category", EntityID: &id,
	})
}

func (s *catalogueService) ListUnits(ctx context.Context, actor domain.Actor, f domain.UnitFilter) (domain.Page[domain.Unit], error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Page[domain.Unit]{}, err
	}
	return s.repos.Unit.List(ctx, actor.StoreID, f)
}

func (s *catalogueService) CreateUnit(ctx context.Context, actor domain.Actor, name string) (domain.Unit, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Unit{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.Unit{}, domain.ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Unit{}, domain.NewValidation("unit name is required",
			domain.FieldError{Field: "name", Message: "is required"})
	}
	// Unit names are unique case-insensitively and need no slug: the index is on
	// lower(name) (§5.4).
	existing, err := s.repos.Unit.GetByName(ctx, actor.StoreID, name)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.Unit{}, err
	}

	created, err := s.repos.Unit.Create(ctx, domain.Unit{
		ID:      uuid.Must(uuid.NewV7()),
		StoreID: actor.StoreID,
		Name:    name,
	})
	if err != nil {
		return domain.Unit{}, err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "unit.create", EntityType: "unit", EntityID: &created.ID,
		After: jsonRaw(map[string]any{"name": created.Name}),
	})
	return created, nil
}

func (s *catalogueService) UpdateUnit(ctx context.Context, actor domain.Actor, id uuid.UUID, name string) (domain.Unit, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Unit{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.Unit{}, domain.ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Unit{}, domain.NewValidation("unit name is required",
			domain.FieldError{Field: "name", Message: "is required"})
	}
	before, err := s.repos.Unit.Get(ctx, actor.StoreID, id)
	if err != nil {
		return domain.Unit{}, err
	}
	updated, err := s.repos.Unit.Update(ctx, actor.StoreID, id, name)
	if err != nil {
		return domain.Unit{}, err
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "unit.update", EntityType: "unit", EntityID: &id,
		Before: jsonRaw(map[string]any{"name": before.Name}),
		After:  jsonRaw(map[string]any{"name": updated.Name}),
	})
	return updated, nil
}

func (s *catalogueService) DeleteUnit(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return domain.ErrForbidden
	}
	if _, err := s.repos.Unit.Get(ctx, actor.StoreID, id); err != nil {
		return err
	}
	count, err := s.repos.Unit.CountProductsIn(ctx, actor.StoreID, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return &domain.StateConflictError{Message: "satuan masih dipakai produk", Current: "in_use"}
	}
	if _, err := s.repos.Unit.SoftDelete(ctx, actor.StoreID, id); err != nil {
		return err
	}
	return audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "unit.delete", EntityType: "unit", EntityID: &id,
	})
}

func (s *catalogueService) ListExpenseCategories(ctx context.Context, actor domain.Actor) ([]domain.ExpenseCategory, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return nil, err
	}
	return s.repos.ExpenseCategory.List(ctx, actor.StoreID)
}
