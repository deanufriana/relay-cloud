package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// UserHandler serves §9.3.
type UserHandler struct {
	users      usecase.UserUsecase
	maxPerPage int
}

// NewUserHandler builds the handler.
func NewUserHandler(users usecase.UserUsecase, maxPerPage int) *UserHandler {
	return &UserHandler{users: users, maxPerPage: maxPerPage}
}

// List handles GET /users.
func (h *UserHandler) List(c *gin.Context) {
	ctx := c.Request.Context()

	q := dto.ListUsersQuery{
		Search: c.Query("search"),
		Role:   c.Query("role"),
		Status: c.Query("status"),
	}
	page := httpx.ParsePage(c, h.maxPerPage)

	f := usecase.ListUsersFilter{Search: &q.Search, Page: page.Page, PerPage: page.PerPage}
	if q.Role != "" {
		role := domain.Role(q.Role)
		f.Role = &role
	}
	if q.Status != "" {
		status := q.Status
		f.Status = &status
	}

	result, err := h.users.List(ctx, middleware.MustActor(c), f)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]dto.MemberResponse, 0, len(result.Items))
	for _, m := range result.Items {
		out = append(out, dto.MemberFrom(m))
	}
	c.JSON(http.StatusOK, httpx.Envelope[dto.MemberResponse]{
		Data: out,
		Meta: httpx.Meta{
			Page: result.Page, PerPage: result.PerPage,
			Total: result.Total, TotalPages: result.TotalPages,
		},
	})
}

// Get handles GET /users/:id.
func (h *UserHandler) Get(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	user, err := h.users.Get(ctx, middleware.MustActor(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.UserFrom(user))
}

// Create handles POST /users.
func (h *UserHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.CreateUserRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	// Status is only forwarded when the caller sent one: an absent field must mean "active"
	// (the usecase's default), not "the empty string", which would fail validation.
	create := usecase.CreateUserInput{
		Username: in.Username, Email: in.Email, FullName: in.FullName,
		Password: in.Password, Phone: in.Phone, Role: domain.Role(in.Role),
	}
	if strings.TrimSpace(in.Status) != "" {
		status := in.Status
		create.Status = &status
	}
	member, err := h.users.Create(ctx, middleware.MustActor(c), create)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, dto.MemberFrom(member))
}

// Update handles PATCH /users/:id.
func (h *UserHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	user, err := h.users.Update(ctx, middleware.MustActor(c), id, usecase.UpdateUserInput{
		Username: in.Username, Email: in.Email, FullName: in.FullName,
		Phone: in.Phone, Status: in.Status,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.UserFrom(user))
}

// Delete handles DELETE /users/:id.
func (h *UserHandler) Delete(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.users.Delete(ctx, middleware.MustActor(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ResetPassword handles POST /users/:id/reset-password.
func (h *UserHandler) ResetPassword(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.ResetUserPasswordRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	if err := h.users.ResetPassword(ctx, middleware.MustActor(c), id, in.NewPassword); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// AddMembership handles POST /users/:id/memberships.
func (h *UserHandler) AddMembership(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.MembershipRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	if err := h.users.AddMembership(ctx, middleware.MustActor(c), id,
		usecase.MembershipInput{Role: rolePtr(in.Role), Status: in.Status}); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// UpdateMembership handles PATCH /users/:id/memberships/:storeId.
func (h *UserHandler) UpdateMembership(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	storeID, ok := pathUUID(c, "storeId")
	if !ok {
		return
	}
	var in dto.MembershipRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	if err := h.users.UpdateMembership(ctx, middleware.MustActor(c), id, storeID,
		usecase.MembershipInput{Role: rolePtr(in.Role), Status: in.Status}); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// RemoveMembership handles DELETE /users/:id/memberships/:storeId.
func (h *UserHandler) RemoveMembership(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	storeID, ok := pathUUID(c, "storeId")
	if !ok {
		return
	}
	if err := h.users.RemoveMembership(ctx, middleware.MustActor(c), id, storeID); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
