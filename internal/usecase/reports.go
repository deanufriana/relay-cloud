package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// Reporting (§9.10, PRD-BACKEND-PORTAL-ENABLEMENT BR-007).
//
// This usecase owns the answers, not just the SQL: the date window, the store's timezone, who
// may read a report at all, and the arithmetic. A handler that assembled these numbers itself
// would be one refactor away from a second set of formulas.

const (
	// DefaultTrendDays is the window used when a caller does not choose one. The upper bound is
	// the enum below, not a separate constant: two rules describing the same window can drift.
	DefaultTrendDays = 30
	// MaxTopProducts keeps the export and the screen in agreement.
	MaxTopProducts = 50
	// MaxTrendSpanDays bounds a date-range timeline. The single-store trend is bounded
	// implicitly by its 7/30/90 enum; the multi-store one takes a range, and an unbounded range
	// is an unbounded allocation: GapFill builds one point per day, so a 200-year window is
	// 73,050 objects per request. A year and a day covers any comparison an owner actually
	// makes.
	MaxTrendSpanDays = 366
)

// ReportUsecase is the reporting surface.
type ReportUsecase interface {
	Dashboard(ctx context.Context, actor domain.Actor, in DateRange) (DashboardView, error)
	SalesTrend(ctx context.Context, actor domain.Actor, days int) ([]domain.TrendPoint, error)
	Profit(ctx context.Context, actor domain.Actor, in DateRange) (domain.ProfitReport, error)
	PaymentBreakdown(ctx context.Context, actor domain.Actor, in DateRange) (PaymentBreakdownView, error)
	ExpenseBreakdown(ctx context.Context, actor domain.Actor, in DateRange) (ExpenseBreakdownView, error)
	TopProducts(ctx context.Context, actor domain.Actor, in DateRange, limit int) ([]TopProductRow, error)
	CashierPerformance(ctx context.Context, actor domain.Actor, in DateRange) ([]CashierRow, error)
	InventoryValue(ctx context.Context, actor domain.Actor) (InventoryValueView, error)
	InventoryAlerts(ctx context.Context, actor domain.Actor) (InventoryAlertsView, error)
	MultiStoreDashboard(ctx context.Context, actor domain.Actor, in DateRange) (MultiStoreDashboardView, error)
	MultiStoreTrend(ctx context.Context, actor domain.Actor, in DateRange) (MultiStoreTrendView, error)
	DevicePerformance(ctx context.Context, actor domain.Actor, in DateRange) ([]DeviceRow, error)
}

type reportService struct {
	repos repository.Repository
	now   func() time.Time
}

// NewReportService builds the reporting usecase.
func NewReportService(repos repository.Repository) *reportService {
	return &reportService{repos: repos, now: func() time.Time { return time.Now().UTC() }}
}

var _ ReportUsecase = (*reportService)(nil)

// DateRange is an inclusive range of business days. Empty fields default in the usecase rather
// than the handler, so the CLI and the API get the same window for the same call.
type DateRange struct {
	From string
	To   string
}

// -------------------------------------------------------------------- types

// DashboardView is one call for everything the dashboard screen needs. It is one call on purpose:
// a dashboard that fires six report requests can show six different periods.
type DashboardView struct {
	Date         string         `json:"date"`
	SummaryCards DashboardCards `json:"summaryCards"`
	Period       DateRangeView  `json:"period"`
	Revenue      int64          `json:"revenue"`
	COGS         int64          `json:"cogs"`
	GrossProfit  int64          `json:"grossProfit"`
	Opex         int64          `json:"opex"`
	NetProfit    int64          `json:"netProfit"`
	ItemsSold    int64          `json:"itemsSold"`
	Expenses     int64          `json:"expenses"`
	// These two carry no JSON tag of their own. domain.Transaction has no JSON tags, so
	// encoding one directly would publish Go field names (ID, StoreID, InvoiceNo) and the
	// internal columns that the store-scoped transactions route does not expose either. The
	// handler re-projects them through the same DTOs every other route uses; see
	// dashboardResponse.
	Recent   []domain.Transaction `json:"-"`
	LowStock []domain.Product     `json:"-"`
}

