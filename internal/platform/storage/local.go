package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ErrNotFound is returned by Get and Delete for a missing key.
var ErrNotFound = errors.New("storage: object not found")

// LocalDisk keeps objects under a root directory. It is the v1 default: running
// MinIO for one 2 MB logo and ~300 product photos is real operator overhead for no
// benefit at this scale (§5.4).
type LocalDisk struct {
	root string
	// mediaPrefix is the public path segment, e.g. "/media".
	mediaPrefix string
	// signingKey authorises short-lived media URLs. An <img src> cannot carry an
	// Authorization header, so bearer-only media would be unusable by the SPA.
	signingKey []byte
	urlTTL     time.Duration
}

// LocalOptions configures LocalDisk.
type LocalOptions struct {
	Root        string
	SigningKey  string
	URLTTL      time.Duration
	MediaPrefix string
}

// NewLocalDisk creates the root directory if needed.
func NewLocalDisk(opts LocalOptions) (*LocalDisk, error) {
	if opts.Root == "" {
		return nil, errors.New("storage: root is required")
	}
	if err := os.MkdirAll(opts.Root, 0o750); err != nil {
		return nil, fmt.Errorf("storage: create root: %w", err)
	}
	if opts.MediaPrefix == "" {
		opts.MediaPrefix = "/media"
	}
	if opts.URLTTL <= 0 {
		opts.URLTTL = 10 * time.Minute
	}
	return &LocalDisk{
		root:        opts.Root,
		mediaPrefix: strings.TrimSuffix(opts.MediaPrefix, "/"),
		signingKey:  []byte(opts.SigningKey),
		urlTTL:      opts.URLTTL,
	}, nil
}

// Put streams r to root/key via a temporary file and an atomic rename, so a crashed
// upload can never leave a half-written object behind.
func (d *LocalDisk) Put(ctx context.Context, key string, r io.Reader) error {
	path, err := d.resolve(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("storage: mkdir: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".upload-*")
	if err != nil {
		return fmt.Errorf("storage: temp file: %w", err)
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name()) // no-op once the rename succeeded
	}()

	if _, err := io.Copy(tmp, r); err != nil {
		return fmt.Errorf("storage: copy: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("storage: sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("storage: close: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("storage: rename: %w", err)
	}
	return nil
}

func (d *LocalDisk) Get(_ context.Context, key string) (io.ReadCloser, error) {
	rel, err := d.relativeKey(key)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(d.root)
	if err != nil {
		return nil, fmt.Errorf("storage: open root: %w", err)
	}
	defer func() { _ = root.Close() }()
	f, err := root.Open(rel)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("storage: open: %w", err)
	}
	return f, nil
}

func (d *LocalDisk) Delete(_ context.Context, key string) error {
	rel, err := d.relativeKey(key)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(d.root)
	if err != nil {
		return fmt.Errorf("storage: open root: %w", err)
	}
	defer func() { _ = root.Close() }()
	if err := root.Remove(rel); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage: delete: %w", err)
	}
	return nil
}

// URLFor returns a signed, expiring URL:
//
//	/media/products/BRG-001.jpg?exp=1767225600&sig=<base64url hmac>
//
// The signature covers the key and the expiry, so a URL cannot be edited to read a
// different key or to live forever.
func (d *LocalDisk) URLFor(key string) string {
	if key == "" {
		return ""
	}
	exp := time.Now().Add(d.urlTTL).Unix()
	return fmt.Sprintf("%s/%s?%s", d.mediaPrefix, escapeKey(key),
		url.Values{"exp": {strconv.FormatInt(exp, 10)}, "sig": {d.sign(key, exp)}}.Encode())
}

// ValidSignature verifies a media request's exp/sig pair against a key.
func (d *LocalDisk) ValidSignature(key, expRaw, sig string, now time.Time) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil {
		return false
	}
	if now.Unix() > exp {
		return false
	}
	want := d.sign(key, exp)
	// Constant-time compare: a byte-by-byte early exit leaks the signature.
	return hmac.Equal([]byte(want), []byte(sig))
}

func (d *LocalDisk) sign(key string, exp int64) string {
	mac := hmac.New(sha256.New, d.signingKey)
	fmt.Fprintf(mac, "%s\n%d", key, exp)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// resolve maps a key to an absolute path and refuses to escape the root. A key is
// attacker-controlled (it comes from a multipart filename), so traversal is blocked here
// rather than trusted.
//
// Two separate defences, because either alone is insufficient:
//
//  1. A ".." segment is REFUSED outright. filepath.Clean would happily rewrite
//     "../products/a.jpg" into "/products/a.jpg", which stays inside the root but
//     silently changes the key the caller asked for - the stored key and the key later
//     used to build a URL would disagree.
//  2. The joined path is checked against the root, so no future edit to the cleaning step
//     can turn this into a write outside the storage directory.
func (d *LocalDisk) relativeKey(key string) (string, error) {
	trimmed := strings.TrimPrefix(key, "/")
	for seg := range strings.SplitSeq(trimmed, "/") {
		if seg == ".." {
			return "", fmt.Errorf("storage: invalid key %q", key)
		}
	}
	clean := filepath.Clean("/" + trimmed)
	if clean == "/" {
		return "", fmt.Errorf("storage: invalid key %q", key)
	}
	return strings.TrimPrefix(clean, "/"), nil
}

func (d *LocalDisk) resolve(key string) (string, error) {
	rel, err := d.relativeKey(key)
	if err != nil {
		return "", err
	}
	abs := filepath.Join(d.root, rel)
	rootAbs, err := filepath.Abs(d.root)
	if err != nil {
		return "", fmt.Errorf("storage: abs root: %w", err)
	}
	if !strings.HasPrefix(abs, rootAbs+string(os.PathSeparator)) {
		return "", fmt.Errorf("storage: key %q escapes root", key)
	}
	return abs, nil
}

// escapeKey keeps the path segments readable while escaping anything unsafe.
func escapeKey(key string) string {
	parts := strings.Split(strings.Trim(key, "/"), "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}
