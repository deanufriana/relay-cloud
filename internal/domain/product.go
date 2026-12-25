package domain

import (
	"time"
	"uuid"
)

// Product is a catalogue item (§5.4). Stock is a cached projection of
// SUM(stock_movements.qty_delta) and may go negative after offline oversell (§5.5).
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

	// List responses only (computed in SQL).
	IsLowStock   bool
	CategoryName string
	CategorySlug string
	UnitName     string
}

// LowStock matches §6.3 for bare Product values without list-query context.
func (p Product) LowStock() bool { return p.IsActive && p.Stock < p.MinStock }

// ProductFilter (§9.5).
type ProductFilter struct {
	Search     *string
	CategoryID *uuid.UUID
	IsActive   *bool
	LowStock   *bool
	Sort       string
	Page       int
	PerPage    int
}

// ProductSortAllowList restricts sort parameters (§8.4).
var ProductSortAllowList = map[string]bool{
	"name": true, "-name": true,
	"code": true, "-code": true,
	"stock": true, "-stock": true,
	"sellPrice": true, "-sellPrice": true,
	"createdAt": true, "-createdAt": true,
}

// ProductPatch omits Stock on purpose: §5.5 allows only StockRepo.ApplyStockChange to write it.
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

// CategoryClear distinguishes omitting a field from setting it to NULL.
type CategoryClear struct {
	Category bool // true when CategoryID should be applied, including as NULL
	Unit     bool
}

// MovementType (§5.4).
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

func (m MovementType) Valid() bool {
	switch m {
	case MovementSale, MovementSaleReturn, MovementPurchase,
		MovementAdjustment, MovementOpname, MovementInitial, MovementVoidRestore:
		return true
	}
	return false
}

// StockMovement is an append-only, commutative ledger row (§5.4).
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

type MovementMode string

const (
	// MovementOnline rejects oversells with ErrInsufficientStock (§5.5.1).
	MovementOnline MovementMode = "online"
	// MovementOfflineSync allows negative stock to preserve offline sales (§7.7).
	MovementOfflineSync MovementMode = "offline_sync"
)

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

// StockAdjustInput (§9.5) requires exactly one of TargetQty or Delta.
type StockAdjustInput struct {
	Type      MovementType
	TargetQty *int
	Delta     *int
	Note      string
}

type NewProductInput struct {
	ID           *uuid.UUID // optional client UUIDv7 for offline sync (§7.2)
	Code         *string
	Barcode      string
	Name         string
	CategoryID   *uuid.UUID
	UnitID       *uuid.UUID
	BuyPrice     int64
	SellPrice    int64
	MinStock     int
	IsActive     *bool
	ImageURL     string
	Description  string
	OpeningStock int // recorded as an initial stock movement (§10.2)
}

type InventorySummary struct {
	TotalItems         int
	TotalUnits         int64
	TotalValueAtCost   int64
	TotalValueAtRetail int64
}

type GlobalProduct struct {
	Barcode   string
	Name      string
	Code      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
