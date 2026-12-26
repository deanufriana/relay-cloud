package handler

import (
	"bytes"
	"cmp"
	"io"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"relay-cloud/internal/adapter/http/dto"
	"relay-cloud/internal/adapter/http/middleware"
	"relay-cloud/internal/domain"
	"relay-cloud/internal/platform/httpx"
	"relay-cloud/internal/platform/storage"
	"relay-cloud/internal/usecase"
)

// ImageHandler serves product image uploads (deviation from §9; see README).
type ImageHandler struct {
	store   storage.Storage
	usecase usecase.ProductUsecase
	maxSize int64
	prefix  string
}

func NewImageHandler(store storage.Storage, products usecase.ProductUsecase, maxSize int64, prefix string) *ImageHandler {
	prefix = cmp.Or(prefix, "products")
	return &ImageHandler{store: store, usecase: products, maxSize: maxSize, prefix: prefix}
}

// Upload validates content type by magic bytes, not the Content-Type header (§11.2).
func (h *ImageHandler) Upload(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	actor := middleware.MustActor(c)

	// Confirm the product exists in this store before accepting bytes for it.
	if _, err := h.usecase.Get(ctx, actor, id); err != nil {
		httpx.Fail(c, err)
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		httpx.Fail(c, domain.NewValidation("file is required",
			domain.FieldError{Field: "file", Message: "multipart field \"file\" is required"}))
		return
	}
	defer func() { _ = file.Close() }()

	if header.Size > h.maxSize {
		httpx.Fail(c, domain.ErrPayloadTooLarge)
		return
	}

	// Read limit+1 bytes so oversized streams are rejected rather than truncated.
	data, err := io.ReadAll(io.LimitReader(file, h.maxSize+1))
	if err != nil {
		httpx.Fail(c, domain.NewValidation("file could not be read",
			domain.FieldError{Field: "file", Message: err.Error()}))
		return
	}
	if int64(len(data)) > h.maxSize {
		httpx.Fail(c, domain.ErrPayloadTooLarge)
		return
	}
	if len(data) == 0 {
		httpx.Fail(c, domain.NewValidation("file is empty",
			domain.FieldError{Field: "file", Message: "no content"}))
		return
	}

	ext, ok := DetectImageExtension(data)
	if !ok {
		httpx.Fail(c, domain.ErrUnsupportedMediaType)
		return
	}

	// Key derives from product id, never client filename.
	key := path.Join(h.prefix, id.String()+ext)
	if err := h.store.Put(ctx, key, bytes.NewReader(data)); err != nil {
		httpx.Fail(c, err)
		return
	}

	updated, err := h.usecase.Update(ctx, actor, id, domain.ProductPatch{ImageURL: &key})
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	httpx.OK(c, gin.H{
		"imageUrl": h.store.URLFor(key),
		"key":      key,
		"product":  productSummary(updated),
	})
}

func productSummary(p domain.Product) gin.H {
	return gin.H{"id": p.ID, "imageUrl": p.ImageURL}
}

func resolveImageURL(raw string, urlFor func(string) string) string {
	if raw == "" || urlFor == nil {
		return raw
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") ||
		strings.HasPrefix(raw, "data:") || strings.HasPrefix(raw, "/") {
		return raw
	}
	return urlFor(raw)
}

func signProductImage(p dto.ProductResponse, urlFor func(string) string) dto.ProductResponse {
	p.ImageURL = resolveImageURL(p.ImageURL, urlFor)
	return p
}

func signProductImages(items []dto.ProductResponse, urlFor func(string) string) []dto.ProductResponse {
	for i := range items {
		items[i].ImageURL = resolveImageURL(items[i].ImageURL, urlFor)
	}
	return items
}

// DetectImageExtension sniffs magic bytes; SVG is excluded to prevent script hosting.
func DetectImageExtension(data []byte) (string, bool) {
	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return ".jpg", true
	case len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n":
		return ".png", true
	case len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a"):
		return ".gif", true
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return ".webp", true
	default:
		return "", false
	}
}
