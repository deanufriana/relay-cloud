// Package license signs Ed25519 licence claims verified offline by terminals.
package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"strings"
)

type Signer struct {
	private ed25519.PrivateKey
}

func NewSigner(key []byte) (*Signer, error) {
	raw, err := decodeKey(key)
	if err != nil {
		return nil, err
	}
	if len(raw) != ed25519.SeedSize && len(raw) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("license: private key is %d bytes, want 32 or 64", len(raw))
	}
	return &Signer{private: ed25519.PrivateKey(raw)}, nil
}

func GenerateSigner() (*Signer, string, error) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, "", err
	}
	return &Signer{private: priv}, base64.RawURLEncoding.EncodeToString(pub), nil
}

func (s *Signer) PublicKey() string {
	return base64.RawURLEncoding.EncodeToString(s.private.Public().(ed25519.PublicKey))
}

func (s *Signer) PrivateKeyBase64() string {
	return base64.RawURLEncoding.EncodeToString(s.private)
}

// Sign signs raw payload bytes as-is (avoids re-marshalling drift).
func (s *Signer) Sign(payload []byte) (string, error) {
	if len(s.private) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("license: signer has no private key")
	}
	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(s.private, payload)), nil
}

// decodeKey accepts raw 32/64-byte keys, base64/base64url, PEM-ish, or base64:<...>.
func decodeKey(key []byte) ([]byte, error) {
	// Check untrimmed raw length first so random whitespace bytes aren't stripped.
	if len(key) == ed25519.SeedSize || len(key) == ed25519.PrivateKeySize {
		return key, nil
	}

	text := strings.TrimSpace(string(key))
	if text == "" {
		return nil, fmt.Errorf("license: signing key is empty")
	}

	if len(text) == ed25519.SeedSize || len(text) == ed25519.PrivateKeySize {
		return []byte(text), nil
	}

	if begin := strings.Index(text, "-----BEGIN"); begin >= 0 {
		if end := strings.Index(text, "-----END"); end > begin {
			text = strings.TrimSpace(text[begin:end])
		}
	}
	text = strings.TrimPrefix(text, "base64:")
	text = strings.ReplaceAll(text, "\n", "")
	text = strings.ReplaceAll(text, "\r", "")

	for _, enc := range []*base64.Encoding{
		base64.RawURLEncoding, base64.URLEncoding,
		base64.RawStdEncoding, base64.StdEncoding,
	} {
		if raw, err := enc.DecodeString(text); err == nil {
			return raw, nil
		}
	}
	return []byte(text), nil
}
