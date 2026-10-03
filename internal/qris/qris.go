// Package qris abstracts the payment provider behind an interface so v1 pays nothing for
// dynamic QR (PRD §7.11).
//
// v1 is STATIC QR: the customer scans a printed code and types the amount. Dynamic QRIS
// (MPM, amount encoded per transaction, webhook-confirmed) is deferred to v1.1, which
// will implement the same interface. The offline trade-off is settled in §7.11: an
// offline QRIS sale is still taken, using the printed static code, and is flagged
// sync_warning = 'qris_offline_unverified' for later spot-checking.
package qris

import (
	"context"
	"errors"
	"net/http"
)

// Request asks the provider for a payment.
type Request struct {
	StoreID   string
	Amount    int64 // whole rupiah
	Reference string
	// Offline is set when the terminal has no network. v1 cannot create a dynamic QR
	// in that case, and pretending otherwise would block the sale.
	Offline bool
}

// Response is the provider's answer.
type Response struct {
	// QRString is what the customer scans. For the static provider it is the store's
	// printed code, identical on every sale.
	QRString string
	// Amount is echoed for the receipt.
	Amount int64
	// Dynamic reports whether this QR encodes the amount. v1 always reports false.
	Dynamic bool
}

// Status is the settlement state of a payment.
type Status struct {
	ExternalID string
	Paid       bool
	PaidAt     *string
	Amount     int64
}

// WebhookEvent is a parsed, signature-verified provider callback.
type WebhookEvent struct {
	ExternalID string
	Status     Status
	Raw        []byte
}

// ErrOffline is returned when a dynamic QR was required but the terminal is offline.
var ErrOffline = errors.New("qris: dynamic QR unavailable offline")

// ErrNotImplemented is returned by the v1 static provider for the v1.1 surface.
var ErrNotImplemented = errors.New("qris: not implemented in v1")

// Provider is the interface checkout depends on. Keep it small: an acquirer SDK should be
// swappable without touching the checkout path.
type Provider interface {
	// CreateQR returns a scannable payload for the request.
	CreateQR(ctx context.Context, req Request) (*Response, error)
	// QueryStatus polls settlement. Used by the v1.1 polling fallback for lost webhooks.
	QueryStatus(ctx context.Context, externalID string) (*Status, error)
	// VerifyWebhook validates the signature and parses the callback body.
	VerifyWebhook(r *http.Request) (*WebhookEvent, error)
}

// StaticProvider implements Provider for v1: one static code per store, amount typed by
// the customer.
type StaticProvider struct {
	// code is the store's printed QR payload.
	code string
}

// NewStaticProvider builds the v1 provider.
func NewStaticProvider(staticCode string) *StaticProvider {
	return &StaticProvider{code: staticCode}
}

// CreateQR returns the static code. It never blocks a sale, online or offline.
func (p *StaticProvider) CreateQR(_ context.Context, req Request) (*Response, error) {
	return &Response{QRString: p.code, Amount: req.Amount, Dynamic: false}, nil
}

// QueryStatus cannot confirm anything in v1: a static QR has no per-transaction id, which
// is exactly why offline QRIS sales carry the 'qris_offline_unverified' warning.
func (p *StaticProvider) QueryStatus(_ context.Context, _ string) (*Status, error) {
	return nil, ErrNotImplemented
}

// VerifyWebhook has nothing to verify in v1.
func (p *StaticProvider) VerifyWebhook(_ *http.Request) (*WebhookEvent, error) {
	return nil, ErrNotImplemented
}

var _ Provider = (*StaticProvider)(nil)