// DashboardCards are the numbers that need a comparison, so they carry one.
type DashboardCards struct {
	TodaySales      int64   `json:"todaySales"`
	TodaySalesCount int64   `json:"todaySalesCount"`
	TodayItemsSold  int64   `json:"todayItemsSold"`
	AvgTransaction  int64   `json:"avgTransaction"`
	SalesTrendPct   float64 `json:"salesTrendPct"`
}

// DateRangeView echoes the window a report answered, so a screen never has to guess it.
type DateRangeView struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// PaymentBreakdownView keeps amount and count apart (BR-007.5).
type PaymentBreakdownView struct {
	Period DateRangeView `json:"period"`
	Total  int64         `json:"total"`
	Data   []PaymentRow  `json:"data"`
}

// PaymentRow is one method's money and its number of sales, separately.
type PaymentRow struct {
	Method           string `json:"method"`
	Amount           int64  `json:"amount"`
	TransactionCount int64  `json:"transactionCount"`
	AvgAmount        int64  `json:"avgAmount"`
	DiscountTotal    int64  `json:"discountTotal"`
	TaxTotal         int64  `json:"taxTotal"`
}

// ExpenseBreakdownView is expenses by category with each category's share of the period.
type ExpenseBreakdownView struct {
	Period DateRangeView `json:"period"`
	Total  int64         `json:"total"`
	Data   []ExpenseRow  `json:"data"`
}

// ExpenseRow is one category. Percentage is of the period total and is computed here rather than
// in SQL so there is one division to keep correct.
type ExpenseRow struct {
	CategoryName string  `json:"categoryName"`
	Amount       int64   `json:"amount"`
	Count        int64   `json:"count"`
	Percentage   float64 `json:"percentage"`
}

// TopProductRow is one product's period performance.
type TopProductRow struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	QtySold     int64  `json:"qtySold"`
	QtyRefunded int64  `json:"qtyRefunded"`
	Revenue     int64  `json:"revenue"`
	COGS        int64  `json:"cogs"`
	GrossProfit int64  `json:"grossProfit"`
}

// CashierRow is one cashier's period performance. It is the transaction snapshot's name, so a
// user renamed since March still appears as they were in March.
type CashierRow struct {
	UserID           uuid.UUID `json:"userId"`
	Name             string    `json:"name"`
	TransactionCount int64     `json:"transactionCount"`
	Revenue          int64     `json:"revenue"`
	ItemsSold        int64     `json:"itemsSold"`
	DiscountTotal    int64     `json:"discountTotal"`
	TaxTotal         int64     `json:"taxTotal"`
}

// InventoryValueView is stock value at cost and at retail, split by category.
type InventoryValueView struct {
	TotalItems         int64                  `json:"totalItems"`
	TotalUnits         int64                  `json:"totalUnits"`
	TotalValueAtCost   int64                  `json:"totalValueAtCost"`
	TotalValueAtRetail int64                  `json:"totalValueAtRetail"`
	OversoldCount      int64                  `json:"oversoldCount"`
	ByCategory         []InventoryCategoryRow `json:"byCategory"`
}

// InventoryCategoryRow is one category's slice of the stock value.
type InventoryCategoryRow struct {
	CategoryName  string `json:"categoryName"`
	ItemCount     int64  `json:"itemCount"`
	Units         int64  `json:"units"`
	ValueAtCost   int64  `json:"valueAtCost"`
	ValueAtRetail int64  `json:"valueAtRetail"`
	OversoldCount int64  `json:"oversoldCount"`
}

// InventoryAlertsView keeps the three families disjoint (BR-007.6). An oversold product is
// reported as oversold; it is not also "low stock, negative".
type InventoryAlertsView struct {
	LowStock   []AlertRow `json:"lowStock"`
	OutOfStock []AlertRow `json:"outOfStock"`
	Oversold   []AlertRow `json:"oversold"`
}

