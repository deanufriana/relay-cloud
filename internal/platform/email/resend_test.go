package email

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPasswordResetEmailLocales(t *testing.T) {
	subjectID, htmlID, textID := PasswordResetEmail("id", "Budi <Admin>", "https://tunaique.app/reset-password?token=abc", 30*time.Minute)
	if !strings.Contains(subjectID, "Reset password") {
		t.Fatalf("unexpected Indonesian subject: %q", subjectID)
	}
	if !strings.Contains(htmlID, "Budi &lt;Admin&gt;") {
		t.Fatalf("expected HTML-escaped name in Indonesian email")
	}
	if !strings.Contains(textID, "berlaku 30 menit") {
		t.Fatalf("expected TTL in Indonesian text body: %q", textID)
	}

	subjectEN, htmlEN, textEN := PasswordResetEmail("en", "Alice", "https://tunaique.app/en/reset-password?token=xyz", 30*time.Minute)
	if subjectEN != "Reset your Tunaique password" {
		t.Fatalf("unexpected English subject: %q", subjectEN)
	}
	if !strings.Contains(htmlEN, "Hello Alice,") {
		t.Fatalf("expected greeting in English HTML body")
	}
	if !strings.Contains(textEN, "valid for 30 minutes") {
		t.Fatalf("expected TTL in English text body: %q", textEN)
	}
}

func TestResendClientSend(t *testing.T) {
	var gotAuth, gotURL string
	var got resendPayload

	hc := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotAuth = r.Header.Get("Authorization")
			gotURL = r.URL.String()
			if err := json.UnmarshalRead(r.Body, &got); err != nil {
				t.Errorf("unmarshal body: %v", err)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"id":"email_123"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	c := NewResendClient("re_test_key", "Tunaique <no-reply@example.com>", WithHTTPClient(hc))
	if err := c.SendPasswordReset(context.Background(), "user@example.com", "Budi", "https://example.com/reset?token=t1", "en", 30*time.Minute); err != nil {
		t.Fatalf("SendPasswordReset: %v", err)
	}
	if gotURL != DefaultResendAPIURL {
		t.Fatalf("got URL %q", gotURL)
	}
	if gotAuth != "Bearer re_test_key" {
		t.Fatalf("got auth %q", gotAuth)
	}
	if got.From != "Tunaique <no-reply@example.com>" || len(got.To) != 1 || got.To[0] != "user@example.com" {
		t.Fatalf("unexpected payload: %+v", got)
	}
	if got.Subject != "Reset your Tunaique password" {
		t.Fatalf("unexpected subject: %q", got.Subject)
	}
}

func TestResendClientNon2xxError(t *testing.T) {
	hc := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusForbidden,
				Body:       io.NopCloser(strings.NewReader(`{"message":"domain not verified"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	c := NewResendClient("re_test_key", "Tunaique <no-reply@example.com>", WithHTTPClient(hc))
	err := c.SendPasswordReset(context.Background(), "user@example.com", "Budi", "https://example.com/reset?token=t1", "id", 30*time.Minute)
	if err == nil || !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "domain not verified") {
		t.Fatalf("expected 403 resend error, got %v", err)
	}
}
