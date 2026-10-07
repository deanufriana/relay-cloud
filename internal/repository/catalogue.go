package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// CategoryRepo is the full CRUD for categories (§9.4).
type CategoryRepo interface {
	Create(ctx context.Context, c domain.Category) (domain.Category, error)
	Get(ctx context.Context, storeID, id uuid.UUID) (domain.Category, error)
	GetBySlug(ctx context.Context, storeID uuid.UUID, slug string) (domain.Category, error)
	GetByName(ctx context.Context, storeID uuid.UUID, name string) (domain.Category, error)
	List(ctx context.Context, storeID uuid.UUID, f domain.CategoryFilter) (domain.Page[domain.Category], error)
	Update(ctx context.Context, storeID, id uuid.UUID, name string) (domain.Category, error)
	// SoftDelete publishes a tombstone so offline devices learn about the deletion.
	SoftDelete(ctx context.Context, storeID, id uuid.UUID) (domain.Category, error)
	CountProductsIn(ctx context.Context, storeID, categoryID uuid.UUID) (int64, error)
}

// UnitRepo is the full CRUD for units (§9.4).
type UnitRepo interface {
	Create(ctx context.Context, u domain.Unit) (domain.Unit, error)
	Get(ctx context.Context, storeID, id uuid.UUID) (domain.Unit, error)
	GetByName(ctx context.Context, storeID uuid.UUID, name string) (domain.Unit, error)
	List(ctx context.Context, storeID uuid.UUID, f domain.UnitFilter) (domain.Page[domain.Unit], error)
	Update(ctx context.Context, storeID, id uuid.UUID, name string) (domain.Unit, error)
	SoftDelete(ctx context.Context, storeID, id uuid.UUID) (domain.Unit, error)
	CountProductsIn(ctx context.Context, storeID, unitID uuid.UUID) (int64, error)
}

// ExpenseCategoryRepo covers expense categories (§9.8).
type ExpenseCategoryRepo interface {
	Create(ctx context.Context, c domain.ExpenseCategory) (domain.ExpenseCategory, error)
	GetBySlug(ctx context.Context, storeID uuid.UUID, slug string) (domain.ExpenseCategory, error)
	List(ctx context.Context, storeID uuid.UUID) ([]domain.ExpenseCategory, error)
}

// ProductRepo is the catalogue plus stock reads (§9.5).
//
// NOTE the absence of any method that sets stock. §5.5 allows exactly ONE writer of
// products.stock and it lives on StockRepo, so the type system itself prevents a bare
// stock update from creeping in here.
type ProductRepo interface {
	Create(ctx context.Context, p domain.Product) (domain.Product, error)
	Get(ctx context.Context, storeID, id uuid.UUID) (domain.Product, error)
	GetByCode(ctx context.Context, storeID uuid.UUID, code string) (domain.Product, error)
	GetByBarcode(ctx context.Context, storeID uuid.UUID, barcode string) (domain.Product, error)
	Count(ctx context.Context, storeID uuid.UUID) (int64, error)
	List(ctx context.Context, storeID uuid.UUID, f domain.ProductFilter) (domain.Page[domain.Product], error)
	LowStock(ctx context.Context, storeID uuid.UUID, limit int) ([]domain.Product, error)
	Oversold(ctx context.Context, storeID uuid.UUID, limit int) ([]domain.Product, error)
	Update(ctx context.Context, storeID, id uuid.UUID, p domain.ProductPatch) (domain.Product, error)
	SoftDelete(ctx context.Context, storeID, id uuid.UUID) (domain.Product, error)
	CountTransactions(ctx context.Context, storeID, productID uuid.UUID) (int64, error)
	// InventorySummary aggregates stock value for the inventory report (§9.10).
	InventorySummary(ctx context.Context, storeID uuid.UUID) (domain.InventorySummary, error)
	// Export returns the whole filtered set with no pagination, for XLSX/CSV export.
	Export(ctx context.Context, storeID uuid.UUID, f domain.ProductFilter) ([]domain.Product, error)
	// UpsertGlobal inserts or updates the global barcode catalog.
	UpsertGlobal(ctx context.Context, p domain.GlobalProduct) error
	// GetGlobalByBarcode reads from the global catalog by barcode.
	GetGlobalByBarcode(ctx context.Context, barcode string) (domain.GlobalProduct, error)
}


