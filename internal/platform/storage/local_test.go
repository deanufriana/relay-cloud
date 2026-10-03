package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newDisk(t *testing.T) *LocalDisk {
	t.Helper()
	d, err := NewLocalDisk(LocalOptions{
		Root:        t.TempDir(),
		SigningKey:  "test-signing-key",
		URLTTL:      10 * time.Minute,
		MediaPrefix: "/media",
	})
	if err != nil {
		t.Fatalf("NewLocalDisk: %v", err)
	}
	return d
}

func TestPutGetDeleteRoundTrip(t *testing.T) {
	d := newDisk(t)
	ctx := context.Background()

	if err := d.Put(ctx, "products/BRG-001.jpg", strings.NewReader("binary-ish")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	rc, err := d.Get(ctx, "products/BRG-001.jpg")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	body, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(body) != "binary-ish" {
		t.Errorf("content = %q", body)
	}

	if err := d.Delete(ctx, "products/BRG-001.jpg"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := d.Get(ctx, "products/BRG-001.jpg"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after Delete = %v, want ErrNotFound", err)
	}
	// Deleting again must not be an error.
	if err := d.Delete(ctx, "products/BRG-001.jpg"); err != nil {
		t.Errorf("second Delete: %v", err)
	}
}

// The key comes from a multipart filename, so traversal has to be blocked here rather
// than trusted.
func TestPathTraversalIsRefused(t *testing.T) {
	d := newDisk(t)
	ctx := context.Background()

	for _, key := range []string{
		"../etc/passwd",
		"products/../../escape.txt",
		"/../outside.txt",
		"..",
		"",
	} {
		if err := d.Put(ctx, key, strings.NewReader("x")); err == nil {
			t.Errorf("Put(%q) should have been refused", key)
		}
		if _, err := d.Get(ctx, key); err == nil {
			t.Errorf("Get(%q) should have been refused", key)
		}
	}
}

// Nothing may be written outside the configured root.
func TestKeysCannotEscapeRoot(t *testing.T) {
	root := t.TempDir()
	d, err := NewLocalDisk(LocalOptions{Root: root, SigningKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(filepath.Dir(root), "escaped.txt")

	if err := d.Put(context.Background(), "../escaped.txt", strings.NewReader("nope")); err == nil {
		t.Fatal("traversal write should fail")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a file was written outside the storage root")
	}
}

// An <img src> cannot send an Authorization header, so media is served behind a signed
// URL. The signature must cover both the key and the expiry, and must be constant-time.
func TestSignedMediaURLs(t *testing.T) {
	d := newDisk(t)
	now := time.Now()

	url := d.URLFor("products/BRG-001.jpg")
	if !strings.HasPrefix(url, "/media/products/BRG-001.jpg?") {
		t.Errorf("URLFor = %q, want a /media path", url)
	}
	if !strings.Contains(url, "exp=") || !strings.Contains(url, "sig=") {
		t.Errorf("URLFor = %q, missing exp/sig", url)
	}

	exp, sig := extract(t, url)
	if !d.ValidSignature("products/BRG-001.jpg", exp, sig, now) {
		t.Error("a freshly minted URL must validate")
	}
	// Editing the key invalidates the URL: it is scoped to one object.
	if d.ValidSignature("products/OTHER.jpg", exp, sig, now) {
		t.Error("a signature must not work for another key")
	}
	// Extending the expiry invalidates it too.
	if d.ValidSignature("products/BRG-001.jpg", futureExp(exp), sig, now) {
		t.Error("a signature must not survive an extended expiry")
	}
	// Expired URLs are refused.
	if d.ValidSignature("products/BRG-001.jpg", exp, sig, now.Add(2*time.Hour)) {
		t.Error("an expired URL must not validate")
	}
	if d.ValidSignature("products/BRG-001.jpg", "not-a-number", sig, now) {
		t.Error("a malformed expiry must be refused")
	}
	if d.ValidSignature("products/BRG-001.jpg", exp, "wrong", now) {
		t.Error("a wrong signature must be refused")
	}
	if got := d.URLFor(""); got != "" {
		t.Errorf("URLFor(\"\") = %q, want empty", got)
	}
}

func TestExtractFailsWithoutRoot(t *testing.T) {
	if _, err := NewLocalDisk(LocalOptions{}); err == nil {
		t.Error("an empty root must be rejected")
	}
}

func extract(t *testing.T, url string) (exp, sig string) {
	t.Helper()
	_, q, ok := strings.Cut(url, "?")
	if !ok {
		t.Fatalf("no query in %q", url)
	}
	for _, part := range strings.Split(q, "&") {
		k, v, _ := strings.Cut(part, "=")
		switch k {
		case "exp":
			exp = v
		case "sig":
			sig = v
		}
	}
	if exp == "" || sig == "" {
		t.Fatalf("query %q missing exp or sig", q)
	}
	return exp, sig
}

func futureExp(exp string) string {
	var n int64
	for _, r := range exp {
		n = n*10 + int64(r-'0')
	}
	return itoa(n + 86400)
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
