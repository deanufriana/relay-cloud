package domain

import (
	"time"

	"github.com/google/uuid"
)

// Product is a catalogue item (§5.4).
//
// Stock is a CACHED PROJECTION of SUM(stock_movements.qty_delta) and may be negative after
// an offline oversell; that is deliberate, because the alternative (clamping) breaks the
// ledger equality the invariant test asserts (§5.5).
type Product struct {
	ID          uuid.UUID
	StoreID     uuid.UUID
	Code        string
	Barcode     string
	Name        string
	CategoryID  *uuid.UUID
	UnitID      *uuid.UUID
	BuyPrice    int64
	SellPrice   int64
	Stock       int
	MinStock    int
	IsActive    bool
	ImageURL    string
	Description string
	ServerSeq   int64
	CreatedAt   time.Time
	UpdatedAt   time.Time

	// Present on list responses only: computed in SQL so the client never has to
	// recompute it, and so the filtered index can serve it.
	IsLowStock   bool
	CategoryName string
	CategorySlug string
	UnitName     string
}

// LowStock is the §6.3 definition: below the minimum, active, not deleted. Callers
// working with a bare Product (no list context) can use it as the single source of truth.
func (p Product) LowStock() bool { return p.IsActive && p.Stock < p.MinStock }

// ProductFilter is the offset-paginated product query (§9.5).
type ProductFilter struct {
	Search     *string
	CategoryID *uuid.UUID
	IsActive   *bool
	LowStock   *bool
	Sort       string
	Page       int
	PerPage    int
}

// ProductSortAllowList is the set of sorts §8.4 permits. An unknown value falls back to
// name rather than reaching SQL, so the sort cannot be injected.
var ProductSortAllowList = map[string]bool{
	"name": true, "-name": true,
	"code": true, "-code": true,
	"stock": true, "-stock": true,
	"sellPrice": true, "-sellPrice": true,
	"createdAt": true, "-createdAt": true,
}

// ProductPatch is a partial update. Stock is deliberately ABSENT: §9.5 rejects a `stock`
// field on PATCH and §5.5 allows exactly one writer of that column.
type ProductPatch struct {
	Code        *string
	Barcode     *string
	Name        *string
	CategoryID  *uuid.UUID
	UnitID      *uuid.UUID
	ClearFields CategoryClear
	BuyPrice    *int64
	SellPrice   *int64
	MinStock    *int
	IsActive    *bool
	ImageURL    *string
	Description *string
}

// CategoryClear distinguishes "leave the category alone" from "set it to null", because a
// plain *uuid.UUID cannot express the difference.
type CategoryClear struct {
	Category bool // true when CategoryID should be applied, including as NULL
	Unit     bool
}

// MovementType is the stock ledger's type column (§5.4).
type MovementType string

const (
	MovementSale        MovementType = "sale"
	MovementSaleReturn  MovementType = "sale_return"
	MovementPurchase    MovementType = "purchase"
	MovementAdjustment  MovementType = "adjustment"
	MovementOpname      MovementType = "opname"
	MovementInitial     MovementType = "initial"
	MovementVoidRestore MovementType = "void_restore"
)

// ValidMovementType mirrors the CHECK constraint.
func (m MovementType) Valid() bool {
	switch m {
	case MovementSale, MovementSaleReturn, MovementPurchase,
		MovementAdjustment, MovementOpname, MovementInitial, MovementVoidRestore:
		return true
	}
	return false
}

// StockMovement is one append-only ledger row. The ledger is COMMUTATIVE, which is
// exactly what makes out-of-order offline sync safe (§5.4).
type StockMovement struct {
	ID              uuid.UUID
	StoreID         uuid.UUID
	ProductID       uuid.UUID
	Type            MovementType
	QtyDelta        int
	StockAfter      int
	RefType         string
	RefID           *uuid.UUID
	Note            string
	CreatedBy       *uuid.UUID
	DeviceID        *uuid.UUID
	ClientCreatedAt *time.Time
	CreatedAt       time.Time
	ServerSeq       int64
}

// MovementMode decides what happens when stock would go negative.
type MovementMode string

const (
	// MovementOnline REJECTS an oversell with ErrInsufficientStock: the server has live
	// stock, so there is no reason to accept an impossible sale (§5.5.1).
	MovementOnline MovementMode = "online"
	// MovementOfflineSync ALLOWS negative stock and flags it. The sale already happened
	// and money changed hands; rejecting it would lose a real transaction. The ledger
	// stays in exact parity with the counter, which is what makes the oversell
	// recoverable rather than merely detectable (§7.7).
	MovementOfflineSync MovementMode = "offline_sync"
)

// Movement is one request to change stock.
type Movement struct {
	ID              uuid.UUID
	StoreID         uuid.UUID
	ProductID       uuid.UUID
	Type            MovementType
	QtyDelta        int
	RefType         string
	RefID           *uuid.UUID
	Note            string
	CreatedBy       *uuid.UUID
	DeviceID        *uuid.UUID
	ClientCreatedAt *time.Time
	Mode            MovementMode
	// OversellNote is appended when an offline movement drives stock negative.
	OversellNote bool
}

// StockAdjustInput is POST /products/:id/stock-adjust (§9.5). Exactly one of TargetQty or
// Delta must be supplied.
type StockAdjustInput struct {
	Type      MovementType
	TargetQty *int
	Delta     *int
	Note      string
}

// NewProductInput is POST /products (§9.5).
type NewProductInput struct {
	// ID may be supplied by the client as a UUIDv7 so an offline terminal can create a
	// product and have the id already be the sync key (§7.2).
	ID          *uuid.UUID
	Code        *string
	Barcode     string
	Name        string
	CategoryID  *uuid.UUID
	UnitID      *uuid.UUID
	BuyPrice    int64
	SellPrice   int64
	MinStock    int
	IsActive    *bool
	ImageURL    string
	Description string
	// OpeningStock writes an `initial` movement rather than setting the column directly,
	// so a new product starts from a ledger row (§10.2).
	OpeningStock int
}

// InventorySummary is the aggregate behind GET /reports/inventory-value (§9.10).
type InventorySummary struct {
	TotalItems         int
	TotalUnits         int64
	TotalValueAtCost   int64
	TotalValueAtRetail int64
}

// GlobalProduct represents a shared catalog product by barcode across stores.
type GlobalProduct struct {
	Barcode   string
	Name      string
	Code      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

