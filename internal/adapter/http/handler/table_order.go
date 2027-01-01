package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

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

func (h *TableOrderHandler) StreamOrders(c *gin.Context) {
	ch, unsubscribe, err := h.svc.SubscribeOrders(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	defer unsubscribe()

	hdr := c.Writer.Header()
	hdr.Set("Content-Type", "text/event-stream")
	hdr.Set("Cache-Control", "no-cache")
	hdr.Set("Connection", "keep-alive")
	hdr.Set("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	if _, err := io.WriteString(c.Writer, ": connected\n\n"); err != nil {
		return
	}
	c.Writer.Flush()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.Request.Context().Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			payload, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", ev.Type, payload); err != nil {
				return
			}
			c.Writer.Flush()
		case <-ticker.C:
			if _, err := io.WriteString(c.Writer, ": ping\n\n"); err != nil {
				return
			}
			c.Writer.Flush()
		}
	}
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
