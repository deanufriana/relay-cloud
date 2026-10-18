package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// ReportRepo is the read-only reporting surface (§9.10, BR-007).
//
// Every method is store-scoped and takes the range explicitly, because a report that guessed its
// own window would answer a different question each time it was called. `from` and `to` are
// inclusive business dates in the store's own timezone.
type ReportRepo interface {
	// SalesTotals is the one pass behind every period figure: revenue, tax, discount, count,
	// items and COGS. Voided sales are excluded by the query.
	SalesTotals(ctx context.Context, storeID uuid.UUID, from, to time.Time) (domain.ProfitInput, error)
	// RefundTotals and ExpenseTotals complete the same period. Refunds post to their own
	// business date, so they are netted where the money came back.
	RefundTotals(ctx context.Context, storeID uuid.UUID, from, to time.Time) (RefundTotals, error)
	ExpenseTotals(ctx context.Context, storeID uuid.UUID, from, to time.Time) (OpexTotals, error)

	// Trend is the per-day rows that HAVE data. The usecase gap-fills, so a caller that wants
	// a complete timeline must go through the usecase rather than reading this directly.
	Trend(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]domain.TrendPoint, error)
	ExpenseTrend(ctx context.Context, storeID uuid.UUID, from, to time.Time) (map[string]int64, error)

	PaymentBreakdown(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]PaymentSlice, error)
	ExpenseBreakdown(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]ExpenseSlice, error)
	TopProducts(ctx context.Context, storeID uuid.UUID, from, to time.Time, limit int) ([]ProductSlice, error)
	CashierPerformance(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]CashierSlice, error)
	InventoryValueByCategory(ctx context.Context, storeID uuid.UUID) ([]InventoryValueSlice, error)
	// InventoryAlerts returns the three alert families together with their severity bucket,
	// still disjoint: an oversold product is not also reported as low stock.
	InventoryAlerts(ctx context.Context, storeID uuid.UUID) ([]AlertProduct, error)

	// MultiStoreTotals aggregates across the store ids the usecase has already authorized.
	// MultiStoreTrend returns per-day rows per store.
	MultiStoreTotals(ctx context.Context, storeIDs []uuid.UUID, from, to time.Time) ([]StoreSlice, error)
	MultiStoreTrend(ctx context.Context, storeIDs []uuid.UUID, from, to time.Time) ([]StoreTrendPoint, error)

	// DevicePerformance groups the period by terminal.
	DevicePerformance(ctx context.Context, storeID uuid.UUID, from, to time.Time) ([]DeviceSlice, error)
	// DailySalesTotal is one business day, for the dashboard's today card.
	DailySalesTotal(ctx context.Context, storeID uuid.UUID, day time.Time) (DayTotal, error)
}

// RefundTotals is the refund side of a period.
type RefundTotals struct {
	Amount int64
	Tax    int64
	COGS   int64
	Qty    int64
	Count  int64
}

// OpexTotals is the expense side of a period.
type OpexTotals struct {
	Amount int64
	Count  int64
}

// PaymentSlice is one payment method. Amount and count are separate on purpose: combining them
// into one number would answer neither question (BR-007.5).
type PaymentSlice struct {
	Method           string
	Amount           int64
	TransactionCount int64
	DiscountTotal    int64
	TaxTotal         int64
}

// ExpenseSlice is one expense category for the period.
type ExpenseSlice struct {
	CategoryName string
	Amount       int64
	Count        int64
}

// ProductSlice is one product's period performance, grouped on the sale-time snapshot.
type ProductSlice struct {
	Code        string
	Name        string
	QtySold     int64
	Revenue     int64
	COGS        int64
	QtyRefunded int64
}

// CashierSlice is one cashier's period performance. The name is the snapshot at sale time.
type CashierSlice struct {
	UserID           uuid.UUID
	Name             string
	TransactionCount int64
	Revenue          int64
	DiscountTotal    int64
	TaxTotal         int64
	ItemsSold        int64
}

// InventoryValueSlice is one category's stock value.
type InventoryValueSlice struct {
	CategoryName  string
	ItemCount     int64
	Units         int64
	ValueAtCost   int64
	ValueAtRetail int64
	OversoldCount int64
}

// AlertProduct is one product in one of the three alert families.
type AlertProduct struct {
	domain.Product
	CategoryName string
	UnitName     string
	// AlertKind is oversold, out_of_stock or low_stock. The buckets are disjoint: an oversold
	// product is reported as oversold, not as "low stock but negative".
	AlertKind string
}

// StoreSlice is one store's totals in a multi-store aggregate. TaxTotal is here so the rollup
// computes gross profit with the same formula as the single-store report; a rollup that used
// revenue - cogs would overstate profit by exactly the tax, on the same screen as the report
// that gets it right.
type StoreSlice struct {
	StoreID          uuid.UUID
	StoreName        string
	Revenue          int64
	TaxTotal         int64
	TransactionCount int64
	ItemsSold        int64
	COGS             int64
}

// StoreTrendPoint is one store's one day.
type StoreTrendPoint struct {
	StoreID          uuid.UUID
	StoreName        string
	BusinessDate     time.Time
	Revenue          int64
	TransactionCount int64
}

// DeviceSlice is one terminal's period performance. DeviceID is nil for a sale posted by a
// terminal that has since been deleted, and those are reported rather than dropped.
type DeviceSlice struct {
	DeviceID         *uuid.UUID
	DeviceName       string
	Platform         string
	TransactionCount int64
	Revenue          int64
	LastBusinessDate time.Time
}

// DayTotal is one business day's sales.
type DayTotal struct {
	Revenue          int64
	TransactionCount int64
	ItemsSold        int64
}
