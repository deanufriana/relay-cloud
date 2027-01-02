package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/adapter/http/dto"
	"tunaique-cloud/internal/adapter/http/middleware"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/usecase"
)

// SyncHandler serves §9.11 sync status and delta changes feed.
type SyncHandler struct {
	sync usecase.SyncUsecase
}

func NewSyncHandler(sync usecase.SyncUsecase) *SyncHandler {
	return &SyncHandler{sync: sync}
}

func (h *SyncHandler) Status(c *gin.Context) {
	status, err := h.sync.Status(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.SyncStatusFrom(status))
}

func (h *SyncHandler) Changes(c *gin.Context) {
	var since int64
	if raw := c.Query("since"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			httpx.Fail(c, domain.NewValidation("since must be a non-negative integer",
				domain.FieldError{Field: "since", Message: "must be >= 0"}))
			return
		}
		since = v
	}

	limit := usecase.DefaultSyncLimit
	if raw := c.Query("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			httpx.Fail(c, domain.NewValidation("limit must be a positive integer",
				domain.FieldError{Field: "limit", Message: "must be >= 1"}))
			return
		}
		limit = v
	}

	full := c.Query("full") == "true" || c.Query("full") == "1"

	actor := middleware.MustActor(c)
	changes, err := h.sync.Changes(c.Request.Context(), actor, since, limit, full)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.SyncChangesFrom(changes, actor.Role))
}
