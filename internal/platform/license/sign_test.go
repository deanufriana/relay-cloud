package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"
)

// TestSignIsVerifiable is the property the whole offline check rests on: a claim signed here
// verifies with the public key alone. If this fails, an offline terminal cannot tell a real
// licence from a forged one and the feature is decoration.
func TestSignIsVerifiable(t *testing.T) {
	signer, public, err := GenerateSigner()
	if err != nil {
		t.Fatalf("GenerateSigner: %v", err)
	}

	payload := `{"v":1,"storeId":"00000000-0000-7000-8000-0000000000a1","plan":"standard"}`
	signature, err := signer.Sign([]byte(payload))
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	pub, err := base64.RawURLEncoding.DecodeString(public)
	if err != nil {
		t.Fatalf("decode public key: %v", err)
	}
	sig, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil {
		t.Fatalf("decode signature: %v", err)
	}

	if !ed25519.Verify(pub, []byte(payload), sig) {
		t.Error("a signature from Sign does not verify against PublicKey")
	}
	// A single changed byte must invalidate it, which is the point of signing the encoded
	// text rather than re-deriving a struct on the other side.
	tampered := strings.Replace(payload, "standard", "standarD", 1)
	if ed25519.Verify(pub, []byte(tampered), sig) {
		t.Error("a tampered payload verified")
	}
	// Another store's licence must not verify against this key.
	if ed25519.Verify(pub, []byte(payload+" "), sig) {
		t.Error("a payload with an appended byte verified")
	}
}

func TestPublicKeyIsThe32ByteKey(t *testing.T) {
	signer, public, err := GenerateSigner()
	if err != nil {
		t.Fatalf("GenerateSigner: %v", err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(public)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		t.Errorf("public key is %d bytes, want %d", len(raw), ed25519.PublicKeySize)
	}
	if signer.PublicKey() != public {
		t.Error("PublicKey() disagrees with the value returned by GenerateSigner")
	}
}

// TestNewSignerAcceptsTheShapesAnEnvVarArrivesIn covers the formats a key is realistically
// pasted as. A boot that only accepted one of them would fail on the machine that matters.
func TestNewSignerAcceptsTheShapesAnEnvVarArrivesIn(t *testing.T) {
	_, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := private.Seed()

	forms := map[string][]byte{
		"raw bytes": seed,
		// Raw key material is random; one byte being a space must not be trimmed into a
		// 31-byte key. Deterministic so the regression is caught on every run, not 1 in 30.
		"raw ends in space": append(append([]byte{}, seed[:31]...), ' '),
		"std base64":        []byte(base64.StdEncoding.EncodeToString(seed)),
		"url base64":        []byte(base64.RawURLEncoding.EncodeToString(seed)),
		"prefixed":          []byte("base64:" + base64.StdEncoding.EncodeToString(seed)),
		"with newlines":     []byte(base64.StdEncoding.EncodeToString(seed) + "\n"),
	}
	for name, form := range forms {
		t.Run(name, func(t *testing.T) {
			if _, err := NewSigner(form); err != nil {
				t.Errorf("NewSigner(%s): %v", name, err)
			}
		})
	}

	if _, err := NewSigner(nil); err == nil {
		t.Error("an empty key must be refused rather than signing nothing")
	}
	if _, err := NewSigner([]byte("too-short")); err == nil {
		t.Error("a key of the wrong length must be refused")
	}
}
