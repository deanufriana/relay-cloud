package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/adapter/http/dto"
	"tunaique-cloud/internal/adapter/http/middleware"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/usecase"
)

type TableOrderHandler struct {
	svc         usecase.TableOrderUsecase
	mediaURLFor func(string) string
}

func NewTableOrderHandler(svc usecase.TableOrderUsecase, mediaURLFor func(string) string) *TableOrderHandler {
	return &TableOrderHandler{svc: svc, mediaURLFor: mediaURLFor}
}

func (h *TableOrderHandler) ListTables(c *gin.Context) {
	items, err := h.svc.ListTables(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]dto.DiningTableResponse, 0, len(items))
	for _, it := range items {
		out = append(out, dto.DiningTableFrom(it))
	}
	httpx.OK(c, out)
}

func (h *TableOrderHandler) CreateTable(c *gin.Context) {
	var in dto.CreateDiningTableRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	created, err := h.svc.CreateTable(c.Request.Context(), middleware.MustActor(c), in.Label)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, dto.DiningTableFrom(created))
}

func (h *TableOrderHandler) UpdateTable(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.UpdateDiningTableRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	updated, err := h.svc.UpdateTable(c.Request.Context(), middleware.MustActor(c), id, usecase.UpdateTableInput{
		Label:    in.Label,
		IsActive: in.IsActive,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.DiningTableFrom(updated))
}

func (h *TableOrderHandler) DeleteTable(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteTable(c.Request.Context(), middleware.MustActor(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *TableOrderHandler) RegenerateQR(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	updated, err := h.svc.RegenerateQR(c.Request.Context(), middleware.MustActor(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.DiningTableFrom(updated))
}

func (h *TableOrderHandler) ListOrders(c *gin.Context) {
	var statuses []string
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		for s := range strings.SplitSeq(raw, ",") {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				statuses = append(statuses, trimmed)
			}
		}
	}
	limit := 100
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	items, err := h.svc.ListOrders(c.Request.Context(), middleware.MustActor(c), statuses, limit)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]dto.TableOrderResponse, 0, len(items))
	for _, it := range items {
		out = append(out, dto.TableOrderFrom(it))
	}
	httpx.OK(c, out)
}

func (h *TableOrderHandler) UpdateOrderStatus(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.UpdateTableOrderStatusRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	updated, err := h.svc.UpdateOrderStatus(c.Request.Context(), middleware.MustActor(c), id, in.Status, in.TransactionID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.TableOrderFrom(updated))
}

func (h *TableOrderHandler) PublicMenu(c *gin.Context) {
	view, err := h.svc.PublicMenu(c.Request.Context(), c.Param("token"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.PublicMenuFrom(view, h.mediaURLFor))
}

func (h *TableOrderHandler) PublicMenuBySlug(c *gin.Context) {
	view, err := h.svc.PublicMenuBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.PublicMenuFrom(view, h.mediaURLFor))
}

func (h *TableOrderHandler) CreatePublicOrder(c *gin.Context) {
	var in dto.CreatePublicOrderRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	items := make([]usecase.PublicOrderItemInput, 0, len(in.Items))
	for _, it := range in.Items {
		items = append(items, usecase.PublicOrderItemInput{
			ProductID: it.ProductID,
			Qty:       it.Qty,
			Note:      it.Note,
		})
	}
	created, err := h.svc.CreatePublicOrder(c.Request.Context(), c.Param("token"), usecase.PublicOrderInput{
		CustomerName: in.CustomerName,
		Note:         in.Note,
		Items:        items,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, dto.TableOrderFrom(created))
}

func (h *TableOrderHandler) GetPublicOrder(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	order, err := h.svc.GetPublicOrder(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.TableOrderFrom(order))
}
