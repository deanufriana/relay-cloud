package handler

import (
	"cmp"
	"net/http"
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/adapter/http/dto"
	"tunaique-cloud/internal/adapter/http/middleware"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/usecase"
)

// InvoiceBlockHandler serves offline invoice number block allocation (§7.3).
type InvoiceBlockHandler struct {
	blocks usecase.InvoiceBlockUsecase
}

func NewInvoiceBlockHandler(blocks usecase.InvoiceBlockUsecase) *InvoiceBlockHandler {
	return &InvoiceBlockHandler{blocks: blocks}
}

func (h *InvoiceBlockHandler) Allocate(c *gin.Context) {
	var req dto.AllocateInvoiceBlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	rawID := cmp.Or(strings.TrimSpace(req.DeviceID), strings.TrimSpace(c.GetHeader(httpx.HeaderDeviceID)))
	if rawID == "" {
		httpx.Fail(c, domain.NewValidation("deviceId is required",
			domain.FieldError{Field: "deviceId", Message: "cannot be empty"}))
		return
	}
	deviceID, err := uuid.Parse(rawID)
	if err != nil {
		httpx.Fail(c, domain.NewValidation("invalid deviceId",
			domain.FieldError{Field: "deviceId", Message: "must be a uuid"}))
		return
	}

	actor := middleware.MustActor(c)
	block, err := h.blocks.Allocate(c.Request.Context(), actor, usecase.AllocateInvoiceBlockInput{
		DeviceID: deviceID,
		Count:    req.Count,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NumberBlockFrom(block))
}

func (h *InvoiceBlockHandler) Commit(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.CommitInvoiceBlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	actor := middleware.MustActor(c)
	block, err := h.blocks.Commit(c.Request.Context(), actor, id, *req.Used)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.NumberBlockFrom(block))
}
