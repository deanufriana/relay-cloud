package handler

import (
	"cmp"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// LicenseHandler serves licence endpoints. GET /license/status is open to every store member.
type LicenseHandler struct {
	license usecase.LicenseUsecase
}

func NewLicenseHandler(license usecase.LicenseUsecase) *LicenseHandler {
	return &LicenseHandler{license: license}
}

// deviceUUID reads X-Device-Id, route param, or bodyDeviceID (avoid re-binding body after EOF).
func deviceUUID(c *gin.Context, bodyDeviceID string) (uuid.UUID, error) {
	raw := cmp.Or(c.GetHeader(httpx.HeaderDeviceID), c.Param("deviceId"), bodyDeviceID)
	if raw == "" {
		return uuid.Nil(), domain.NewValidation("deviceId is required",
			domain.FieldError{Field: "deviceId", Message: "a licence is held by a terminal, so its id is required"})
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil(), domain.NewValidation("invalid deviceId",
			domain.FieldError{Field: "deviceId", Message: "must be a uuid"})
	}
	return id, nil
}

func (h *LicenseHandler) Status(c *gin.Context) {
	deviceID, err := deviceUUID(c, "")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	view, err := h.license.Status(c.Request.Context(), middleware.MustActor(c), deviceID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

func (h *LicenseHandler) Summary(c *gin.Context) {
	summary, err := h.license.Summary(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, summary)
}

type ActivateLicenseRequest struct {
	Plan        string `json:"plan"`
	Mode        string `json:"mode"`
	DeviceSeats int    `json:"deviceSeats"`
	Months      int    `json:"months"` // 0 defaults to 1
	DeviceID    string `json:"deviceId"`
}

func (h *LicenseHandler) Activate(c *gin.Context) {
	var in ActivateLicenseRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}

	deviceID, err := deviceUUID(c, in.DeviceID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	view, err := h.license.Activate(c.Request.Context(), middleware.MustActor(c),
		usecase.ActivateLicenseInput{
			Plan:        domain.Plan(in.Plan),
			Mode:        domain.LicenseMode(in.Mode),
			DeviceSeats: in.DeviceSeats,
			Months:      in.Months,
			DeviceID:    deviceID,
		})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

func (h *LicenseHandler) Revoke(c *gin.Context) {
	if err := h.license.Revoke(c.Request.Context(), middleware.MustActor(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"revoked": true, "at": time.Now().UTC()})
}

type RedeemLicenseRequest struct {
	Key      string `json:"key"`
	DeviceID string `json:"deviceId"`
}

func (h *LicenseHandler) Redeem(c *gin.Context) {
	var in RedeemLicenseRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	if strings.TrimSpace(in.Key) == "" {
		httpx.Fail(c, domain.NewValidation("key is required",
			domain.FieldError{Field: "key", Message: "a key is required"}))
		return
	}
	deviceID := uuid.Nil()
	if cmp.Or(c.GetHeader(httpx.HeaderDeviceID), c.Param("deviceId"), in.DeviceID) != "" {
		var err error
		deviceID, err = deviceUUID(c, in.DeviceID)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	view, err := h.license.RedeemKey(c.Request.Context(), middleware.MustActor(c), in.Key, deviceID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

type CreateLicenseKeyRequest struct {
	Plan        string `json:"plan"`
	Mode        string `json:"mode"`
	Months      int    `json:"months"`
	DeviceSeats int    `json:"deviceSeats"`
}

// CreateKey is super-admin only (enforced in the usecase).
func (h *LicenseHandler) CreateKey(c *gin.Context) {
	var in CreateLicenseKeyRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	issued, err := h.license.CreateKey(c.Request.Context(), middleware.MustActor(c),
		usecase.CreateKeyInput{
			Plan:        domain.Plan(in.Plan),
			Mode:        domain.LicenseMode(in.Mode),
			Months:      in.Months,
			DeviceSeats: in.DeviceSeats,
		})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, gin.H{
		"key":         issued.RawKey,
		"id":          issued.Key.ID,
		"plan":        issued.Key.Plan,
		"mode":        issued.Key.Mode,
		"months":      issued.Key.Months,
		"deviceSeats": issued.Key.DeviceSeats,
	})
}
