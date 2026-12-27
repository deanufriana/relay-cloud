package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/adapter/http/dto"
	"tunaique-cloud/internal/adapter/http/middleware"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/usecase"
)

// ReportHandler serves §9.10 (BR-007).
type ReportHandler struct {
	reports    usecase.ReportUsecase
	maxPerPage int
	urlFor     func(string) string
}

func NewReportHandler(reports usecase.ReportUsecase, maxPerPage int, urlFor func(string) string) *ReportHandler {
	return &ReportHandler{reports: reports, maxPerPage: maxPerPage, urlFor: urlFor}
}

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
		LowStockItems:      signProductImages(dto.ProductsFromForRole(view.LowStock, actor.Role), h.urlFor),
	})
}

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

func (h *ReportHandler) Profit(c *gin.Context) {
	ctx := c.Request.Context()
	report, err := h.reports.Profit(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, report)
}

func (h *ReportHandler) PaymentBreakdown(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.PaymentBreakdown(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

func (h *ReportHandler) ExpenseBreakdown(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.ExpenseBreakdown(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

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

func (h *ReportHandler) CashierPerformance(c *gin.Context) {
	ctx := c.Request.Context()
	rows, err := h.reports.CashierPerformance(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"data": rows})
}

func (h *ReportHandler) InventoryValue(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.InventoryValue(ctx, middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

func (h *ReportHandler) InventoryAlerts(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.InventoryAlerts(ctx, middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

func (h *ReportHandler) MultiStoreDashboard(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.MultiStoreDashboard(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

func (h *ReportHandler) MultiStoreTrend(c *gin.Context) {
	ctx := c.Request.Context()
	view, err := h.reports.MultiStoreTrend(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

func (h *ReportHandler) DevicePerformance(c *gin.Context) {
	ctx := c.Request.Context()
	rows, err := h.reports.DevicePerformance(ctx, middleware.MustActor(c), dateRangeQuery(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"data": rows})
}

type dashboardResponse struct {
	usecase.DashboardView
	RecentTransactions []dto.TransactionResponse `json:"recentTransactions"`
	LowStockItems      []dto.ProductResponse     `json:"lowStockItems"`
}

func dateRangeQuery(c *gin.Context) usecase.DateRange {
	return usecase.DateRange{From: c.Query("from"), To: c.Query("to")}
}
