package handler

import (
	"io"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/platform/storage"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// ImageHandler serves product image uploads.
//
// §9 does not define this endpoint, but §1.1 lists image upload as a required capability
// and products carry an image_url column, so the route is added deliberately and recorded
// as a deviation. The alternative was leaving the UI unable to photograph a product.
type ImageHandler struct {
	store   storage.Storage
	usecase usecase.ProductUsecase
	maxSize int64
	// prefixes are the object key prefixes this handler may write to. A caller cannot
	// choose where its bytes land beyond the product id.
	prefix string
}

// NewImageHandler builds the handler.
func NewImageHandler(store storage.Storage, products usecase.ProductUsecase, maxSize int64, prefix string) *ImageHandler {
	if prefix == "" {
		prefix = "products"
	}
	return &ImageHandler{store: store, usecase: products, maxSize: maxSize, prefix: prefix}
}

// Upload handles POST /products/:id/image.
//
// The content type is decided by MAGIC BYTES, not by the client's Content-Type header
// (§11.2): a browser or a curl command can claim anything, and the sniffed type is what
// decides whether we serve it back as an image at all.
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

	// Read one byte more than the limit so an oversized stream is detected rather than
	// silently truncated.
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
		// 415 rather than 400: the content is not an image we accept.
		httpx.Fail(c, domain.ErrUnsupportedMediaType)
		return
	}

	// The key is derived server-side from the product id, never from the client's filename.
	key := path.Join(h.prefix, id.String()+ext)
	if err := h.store.Put(ctx, key, strings.NewReader(string(data))); err != nil {
		httpx.Fail(c, err)
		return
	}

	updated, err := h.usecase.Update(ctx, actor, id, domain.ProductPatch{ImageURL: &key})
	if err != nil {
		// The bytes are stored but the row was not updated. Report the failure rather than
		// pretending success; the orphaned object is harmless and gets overwritten on retry.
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

// DetectImageExtension sniffs the real type from the leading bytes and returns the
// extension to store.
//
// SVG is deliberately NOT accepted for products. It can carry script, and it would be
// served from the API origin; the store logo endpoint accepts it as an explicit exception
// because a brand mark often has no raster form, and even there it is served as an
// attachment with a sandbox CSP.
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
