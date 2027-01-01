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

// DeviceHandler serves terminal registration and listing (§9.11).
type DeviceHandler struct {
	devices usecase.DeviceUsecase
}

func NewDeviceHandler(devices usecase.DeviceUsecase) *DeviceHandler {
	return &DeviceHandler{devices: devices}
}

func (h *DeviceHandler) Register(c *gin.Context) {
	var req dto.RegisterDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}
	var deviceID *uuid.UUID
	if rawID := cmp.Or(strings.TrimSpace(req.DeviceID), strings.TrimSpace(c.GetHeader(httpx.HeaderDeviceID))); rawID != "" {
		parsed, err := uuid.Parse(rawID)
		if err != nil {
			httpx.Fail(c, domain.NewValidation("invalid deviceId",
				domain.FieldError{Field: "deviceId", Message: "must be a uuid"}))
			return
		}
		deviceID = &parsed
	}
	actor := middleware.MustActor(c)
	reg, err := h.devices.Register(c.Request.Context(), actor, usecase.RegisterDeviceInput{
		DeviceID:   deviceID,
		Name:       req.Name,
		Platform:   req.Platform,
		AppVersion: req.AppVersion,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.DeviceRegistrationFrom(reg))
}

func (h *DeviceHandler) List(c *gin.Context) {
	actor := middleware.MustActor(c)
	devices, err := h.devices.List(c.Request.Context(), actor)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]dto.DeviceResponse, 0, len(devices))
	for _, d := range devices {
		out = append(out, dto.DeviceFrom(d))
	}
	c.JSON(http.StatusOK, httpx.Envelope[dto.DeviceResponse]{Data: out})
}

func (h *DeviceHandler) ReleaseSeat(c *gin.Context) {
	deviceID, err := uuid.Parse(c.Param("deviceId"))
	if err != nil {
		httpx.Fail(c, domain.NewValidation("invalid deviceId",
			domain.FieldError{Field: "deviceId", Message: "must be a uuid"}))
		return
	}
	actor := middleware.MustActor(c)
	if err := h.devices.ReleaseSeat(c.Request.Context(), actor, deviceID); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
