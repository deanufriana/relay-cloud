package handler

import (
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
