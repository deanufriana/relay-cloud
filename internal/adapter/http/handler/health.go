package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/platform/storage"
)

type ReadyChecker interface {
	Ping(ctx context.Context) error
}

// HealthHandler serves §9.12.
type HealthHandler struct {
	version string
	env     string
	started time.Time
	ready   ReadyChecker // nil in tests reports ready
}

func NewHealthHandler(version, env string, started time.Time, ready ReadyChecker) *HealthHandler {
	return &HealthHandler{version: version, env: env, started: started, ready: ready}
}

func (h *HealthHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "senjapos-api",
		"version": h.version,
		"env":     h.env,
		"uptime":  time.Since(h.started).Round(time.Second).String(),
	})
}

// Readiness pings Postgres (§11.4).
func (h *HealthHandler) Readiness(c *gin.Context) {
	if h.ready != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := h.ready.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unavailable",
				"reason": "database unreachable",
			})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

func (h *HealthHandler) Root(c *gin.Context) {
	httpx.OK(c, gin.H{
		"service": "senjapos-api",
		"version": h.version,
		"docs":    "/openapi.yaml",
		"api":     "/api/v1",
	})
}

// MetricsHandler serves Prometheus text format (§11.3).
type MetricsHandler struct {
	render func() string
}

func NewMetricsHandler(render func() string) *MetricsHandler {
	return &MetricsHandler{render: render}
}

func (h *MetricsHandler) Get(c *gin.Context) {
	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	c.String(http.StatusOK, h.render())
}

// MediaHandler serves signed local storage URLs (404 on invalid signature to avoid enumeration).
type MediaHandler struct {
	disk *storage.LocalDisk
}

func NewMediaHandler(disk *storage.LocalDisk) *MediaHandler { return &MediaHandler{disk: disk} }

func (h *MediaHandler) Get(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("path"), "/")
	if key == "" {
		httpx.Fail(c, domain.ErrNotFound)
		return
	}
	if !h.disk.ValidSignature(key, c.Query("exp"), c.Query("sig"), time.Now()) {
		httpx.Fail(c, domain.ErrNotFound)
		return
	}
	rc, err := h.disk.Get(c.Request.Context(), key)
	if err != nil {
		httpx.Fail(c, domain.ErrNotFound)
		return
	}
	defer func() { _ = rc.Close() }()

	contentType := contentTypeFor(key)
	headers := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Cache-Control":          "private, max-age=300",
	}
	if strings.HasSuffix(key, ".svg") {
		// Sandbox user-uploaded SVGs so embedded scripts cannot run on the API origin.
		headers["Content-Security-Policy"] = "default-src 'none'; style-src 'unsafe-inline'; sandbox"
		headers["Content-Disposition"] = `attachment; filename="upload.svg"`
	}
	c.DataFromReader(http.StatusOK, -1, contentType, rc, headers)
}

func contentTypeFor(key string) string {
	switch {
	case strings.HasSuffix(key, ".jpg"), strings.HasSuffix(key, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(key, ".png"):
		return "image/png"
	case strings.HasSuffix(key, ".webp"):
		return "image/webp"
	case strings.HasSuffix(key, ".gif"):
		return "image/gif"
	case strings.HasSuffix(key, ".svg"):
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}
