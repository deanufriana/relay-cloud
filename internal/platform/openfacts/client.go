// Package openfacts looks up product names by barcode against Open Food Facts
// and Open Products Facts as a best-effort fallback for global_products.
package openfacts

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultFoodBaseURL     = "https://world.openfoodfacts.org"
	defaultProductsBaseURL = "https://world.openproductsfacts.org"
	defaultUserAgent       = "TunaiqueCloud/1.0 (+https://tunaique.com)"
	defaultTimeout         = 3 * time.Second
	maxResponseBytes       = 256 << 10
	queryFields            = "product_name,product_name_id,quantity,image_front_url,image_front_small_url,image_url"
)

// Client queries Open Food Facts first, then Open Products Facts.
type Client struct {
	baseURLs   []string
	userAgent  string
	httpClient *http.Client
}

type Option func(*Client)

func WithHTTPClient(c *http.Client) Option {
	return func(cl *Client) {
		if c != nil {
			cl.httpClient = c
		}
	}
}

func WithBaseURLs(urls ...string) Option {
	return func(cl *Client) {
		var clean []string
		for _, u := range urls {
			if s := strings.TrimRight(strings.TrimSpace(u), "/"); s != "" {
				clean = append(clean, s)
			}
		}
		if len(clean) > 0 {
			cl.baseURLs = clean
		}
	}
}

func NewClient(opts ...Option) *Client {
	c := &Client{
		baseURLs:  []string{defaultFoodBaseURL, defaultProductsBaseURL},
		userAgent: defaultUserAgent,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type apiResponse struct {
	Status  int        `json:"status"`
	Product apiProduct `json:"product"`
}

type apiProduct struct {
	ProductName        string `json:"product_name"`
	ProductNameID      string `json:"product_name_id"`
	Quantity           string `json:"quantity"`
	ImageFrontURL      string `json:"image_front_url"`
	ImageFrontSmallURL string `json:"image_front_small_url"`
	ImageURL           string `json:"image_url"`
}

// Lookup returns a formatted product name and optional HTTPS image URL for a numeric retail barcode (EAN-8..GTIN-14).
// Non-numeric barcodes or upstream misses return ("", "", false, nil).
func (c *Client) Lookup(ctx context.Context, barcode string) (string, string, bool, error) {
	barcode = strings.TrimSpace(barcode)
	if !isRetailBarcode(barcode) {
		return "", "", false, nil
	}

	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	var lastErr error
	for _, base := range c.baseURLs {
		name, imageURL, found, err := c.fetchOne(ctx, base, barcode)
		if err != nil {
			lastErr = err
			continue
		}
		if found {
			return name, imageURL, true, nil
		}
	}
	return "", "", false, lastErr
}

func (c *Client) fetchOne(ctx context.Context, baseURL, barcode string) (string, string, bool, error) {
	endpoint := fmt.Sprintf("%s/api/v2/product/%s.json?fields=%s",
		baseURL, url.PathEscape(barcode), queryFields)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", "", false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", "", false, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return "", "", false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", "", false, fmt.Errorf("openfacts %s returned %d", baseURL, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return "", "", false, err
	}

	var payload apiResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", "", false, err
	}
	if payload.Status != 1 {
		return "", "", false, nil
	}

	name := formatProductName(payload.Product)
	if name == "" {
		return "", "", false, nil
	}
	return name, pickImageURL(payload.Product), true, nil
}

func pickImageURL(p apiProduct) string {
	for _, candidate := range []string{p.ImageFrontURL, p.ImageFrontSmallURL, p.ImageURL} {
		raw := strings.TrimSpace(candidate)
		if raw == "" || len(raw) > 2048 {
			continue
		}
		u, err := url.Parse(raw)
		if err == nil && u.Scheme == "https" && u.Host != "" {
			return raw
		}
	}
	return ""
}

func formatProductName(p apiProduct) string {
	name := strings.TrimSpace(p.ProductNameID)
	if name == "" {
		name = strings.TrimSpace(p.ProductName)
	}
	if name == "" {
		return ""
	}
	qty := strings.TrimSpace(p.Quantity)
	if qty != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(qty)) {
		name = name + " " + qty
	}
	return name
}

func isRetailBarcode(s string) bool {
	if len(s) < 8 || len(s) > 14 {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
