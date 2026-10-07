package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// ProductUsecase covers §9.5 apart from stock movement, which lives on StockUsecase.
type ProductUsecase interface {
	List(ctx context.Context, actor domain.Actor, f domain.ProductFilter) (domain.Page[domain.Product], error)
	Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Product, error)
	Create(ctx context.Context, actor domain.Actor, in domain.NewProductInput) (domain.Product, error)
	Update(ctx context.Context, actor domain.Actor, id uuid.UUID, in domain.ProductPatch) (domain.Product, error)
	Delete(ctx context.Context, actor domain.Actor, id uuid.UUID) (bool, error)
	LowStock(ctx context.Context, actor domain.Actor, limit int) ([]domain.Product, error)
	Export(ctx context.Context, actor domain.Actor, f domain.ProductFilter) ([]domain.Product, error)
	// ExportBytes serialises the export (§10.1) and returns the body plus its content type.
	ExportBytes(ctx context.Context, actor domain.Actor, f domain.ProductFilter, format ExportFormat) ([]byte, string, error)
	// ImportProducts validates the whole file, then inserts the valid rows in one
	// transaction, returning a per-row report (§10.2).
	ImportProducts(ctx context.Context, actor domain.Actor, data []byte, fileName string) (ImportReport, error)
	// LookupGlobal looks up a product by barcode in the shared global catalog.
	LookupGlobal(ctx context.Context, actor domain.Actor, barcode string) (domain.GlobalProduct, error)
}

type productService struct {
	repos repository.Repository
	txm   repository.TxManager
}

func NewProductService(repos repository.Repository, txm repository.TxManager) *productService {
	return &productService{repos: repos, txm: txm}
}

func (s *productService) List(ctx context.Context, actor domain.Actor, f domain.ProductFilter) (domain.Page[domain.Product], error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Page[domain.Product]{}, err
	}
	return s.repos.Product.List(ctx, actor.StoreID, f)
}

func (s *productService) Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Product, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Product{}, err
	}
	return s.repos.Product.Get(ctx, actor.StoreID, id)
}

// Create provisions a product.
//
// Two §6.3 rules shape the code column:
//
//   - When the client omits `code`, the server generates BRG-%03d and RETRIES on a unique
//     violation up to 5 times. Two cashiers creating a product at the same moment both
//     compute count+1; without the retry one of them gets a spurious 409 for something they
//     never asked for.
//   - When the client supplies `code`, a collision is a genuine 409 the user must see,
//     because they chose that code.
//
// Opening stock is written as an `initial` ledger row rather than a bare column update, so
// the stock invariant holds from the very first row.
func (s *productService) Create(ctx context.Context, actor domain.Actor, in domain.NewProductInput) (domain.Product, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Product{}, err
	}
	if !actor.Role.AtLeast(domain.RoleKasir) && !actor.IsSuperAdmin {
		return domain.Product{}, domain.ErrForbidden
	}

	if err := validateProductInput(in); err != nil {
		return domain.Product{}, err
	}
	if err := s.checkCategoryAndUnit(ctx, actor.StoreID, in.CategoryID, in.UnitID); err != nil {
		return domain.Product{}, err
	}

	id := uuid.Must(uuid.NewV7())
	if in.ID != nil {
		id = *in.ID
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}

	// The retry has to span its own transaction so a unique violation does not poison it.
	const maxAttempts = 5
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		code := ""
		if in.Code != nil && *in.Code != "" {
			code = NormaliseCode(*in.Code)
		} else {
			count, err := s.repos.Product.Count(ctx, actor.StoreID)
			if err != nil {
				return domain.Product{}, err
			}
			// Each attempt advances the guess, which is what makes the retry converge when
			// the other writer's row committed between our count and our insert.
			code = FormatGeneratedCode(count + 1 + int64(attempt))
		}

		product := domain.Product{
			ID:          id,
			StoreID:     actor.StoreID,
			Code:        code,
			Barcode:     strings.TrimSpace(in.Barcode),
			Name:        strings.TrimSpace(in.Name),
			CategoryID:  in.CategoryID,
			UnitID:      in.UnitID,
			BuyPrice:    in.BuyPrice,
			SellPrice:   in.SellPrice,
			Stock:       0,
			MinStock:    in.MinStock,
			IsActive:    isActive,
			ImageURL:    in.ImageURL,
			Description: in.Description,
		}

		created, err := s.createWithStock(ctx, actor, product, in.OpeningStock)
		if err == nil {
			if created.Barcode != "" {
				_ = s.repos.Product.UpsertGlobal(ctx, domain.GlobalProduct{
					Barcode: created.Barcode,
					Name:    created.Name,
					Code:    created.Code,
				})
			}
			_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
				ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
				Action: "product.create", EntityType: "product", EntityID: &created.ID,
				After: jsonRaw(map[string]any{
					"code": created.Code, "name": created.Name,
					"sellPrice": created.SellPrice, "openingStock": in.OpeningStock,
				}),
			})
			return created, nil
		}

		// A client-chosen code is never retried: the collision is real and the user must
		// pick a different code.
		if in.Code != nil && *in.Code != "" {
			return domain.Product{}, err
		}
		if !errors.Is(err, domain.ErrDuplicate) {
			return domain.Product{}, err
		}
		lastErr = err
	}
	return domain.Product{}, lastErr
}

