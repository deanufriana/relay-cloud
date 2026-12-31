package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/adapter/http/dto"
	"tunaique-cloud/internal/adapter/http/middleware"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/usecase"
)

// StoreHandler serves §9.2.
type StoreHandler struct {
	stores usecase.StoreUsecase
}

func NewStoreHandler(stores usecase.StoreUsecase) *StoreHandler { return &StoreHandler{stores: stores} }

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

// SupervisorAuth handles POST /stores/:id/supervisor-auth (RBAC §7.1).
func (h *StoreHandler) SupervisorAuth(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in struct {
		PIN     string         `json:"pin" binding:"required"`
		Action  string         `json:"action"`
		Details map[string]any `json:"details"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	res, err := h.stores.VerifySupervisorPIN(ctx, middleware.MustActor(c), id, in.PIN)
	if err != nil {
		if err == domain.ErrForbidden {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    "SUPERVISOR_AUTH_FAILED",
				"message": "PIN supervisor tidak valid atau bukan admin toko ini.",
			})
			return
		}
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}
