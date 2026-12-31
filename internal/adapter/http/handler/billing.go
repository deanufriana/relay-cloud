package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/adapter/http/middleware"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/usecase"
)

type BillingHandler struct {
	billing usecase.BillingUsecase
	idem    *usecase.IdempotencyGuard
}

func NewBillingHandler(billing usecase.BillingUsecase, idem *usecase.IdempotencyGuard) *BillingHandler {
	return &BillingHandler{billing: billing, idem: idem}
}

func (h *BillingHandler) Config(c *gin.Context) {
	httpx.OK(c, h.billing.Config())
}

// PublicPricing exposes only the IDR pricing catalog (no payment gateway keys).
func (h *BillingHandler) PublicPricing(c *gin.Context) {
	cfg := h.billing.Config()
	httpx.OK(c, gin.H{
		"baseMonthlyIdr": cfg.BaseMonthlyIDR,
		"tier2SeatIdr":   cfg.Tier2SeatIDR,
		"tier3SeatIdr":   cfg.Tier3SeatIDR,
		"annualMonths":   cfg.AnnualMonths,
	})
}

type BillingCheckoutRequest struct {
	PlanCode         string `json:"planCode"`
	Cycle            string `json:"cycle"`
	ExtraSeats       int    `json:"extraSeats"`
	NewStoreName     string `json:"newStoreName"`
	NewStoreTimezone string `json:"newStoreTimezone"`
	IsSeatAddon      bool   `json:"isSeatAddon"`
}

func (h *BillingHandler) Checkout(c *gin.Context) {
	var in BillingCheckoutRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	actor := middleware.MustActor(c)
	key := c.GetHeader(httpx.HeaderIdempotency)
	outcome, err := h.idem.Do(c.Request.Context(), usecase.Request{
		StoreID:  actor.StoreID,
		Endpoint: "POST /billing/checkout",
		Key:      key,
		Body:     in,
	}, func(ctx context.Context) (int, any, error) {
		order, err := h.billing.Checkout(ctx, actor, usecase.CheckoutBillingInput{
			PlanCode:         domain.BillingPlanCode(in.PlanCode),
			Cycle:            domain.BillingCycle(in.Cycle),
			ExtraSeats:       in.ExtraSeats,
			NewStoreName:     in.NewStoreName,
			NewStoreTimezone: in.NewStoreTimezone,
			IsSeatAddon:      in.IsSeatAddon,
		})
		if err != nil {
			return 0, nil, err
		}
		return http.StatusCreated, order, nil
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	writeOutcome(c, outcome)
}

type BillingCheckoutAllRequest struct {
	Cycle string `json:"cycle"`
}

func (h *BillingHandler) CheckoutAllBranches(c *gin.Context) {
	var in BillingCheckoutAllRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	actor := middleware.MustActor(c)
	key := c.GetHeader(httpx.HeaderIdempotency)
	outcome, err := h.idem.Do(c.Request.Context(), usecase.Request{
		StoreID:  actor.StoreID,
		Endpoint: "POST /billing/checkout-all",
		Key:      key,
		Body:     in,
	}, func(ctx context.Context) (int, any, error) {
		order, err := h.billing.CheckoutAllBranches(ctx, actor, domain.BillingCycle(in.Cycle))
		if err != nil {
			return 0, nil, err
		}
		return http.StatusCreated, order, nil
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	writeOutcome(c, outcome)
}

func (h *BillingHandler) ListOrders(c *gin.Context) {
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	orders, err := h.billing.ListOrders(c.Request.Context(), middleware.MustActor(c), limit)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"items": orders})
}

func (h *BillingHandler) SyncOrderStatus(c *gin.Context) {
	orderCode := c.Param("orderCode")
	order, err := h.billing.SyncOrderStatus(c.Request.Context(), middleware.MustActor(c), orderCode)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, order)
}

func (h *BillingHandler) MidtransWebhook(c *gin.Context) {
	var in usecase.MidtransWebhookInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	if err := h.billing.HandleMidtransWebhook(c.Request.Context(), in); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"ok": true})
}