// StockRepo owns the append-only movement ledger and is the ONLY writer of
// products.stock (§5.5).
//
// Every method runs against whichever querier the repository set was built with, so the
// same implementation serves both the pool and an in-flight transaction. That is what lets
// a checkout lock N products and then apply N movements inside ONE transaction without the
// pgx.Tx leaking into this interface, and without a usecase ever importing pgx (§4.1).
type StockRepo interface {
	// Lock takes row locks for the given ids IN ASCENDING ORDER. The ordering is enforced
	// in SQL, not in Go, because that is the only place it is guaranteed (§5.5.3).
	Lock(ctx context.Context, storeID uuid.UUID, ids []uuid.UUID) ([]LockedProduct, error)

	// ApplyStockChange is the single writer of products.stock.
	//
	// Callers MUST have locked the products first, in ascending id order, and MUST NOT hold
	// a lock across an HTTP call or a channel send. It writes the SAME projected value to
	// stock_movements.stock_after and to products.stock, so the ledger and the counter can
	// never disagree.
	//
	// Mode decides what happens when stock would go negative: MovementOnline rejects with
	// ErrInsufficientStock, MovementOfflineSync allows it and flags it (§5.5.1, §7.7).
	ApplyStockChange(ctx context.Context, m domain.Movement) (int, error)

	Insert(ctx context.Context, m domain.StockMovement) (domain.StockMovement, error)
	List(ctx context.Context, storeID, productID uuid.UUID, limit int) ([]domain.StockMovement, error)
	// SumDelta is what the invariant test compares against products.stock (§11.5). The
	// store scope is explicit even though product_id alone would be unique, because a
	// signature without it is exactly the cross-tenant read §11.2 forbids.
	SumDelta(ctx context.Context, storeID, productID uuid.UUID) (int64, error)
	// FindBreaches returns every product whose counter disagrees with its ledger, in one
	// query (§11.5). An empty result is the pass condition.
	FindBreaches(ctx context.Context, storeID uuid.UUID) ([]StockBreach, error)
}

// StockBreach is one product where products.stock != SUM(stock_movements.qty_delta).
type StockBreach struct {
	ProductID uuid.UUID
	Code      string
	Name      string
	Counter   int
	Ledger    int64
}

// LockedProduct is a product row under FOR UPDATE.
type LockedProduct struct {
	ID        uuid.UUID
	Name      string
	Code      string
	Stock     int
	BuyPrice  int64
	SellPrice int64
	IsActive  bool
	Deleted   bool
}

// IdempotencyRepo implements §8.5.1. It is a request-level mechanism and shares no key
// space with the sync op_id mechanism (§8.5.2).
type IdempotencyRepo interface {
	Get(ctx context.Context, storeID uuid.UUID, key, endpoint string) (IdempotencyRecord, error)
	// Create returns ErrDuplicate when another request already stored this key, which is
	// how a lost race reads the winner's response instead of running the work twice.
	Create(ctx context.Context, r IdempotencyRecord) (IdempotencyRecord, error)
	DeleteBefore(ctx context.Context, before time.Time) (int64, error)
	Count(ctx context.Context, storeID uuid.UUID, endpoint string) (int64, error)
}

// IdempotencyRecord is one stored response.
type IdempotencyRecord struct {
	Key          string
	StoreID      uuid.UUID
	Endpoint     string
	RequestHash  string
	StatusCode   int
	ResponseBody []byte
	CreatedAt    time.Time
}