// createWithStock inserts the product and its opening movement in one transaction.
func (s *productService) createWithStock(
	ctx context.Context, actor domain.Actor, p domain.Product, openingStock int,
) (domain.Product, error) {
	var created domain.Product
	err := s.txm.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		out, err := repos.Product.Create(ctx, p)
		if err != nil {
			return err
		}
		created = out

		if openingStock > 0 {
			if _, err := repos.Stock.ApplyStockChange(ctx, domain.Movement{
				ID:        uuid.Must(uuid.NewV7()),
				StoreID:   actor.StoreID,
				ProductID: p.ID,
				Type:      domain.MovementInitial,
				QtyDelta:  openingStock,
				RefType:   "manual",
				Note:      "opening stock",
				CreatedBy: &actor.UserID,
				Mode:      domain.MovementOnline,
			}); err != nil {
				return err
			}
			// Re-read so the response carries the post-movement stock.
			out, err = repos.Product.Get(ctx, actor.StoreID, p.ID)
			if err != nil {
				return err
			}
			created = out
		}
		return nil
	})
	if err != nil {
		return domain.Product{}, err
	}
	return created, nil
}

func (s *productService) Update(ctx context.Context, actor domain.Actor, id uuid.UUID, in domain.ProductPatch) (domain.Product, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Product{}, err
	}
	if !actor.Role.AtLeast(domain.RoleKasir) && !actor.IsSuperAdmin {
		return domain.Product{}, domain.ErrForbidden
	}
	before, err := s.repos.Product.Get(ctx, actor.StoreID, id)
	if err != nil {
		return domain.Product{}, err
	}
	if in.Code != nil {
		normalised := NormaliseCode(*in.Code)
		in.Code = &normalised
	}
	if in.BuyPrice != nil && *in.BuyPrice < 0 {
		return domain.Product{}, domain.NewValidation("buy price must not be negative",
			domain.FieldError{Field: "buyPrice", Message: "must be >= 0"})
	}
	if in.SellPrice != nil && *in.SellPrice < 0 {
		return domain.Product{}, domain.NewValidation("sell price must not be negative",
			domain.FieldError{Field: "sellPrice", Message: "must be >= 0"})
	}
	if in.MinStock != nil && *in.MinStock < 0 {
		return domain.Product{}, domain.NewValidation("minimum stock must not be negative",
			domain.FieldError{Field: "minStock", Message: "must be >= 0"})
	}
	if in.ClearFields.Category || in.ClearFields.Unit {
		if err := s.checkCategoryAndUnit(ctx, actor.StoreID, in.CategoryID, in.UnitID); err != nil {
			return domain.Product{}, err
		}
	}

	updated, err := s.repos.Product.Update(ctx, actor.StoreID, id, in)
	if err != nil {
		return domain.Product{}, err
	}
	if updated.Barcode != "" {
		_ = s.repos.Product.UpsertGlobal(ctx, domain.GlobalProduct{
			Barcode: updated.Barcode,
			Name:    updated.Name,
			Code:    updated.Code,
		})
	}

	// Price changes get their own audit action because they are the change an owner
	// actually investigates (§5.4).
	action := "product.update"
	if in.SellPrice != nil && *in.SellPrice != before.SellPrice {
		action = "product.price_change"
	}
	after := map[string]any{}
	if in.SellPrice != nil {
		after["sellPrice"] = *in.SellPrice
	}
	if in.BuyPrice != nil {
		after["buyPrice"] = *in.BuyPrice
	}
	if in.MinStock != nil {
		after["minStock"] = *in.MinStock
	}
	if in.IsActive != nil {
		after["isActive"] = *in.IsActive
	}
	if in.Name != nil {
		after["name"] = *in.Name
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: action, EntityType: "product", EntityID: &id,
		Before: jsonRaw(map[string]any{
			"sellPrice": before.SellPrice, "buyPrice": before.BuyPrice,
			"minStock": before.MinStock, "isActive": before.IsActive,
		}),
		After: afterJSON(after),
	})
	return updated, nil
}

