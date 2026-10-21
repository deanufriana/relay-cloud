package storage

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// LocalDisk. The two things that matter are that a key can never escape the root, and that a
// media URL cannot be forged or replayed past its expiry.

func newDisk(t *testing.T) *LocalDisk {
	t.Helper()
	disk, err := NewLocalDisk(LocalOptions{Root: t.TempDir(), SigningKey: "k"})
	if err != nil {
		t.Fatalf("NewLocalDisk: %v", err)
	}
	return disk
}

func TestNewLocalDiskRequiresARoot(t *testing.T) {
	if _, err := NewLocalDisk(LocalOptions{}); err == nil {
		t.Error("a disk with no root was accepted")
	}
}

func TestLocalDiskPutGetDelete(t *testing.T) {
	disk := newDisk(t)
	ctx := context.Background()

	if err := disk.Put(ctx, "products/a.txt", strings.NewReader("hello")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	rc, err := disk.Get(ctx, "products/a.txt")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	body := make([]byte, 5)
	if _, err := rc.Read(body); err != nil {
		t.Fatalf("read: %v", err)
	}
	_ = rc.Close()
	if string(body) != "hello" {
		t.Errorf("body = %q, want hello", body)
	}

	if err := disk.Delete(ctx, "products/a.txt"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := disk.Get(ctx, "products/a.txt"); err == nil {
		t.Error("a deleted object is still readable")
	}

	// Reading something that was never written is ErrNotFound, not a path error.
	if _, err := disk.Get(ctx, "products/never.txt"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(missing) = %v, want ErrNotFound", err)
	}
	// Deleting something absent is a no-op rather than an error.
	if err := disk.Delete(ctx, "products/never.txt"); err != nil {
		t.Errorf("Delete(missing) = %v, want nil", err)
	}
}

// A key is attacker-controlled (it comes from a multipart filename), so a ".." anywhere is
// refused outright rather than cleaned into a different key.
func TestLocalDiskRefusesTraversal(t *testing.T) {
	disk := newDisk(t)
	ctx := context.Background()

	for _, key := range []string{
		"../escape.txt",
		"products/../../escape.txt",
		"/../escape.txt",
	} {
		if err := disk.Put(ctx, key, strings.NewReader("nope")); err == nil {
			t.Errorf("Put(%q) was accepted", key)
		}
		if _, err := disk.Get(ctx, key); err == nil {
			t.Errorf("Get(%q) was accepted", key)
		}
	}
}

// URLFor signs a key with an expiry; ValidSignature checks the HMAC and the clock.
func TestLocalDiskSignatures(t *testing.T) {
	disk := newDisk(t)
	signed := disk.URLFor("products/a.png")
	if !strings.HasPrefix(signed, "/media/products/a.png?") {
		t.Fatalf("URLFor = %q, want the media prefix and the key", signed)
	}
	if disk.URLFor("") != "" {
		t.Error("URLFor(\"\") should be empty, not a signed empty key")
	}

	// Pull exp/sig out the way the handler does.
	exp, sig := queryPair(t, signed)
	if !disk.ValidSignature("products/a.png", exp, sig, time.Now()) {
		t.Error("a freshly signed URL did not verify")
	}
	// A different key does not verify against that signature.
	if disk.ValidSignature("products/b.png", exp, sig, time.Now()) {
		t.Error("a signature verified for a different key")
	}
	// A malformed expiry is refused rather than treated as "never expires".
	if disk.ValidSignature("products/a.png", "soon", sig, time.Now()) {
		t.Error("a non-numeric expiry was accepted")
	}
	// An expired URL is refused even with a correct signature. The disk's TTL is ten minutes, so
	// ask it to validate at a time past the expiry.
	later := time.Now().Add(time.Hour)
	if disk.ValidSignature("products/a.png", exp, sig, later) {
		t.Error("an expired signature was accepted")
	}
}

// A signed URL is only as good as the key it was signed with.
func TestLocalDiskSignatureNeedsTheRightKey(t *testing.T) {
	other, err := NewLocalDisk(LocalOptions{Root: t.TempDir(), SigningKey: "a-different-key"})
	if err != nil {
		t.Fatal(err)
	}
	disk := newDisk(t)
	exp, sig := queryPair(t, disk.URLFor("products/a.png"))
	if other.ValidSignature("products/a.png", exp, sig, time.Now()) {
		t.Error("a signature made with one key verified under another")
	}
}

// queryPair splits a signed URL into its exp and sig query values.
func queryPair(t *testing.T, raw string) (string, string) {
	t.Helper()
	idx := strings.Index(raw, "?")
	if idx < 0 {
		t.Fatalf("signed URL has no query: %q", raw)
	}
	var exp, sig string
	for _, pair := range strings.Split(raw[idx+1:], "&") {
		key, value, _ := strings.Cut(pair, "=")
		switch key {
		case "exp":
			exp = value
		case "sig":
			sig = value
		}
	}
	if exp == "" || sig == "" {
		t.Fatalf("signed URL is missing exp or sig: %q", raw)
	}
	return exp, sig
}
