package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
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
	actor := middleware.MustActor(c)
	reg, err := h.devices.Register(c.Request.Context(), actor, usecase.RegisterDeviceInput{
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
