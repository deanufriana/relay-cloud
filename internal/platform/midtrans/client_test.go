package midtrans

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestVerifySignature(t *testing.T) {
	serverKey := "SB-Mid-server-secret"
	orderID := "TNQ-20261230-ABCD1234"
	statusCode := "200"
	grossAmount := "99000.00"

	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	validSig := hex.EncodeToString(sum[:])

	if !VerifySignature(orderID, statusCode, grossAmount, serverKey, validSig) {
		t.Fatal("expected valid signature to pass")
	}
	if VerifySignature(orderID, statusCode, "1000.00", serverKey, validSig) {
		t.Fatal("expected tampered grossAmount to fail")
	}
	if VerifySignature(orderID, statusCode, grossAmount, serverKey, "bad-sig") {
		t.Fatal("expected bad signature to fail")
	}
	if VerifySignature(orderID, statusCode, grossAmount, "", validSig) {
		t.Fatal("expected empty serverKey to fail")
	}
}

func TestCreateSnapTransaction(t *testing.T) {
	var gotAuth string
	var gotURL string
	var gotBody map[string]any

	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotURL = r.URL.String()
			gotAuth = r.Header.Get("Authorization")
			if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
				t.Errorf("decode body: %v", err)
			}
			return &http.Response{
				StatusCode: http.StatusCreated,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"token":"snap-tok-123","redirect_url":"https://app.sandbox.midtrans.com/snap/v2/vtweb/snap-tok-123"}`)),
			}, nil
		}),
	}

	client := NewClient("SB-Mid-key", false, WithSnapURL("https://snap.test/tx"), WithHTTPClient(httpClient))
	resp, err := client.CreateSnapTransaction(context.Background(), SnapRequest{
		OrderCode:     "TNQ-20261230-0001",
		GrossAmount:   99000,
		ItemID:        "starter-monthly",
		ItemName:      "Tunaique starter (1 bln, 2 terminal)",
		CustomerName:  "Budi",
		CustomerEmail: "budi@example.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotURL != "https://snap.test/tx" || gotAuth == "" || resp.Token != "snap-tok-123" || resp.RedirectURL == "" {
		t.Fatalf("unexpected request/response: url=%q auth=%q resp=%+v", gotURL, gotAuth, resp)
	}
	td, _ := gotBody["transaction_details"].(map[string]any)
	if td["order_id"] != "TNQ-20261230-0001" {
		t.Fatalf("unexpected order_id: %v", td["order_id"])
	}
}
