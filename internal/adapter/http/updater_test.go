package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/handler"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
)

// updaterRouter builds the real router with UPDATE_DIR set. The updater routes are public,
// so every request below deliberately carries no Authorization header.
func updaterRouter(t *testing.T, dir string) stdhttp.Handler {
	t.Helper()
	cfg := config.Config{}
	cfg.Server.BasePath = "/api/v1"
	cfg.Updates.Dir = dir
	metrics := httpx.NewMetrics()
	return New(Deps{
		Config:   cfg,
		Health:   handler.NewHealthHandler("test", "test", time.Now(), nil),
		Metrics:  handler.NewMetricsHandler(metrics.Render),
		MetricsR: metrics,
	})
}

func serve(t *testing.T, h stdhttp.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(method, path, nil))
	return rr
}

func TestUpdaterRoutesDisabledWithoutUpdateDir(t *testing.T) {
	h := updaterRouter(t, "")

	rr := serve(t, h, stdhttp.MethodGet, "/updates/latest.json")
	if rr.Code != stdhttp.StatusNotFound {
		t.Fatalf("status = %d, want 404 when UPDATE_DIR is empty", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want the API's problem document", ct)
	}
}

func TestUpdaterServesManifestWithoutAuthentication(t *testing.T) {
	dir := t.TempDir()
	manifest := `{"version":"0.2.0","notes":"rilis","pub_date":"2026-10-20T10:00:00Z","platforms":{}}`
	if err := os.WriteFile(filepath.Join(dir, "latest.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	h := updaterRouter(t, dir)

	rr := serve(t, h, stdhttp.MethodGet, "/updates/latest.json")
	if rr.Code != stdhttp.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	if got := rr.Body.String(); got != manifest {
		t.Errorf("body = %q, want the manifest verbatim", got)
	}
	if cc := rr.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store: a cached manifest pins the fleet", cc)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want JSON", ct)
	}
}

func TestUpdaterServesImmutableArtifacts(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "files"), 0o755); err != nil {
		t.Fatal(err)
	}
	const name = "SenjaPOS_0.2.0_x64-setup.exe"
	payload := []byte("MZ\x90\x00 this is not a real installer")
	if err := os.WriteFile(filepath.Join(dir, "files", name), payload, 0o644); err != nil {
		t.Fatal(err)
	}
	h := updaterRouter(t, dir)

	rr := serve(t, h, stdhttp.MethodGet, "/updates/files/"+name)
	if rr.Code != stdhttp.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	if rr.Body.String() != string(payload) {
		t.Errorf("body = %q, want the artifact bytes", rr.Body.String())
	}
	if cc := rr.Header().Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q, want an immutable versioned artifact", cc)
	}
	// A PE image has no registered extension type, so the sniffed answer is the safe
	// generic one the updater expects.
	if ct := rr.Header().Get("Content-Type"); ct != "application/octet-stream" {
		t.Errorf("Content-Type = %q, want application/octet-stream", ct)
	}
}

// The task's verification checklist uses `curl -I`, which sends HEAD. Without an explicit
// HEAD route gin answers 404 and a healthy release looks missing.
func TestUpdaterAnswersHead(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "files"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "latest.json"), []byte(`{"version":"0.2.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "files", "SenjaPOS_0.2.0_aarch64.app.tar.gz"), []byte("archive"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := updaterRouter(t, dir)

	for _, path := range []string{
		"/updates/latest.json",
		"/updates/files/SenjaPOS_0.2.0_aarch64.app.tar.gz",
	} {
		rr := serve(t, h, stdhttp.MethodHead, path)
		if rr.Code != stdhttp.StatusOK {
			t.Errorf("HEAD %s = %d, want 200", path, rr.Code)
		}
		if rr.Body.Len() != 0 {
			t.Errorf("HEAD %s wrote %d body bytes", path, rr.Body.Len())
		}
	}
}

func TestUpdaterRejectsPathsOutsideTheFilesDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "files"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Would be reachable if the name were joined without validation.
	if err := os.WriteFile(filepath.Join(dir, "secret.json"), []byte("do not serve"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := updaterRouter(t, dir)

	for _, path := range []string{
		"/updates/files/..%2Fsecret.json",
		"/updates/files/a%20b",
		"/updates/files/..",
	} {
		rr := serve(t, h, stdhttp.MethodGet, path)
		if rr.Code != stdhttp.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, rr.Code)
		}
		if strings.Contains(rr.Body.String(), "do not serve") {
			t.Errorf("GET %s leaked a file outside files/", path)
		}
	}
}

func TestValidUpdateName(t *testing.T) {
	for _, name := range []string{
		"SenjaPOS_0.2.0_x64-setup.exe",
		"SenjaPOS_0.2.0_aarch64.app.tar.gz",
		"a",
	} {
		if !validUpdateName(name) {
			t.Errorf("validUpdateName(%q) = false, want true", name)
		}
	}
	for _, name := range []string{
		"", ".", "..", "a/b", `a\b`, "a b", "a?b", "a%2Fb", strings.Repeat("a", 256),
	} {
		if validUpdateName(name) {
			t.Errorf("validUpdateName(%q) = true, want false", name)
		}
	}
}
