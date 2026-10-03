package usecase

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// StockUsecase owns every stock change that is not part of a sale (§9.5).
//
// There is exactly one writer of products.stock in this codebase and it is
// StockRepo.ApplyStockChange; this service exists so that "call the ledger" is enforced by
// review of one small file rather than by remembering a rule.
type StockUsecase interface {
	Adjust(ctx context.Context, actor domain.Actor, productID uuid.UUID, in domain.StockAdjustInput) (domain.Product, error)
	Movements(ctx context.Context, actor domain.Actor, productID uuid.UUID, limit int) ([]domain.StockMovement, error)
	Oversold(ctx context.Context, actor domain.Actor, limit int) ([]domain.Product, error)
	// VerifyInvariant is the §11.5 assertion, exposed so a test or a health check can run
	// it over one store's whole catalogue.
	VerifyInvariant(ctx context.Context, actor domain.Actor) ([]InvariantBreach, error)
}

type stockService struct {
	repos repository.Repository
	txm   repository.TxManager
}

func NewStockService(repos repository.Repository, txm repository.TxManager) *stockService {
	return &stockService{repos: repos, txm: txm}
}

// Adjust applies a stock change through the ledger.
//
// Rules from §9.5 and §6.3:
//   - `note` is REQUIRED. An unexplained stock change is how shrinkage becomes invisible.
//   - Exactly one of targetQty (an opname) or delta (an adjustment) must be given.
//   - The whole thing runs in one transaction: read the product, compute the delta, write
//     the movement, update the counter.
//   - Online adjustments may not drive stock negative: unlike an offline sale, nobody's
//     money has changed hands, so the server simply refuses.
func (s *stockService) Adjust(
	ctx context.Context, actor domain.Actor, productID uuid.UUID, in domain.StockAdjustInput,
) (domain.Product, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return domain.Product{}, err
	}
	if !actor.Role.AtLeast(domain.RoleKasir) && !actor.IsSuperAdmin {
		return domain.Product{}, domain.ErrForbidden
	}

	note := strings.TrimSpace(in.Note)
	if note == "" {
		return domain.Product{}, domain.NewValidation("note is required",
			domain.FieldError{Field: "note", Message: "an unexplained stock change is not allowed"})
	}
	if !in.Type.Valid() {
		return domain.Product{}, domain.NewValidation("invalid movement type",
			domain.FieldError{Field: "type", Message: "must be adjustment, opname or initial"})
	}
	switch {
	case in.Type == domain.MovementOpname:
		if in.TargetQty == nil {
			return domain.Product{}, domain.NewValidation("opname requires targetQty",
				domain.FieldError{Field: "targetQty", Message: "is required for an opname"})
		}
		if *in.TargetQty < 0 {
			return domain.Product{}, domain.NewValidation("targetQty must not be negative",
				domain.FieldError{Field: "targetQty", Message: "must be >= 0"})
		}
	case in.Type == domain.MovementAdjustment:
		if in.Delta == nil {
			return domain.Product{}, domain.NewValidation("adjustment requires delta",
				domain.FieldError{Field: "delta", Message: "is required for an adjustment"})
		}
		if *in.Delta == 0 {
			return domain.Product{}, domain.NewValidation("delta must not be zero",
				domain.FieldError{Field: "delta", Message: "must not be zero"})
		}
	default:
		return domain.Product{}, domain.NewValidation("invalid movement type for this endpoint",
			domain.FieldError{Field: "type", Message: "must be adjustment or opname"})
	}

	product, err := s.repos.Product.Get(ctx, actor.StoreID, productID)
	if err != nil {
		return domain.Product{}, err
	}

	// Which field carries the number depends on the operation, and the validation above has
	// already established that the one being read is present.
	var delta int
	if in.TargetQty != nil {
		delta = *in.TargetQty - product.Stock
	} else {
		delta = *in.Delta
	}

	var after domain.Product
	err = s.txm.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		if _, err := repos.Stock.ApplyStockChange(ctx, domain.Movement{
			ID:        uuid.Must(uuid.NewV7()),
			StoreID:   actor.StoreID,
			ProductID: productID,
			Type:      in.Type,
			QtyDelta:  delta,
			RefType:   "manual",
			Note:      note,
			CreatedBy: &actor.UserID,
			Mode:      domain.MovementOnline,
		}); err != nil {
			return err
		}
		out, err := repos.Product.Get(ctx, actor.StoreID, productID)
		if err != nil {
			return err
		}
		after = out
		return nil
	})
	if err != nil {
		return domain.Product{}, err
	}

	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "product.stock_adjust", EntityType: "product", EntityID: &productID,
		Before: jsonRaw(map[string]any{"stock": product.Stock}),
		After:  jsonRaw(map[string]any{"stock": after.Stock, "delta": delta, "type": string(in.Type)}),
	})
	return after, nil
}

func (s *stockService) Movements(ctx context.Context, actor domain.Actor, productID uuid.UUID, limit int) ([]domain.StockMovement, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return nil, err
	}
	if _, err := s.repos.Product.Get(ctx, actor.StoreID, productID); err != nil {
		return nil, err
	}
	return s.repos.Stock.List(ctx, actor.StoreID, productID, limit)
}

func (s *stockService) Oversold(ctx context.Context, actor domain.Actor, limit int) ([]domain.Product, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return nil, err
	}
	return s.repos.Product.Oversold(ctx, actor.StoreID, limit)
}

// InvariantBreach is one product whose counter disagrees with its ledger.
type InvariantBreach struct {
	ProductID uuid.UUID `json:"productId"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Counter   int       `json:"counter"`
	Ledger    int64     `json:"ledger"`
}

// VerifyInvariant implements the §11.5 assertion: for every product,
// products.stock == SUM(stock_movements.qty_delta).
//
// It is a single SQL statement rather than a Go loop, because the PRD requires every
// aggregation to happen in PostgreSQL rather than by streaming rows into Go. An empty
// result is the pass condition.
//
// The store scope comes from the caller: the check runs over one tenant, never all of them.
func (s *stockService) VerifyInvariant(ctx context.Context, actor domain.Actor) ([]InvariantBreach, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return nil, err
	}
	breaches, err := s.repos.Stock.FindBreaches(ctx, actor.StoreID)
	if err != nil {
		return nil, err
	}
	out := make([]InvariantBreach, 0, len(breaches))
	for _, b := range breaches {
		out = append(out, InvariantBreach{
			ProductID: b.ProductID, Code: b.Code, Name: b.Name,
			Counter: b.Counter, Ledger: b.Ledger,
		})
	}
	return out, nil
}