// AlertRow is one alerting product with the bucket it belongs to.
type AlertRow struct {
	ID           uuid.UUID `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	CategoryName string    `json:"categoryName"`
	UnitName     string    `json:"unitName"`
	Stock        int       `json:"stock"`
	MinStock     int       `json:"minStock"`
	BuyPrice     int64     `json:"buyPrice"`
	SellPrice    int64     `json:"sellPrice"`
	AlertKind    string    `json:"alertKind"`
}

// MultiStoreDashboardView aggregates only across shops the caller actively owns.
type MultiStoreDashboardView struct {
	Period     DateRangeView `json:"period"`
	Total      int64         `json:"total"`
	StoreCount int           `json:"storeCount"`
	Stores     []StoreRollup `json:"stores"`
}

// StoreRollup is one shop inside the aggregate.
type StoreRollup struct {
	StoreID          uuid.UUID `json:"storeId"`
	StoreName        string    `json:"storeName"`
	Revenue          int64     `json:"revenue"`
	TaxTotal         int64     `json:"taxTotal"`
	TransactionCount int64     `json:"transactionCount"`
	ItemsSold        int64     `json:"itemsSold"`
	COGS             int64     `json:"cogs"`
	// GrossProfit uses the same formula as /reports/profit: (revenue - tax) - cogs. The tax
	// was collected on the shop's behalf and was never its money.
	GrossProfit int64 `json:"grossProfit"`
}

// MultiStoreTrendView is the aggregate timeline plus the per-store breakdown, because a total
// line tells an owner which day was bad, not which shop made it bad.
type MultiStoreTrendView struct {
	Period     DateRangeView       `json:"period"`
	Timeline   []domain.TrendPoint `json:"timeline"`
	ByStore    []StoreTrendDay     `json:"byStore"`
	StoreNames map[string]string   `json:"-"`
}

// StoreTrendDay is one store on one day.
type StoreTrendDay struct {
	StoreID          uuid.UUID `json:"storeId"`
	StoreName        string    `json:"storeName"`
	Date             string    `json:"date"`
	Revenue          int64     `json:"revenue"`
	TransactionCount int64     `json:"transactionCount"`
}

// DeviceRow is one terminal's period performance. DeviceID is null when the terminal has been
// deleted; the row is still reported, because "sales nobody can attribute" is the thing an owner
// investigating a till needs to see.
type DeviceRow struct {
	DeviceID         *uuid.UUID `json:"deviceId"`
	DeviceName       string     `json:"deviceName"`
	Platform         string     `json:"platform"`
	TransactionCount int64      `json:"transactionCount"`
	Revenue          int64      `json:"revenue"`
	LastBusinessDate string     `json:"lastBusinessDate"`
}

// ------------------------------------------------------------------ queries

// Dashboard answers for the store's business day plus a month of context.
//
// "Today" is resolved in the store's timezone, not the server's: a shop in Bali and a server in
// UTC disagree about what day it is for eight hours a day, and the dashboard would show yesterday
// to half the country.
func (s *reportService) Dashboard(
	ctx context.Context, actor domain.Actor, in DateRange,
) (DashboardView, error) {
	store, err := s.store(ctx, actor)
	if err != nil {
		return DashboardView{}, err
	}
	today := domain.BusinessDateNow(store.Location(), s.now())

	// The window is the trailing 30 business days including today. A dashboard with a period
	// control would be a different screen.
	from := today.AddDate(0, 0, -DefaultTrendDays+1)
	sales, err := s.periodAggregates(ctx, actor.StoreID, from, today)
	if err != nil {
		return DashboardView{}, err
	}
	profit := domain.ComputeProfit(sales, dateArg(from), dateArg(today), s.now())

	dayTotals, err := s.repos.Report.DailySalesTotal(ctx, actor.StoreID, today)
	if err != nil {
		return DashboardView{}, err
	}
	previous, err := s.repos.Report.DailySalesTotal(ctx, actor.StoreID, today.AddDate(0, 0, -1))
	if err != nil {
		return DashboardView{}, err
	}

	recent, err := s.repos.Txn.ListRecent(ctx, actor.StoreID, 10)
	if err != nil {
		return DashboardView{}, err
	}
	low, err := s.repos.Product.LowStock(ctx, actor.StoreID, 10)
	if err != nil {
		return DashboardView{}, err
	}

	view := DashboardView{
		Date:        dateArg(today),
		Period:      DateRangeView{From: dateArg(from), To: dateArg(today)},
		Revenue:     profit.Revenue,
		COGS:        profit.COGS,
		GrossProfit: profit.GrossProfit,
		Opex:        sales.Opex,
		NetProfit:   profit.NetProfit,
		ItemsSold:   sales.ItemsSold,
		Expenses:    sales.Opex,
		Recent:      recent,
		LowStock:    low,
		SummaryCards: DashboardCards{
			TodaySales:      dayTotals.Revenue,
			TodaySalesCount: dayTotals.TransactionCount,
			TodayItemsSold:  dayTotals.ItemsSold,
			AvgTransaction:  profit.AvgTransaction,
			SalesTrendPct:   trendPercent(dayTotals.Revenue, previous.Revenue),
		},
	}
	return view, nil
}

// SalesTrend is a complete timeline: every day in the window, including the days with nothing on
// them (BR-007.4).
func (s *reportService) SalesTrend(
	ctx context.Context, actor domain.Actor, days int,
) ([]domain.TrendPoint, error) {
	store, err := s.store(ctx, actor)
	if err != nil {
		return nil, err
	}
	if days <= 0 {
		days = DefaultTrendDays
	}
	// The enum is the contract: 7, 30 or 90 days, and nothing else. A year-long daily timeline
	// is a table, not a chart.
	if days != 7 && days != 30 && days != 90 {
		return nil, domain.NewValidation("days out of range",
			domain.FieldError{Field: "days", Message: "must be 7, 30 or 90"})
	}

	today := domain.BusinessDateNow(store.Location(), s.now())
	from := today.AddDate(0, 0, -days+1)

	salesDays, err := s.repos.Report.Trend(ctx, actor.StoreID, from, today)
	if err != nil {
		return nil, err
	}
	expenseDays, err := s.repos.Report.ExpenseTrend(ctx, actor.StoreID, from, today)
	if err != nil {
		return nil, err
	}

	byDate := make(map[string]domain.TrendPoint, len(salesDays))
	for _, point := range salesDays {
		byDate[point.Date] = point
	}
	for day, amount := range expenseDays {
		point, ok := byDate[day]
		if !ok {
			point = domain.TrendPoint{Date: day}
			byDate[day] = point
		}
		point.Expense = amount
		byDate[day] = point
	}
	return domain.GapFill(from, today, byDate), nil
}

func (s *reportService) Profit(
	ctx context.Context, actor domain.Actor, in DateRange,
) (domain.ProfitReport, error) {
	if _, err := s.store(ctx, actor); err != nil {
		return domain.ProfitReport{}, err
	}
	from, to, err := s.resolveRange(ctx, actor, in)
	if err != nil {
		return domain.ProfitReport{}, err
	}
	sales, err := s.periodAggregates(ctx, actor.StoreID, from, to)
	if err != nil {
		return domain.ProfitReport{}, err
	}
	return domain.ComputeProfit(sales, dateArg(from), dateArg(to), s.now()), nil
}

func (s *reportService) PaymentBreakdown(
	ctx context.Context, actor domain.Actor, in DateRange,
) (PaymentBreakdownView, error) {
	if _, err := s.store(ctx, actor); err != nil {
		return PaymentBreakdownView{}, err
	}
	from, to, err := s.resolveRange(ctx, actor, in)
	if err != nil {
		return PaymentBreakdownView{}, err
	}
	slices, err := s.repos.Report.PaymentBreakdown(ctx, actor.StoreID, from, to)
	if err != nil {
		return PaymentBreakdownView{}, err
	}
	view := PaymentBreakdownView{Period: DateRangeView{From: dateArg(from), To: dateArg(to)}}
	view.Data = make([]PaymentRow, 0, len(slices))
	for _, slice := range slices {
		row := PaymentRow{
			Method: slice.Method, Amount: slice.Amount,
			TransactionCount: slice.TransactionCount, AvgAmount: avg(slice.Amount, slice.TransactionCount),
			DiscountTotal: slice.DiscountTotal, TaxTotal: slice.TaxTotal,
		}
		view.Total += slice.Amount
		view.Data = append(view.Data, row)
	}
	return view, nil
}

func (s *reportService) ExpenseBreakdown(
	ctx context.Context, actor domain.Actor, in DateRange,
) (ExpenseBreakdownView, error) {
	if _, err := s.store(ctx, actor); err != nil {
		return ExpenseBreakdownView{}, err
	}
	from, to, err := s.resolveRange(ctx, actor, in)
	if err != nil {
		return ExpenseBreakdownView{}, err
	}
	slices, err := s.repos.Report.ExpenseBreakdown(ctx, actor.StoreID, from, to)
	if err != nil {
		return ExpenseBreakdownView{}, err
	}
	view := ExpenseBreakdownView{Period: DateRangeView{From: dateArg(from), To: dateArg(to)}}
	for _, slice := range slices {
		view.Total += slice.Amount
	}
	view.Data = make([]ExpenseRow, 0, len(slices))
	for _, slice := range slices {
		view.Data = append(view.Data, ExpenseRow{
			CategoryName: slice.CategoryName, Amount: slice.Amount, Count: slice.Count,
			Percentage: percentage(slice.Amount, view.Total),
		})
	}
	return view, nil
}

func (s *reportService) TopProducts(
	ctx context.Context, actor domain.Actor, in DateRange, limit int,
) ([]TopProductRow, error) {
	if _, err := s.store(ctx, actor); err != nil {
		return nil, err
	}
	from, to, err := s.resolveRange(ctx, actor, in)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > MaxTopProducts {
		limit = MaxTopProducts
	}
	slices, err := s.repos.Report.TopProducts(ctx, actor.StoreID, from, to, limit)
	if err != nil {
		return nil, err
	}
	out := make([]TopProductRow, 0, len(slices))
	for _, slice := range slices {
		out = append(out, TopProductRow{
			Code: slice.Code, Name: slice.Name, QtySold: slice.QtySold,
			QtyRefunded: slice.QtyRefunded, Revenue: slice.Revenue, COGS: slice.COGS,
			GrossProfit: slice.Revenue - slice.COGS,
		})
	}
	return out, nil
}

// CashierPerformance is owner-and-above only: it ranks people by money taken, which is a
// management question and not a till's.
func (s *reportService) CashierPerformance(
	ctx context.Context, actor domain.Actor, in DateRange,
) ([]CashierRow, error) {
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return nil, domain.ErrForbidden
	}
	if _, err := s.store(ctx, actor); err != nil {
		return nil, err
	}
	from, to, err := s.resolveRange(ctx, actor, in)
	if err != nil {
		return nil, err
	}
	slices, err := s.repos.Report.CashierPerformance(ctx, actor.StoreID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]CashierRow, 0, len(slices))
	for _, slice := range slices {
		out = append(out, CashierRow{
			UserID: slice.UserID, Name: slice.Name,
			TransactionCount: slice.TransactionCount, Revenue: slice.Revenue,
			ItemsSold: slice.ItemsSold, DiscountTotal: slice.DiscountTotal, TaxTotal: slice.TaxTotal,
		})
	}
	return out, nil
}

func (s *reportService) InventoryValue(
	ctx context.Context, actor domain.Actor,
) (InventoryValueView, error) {
	if _, err := s.store(ctx, actor); err != nil {
		return InventoryValueView{}, err
	}
	slices, err := s.repos.Report.InventoryValueByCategory(ctx, actor.StoreID)
	if err != nil {
		return InventoryValueView{}, err
	}
	view := InventoryValueView{ByCategory: make([]InventoryCategoryRow, 0, len(slices))}
	for _, slice := range slices {
		view.TotalItems += slice.ItemCount
		view.TotalUnits += slice.Units
		view.TotalValueAtCost += slice.ValueAtCost
		view.TotalValueAtRetail += slice.ValueAtRetail
		view.OversoldCount += slice.OversoldCount
		view.ByCategory = append(view.ByCategory, InventoryCategoryRow{
			CategoryName: slice.CategoryName, ItemCount: slice.ItemCount, Units: slice.Units,
			ValueAtCost: slice.ValueAtCost, ValueAtRetail: slice.ValueAtRetail,
			OversoldCount: slice.OversoldCount,
		})
	}
	return view, nil
}

// InventoryAlerts splits one query into three buckets rather than filtering three times, so a
// product cannot land in two of them and a caller cannot present it twice.
func (s *reportService) InventoryAlerts(
	ctx context.Context, actor domain.Actor,
) (InventoryAlertsView, error) {
	if _, err := s.store(ctx, actor); err != nil {
		return InventoryAlertsView{}, err
	}
	rows, err := s.repos.Report.InventoryAlerts(ctx, actor.StoreID)
	if err != nil {
		return InventoryAlertsView{}, err
	}
	view := InventoryAlertsView{
		LowStock: []AlertRow{}, OutOfStock: []AlertRow{}, Oversold: []AlertRow{},
	}
	for _, row := range rows {
		alert := AlertRow{
			ID: row.ID, Code: row.Code, Name: row.Name, CategoryName: row.CategoryName,
			UnitName: row.UnitName, Stock: row.Stock, MinStock: row.MinStock,
			BuyPrice: row.BuyPrice, SellPrice: row.SellPrice, AlertKind: row.AlertKind,
		}
		switch row.AlertKind {
		case "oversold":
			view.Oversold = append(view.Oversold, alert)
		case "out_of_stock":
			view.OutOfStock = append(view.OutOfStock, alert)
		default:
			view.LowStock = append(view.LowStock, alert)
		}
	}
	return view, nil
}

// MultiStoreDashboard aggregates across the shops the caller is an ACTIVE OWNER of. Owner, not
// member: a chain's owner sees the chain, a cashier employed at all of them does not get a view
// of every till's takings (BR-007 addendum).
func (s *reportService) MultiStoreDashboard(
	ctx context.Context, actor domain.Actor, in DateRange,
) (MultiStoreDashboardView, error) {
	owned, err := s.ownedStores(ctx, actor)
	if err != nil {
		return MultiStoreDashboardView{}, err
	}
	if len(owned) == 0 {
		return MultiStoreDashboardView{
			Period: DateRangeView{From: in.From, To: in.To}, Stores: []StoreRollup{},
		}, nil
	}
	from, to, err := s.resolveRangeFor(ctx, owned, in)
	if err != nil {
		return MultiStoreDashboardView{}, err
	}
	slices, err := s.repos.Report.MultiStoreTotals(ctx, owned, from, to)
	if err != nil {
		return MultiStoreDashboardView{}, err
	}
	view := MultiStoreDashboardView{
		Period: DateRangeView{From: dateArg(from), To: dateArg(to)},
		// StoreCount is the number the caller may see, not the number that had sales: an owner
		// with two quiet shops still has two shops.
		StoreCount: len(owned),
		Stores:     make([]StoreRollup, 0, len(slices)),
	}
	for _, slice := range slices {
		view.Total += slice.Revenue
		view.Stores = append(view.Stores, StoreRollup{
			StoreID: slice.StoreID, StoreName: slice.StoreName, Revenue: slice.Revenue,
			TaxTotal: slice.TaxTotal, TransactionCount: slice.TransactionCount,
			ItemsSold: slice.ItemsSold, COGS: slice.COGS,
			GrossProfit: (slice.Revenue - slice.TaxTotal) - slice.COGS,
		})
	}
	return view, nil
}

func (s *reportService) MultiStoreTrend(
	ctx context.Context, actor domain.Actor, in DateRange,
) (MultiStoreTrendView, error) {
	owned, err := s.ownedStores(ctx, actor)
	if err != nil {
		return MultiStoreTrendView{}, err
	}
	if len(owned) == 0 {
		return MultiStoreTrendView{Period: DateRangeView{From: in.From, To: in.To}}, nil
	}
	from, to, err := s.resolveRangeFor(ctx, owned, in)
	if err != nil {
		return MultiStoreTrendView{}, err
	}
	if span := int(to.Sub(from).Hours()/24) + 1; span > MaxTrendSpanDays {
		return MultiStoreTrendView{}, domain.NewValidation("range too long",
			domain.FieldError{
				Field:   "from",
				Message: fmt.Sprintf("a timeline covers at most %d days", MaxTrendSpanDays),
			})
	}
	rows, err := s.repos.Report.MultiStoreTrend(ctx, owned, from, to)
	if err != nil {
		return MultiStoreTrendView{}, err
	}

	totals := make(map[string]domain.TrendPoint)
	view := MultiStoreTrendView{
		Period:  DateRangeView{From: dateArg(from), To: dateArg(to)},
		ByStore: make([]StoreTrendDay, 0, len(rows)),
	}
	for _, row := range rows {
		day := dateArg(row.BusinessDate)
		point := totals[day]
		point.Date = day
		point.Revenue += row.Revenue
		point.TransactionCount += row.TransactionCount
		totals[day] = point
		view.ByStore = append(view.ByStore, StoreTrendDay{
			StoreID: row.StoreID, StoreName: row.StoreName, Date: day,
			Revenue: row.Revenue, TransactionCount: row.TransactionCount,
		})
	}
	view.Timeline = domain.GapFill(from, to, totals)
	return view, nil
}

// DevicePerformance is owner-and-above for the same reason cashier performance is: it says which
// till took how much.
func (s *reportService) DevicePerformance(
	ctx context.Context, actor domain.Actor, in DateRange,
) ([]DeviceRow, error) {
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return nil, domain.ErrForbidden
	}
	if _, err := s.store(ctx, actor); err != nil {
		return nil, err
	}
	from, to, err := s.resolveRange(ctx, actor, in)
	if err != nil {
		return nil, err
	}
	slices, err := s.repos.Report.DevicePerformance(ctx, actor.StoreID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]DeviceRow, 0, len(slices))
	for _, slice := range slices {
		out = append(out, DeviceRow{
			DeviceID: slice.DeviceID, DeviceName: slice.DeviceName, Platform: slice.Platform,
			TransactionCount: slice.TransactionCount, Revenue: slice.Revenue,
			LastBusinessDate: dateArg(slice.LastBusinessDate),
		})
	}
	return out, nil
}

// ------------------------------------------------------------------ helpers

// store loads the store the report is about, so a report can never be built for a store the
// caller is not in. It is also how the timezone comes with it.
func (s *reportService) store(ctx context.Context, actor domain.Actor) (domain.Store, error) {
	if actor.StoreID == uuid.Nil {
		return domain.Store{}, domain.NewValidation("no store selected",
			domain.FieldError{Field: "storeId", Message: "choose a store first"})
	}
	return s.repos.Store.Get(ctx, actor.StoreID)
}

// ownedStores resolves the caller's active owner memberships. This is the authorization for the
// multi-store routes: a store id in the query is a filter on this list, never a way into it.
func (s *reportService) ownedStores(ctx context.Context, actor domain.Actor) ([]uuid.UUID, error) {
	memberships, err := s.repos.Member.ListByUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, 0, len(memberships))
	for _, m := range memberships {
		if m.Status == "active" && m.Role == domain.RoleOwner {
			out = append(out, m.StoreID)
		}
	}
	// An owner of nothing gets an empty report rather than a 403: they were allowed to ask, and
	// the honest answer is "no stores", not "you may not look".
	return out, nil
}

// periodAggregates is the three queries behind every period figure. Refunds and expenses are
// fetched separately because they post to their own dates and belong to different tables; the
// arithmetic that combines them is domain.ComputeProfit's, not this function's.
func (s *reportService) periodAggregates(
	ctx context.Context, storeID uuid.UUID, from, to time.Time,
) (domain.ProfitInput, error) {
	sales, err := s.repos.Report.SalesTotals(ctx, storeID, from, to)
	if err != nil {
		return domain.ProfitInput{}, err
	}
	refunds, err := s.repos.Report.RefundTotals(ctx, storeID, from, to)
	if err != nil {
		return domain.ProfitInput{}, err
	}
	expenses, err := s.repos.Report.ExpenseTotals(ctx, storeID, from, to)
	if err != nil {
		return domain.ProfitInput{}, err
	}
	sales.RefundedAmount = refunds.Amount
	sales.RefundedTax = refunds.Tax
	sales.RefundedCOGS = refunds.COGS
	sales.Opex = expenses.Amount
	return sales, nil
}

// resolveRange applies the date rules: both ends inclusive, from > to refused rather than
// silently swapped, and an absent range means the trailing 30 days.
func (s *reportService) resolveRange(
	ctx context.Context, actor domain.Actor, in DateRange,
) (time.Time, time.Time, error) {
	store, err := s.store(ctx, actor)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return s.rangeFor(store, in)
}

func (s *reportService) resolveRangeFor(
	ctx context.Context, storeIDs []uuid.UUID, in DateRange,
) (time.Time, time.Time, error) {
	if len(storeIDs) == 0 {
		// Nothing to aggregate. The caller still gets a well-formed empty report rather than an
		// error, because "you own no shops" is a fact, not a failure.
		return time.Time{}, time.Time{}, nil
	}
	// The timezone is the first owned store's: a chain across two zones reports on the owner's
	// own clock, and the alternative is a report with no single business day at all.
	store, err := s.repos.Store.Get(ctx, storeIDs[0])
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return s.rangeFor(store, in)
}

func (s *reportService) rangeFor(store domain.Store, in DateRange) (time.Time, time.Time, error) {
	loc := store.Location()
	today := domain.BusinessDateNow(loc, s.now())

	var from, to time.Time
	switch {
	case in.From == "" && in.To == "":
		to = today
		from = today.AddDate(0, 0, -DefaultTrendDays+1)
	default:
		var err error
		from, err = parseBusinessDate(in.From, loc)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		to = today
		if in.To != "" {
			to, err = parseBusinessDate(in.To, loc)
			if err != nil {
				return time.Time{}, time.Time{}, err
			}
		}
	}
	// A range the caller got backwards is refused. Swapping the ends silently would answer a
	// question nobody asked.
	if to.Before(from) {
		return time.Time{}, time.Time{}, domain.NewValidation("invalid date range",
			domain.FieldError{Field: "from", Message: "from must not be after to"})
	}
	return from, to, nil
}

func parseBusinessDate(raw string, loc *time.Location) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(raw), loc)
	if err != nil {
		return time.Time{}, domain.NewValidation("invalid date",
			domain.FieldError{Field: "date", Message: "must be YYYY-MM-DD"})
	}
	return t, nil
}

func dateArg(t time.Time) string { return t.Format("2006-01-02") }

func avg(amount, count int64) int64 {
	if count <= 0 {
		return 0
	}
	return amount / count
}

// trendPercent is this day against yesterday. Yesterday at zero is 0% rather than infinity: a
// shop that took nothing yesterday has no trend, and the card should read flat, not exploding.
func trendPercent(today, yesterday int64) float64 {
	if yesterday == 0 {
		return 0
	}
	return float64(today-yesterday) / float64(yesterday) * 100
}

func percentage(part, whole int64) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole) * 100
}
