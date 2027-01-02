// Package midtrans implements a minimal HTTP client for the Midtrans Snap API
// and SHA-512 webhook signature verification.
package midtrans

import (
	"bytes"
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	SandboxSnapURL    = "https://app.sandbox.midtrans.com/snap/v1/transactions"
	ProductionSnapURL = "https://app.midtrans.com/snap/v1/transactions"
	SandboxAPIURL     = "https://api.sandbox.midtrans.com/v2"
	ProductionAPIURL  = "https://api.midtrans.com/v2"
	SnapExpiry        = 24 * time.Hour
)

type Client struct {
	serverKey  string
	snapURL    string
	apiURL     string
	httpClient *http.Client
}

type Option func(*Client)

func WithHTTPClient(c *http.Client) Option {
	return func(m *Client) {
		if c != nil {
			m.httpClient = c
		}
	}
}

func WithSnapURL(url string) Option {
	return func(m *Client) {
		if strings.TrimSpace(url) != "" {
			m.snapURL = strings.TrimSpace(url)
		}
	}
}

func NewClient(serverKey string, isProduction bool, opts ...Option) *Client {
	snapURL := SandboxSnapURL
	apiURL := SandboxAPIURL
	if isProduction {
		snapURL = ProductionSnapURL
		apiURL = ProductionAPIURL
	}
	c := &Client{
		serverKey: strings.TrimSpace(serverKey),
		snapURL:   snapURL,
		apiURL:    apiURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type SnapRequest struct {
	OrderCode     string
	GrossAmount   int64
	ItemID        string
	ItemName      string
	CustomerName  string
	CustomerEmail string
	CustomerPhone string
}

type SnapResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

type StatusResponse struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	TransactionID     string `json:"transaction_id"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
}

func (c *Client) GetTransactionStatus(ctx context.Context, orderCode string) (StatusResponse, error) {
	if !c.Enabled() {
		return StatusResponse{}, fmt.Errorf("midtrans is not configured")
	}
	statusURL := fmt.Sprintf("%s/%s/status", strings.TrimRight(c.apiURL, "/"), url.PathEscape(strings.TrimSpace(orderCode)))
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, statusURL, nil)
	if err != nil {
		return StatusResponse{}, fmt.Errorf("create status request: %w", err)
	}
	auth := base64.StdEncoding.EncodeToString([]byte(c.serverKey + ":"))
	httpReq.Header.Set("Authorization", "Basic "+auth)
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return StatusResponse{}, fmt.Errorf("call midtrans status: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return StatusResponse{}, fmt.Errorf("read midtrans status response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return StatusResponse{}, fmt.Errorf("midtrans status returned %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var out StatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return StatusResponse{}, fmt.Errorf("decode midtrans status response: %w", err)
	}
	return out, nil
}

func (c *Client) Enabled() bool {
	return c != nil && c.serverKey != ""
}

func (c *Client) CreateSnapTransaction(ctx context.Context, req SnapRequest) (SnapResponse, error) {
	if !c.Enabled() {
		return SnapResponse{}, fmt.Errorf("midtrans is not configured")
	}

	payload := map[string]any{
		"transaction_details": map[string]any{
			"order_id":     req.OrderCode,
			"gross_amount": req.GrossAmount,
		},
		"item_details": []map[string]any{
			{
				"id":       req.ItemID,
				"price":    req.GrossAmount,
				"quantity": 1,
				"name":     truncate(req.ItemName, 50),
			},
		},
		"customer_details": map[string]any{
			"first_name": truncate(req.CustomerName, 50),
			"email":      req.CustomerEmail,
			"phone":      req.CustomerPhone,
		},
		"expiry": map[string]any{
			"unit":     "hour",
			"duration": int(SnapExpiry / time.Hour),
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return SnapResponse{}, fmt.Errorf("marshal snap request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.snapURL, bytes.NewReader(body))
	if err != nil {
		return SnapResponse{}, fmt.Errorf("create snap request: %w", err)
	}
	auth := base64.StdEncoding.EncodeToString([]byte(c.serverKey + ":"))
	httpReq.Header.Set("Authorization", "Basic "+auth)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return SnapResponse{}, fmt.Errorf("call midtrans snap: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return SnapResponse{}, fmt.Errorf("read midtrans response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return SnapResponse{}, fmt.Errorf("midtrans snap returned %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var out SnapResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return SnapResponse{}, fmt.Errorf("decode midtrans response: %w", err)
	}
	if out.Token == "" && out.RedirectURL == "" {
		return SnapResponse{}, fmt.Errorf("midtrans snap returned empty token and redirect_url")
	}
	return out, nil
}

// VerifySignature checks Midtrans webhook signature:
// SHA512(order_id + status_code + gross_amount + server_key).
func VerifySignature(orderID, statusCode, grossAmount, serverKey, signatureKey string) bool {
	if serverKey == "" || signatureKey == "" {
		return false
	}
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	expected := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(expected), []byte(strings.ToLower(strings.TrimSpace(signatureKey)))) == 1
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}