// Delete is ALWAYS a soft delete, even when the product appears in transactions, because
// line items carry their own snapshots and historical receipts must survive (§6.3, §12.3).
//
// It returns true so the handler can answer {"softDeleted": true}.
func (s *productService) Delete(ctx context.Context, actor domain.Actor, id uuid.UUID) (bool, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return false, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return false, domain.ErrForbidden
	}
	before, err := s.repos.Product.Get(ctx, actor.StoreID, id)
	if err != nil {
		return false, err
	}
	txnCount, err := s.repos.Product.CountTransactions(ctx, actor.StoreID, id)
	if err != nil {
		return false, err
	}
	if _, err := s.repos.Product.SoftDelete(ctx, actor.StoreID, id); err != nil {
		return false, err
	}
	note := "soft delete"
	if txnCount > 0 {
		// Recorded, not blocked. The PRD is explicit that this must not be a conflict: the
		// snapshots keep history correct.
		note = "soft delete; product appears in transactions; history preserved by snapshots"
	}
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "product.delete", EntityType: "product", EntityID: &id,
		Before: jsonRaw(map[string]any{
			"code": before.Code, "name": before.Name,
			"isActive": before.IsActive, "stock": before.Stock,
		}),
		After: jsonRaw(map[string]any{"softDeleted": true, "note": note, "transactionCount": txnCount}),
	})
	return true, nil
}

func (s *productService) LowStock(ctx context.Context, actor domain.Actor, limit int) ([]domain.Product, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return nil, err
	}
	return s.repos.Product.LowStock(ctx, actor.StoreID, limit)
}

func (s *productService) Export(ctx context.Context, actor domain.Actor, f domain.ProductFilter) ([]domain.Product, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return nil, err
	}
	return s.repos.Product.Export(ctx, actor.StoreID, f)
}

func (s *productService) LookupGlobal(ctx context.Context, actor domain.Actor, barcode string) (domain.GlobalProduct, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.GlobalProduct{}, err
	}
	barcode = strings.TrimSpace(barcode)
	if barcode == "" {
		return domain.GlobalProduct{}, domain.NewValidation("barcode query parameter is required",
			domain.FieldError{Field: "barcode", Message: "cannot be empty"})
	}
	return s.repos.Product.GetGlobalByBarcode(ctx, barcode)
}

// checkCategoryAndUnit rejects ids that do not belong to this store. Without this a
// product could be attached to another tenant's category.
func (s *productService) checkCategoryAndUnit(ctx context.Context, storeID uuid.UUID, categoryID, unitID *uuid.UUID) error {
	if categoryID != nil {
		if _, err := s.repos.Category.Get(ctx, storeID, *categoryID); err != nil {
			return domain.NewValidation("unknown category",
				domain.FieldError{Field: "categoryId", Message: "not found"})
		}
	}
	if unitID != nil {
		if _, err := s.repos.Unit.Get(ctx, storeID, *unitID); err != nil {
			return domain.NewValidation("unknown unit",
				domain.FieldError{Field: "unitId", Message: "not found"})
		}
	}
	return nil
}

func validateProductInput(in domain.NewProductInput) error {
	var fields []domain.FieldError
	if strings.TrimSpace(in.Name) == "" {
		fields = append(fields, domain.FieldError{Field: "name", Message: "is required"})
	}
	if in.SellPrice < 0 {
		fields = append(fields, domain.FieldError{Field: "sellPrice", Message: "must be >= 0"})
	}
	if in.BuyPrice < 0 {
		fields = append(fields, domain.FieldError{Field: "buyPrice", Message: "must be >= 0"})
	}
	if in.BuyPrice > maxMoneyGuard {
		fields = append(fields, domain.FieldError{Field: "buyPrice", Message: "is unrealistically large"})
	}
	if in.SellPrice > maxMoneyGuard {
		fields = append(fields, domain.FieldError{Field: "sellPrice", Message: "is unrealistically large"})
	}
	if in.MinStock < 0 {
		fields = append(fields, domain.FieldError{Field: "minStock", Message: "must be >= 0"})
	}
	if in.OpeningStock < 0 {
		fields = append(fields, domain.FieldError{Field: "openingStock", Message: "must be >= 0"})
	}
	if len(fields) > 0 {
		return domain.NewValidation("invalid product", fields...)
	}
	return nil
}

// maxMoneyGuard rejects absurd prices before they reach the money arithmetic.
const maxMoneyGuard = 9_000_000_000_000

func afterJSON(m map[string]any) []byte { return jsonRaw(m) }
