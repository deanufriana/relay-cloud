// Package handler holds gin HTTP handlers (§4.1): decode DTO, call one usecase, encode response.
package handler

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"uuid"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// AuthHandler serves §9.1.
type AuthHandler struct {
	auth usecase.AuthUsecase
	idem *usecase.IdempotencyGuard
}

func NewAuthHandler(auth usecase.AuthUsecase, idem *usecase.IdempotencyGuard) *AuthHandler {
	return &AuthHandler{auth: auth, idem: idem}
}

func (h *AuthHandler) Register(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.RegisterRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}

	body := usecase.RegisterInput{
		Store: usecase.RegisterStoreInput{
			Name: in.Store.Name, Address: in.Store.Address, Phone: in.Store.Phone,
			Whatsapp: in.Store.Whatsapp, NPWP: in.Store.NPWP,
			City: in.Store.City, Province: in.Store.Province, Timezone: in.Store.Timezone,
		},
		Owner: usecase.RegisterOwnerInput{
			Username: in.Owner.Username, Email: in.Owner.Email,
			FullName: in.Owner.FullName, Password: in.Owner.Password,
		},
	}

	// StoreID stays zero because the tenant does not exist yet.
	outcome, err := h.idem.Do(ctx, usecase.Request{
		Endpoint: "POST /auth/register",
		Key:      c.GetHeader(httpx.HeaderIdempotency),
		Body:     body,
	}, func(ctx context.Context) (int, any, error) {
		res, err := h.auth.Register(ctx, body, authInput(c))
		if err != nil {
			return 0, nil, err
		}
		return http.StatusCreated, res, nil
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if outcome.Replayed {
		c.Header(httpx.HeaderIdemReplayed, "true")
	}
	c.Data(outcome.Status, "application/json; charset=utf-8", outcome.Body)
}

func (h *AuthHandler) Login(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.LoginRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	handle := in.Username
	if handle == "" {
		handle = in.Email
	}

	res, err := h.auth.Login(ctx, usecase.LoginInput{
		Handle:   handle,
		Password: in.Password,
		DeviceID: in.DeviceID,
	}, authInput(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.RefreshRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	res, err := h.auth.Refresh(ctx, in.RefreshToken, authInput(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.LogoutRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		in = dto.LogoutRequest{}
	}
	if err := h.auth.Logout(ctx, in.RefreshToken, authInput(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(204)
}

func (h *AuthHandler) Me(c *gin.Context) {
	ctx := c.Request.Context()

	actor := middleware.MustActor(c)
	res, err := h.auth.Me(ctx, actor.UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

// ForgotPassword returns 501 because v1 has no mail transport.
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	if err := h.auth.ForgotPassword(ctx, in.Email, authInput(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(202, gin.H{
		"message": "Jika email terdaftar, tautan reset telah dikirim.",
	})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	if err := h.auth.ResetPassword(ctx, in.Token, in.NewPassword, authInput(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"message": "Password berhasil diperbarui."})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	actor := middleware.MustActor(c)
	if err := h.auth.ChangePassword(ctx, actor.UserID, in.CurrentPassword, in.NewPassword, authInput(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"message": "Password berhasil diperbarui."})
}

// IssueResetLink is registered only when DEV_RESET_TOKEN_LOGGING is enabled.
func (h *AuthHandler) IssueResetLink(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	link, err := h.auth.IssueResetLink(ctx, in.Email)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"resetLink": link})
}

func authInput(c *gin.Context) usecase.AuthInput {
	in := usecase.AuthInput{
		RequestID: httpx.RequestID(c),
		UserAgent: c.Request.UserAgent(),
		IP:        netip.Addr{},
	}
	if actor, ok := middleware.Actor(c); ok {
		in.Actor = actor
		in.IP = actor.IP
	}
	return in
}

func bindError(err error) error {
	if verrs, ok := errors.AsType[validator.ValidationErrors](err); ok && len(verrs) > 0 {
		fields := make([]domain.FieldError, 0, len(verrs))
		for _, fe := range verrs {
			msg := fe.Error()
			// Strip the validator's noisy prefix; the field name is already separate.
			if idx := strings.Index(msg, ": "); idx >= 0 {
				msg = msg[idx+2:]
			}
			fields = append(fields, domain.FieldError{
				Field:   lowerFirst(fe.Field()),
				Message: msg,
			})
		}
		return domain.NewValidation("invalid request body", fields...)
	}
	return domain.NewValidation("invalid request body",
		domain.FieldError{Field: "body", Message: err.Error()})
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	b := []byte(s)
	if b[0] >= 'A' && b[0] <= 'Z' {
		b[0] += 'a' - 'A'
	}
	return string(b)
}

func pathUUID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		httpx.Fail(c, domain.NewValidation("invalid identifier",
			domain.FieldError{Field: name, Message: "must be a uuid"}))
		return uuid.Nil(), false
	}
	return id, true
}

func rolePtr(s *string) *domain.Role {
	if s == nil || *s == "" {
		return nil
	}
	r := domain.Role(*s)
	return &r
}
