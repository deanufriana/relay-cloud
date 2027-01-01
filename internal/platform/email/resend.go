// Package email implements transactional email delivery via the Resend HTTP API.
package email

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"time"
)

const DefaultResendAPIURL = "https://api.resend.com/emails"

type ResendClient struct {
	apiKey     string
	from       string
	apiURL     string
	httpClient *http.Client
}

type Option func(*ResendClient)

func WithHTTPClient(c *http.Client) Option {
	return func(r *ResendClient) {
		if c != nil {
			r.httpClient = c
		}
	}
}

func NewResendClient(apiKey, from string, opts ...Option) *ResendClient {
	c := &ResendClient{
		apiKey: strings.TrimSpace(apiKey),
		from:   strings.TrimSpace(from),
		apiURL: DefaultResendAPIURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type resendPayload struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
	Text    string   `json:"text"`
}

func (c *ResendClient) Send(ctx context.Context, to, subject, htmlBody, textBody string) error {
	if c.apiKey == "" || c.from == "" {
		return fmt.Errorf("resend is not configured")
	}
	body, err := json.Marshal(resendPayload{
		From:    c.from,
		To:      []string{strings.TrimSpace(to)},
		Subject: subject,
		HTML:    htmlBody,
		Text:    textBody,
	})
	if err != nil {
		return fmt.Errorf("marshal resend payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call resend api: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("resend api returned %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}

// SendPasswordReset formats and sends a localised (id/en) password reset email.
func (c *ResendClient) SendPasswordReset(ctx context.Context, to, fullName, resetURL, locale string, ttl time.Duration) error {
	subject, htmlBody, textBody := PasswordResetEmail(locale, fullName, resetURL, ttl)
	return c.Send(ctx, to, subject, htmlBody, textBody)
}

// SendEmailVerification formats and sends a localised (id/en) email verification link.
func (c *ResendClient) SendEmailVerification(ctx context.Context, to, fullName, verifyURL, locale string, ttl time.Duration) error {
	subject, htmlBody, textBody := VerificationEmail(locale, fullName, verifyURL, ttl)
	return c.Send(ctx, to, subject, htmlBody, textBody)
}

type actionEmailCopy struct {
	subject    string
	greeting   string
	body       string
	ctaLabel   string
	expiryNote string
	footerNote string
	plainIntro string
	plainEnd   string
}

func formatActionEmail(fullName, actionURL string, c actionEmailCopy) (subject, htmlBody, textBody string) {
	name := strings.TrimSpace(fullName)
	greeting := c.greeting + ","
	plainGreeting := c.greeting + ","
	if name != "" {
		greeting = fmt.Sprintf("%s %s,", c.greeting, html.EscapeString(name))
		plainGreeting = fmt.Sprintf("%s %s,", c.greeting, name)
	}
	safeURL := html.EscapeString(actionURL)
	textBody = fmt.Sprintf(
		"%s\n\n%s\n\n%s\n\n%s\n\n— Tunaique",
		plainGreeting, c.plainIntro, actionURL, c.plainEnd,
	)
	htmlBody = buildEmailHTML(c.subject, greeting, c.body, c.ctaLabel, safeURL, c.expiryNote, c.footerNote)
	return c.subject, htmlBody, textBody
}

// VerificationEmail returns the subject, HTML body, and plain-text body for an email verification message.
func VerificationEmail(locale, fullName, verifyURL string, ttl time.Duration) (subject, htmlBody, textBody string) {
	hours := max(int(ttl.Round(time.Hour)/time.Hour), 1)
	if strings.EqualFold(strings.TrimSpace(locale), "en") {
		return formatActionEmail(fullName, verifyURL, actionEmailCopy{
			subject:    "Verify your Tunaique email",
			greeting:   "Hello",
			body:       "Welcome to Tunaique! Click the button below to verify your email address and sign in.",
			ctaLabel:   "Verify Email",
			expiryNote: fmt.Sprintf("This link will expire in %d hours.", hours),
			footerNote: "If you didn't create a Tunaique account, you can safely ignore this email.",
			plainIntro: fmt.Sprintf("Please verify your email address to sign in to Tunaique (valid for %d hours):", hours),
			plainEnd:   "If you did not create this account, you can safely ignore this email.",
		})
	}
	return formatActionEmail(fullName, verifyURL, actionEmailCopy{
		subject:    "Verifikasi email akun Tunaique Anda",
		greeting:   "Halo",
		body:       "Selamat datang di Tunaique! Klik tombol di bawah untuk memverifikasi alamat email Anda dan masuk.",
		ctaLabel:   "Verifikasi Email",
		expiryNote: fmt.Sprintf("Tautan ini berlaku selama %d jam.", hours),
		footerNote: "Jika Anda tidak merasa membuat akun Tunaique, abaikan saja email ini.",
		plainIntro: fmt.Sprintf("Silakan verifikasi alamat email Anda untuk masuk ke Tunaique (berlaku %d jam):", hours),
		plainEnd:   "Jika Anda tidak merasa membuat akun ini, abaikan saja email ini.",
	})
}

// PasswordResetEmail returns the subject, HTML body, and plain-text body for a password reset email.
// Supported locales: "en" and "id" (default).
func PasswordResetEmail(locale, fullName, resetURL string, ttl time.Duration) (subject, htmlBody, textBody string) {
	minutes := max(int(ttl.Round(time.Minute)/time.Minute), 1)
	if strings.EqualFold(strings.TrimSpace(locale), "en") {
		return formatActionEmail(fullName, resetURL, actionEmailCopy{
			subject:    "Reset your Tunaique password",
			greeting:   "Hello",
			body:       "We received a request to reset your Tunaique password. Click the button below to choose a new one.",
			ctaLabel:   "Reset Password",
			expiryNote: fmt.Sprintf("This link will expire in %d minutes.", minutes),
			footerNote: "If you didn't request a password reset, you can safely ignore this email.",
			plainIntro: fmt.Sprintf("We received a request to reset your Tunaique password.\nOpen the link below to set a new password (valid for %d minutes):", minutes),
			plainEnd:   "If you did not request this, you can safely ignore this email.",
		})
	}
	return formatActionEmail(fullName, resetURL, actionEmailCopy{
		subject:    "Reset password akun Tunaique Anda",
		greeting:   "Halo",
		body:       "Kami menerima permintaan untuk mereset password akun Tunaique Anda. Klik tombol di bawah untuk membuat password baru.",
		ctaLabel:   "Reset Password",
		expiryNote: fmt.Sprintf("Tautan ini berlaku selama %d menit.", minutes),
		footerNote: "Jika Anda tidak merasa meminta reset password, abaikan saja email ini.",
		plainIntro: fmt.Sprintf("Kami menerima permintaan untuk mereset password akun Tunaique Anda.\nBuka tautan berikut untuk membuat password baru (berlaku %d menit):", minutes),
		plainEnd:   "Jika Anda tidak merasa meminta ini, abaikan saja email ini.",
	})
}

//nolint:misspell // CSS `color` property must use US spelling.
func buildEmailHTML(title, greeting, body, ctaLabel, safeURL, expiryNote, footerNote string) string {
	return fmt.Sprintf(`<!doctype html>
<html>
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s</title></head>
<body style="margin:0;padding:24px;background:#f4f4f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#18181b;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:520px;margin:0 auto;background:#ffffff;border:1px solid #e4e4e7;border-radius:8px;padding:32px;">
    <tr><td>
      <p style="margin:0 0 20px;font-size:18px;font-weight:700;letter-spacing:-0.02em;color:#18181b;">Tunaique</p>
      <p style="margin:0 0 12px;font-size:15px;line-height:1.6;">%s</p>
      <p style="margin:0 0 24px;font-size:15px;line-height:1.6;color:#3f3f46;">%s</p>
      <p style="margin:0 0 24px;">
        <a href="%s" style="display:inline-block;padding:12px 24px;background:#18181b;color:#ffffff;text-decoration:none;border-radius:6px;font-size:14px;font-weight:600;">%s</a>
      </p>
      <p style="margin:0 0 8px;font-size:13px;line-height:1.5;color:#71717a;">%s</p>
      <p style="margin:0 0 20px;font-size:13px;line-height:1.5;color:#71717a;">%s</p>
      <p style="margin:0;padding-top:16px;border-top:1px solid #e4e4e7;font-size:12px;line-height:1.5;color:#71717a;word-break:break-all;">%s</p>
    </td></tr>
  </table>
</body>
</html>`, html.EscapeString(title), greeting, body, safeURL, ctaLabel, expiryNote, footerNote, safeURL)
}
