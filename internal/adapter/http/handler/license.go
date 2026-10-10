package handler

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// LicenseHandler serves the licence endpoints.
//
// GET /license/status is the one the running app calls, and it is deliberately open to every
// member of the store: a cashier's till has to know whether management features are open
// before a manager walks over, and the answer costs nothing to expose to someone who can
// already read the store's catalogue and sales.
type LicenseHandler struct {
	license usecase.LicenseUsecase
}

// NewLicenseHandler builds the handler.
func NewLicenseHandler(license usecase.LicenseUsecase) *LicenseHandler {
	return &LicenseHandler{license: license}
}

// deviceUUID reads the terminal's id from the request.
//
// Three sources, in the order §8.7 already establishes for the transaction device: the
// X-Device-Id header is set by the terminal's own client and cannot be forgotten, the body is
// for a client that cannot set headers, and the path is for a human clicking in a browser.
// A licence is counted per terminal, so this value decides which seat the caller takes and a
// missing one is an error rather than a default: an unnamed terminal cannot be licensed.
func deviceUUID(c *gin.Context) (uuid.UUID, error) {
	raw := c.GetHeader(httpx.HeaderDeviceID)
	if raw == "" {
		if v := c.Param("deviceId"); v != "" {
			raw = v
		}
	}
	if raw == "" {
		var body struct {
			DeviceID string `json:"deviceId"`
		}
		if err := c.ShouldBindJSON(&body); err == nil {
			raw = body.DeviceID
		}
	}
	if raw == "" {
		return uuid.Nil, domain.NewValidation("deviceId is required",
			domain.FieldError{Field: "deviceId", Message: "a licence is held by a terminal, so its id is required"})
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domain.NewValidation("invalid deviceId",
			domain.FieldError{Field: "deviceId", Message: "must be a uuid"})
	}
	return id, nil
}

// Status handles GET /license/status.
func (h *LicenseHandler) Status(c *gin.Context) {
	deviceID, err := deviceUUID(c)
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

// ActivateLicenseRequest buys or renews. Months of zero is read as one month so a renewal
// cannot be sent with an empty field and silently expire the next day.
type ActivateLicenseRequest struct {
	Plan        string `json:"plan"`
	Mode        string `json:"mode"`
	DeviceSeats int    `json:"deviceSeats"`
	Months      int    `json:"months"`
	DeviceID    string `json:"deviceId"`
}

// Activate handles POST /license/activate. Owner only: see the usecase for why buying is not
// an admin's decision.
func (h *LicenseHandler) Activate(c *gin.Context) {
	var in ActivateLicenseRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}

	deviceID := uuid.Nil
	if in.DeviceID != "" {
		parsed, err := uuid.Parse(in.DeviceID)
		if err != nil {
			httpx.Fail(c, domain.NewValidation("invalid deviceId",
				domain.FieldError{Field: "deviceId", Message: "must be a uuid"}))
			return
		}
		deviceID = parsed
	}
	if deviceID == uuid.Nil {
		deviceID, _ = deviceUUID(c)
	}
	if deviceID == uuid.Nil {
		httpx.Fail(c, domain.NewValidation("deviceId is required",
			domain.FieldError{Field: "deviceId", Message: "a licence is held by a terminal, so its id is required"}))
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

// Revoke handles POST /license/revoke. Owner only.
func (h *LicenseHandler) Revoke(c *gin.Context) {
	if err := h.license.Revoke(c.Request.Context(), middleware.MustActor(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"revoked": true, "at": time.Now().UTC()})
}

// RedeemLicenseRequest carries the single-use key.
type RedeemLicenseRequest struct {
	Key string `json:"key"`
}

// Redeem handles POST /license/redeem. Owner only, like activation: spending a key is the owner's
// decision, and the store it applies to is the caller's own.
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
	deviceID, err := deviceUUID(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	view, err := h.license.RedeemKey(c.Request.Context(), middleware.MustActor(c), in.Key, deviceID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

// CreateLicenseKeyRequest mints a key. Empty fields take the activation defaults.
type CreateLicenseKeyRequest struct {
	Plan        string `json:"plan"`
	Mode        string `json:"mode"`
	Months      int    `json:"months"`
	DeviceSeats int    `json:"deviceSeats"`
}

// CreateKey handles POST /license/keys. Super-admin only, and the check lives in the usecase (the
// same shape POST /stores uses): a store owner must not mint their own upgrades.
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
