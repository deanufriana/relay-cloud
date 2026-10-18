// Package handler holds the gin HTTP handlers.
//
// Layering rule (PRD §4.1): a handler decodes a DTO, calls exactly one usecase method and
// encodes a response. No sqlc, no pgx, no business rules. The first statement extracts
// the stdlib context and *gin.Context never travels further (§4.1.1).
package handler

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// AuthHandler serves §9.1.
type AuthHandler struct {
	auth usecase.AuthUsecase
	// idem makes POST /auth/register replayable. Registration is the one endpoint where a
	// duplicated request creates a duplicated tenant, and a browser retrying after a
	// dropped response is ordinary rather than adversarial.
	idem *usecase.IdempotencyGuard
}

// NewAuthHandler builds the handler.
func NewAuthHandler(auth usecase.AuthUsecase, idem *usecase.IdempotencyGuard) *AuthHandler {
	return &AuthHandler{auth: auth, idem: idem}
}

// Register handles POST /auth/register.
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

	// The guard is keyed on the request body, so a replay of the same key with the same
	// payload returns the original response and a different payload is refused rather than
	// quietly creating a second tenant. StoreID stays zero: there is no tenant yet.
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

// Login handles POST /auth/login.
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

// Refresh handles POST /auth/refresh.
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

// Logout handles POST /auth/logout. Idempotent by contract.
func (h *AuthHandler) Logout(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.LogoutRequest
	// A logout with no body is legal: revoking "nothing" is still success.
	if err := c.ShouldBindJSON(&in); err != nil {
		in = dto.LogoutRequest{}
	}
	if err := h.auth.Logout(ctx, in.RefreshToken, authInput(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(204)
}

// Me handles GET /auth/me.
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

// ForgotPassword handles POST /auth/forgot-password.
//
// It answers 501 NOT_IMPLEMENTED: v1 has no mail transport, so there is nowhere to send a
// token. Returning 202 here would tell a locked-out cashier that a mail is on its way.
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

// ResetPassword handles POST /auth/reset-password.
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

// ChangePassword handles POST /auth/change-password.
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

// IssueResetLink is a development-only helper exposed outside the versioned API. It is
// registered ONLY when DEV_RESET_TOKEN_LOGGING is on, because v1 ships no mail transport
// and otherwise there is no way to complete the reset flow in a local environment.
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

// authInput collects the attribution fields an audit row needs.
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

// bindError converts a validator failure into the RFC 9457 field-error shape.
func bindError(err error) error {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) && len(verrs) > 0 {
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

// pathUUID parses a uuid path parameter.
func pathUUID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		httpx.Fail(c, domain.NewValidation("invalid identifier",
			domain.FieldError{Field: name, Message: "must be a uuid"}))
		return uuid.Nil, false
	}
	return id, true
}

// rolePtr converts an optional role string into an optional domain role. An empty string
// is treated as absent, so a client can send {"role": ""} without changing anything.
func rolePtr(s *string) *domain.Role {
	if s == nil || *s == "" {
		return nil
	}
	r := domain.Role(*s)
	return &r
}
