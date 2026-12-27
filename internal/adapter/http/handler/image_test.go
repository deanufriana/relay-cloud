package handler

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color" //nolint:misspell // Go standard library package name
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestProductFilterUsesConfiguredMaxPerPage(t *testing.T) {
	for _, maxPerPage := range []int{100, 7} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/products?perPage=500", nil)

		f := productFilterFrom(c, maxPerPage)
		require.Equal(t, maxPerPage, f.PerPage,
			"perPage must clamp to the configured max, not a hardcoded one")
	}
}

// §11.2: magic-byte sniffing.
func TestDetectImageExtension(t *testing.T) {
	jpg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, []byte("JFIF....")...)
	png := append([]byte("\x89PNG\r\n\x1a\n"), []byte{0x00, 0x01, 0x02}...)
	gif := []byte("GIF89a....")
	webp := append([]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), []byte{0x00}...)

	accepted := []struct {
		name string
		data []byte
		want string
	}{
		{"jpeg", jpg, ".jpg"},
		{"png", png, ".png"},
		{"gif87a", []byte("GIF87a...."), ".gif"},
		{"gif89a", gif, ".gif"},
		{"webp", webp, ".webp"},
	}
	for _, tc := range accepted {
		t.Run(tc.name, func(t *testing.T) {
			ext, ok := DetectImageExtension(tc.data)
			require.True(t, ok, "should be accepted")
			require.Equal(t, tc.want, ext)
		})
	}

	rejected := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"html", []byte("<html><body>hi</body></html>")},
		{"plain text", []byte("just some text")},
		{"script", []byte("<script>alert(1)</script>")},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`)},
		{"pdf", []byte("%PDF-1.7\n")},
		{"zip", []byte("PK\x03\x04")},
		// A truncated header must not be accepted.
		{"one byte", []byte{0xFF}},
		{"truncated png magic", []byte("\x89PNG")},
		// RIFF without the WEBP fourcc is a different container.
		{"riff wav", append([]byte("RIFF\x00\x00\x00\x00WAVEfmt "), 0x00)},
	}
	for _, tc := range rejected {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			if ext, ok := DetectImageExtension(tc.data); ok {
				t.Errorf("should have been rejected, got %q", ext)
			}
		})
	}
}

func TestSVGIsNeverAcceptedAsAProductImage(t *testing.T) {
	svgs := [][]byte{
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`),
		[]byte(`<?xml version="1.0"?><svg onload="alert(1)"></svg>`),
		[]byte(`<svg><script>alert(1)</script></svg>`),
	}
	for _, data := range svgs {
		if _, ok := DetectImageExtension(data); ok {
			t.Errorf("svg accepted: %q", data)
		}
	}
}

func TestResolveImageURL(t *testing.T) {
	signer := func(key string) string { return "/media/" + key + "?sig=abc" }
	tests := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{"products/abc.jpg", "/media/products/abc.jpg?sig=abc"},
		{"/media/already-signed.jpg?sig=1", "/media/already-signed.jpg?sig=1"},
		{"https://cdn.example.com/a.jpg", "https://cdn.example.com/a.jpg"},
		{"http://cdn.example.com/a.jpg", "http://cdn.example.com/a.jpg"},
		{"data:image/png;base64,abc", "data:image/png;base64,abc"},
	}
	for _, tc := range tests {
		require.Equal(t, tc.want, resolveImageURL(tc.raw, signer))
	}
	require.Equal(t, "products/abc.jpg", resolveImageURL("products/abc.jpg", nil))
}

func TestFitWithin(t *testing.T) {
	tests := []struct {
		w, h, maxDim int
		wantW, wantH int
	}{
		{200, 150, 512, 200, 150},
		{512, 512, 512, 512, 512},
		{1024, 512, 512, 512, 256},
		{512, 1024, 512, 256, 512},
		{1000, 1, 512, 512, 1},
	}
	for _, tc := range tests {
		gotW, gotH := fitWithin(tc.w, tc.h, tc.maxDim)
		require.Equal(t, tc.wantW, gotW)
		require.Equal(t, tc.wantH, gotH)
	}
}

func TestCompressImageResizesLargePNGToJPEG(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1600, 1200))
	for y := range 1200 {
		for x := range 1600 {
			n := (x*73 + y*151 + x*y) % 256
			src.Set(x, y, color.RGBA{R: uint8(n), G: uint8((n + x) % 256), B: uint8((n + y) % 256), A: 255}) //nolint:misspell // stdlib identifier
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, src))

	out, ext, err := compressImage(buf.Bytes(), ".png")
	require.NoError(t, err)
	require.Equal(t, ".jpg", ext)
	require.Less(t, len(out), buf.Len())

	decoded, format, err := image.Decode(bytes.NewReader(out))
	require.NoError(t, err)
	require.Equal(t, "jpeg", format)
	require.Equal(t, 800, decoded.Bounds().Dx())
	require.Equal(t, 600, decoded.Bounds().Dy())
}

func TestCompressImageSkipsAlreadySizedJPEG(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 640, 480))
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, src, &jpeg.Options{Quality: 95}))

	out, ext, err := compressImage(buf.Bytes(), ".jpg")
	require.NoError(t, err)
	require.Equal(t, ".jpg", ext)
	require.Equal(t, buf.Bytes(), out, "must not re-encode already-sized JPEG")
}

func TestCompressImageSkipsDecompressionBomb(t *testing.T) {
	// Build a minimal PNG signature + IHDR claiming 20000x20000 pixels (1.6 GB RGBA).
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 20000)
	binary.BigEndian.PutUint32(ihdr[4:8], 20000)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 6 // RGBA

	var buf bytes.Buffer
	buf.WriteString("\x89PNG\r\n\x1a\n")
	_ = binary.Write(&buf, binary.BigEndian, uint32(len(ihdr)))
	buf.WriteString("IHDR")
	buf.Write(ihdr)
	_ = binary.Write(&buf, binary.BigEndian, crc32.ChecksumIEEE(append([]byte("IHDR"), ihdr...)))

	out, ext, err := compressImage(buf.Bytes(), ".png")
	require.Error(t, err, "must reject oversized pixel count via DecodeConfig without allocating")
	require.Empty(t, out)
	require.Empty(t, ext)
}

func TestCompressImageRejectsTruncatedHeader(t *testing.T) {
	raw := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0x00}, 32)...)
	out, ext, err := compressImage(raw, ".png")
	require.Error(t, err)
	require.Empty(t, out)
	require.Empty(t, ext)
}

func TestCompressImageFlattensTransparencyToWhite(t *testing.T) {
	// Fully transparent 1000x1000 PNG should decode as near-white after JPEG encoding.
	src := image.NewNRGBA(image.Rect(0, 0, 1000, 1000))
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, src))

	out, ext, err := compressImage(buf.Bytes(), ".png")
	require.NoError(t, err)
	require.Equal(t, ".jpg", ext)

	decoded, _, err := image.Decode(bytes.NewReader(out))
	require.NoError(t, err)
	r, g, b, _ := decoded.At(0, 0).RGBA()
	require.Greater(t, r>>8, uint32(250))
	require.Greater(t, g>>8, uint32(250))
	require.Greater(t, b>>8, uint32(250))
}
