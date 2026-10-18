package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// StoreHandler serves §9.2.
type StoreHandler struct {
	stores usecase.StoreUsecase
}

// NewStoreHandler builds the handler.
func NewStoreHandler(stores usecase.StoreUsecase) *StoreHandler { return &StoreHandler{stores: stores} }

// List handles GET /stores. Returns only the caller's memberships.
func (h *StoreHandler) List(c *gin.Context) {
	ctx := c.Request.Context()

	actor := middleware.MustActor(c)
	stores, err := h.stores.ListForUser(ctx, actor.UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]dto.StoreWithRoleResponse, 0, len(stores))
	for _, s := range stores {
		out = append(out, dto.StoreWithRoleFrom(s))
	}
	c.JSON(http.StatusOK, httpx.Envelope[dto.StoreWithRoleResponse]{Data: out})
}

// ListAll handles GET /stores?scope=all for super admins.
func (h *StoreHandler) ListAll(c *gin.Context) {
	ctx := c.Request.Context()

	actor := middleware.MustActor(c)
	if !actor.IsSuperAdmin {
		httpx.Fail(c, domain.ErrForbidden)
		return
	}
	stores, err := h.stores.ListAll(ctx)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]dto.StoreResponse, 0, len(stores))
	for _, s := range stores {
		out = append(out, dto.StoreFrom(s))
	}
	c.JSON(http.StatusOK, httpx.Envelope[dto.StoreResponse]{Data: out})
}

// Get handles GET /stores/:id.
func (h *StoreHandler) Get(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	store, err := h.stores.Get(ctx, middleware.MustActor(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.StoreFrom(store))
}

// Create handles POST /stores (super admin only).
func (h *StoreHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.CreateStoreRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	store, err := h.stores.Create(ctx, middleware.MustActor(c), usecase.CreateStoreInput{
		Name: in.Name, Address: in.Address, Phone: in.Phone,
		Whatsapp: in.Whatsapp, NPWP: in.NPWP, City: in.City, Province: in.Province,
		Timezone: in.Timezone,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, dto.StoreFrom(store))
}

// Update handles PATCH /stores/:id.
func (h *StoreHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.UpdateStoreRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	store, err := h.stores.Update(ctx, middleware.MustActor(c), id, usecase.UpdateStoreInput{
		Name: in.Name, Address: in.Address, Phone: in.Phone, Whatsapp: in.Whatsapp,
		NPWP: in.NPWP, City: in.City, Province: in.Province,
		LogoURL: in.LogoURL, Timezone: in.Timezone,
		TaxRate: in.TaxRate, PriceRounding: in.PriceRounding,
		InvoiceFormat: in.InvoiceFormat, InvoiceSeqWidth: in.InvoiceSeqWidth,
		IsActive: in.IsActive,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.StoreFrom(store))
}

// PreviewInvoiceFormat handles POST /stores/:id/invoice-format/preview: render a
// candidate template before it is saved (§6.6 guard 1).
func (h *StoreHandler) PreviewInvoiceFormat(c *gin.Context) {
	ctx := c.Request.Context()

	_, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in struct {
		Format string `json:"format" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	out, err := h.stores.PreviewInvoiceFormat(ctx, middleware.MustActor(c), in.Format)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"format": in.Format, "sample": out})
}
