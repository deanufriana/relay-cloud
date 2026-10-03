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

// CatalogueHandler serves §9.4 (categories and units) and §9.8's expense categories.
type CatalogueHandler struct {
	cat        usecase.CatalogueUsecase
	maxPerPage int
}

// NewCatalogueHandler builds the handler.
func NewCatalogueHandler(cat usecase.CatalogueUsecase, maxPerPage int) *CatalogueHandler {
	return &CatalogueHandler{cat: cat, maxPerPage: maxPerPage}
}

// ListCategories handles GET /categories.
func (h *CatalogueHandler) ListCategories(c *gin.Context) {
	ctx := c.Request.Context()

	page := httpx.ParsePage(c, h.maxPerPage)
	search := c.Query("search")
	f := domain.CategoryFilter{Page: page.Page, PerPage: page.PerPage}
	if search != "" {
		f.Search = &search
	}

	result, err := h.cat.ListCategories(ctx, middleware.MustActor(c), f)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	data := make([]dto.CategoryResponse, 0, len(result.Items))
	for _, item := range result.Items {
		data = append(data, dto.CategoryFrom(item))
	}
	c.JSON(http.StatusOK, httpx.Envelope[dto.CategoryResponse]{
		Data: data,
		Meta: httpx.Meta{
			Page: result.Page, PerPage: result.PerPage,
			Total: result.Total, TotalPages: result.TotalPages,
		},
	})
}

// CreateCategory handles POST /categories.
func (h *CatalogueHandler) CreateCategory(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.CategoryRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	created, err := h.cat.CreateCategory(ctx, middleware.MustActor(c), in.Name)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, dto.CategoryFrom(created))
}

// UpdateCategory handles PATCH /categories/:id.
func (h *CatalogueHandler) UpdateCategory(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.CategoryRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	updated, err := h.cat.UpdateCategory(ctx, middleware.MustActor(c), id, in.Name)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.CategoryFrom(updated))
}

// DeleteCategory handles DELETE /categories/:id.
func (h *CatalogueHandler) DeleteCategory(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.cat.DeleteCategory(ctx, middleware.MustActor(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ListUnits handles GET /units.
func (h *CatalogueHandler) ListUnits(c *gin.Context) {
	ctx := c.Request.Context()

	page := httpx.ParsePage(c, h.maxPerPage)
	search := c.Query("search")
	f := domain.UnitFilter{Page: page.Page, PerPage: page.PerPage}
	if search != "" {
		f.Search = &search
	}

	result, err := h.cat.ListUnits(ctx, middleware.MustActor(c), f)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	data := make([]dto.UnitResponse, 0, len(result.Items))
	for _, item := range result.Items {
		data = append(data, dto.UnitFrom(item))
	}
	c.JSON(http.StatusOK, httpx.Envelope[dto.UnitResponse]{
		Data: data,
		Meta: httpx.Meta{
			Page: result.Page, PerPage: result.PerPage,
			Total: result.Total, TotalPages: result.TotalPages,
		},
	})
}

// CreateUnit handles POST /units.
func (h *CatalogueHandler) CreateUnit(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.UnitRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	created, err := h.cat.CreateUnit(ctx, middleware.MustActor(c), in.Name)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, dto.UnitFrom(created))
}

// UpdateUnit handles PATCH /units/:id.
func (h *CatalogueHandler) UpdateUnit(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.UnitRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	updated, err := h.cat.UpdateUnit(ctx, middleware.MustActor(c), id, in.Name)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.UnitFrom(updated))
}

// DeleteUnit handles DELETE /units/:id.
func (h *CatalogueHandler) DeleteUnit(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.cat.DeleteUnit(ctx, middleware.MustActor(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ListExpenseCategories handles GET /expense-categories. Defined here because it shares
// the catalogue service; the expenses phase adds the write endpoints.
func (h *CatalogueHandler) ListExpenseCategories(c *gin.Context) {
	ctx := c.Request.Context()

	items, err := h.cat.ListExpenseCategories(ctx, middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	data := make([]dto.ExpenseCategoryResponse, 0, len(items))
	for _, item := range items {
		data = append(data, dto.ExpenseCategoryFrom(item))
	}
	c.JSON(http.StatusOK, httpx.Envelope[dto.ExpenseCategoryResponse]{Data: data})
}
