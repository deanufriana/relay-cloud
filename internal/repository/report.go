package repository

import (
	"context"
	"time"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// ReportRepo is the read-only reporting surface (§9.10, BR-007).
// `from` and `to` are inclusive business dates in the store timezone.
type ReportRepo interface {
	// SalesTotals excludes voided sales.
	SalesTotals(ctx context.Context, storeID uuid.UUID, from, to time.Time) (domain.ProfitInput, error)
	RefundTotals(ctx context.Context, storeID uuid.UUID, from, to time.Time) (RefundTotals, error)
	ExpenseTotals(ctx context.Context, storeID uuid.UUID, from, to time.Time) (OpexTotals, error)

	// Trend returns days that have data only; the usecase gap-fills.
	Trend(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]domain.TrendPoint, error)
	ExpenseTrend(ctx context.Context, storeID uuid.UUID, from, to time.Time) (map[string]int64, error)

	PaymentBreakdown(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]PaymentSlice, error)
	ExpenseBreakdown(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]ExpenseSlice, error)
	TopProducts(ctx context.Context, storeID uuid.UUID, from, to time.Time, limit int) ([]ProductSlice, error)
	CashierPerformance(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]CashierSlice, error)
	InventoryValueByCategory(ctx context.Context, storeID uuid.UUID) ([]InventoryValueSlice, error)
	// InventoryAlerts returns disjoint buckets: oversold, out_of_stock, low_stock.
	InventoryAlerts(ctx context.Context, storeID uuid.UUID) ([]AlertProduct, error)

	MultiStoreTotals(ctx context.Context, storeIDs []uuid.UUID, from, to time.Time) ([]StoreSlice, error)
	MultiStoreTrend(ctx context.Context, storeIDs []uuid.UUID, from, to time.Time) ([]StoreTrendPoint, error)

	DevicePerformance(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]DeviceSlice, error)
	DailySalesTotal(ctx context.Context, storeID uuid.UUID, day time.Time) (DayTotal, error)
}

type RefundTotals struct {
	Amount int64
	Tax    int64
	COGS   int64
	Qty    int64
	Count  int64
}

type OpexTotals struct {
	Amount int64
	Count  int64
}

// PaymentSlice keeps amount and count separate (BR-007.5).
type PaymentSlice struct {
	Method           string
	Amount           int64
	TransactionCount int64
	DiscountTotal    int64
	TaxTotal         int64
}

type ExpenseSlice struct {
	CategoryName string
	Amount       int64
	Count        int64
}

type ProductSlice struct {
	Code        string
	Name        string
	QtySold     int64
	Revenue     int64
	COGS        int64
	QtyRefunded int64
}

type CashierSlice struct {
	UserID           uuid.UUID
	Name             string
	TransactionCount int64
	Revenue          int64
	DiscountTotal    int64
	TaxTotal         int64
	ItemsSold        int64
}

type InventoryValueSlice struct {
	CategoryName  string
	ItemCount     int64
	Units         int64
	ValueAtCost   int64
	ValueAtRetail int64
	OversoldCount int64
}

type AlertProduct struct {
	domain.Product
	CategoryName string
	UnitName     string
	AlertKind    string // "oversold" | "out_of_stock" | "low_stock"
}

// StoreSlice includes TaxTotal so multi-store gross profit excludes tax like single-store reports.
type StoreSlice struct {
	StoreID          uuid.UUID
	StoreName        string
	Revenue          int64
	TaxTotal         int64
	TransactionCount int64
	ItemsSold        int64
	COGS             int64
}

type StoreTrendPoint struct {
	StoreID          uuid.UUID
	StoreName        string
	BusinessDate     time.Time
	Revenue          int64
	TransactionCount int64
}

type DeviceSlice struct {
	DeviceID         *uuid.UUID // nil if device was deleted
	DeviceName       string
	Platform         string
	TransactionCount int64
	Revenue          int64
	LastBusinessDate time.Time
}

type DayTotal struct {
	Revenue          int64
	TransactionCount int64
	ItemsSold        int64
}
