package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/platform/storage"
)

// The health and media handlers. Both are small, and both are the first thing an orchestrator or
// a browser touches, so their failure modes matter more than their size suggests.

func healthRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHealthHandler("test", "test", time.Now(), nil)
	r.GET("/healthz", h.Liveness)
	r.GET("/readyz", h.Readiness)
	r.GET("/", h.Root)
	return r
}

// Liveness answers while the process is running; it must not depend on the database, or a brief
// database blip would restart a healthy container.
func TestHealthLivenessIsIndependentOfTheDatabase(t *testing.T) {
	r := healthRouter()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("liveness = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, field := range []string{`"status":"ok"`, `"service"`, `"version"`} {
		if !strings.Contains(body, field) {
			t.Errorf("liveness body is missing %s: %s", field, body)
		}
	}
}

// Readiness is where a broken database must show. A nil checker means "no database configured"
// and is treated as ready, which is what the test harness uses; a checker that fails is a 503.
func TestHealthReadinessReflectsTheDatabase(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		name    string
		checker ReadyChecker
		want    int
	}{
		{"no checker configured", nil, http.StatusOK},
		{"database reachable", stubReady{err: nil}, http.StatusOK},
		{"database unreachable", stubReady{err: errStub}, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/readyz", NewHealthHandler("test", "test", time.Now(), tc.checker).Readiness)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			if w.Code != tc.want {
				t.Errorf("readiness = %d, want %d: %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

// stubReady is the narrow ReadyChecker the handler needs.
type stubReady struct{ err error }

func (s stubReady) Ping(context.Context) error { return s.err }

var errStub = errors.New("database is down")

// Root is the unprefixed alias orchestrators sometimes probe.
func TestHealthRootAnswers(t *testing.T) {
	r := healthRouter()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK {
		t.Errorf("root = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "senjapos") {
		t.Errorf("root body = %s", w.Body.String())
	}
}

// Media is authorised by a signed URL rather than a bearer token, because an <img src> cannot
// send a header. Every refusal here is a 404: a browser must not learn whether a key exists.
func TestMediaHandlerRequiresAValidSignature(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	disk, err := storage.NewLocalDisk(storage.LocalOptions{
		Root: dir, SigningKey: "test-signing-key", MediaPrefix: "/media",
	})
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "logos"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "logos", "a.png"), []byte("\x89PNG"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	r.GET("/media/*path", NewMediaHandler(disk).Get)

	// A fresh signed URL works, with the type taken from the extension.
	signed := disk.URLFor("logos/a.png")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, signed, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("signed media = %d: %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", ct)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("media is served without nosniff")
	}
	if !strings.Contains(w.Header().Get("Cache-Control"), "private") {
		t.Errorf("Cache-Control = %q, want private: media is per-store", w.Header().Get("Cache-Control"))
	}

	// Tampering with the signature is refused.
	parsed, err := url.Parse(signed)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	q.Set("sig", "not-the-signature")
	parsed.RawQuery = q.Encode()
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, parsed.String(), nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("bad signature = %d, want 404", w.Code)
	}

	// No signature at all is refused.
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/logos/a.png", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("unsigned media = %d, want 404", w.Code)
	}

	// A signed key that does not exist is a 404, not a 500.
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, disk.URLFor("logos/missing.png"), nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("missing object = %d, want 404", w.Code)
	}

	// An empty key is refused before any storage call.
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("empty key = %d, want 404", w.Code)
	}
}

// An SVG is served as an attachment under a sandbox policy: user-uploaded SVG can carry script,
// and it must never execute on the API origin.
func TestMediaHandlerSandboxesSVG(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	disk, err := storage.NewLocalDisk(storage.LocalOptions{
		Root: dir, SigningKey: "test-signing-key", MediaPrefix: "/media",
	})
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "logo.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	r.GET("/media/*path", NewMediaHandler(disk).Get)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, disk.URLFor("logo.svg"), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("svg = %d", w.Code)
	}
	if w.Header().Get("Content-Security-Policy") == "" {
		t.Error("an SVG is served without a CSP sandbox")
	}
	if !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") {
		t.Errorf("Content-Disposition = %q, want an attachment", w.Header().Get("Content-Disposition"))
	}
}
