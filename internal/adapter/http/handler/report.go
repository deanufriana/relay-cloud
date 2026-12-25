package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// ReportHandler serves §9.10 (PRD-BACKEND-PORTAL-ENABLEMENT BR-007).
//
// The handler only reads query parameters. Every date rule, every authorization decision and every
// formula lives in the usecase, so the numbers a CLI prints and the numbers this screen shows are
// the same numbers.
type ReportHandler struct {
	reports usecase.ReportUsecase
	// maxPerPage is unused for now: no report paginates, because every one of them is an
	// aggregate bounded by a date range rather than a row count.
	maxPerPage int
}

// NewReportHandler builds the handler.
func NewReportHandler(reports usecase.ReportUsecase, maxPerPage int) *ReportHandler {
	return &ReportHandler{reports: reports, maxPerPage: maxPerPage}
}

// Dashboard handles GET /reports/dashboard.
func (h *ReportHandler) Dashboard(c *gin.Context) {
	ctx := c.Request.Context()
	actor := middleware.MustActor(c)
	view, err := h.reports.Dashboard(ctx, actor, usecase.DateRange{})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dashboardResponse{
		DashboardView:      view,
		RecentTransactions: dto.TransactionsFrom(view.Recent),
		LowStockItems:      dto.ProductsFromForRole(view.LowStock, actor.Role),
	})
}

// SalesTrend handles GET /reports/sales-trend?days=7|30|90.
func (h *ReportHandler) SalesTrend(c *gin.Context) {
	ctx := c.Request.Context()
	days := 0
	if raw := c.Query("days"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			httpx.Fail(c, domain.NewValidation("invalid days",
				domain.FieldError{Field: "days", Message: "must be 7, 30 or 90"}))
			return
		}
		days = parsed
	}
	points, err := h.reports.SalesTrend(ctx, middleware.MustActor(c), days)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"data": points})
}

// Profit handles GET /reports/profit?from=&to=.
func (h *ReportHandler) Profit(c *gin.Context) {
	ctx := c.Request.Context()
	report, err := h.reports.Profit(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, report)
}

// PaymentBreakdown handles GET /reports/payment-breakdown.
func (h *ReportHandler) PaymentBreakdown(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.PaymentBreakdown(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

// ExpenseBreakdown handles GET /reports/expense-breakdown.
func (h *ReportHandler) ExpenseBreakdown(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.ExpenseBreakdown(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

// TopProducts handles GET /reports/top-products.
func (h *ReportHandler) TopProducts(c *gin.Context) {
	ctx := c.Request.Context()
	limit := 0
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			httpx.Fail(c, domain.NewValidation("invalid limit",
				domain.FieldError{Field: "limit", Message: "must be a number"}))
			return
		}
		limit = parsed
	}
	rows, err := h.reports.TopProducts(ctx, middleware.MustActor(c), dateRangeQuery(c), limit)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"data": rows})
}

// CashierPerformance handles GET /reports/cashier-performance. Owner and admin only, enforced in
// the usecase because a role rule that lives only in a middleware can be bypassed by any other
// caller of the same usecase.
func (h *ReportHandler) CashierPerformance(c *gin.Context) {
	ctx := c.Request.Context()
	rows, err := h.reports.CashierPerformance(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"data": rows})
}

// InventoryValue handles GET /reports/inventory-value.
func (h *ReportHandler) InventoryValue(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.InventoryValue(ctx, middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

// InventoryAlerts handles GET /reports/inventory-alerts.
func (h *ReportHandler) InventoryAlerts(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.InventoryAlerts(ctx, middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

// MultiStoreDashboard handles GET /reports/multi-store/dashboard.
func (h *ReportHandler) MultiStoreDashboard(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.MultiStoreDashboard(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

// MultiStoreTrend handles GET /reports/multi-store/sales-trend.
func (h *ReportHandler) MultiStoreTrend(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.MultiStoreTrend(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

// DevicePerformance handles GET /reports/device-performance.
func (h *ReportHandler) DevicePerformance(c *gin.Context) {
	ctx := c.Request.Context()
	rows, err := h.reports.DevicePerformance(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"data": rows})
}

// dashboardResponse re-projects the two lists the domain owns. Embedding keeps every other
// dashboard field exactly as the usecase computed it.
type dashboardResponse struct {
	usecase.DashboardView
	RecentTransactions []dto.TransactionResponse `json:"recentTransactions"`
	LowStockItems      []dto.ProductResponse     `json:"lowStockItems"`
}

// dateRangeQuery reads the inclusive range. It does no validation beyond "is it a date": an
// inverted range is the usecase's answer to reject, so there is one place that decides.
func dateRangeQuery(c *gin.Context) usecase.DateRange {
	return usecase.DateRange{From: c.Query("from"), To: c.Query("to")}
}
