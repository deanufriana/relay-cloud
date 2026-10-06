// Package license signs the licence claim a terminal verifies offline.
//
// Ed25519, and asymmetric on purpose. The server holds the private key; the app ships only
// the public key. A terminal with no network can therefore prove a claim is genuine, and no
// copy of the app can mint one, which is the entire reason the offline check is worth
// having at all. A shared secret would mean every installed copy was an issuing machine.
package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
)

// Signer signs claims with the store's private key.
type Signer struct {
	private ed25519.PrivateKey
}

// NewSigner takes the private key as raw 32 or 64 bytes, or as base64 of either.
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

// GenerateSigner mints a key pair and returns the signer plus the public key to embed in the
// app. This is for `make license-key` and for a dev server with no key configured.
func GenerateSigner() (*Signer, string, error) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, "", err
	}
	return &Signer{private: priv}, base64.RawURLEncoding.EncodeToString(pub), nil
}

// PublicKey is the raw 32-byte key in base64url without padding, which is the form the app
// embeds and the form `decodeKey` accepts back.
func (s *Signer) PublicKey() string {
	return base64.RawURLEncoding.EncodeToString(s.private.Public().(ed25519.PublicKey))
}

// PrivateKeyBase64 is the 64-byte private key, base64url encoded, for printing into an env
// file. It is deliberately a separate method from PublicKey: nothing in the request path
// should reach for the private key by accident.
func (s *Signer) PrivateKeyBase64() string {
	return base64.RawURLEncoding.EncodeToString(s.private)
}

// Sign returns the signature over exactly the bytes it is given, base64url encoded.
//
// The payload is signed as already-encoded text rather than as a re-marshalled struct: a
// signature that depends on field order or float formatting agreeing twice is not a
// signature, it is a coincidence.
func (s *Signer) Sign(payload []byte) (string, error) {
	if len(s.private) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("license: signer has no private key")
	}
	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(s.private, payload)), nil
}

// decodeKey accepts raw bytes, standard base64, base64url with or without padding, and the
// PEM-ish `base64:<...>` form an env var tends to arrive in.
func decodeKey(key []byte) ([]byte, error) {
	// An exact key length is unambiguous, so it wins over every decoding — and it is checked
	// on the UNTRIMMED bytes. Raw key material is random, so a byte that happens to be a
	// space or newline would otherwise be trimmed away and turn a valid 32-byte key into a
	// 31-byte rejection roughly once in thirty generations.
	if len(key) == ed25519.SeedSize || len(key) == ed25519.PrivateKeySize {
		return key, nil
	}

	text := trimSpace(string(key))
	if text == "" {
		return nil, fmt.Errorf("license: signing key is empty")
	}

	// The trimmed form may be the exact length too (a raw key with a pasted trailing newline).
	if len(text) == ed25519.SeedSize || len(text) == ed25519.PrivateKeySize {
		return []byte(text), nil
	}

	// A PEM block carries the key as base64 inside; take the part between the headers.
	if begin := indexOf(text, "-----BEGIN"); begin >= 0 {
		if end := indexOf(text, "-----END"); end > begin {
			text = trimSpace(text[begin:end])
		}
	}
	if len(text) > 7 && text[:7] == "base64:" {
		text = text[7:]
	}
	text = removeAll(text, "\n")
	text = removeAll(text, "\r")

	for _, enc := range []*base64.Encoding{
		base64.RawURLEncoding, base64.URLEncoding,
		base64.RawStdEncoding, base64.StdEncoding,
	} {
		if raw, err := enc.DecodeString(text); err == nil {
			return raw, nil
		}
	}
	// Not encoded at all, and not a key length either: hand back the bytes and let the caller
	// report the length, which is a better message than "invalid base64".
	return []byte(text), nil
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && isSpace(s[start]) {
		start++
	}
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func removeAll(s, sub string) string {
	out := ""
	for {
		i := indexOf(s, sub)
		if i < 0 {
			return out + s
		}
		out += s[:i]
		s = s[i+len(sub):]
	}
}
