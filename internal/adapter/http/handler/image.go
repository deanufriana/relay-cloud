package handler

import (
	"bytes"
	"cmp"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"tunaique-cloud/internal/adapter/http/dto"
	"tunaique-cloud/internal/adapter/http/middleware"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/platform/storage"
	"tunaique-cloud/internal/usecase"
)

const (
	maxProductImageDim    = 800
	maxProductImagePixels = 25_000_000
	productJPEGQuality    = 85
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
	before, err := h.usecase.Get(ctx, actor, id)
	if err != nil {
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

	data, ext, err = compressImage(data, ext)
	if err != nil {
		httpx.Fail(c, err)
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
		if before.ImageURL != key {
			_ = h.store.Delete(ctx, key)
		}
		httpx.Fail(c, err)
		return
	}
	if before.ImageURL != "" && before.ImageURL != key && isStoredKey(before.ImageURL) {
		_ = h.store.Delete(ctx, before.ImageURL)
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
	if raw == "" || urlFor == nil || !isStoredKey(raw) {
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

// compressImage downscales images larger than maxProductImageDim and re-encodes
// as JPEG. Invalid or oversized images are rejected instead of stored verbatim. If the
// original is already within bounds and smaller, the original bytes and extension are kept.
func compressImage(data []byte, ext string) ([]byte, string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, "", domain.NewValidation("invalid image",
			domain.FieldError{Field: "file", Message: "file is not a valid image"})
	}
	// Reject decompression bombs before allocating the full pixel buffer.
	if int64(cfg.Width)*int64(cfg.Height) > maxProductImagePixels {
		return nil, "", domain.NewValidation("invalid image",
			domain.FieldError{Field: "file", Message: "image dimensions are too large"})
	}

	dstW, dstH := fitWithin(cfg.Width, cfg.Height, maxProductImageDim)
	resized := dstW != cfg.Width || dstH != cfg.Height

	// Never re-encode already-sized lossy formats (avoids double compression from client uploads).
	if !resized && (ext == ".webp" || ext == ".jpg") {
		return data, ext, nil
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", domain.NewValidation("invalid image",
			domain.FieldError{Field: "file", Message: "image could not be decoded"})
	}
	bounds := src.Bounds()

	// Composite onto white so transparent PNG/WebP backgrounds do not turn black in JPEG.
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	if resized {
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	} else {
		draw.Draw(dst, dst.Bounds(), src, bounds.Min, draw.Over)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: productJPEGQuality}); err != nil {
		return nil, "", domain.NewValidation("invalid image",
			domain.FieldError{Field: "file", Message: "image could not be encoded"})
	}
	if !resized && buf.Len() >= len(data) {
		return data, ext, nil
	}
	return buf.Bytes(), ".jpg", nil
}

func isStoredKey(raw string) bool {
	return !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") &&
		!strings.HasPrefix(raw, "data:") && !strings.HasPrefix(raw, "/")
}

func fitWithin(w, h, maxDim int) (int, int) {
	if w <= maxDim && h <= maxDim {
		return w, h
	}
	if w >= h {
		return maxDim, max(1, (h*maxDim+w/2)/w)
	}
	return max(1, (w*maxDim+h/2)/h), maxDim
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
