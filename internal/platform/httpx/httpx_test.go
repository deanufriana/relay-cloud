package httpx

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

func newCtx(t *testing.T, method, path string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, nil)
	c.Set(CtxRequestID, "req-123")
	return c, w
}

// The code catalogue is the frontend's contract, so every sentinel must map to the right
// status and code (§8.3, §8.6).
func TestDomainErrorToStatusMapping(t *testing.T) {
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrValidation, 400, CodeValidation},
		{domain.ErrInvalidCredentials, 401, CodeInvalidCredentials},
		{domain.ErrUnauthenticated, 401, CodeUnauthenticated},
		{domain.ErrForbidden, 403, CodeForbidden},
		{domain.ErrStoreAccessDenied, 403, CodeStoreAccessDenied},
		{domain.ErrNotFound, 404, CodeNotFound},
		{domain.ErrInsufficientStock, 409, CodeInsufficientStock},
		{domain.ErrPriceChanged, 409, CodePriceChanged},
		{domain.ErrIdempotencyMismatch, 409, CodeIdempotencyKeyReused},
		{domain.ErrStateConflict, 409, CodeStateConflict},
		{domain.ErrInvoiceFormatConflict, 409, CodeInvoiceFormatConflict},
		{domain.ErrDuplicate, 409, CodeDuplicate},
		{domain.ErrPayloadTooLarge, 413, CodePayloadTooLarge},
		{domain.ErrUnsupportedMediaType, 415, CodeUnsupportedMediaType},
		{domain.ErrInsufficientPayment, 422, CodeInsufficientPayment},
		{domain.ErrInactiveProduct, 422, CodeProductInactive},
		{domain.ErrBusinessDateOutOfRange, 422, CodeBusinessDateRange},
		{domain.ErrBizRule, 422, CodeBizRuleViolation},
		{domain.ErrRateLimited, 429, CodeRateLimited},
		{domain.ErrServiceUnavailable, 503, CodeServiceUnavailable},
	}

	for _, tc := range tests {
		t.Run(tc.code, func(t *testing.T) {
			c, w := newCtx(t, http.MethodGet, "/x")
			Fail(c, tc.err)

			if w.Code != tc.status {
				t.Errorf("status = %d, want %d", w.Code, tc.status)
			}
			if ct := w.Header().Get("Content-Type"); ct != "application/problem+json" {
				t.Errorf("Content-Type = %q", ct)
			}
			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not JSON: %v", err)
			}
			if body["code"] != tc.code {
				t.Errorf("code = %v, want %s", body["code"], tc.code)
			}
			if body["requestId"] != "req-123" {
				t.Errorf("requestId = %v, want req-123", body["requestId"])
			}
			if body["type"] == "" || body["title"] == "" {
				t.Errorf("type/title must be present: %v", body)
			}
		})
	}
}

// A 500 must never leak the internal error message.
func TestInternalErrorDoesNotLeak(t *testing.T) {
	c, w := newCtx(t, http.MethodGet, "/x")
	Fail(c, fmt.Errorf("pq: duplicate key value violates unique constraint users_email_key"))

	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["code"] != CodeInternal {
		t.Errorf("code = %v", body["code"])
	}
	if detail, _ := body["detail"].(string); detail != "" &&
		(detail != "Terjadi kesalahan pada server.") {
		t.Errorf("internal detail leaked: %q", detail)
	}
	if contains(body["detail"], "users_email_key") {
		t.Error("the database constraint name must not reach the client")
	}
}

// Typed errors carry their machine-readable payload at the top level of the same object,
// so the client reads one shape instead of nesting.
func TestTypedErrorPayloads(t *testing.T) {
	t.Run("stock", func(t *testing.T) {
		c, w := newCtx(t, http.MethodPost, "/txn")
		Fail(c, &domain.StockError{Items: []domain.StockShortfall{
			{ProductID: "p1", Name: "Ocha", Requested: 5, Available: 3},
		}})
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		items, ok := body["items"].([]any)
		if !ok || len(items) != 1 {
			t.Fatalf("items missing from problem body: %v", body)
		}
		first, _ := items[0].(map[string]any)
		if first["requested"] != float64(5) || first["available"] != float64(3) {
			t.Errorf("shortfall fields wrong: %v", first)
		}
	})

	t.Run("price", func(t *testing.T) {
		c, w := newCtx(t, http.MethodPost, "/txn")
		Fail(c, &domain.PriceChangedError{ProductID: "p1", SentPrice: 8000, CurrentPrice: 8500})
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["currentPrice"] != float64(8500) || body["sentPrice"] != float64(8000) {
			t.Errorf("price payload wrong: %v", body)
		}
	})

	t.Run("validation fields", func(t *testing.T) {
		c, w := newCtx(t, http.MethodPost, "/u")
		Fail(c, domain.NewValidation("invalid",
			domain.FieldError{Field: "email", Message: "must be a valid email address"}))
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		fields, ok := body["errors"].([]any)
		if !ok || len(fields) != 1 {
			t.Fatalf("errors[] missing: %v", body)
		}
	})
}

func TestCursorRoundTrip(t *testing.T) {
	when := time.Date(2026, 10, 3, 9, 42, 11, 0, time.UTC)
	raw := EncodeCursor(Cursor{Date: when, ID: "0198f0a2-1c3d-7a10-9f21-2f6a1d0b4c55"})
	if raw == "" {
		t.Fatal("EncodeCursor produced nothing")
	}
	got, err := DecodeCursor(raw)
	if err != nil {
		t.Fatalf("DecodeCursor: %v", err)
	}
	if !got.Date.Equal(when) || got.ID != "0198f0a2-1c3d-7a10-9f21-2f6a1d0b4c55" {
		t.Errorf("round trip lost data: %+v", got)
	}

	// An absent cursor is the first page, not an error.
	empty, err := DecodeCursor("")
	if err != nil || !empty.Date.IsZero() {
		t.Errorf("empty cursor should decode to zero: %+v %v", empty, err)
	}
	for _, bad := range []string{"not-base64!", "YWJj", "MjAyNi0xMC0wM3x6"} {
		if _, err := DecodeCursor(bad); err == nil {
			t.Errorf("DecodeCursor(%q) should fail", bad)
		}
	}
}

func TestParsePageClamps(t *testing.T) {
	// A fresh context per case: gin caches parsed query values on the context, so reusing
	// one would silently read the first request's parameters.
	tests := []struct {
		query   string
		page    int
		perPage int
		note    string
	}{
		{"", 1, 20, "defaults"},
		{"?page=3&perPage=500", 3, 100, "perPage clamps to the max"},
		{"?page=-2&perPage=0", 1, 20, "negative and zero fall back"},
		{"?page=abc&perPage=xyz", 1, 20, "non-numeric falls back"},
	}

	for _, tc := range tests {
		t.Run(tc.note, func(t *testing.T) {
			c, _ := newCtx(t, http.MethodGet, "/x"+tc.query)
			got := ParsePage(c, 100)
			if got.Page != tc.page || got.PerPage != tc.perPage {
				t.Errorf("ParsePage(%q) = %+v, want page=%d perPage=%d", tc.query, got, tc.page, tc.perPage)
			}
		})
	}
}

// Two bodies that differ only in key order must hash identically, or an idempotent retry
// would be rejected as a conflict (§8.5.1).
func TestCanonicalJSONIsOrderIndependent(t *testing.T) {
	a := map[string]any{"price": 8000, "qty": 2, "nested": map[string]any{"b": 1, "a": 2}}
	b := map[string]any{"nested": map[string]any{"a": 2, "b": 1}, "qty": 2, "price": 8000}

	ca, err := CanonicalJSON(a)
	if err != nil {
		t.Fatal(err)
	}
	cb, err := CanonicalJSON(b)
	if err != nil {
		t.Fatal(err)
	}
	if string(ca) != string(cb) {
		t.Errorf("canonical forms differ:\n%s\n%s", ca, cb)
	}

	// A genuinely different body must NOT hash the same.
	cc, err := CanonicalJSON(map[string]any{"price": 9000, "qty": 2, "nested": map[string]any{"a": 2, "b": 1}})
	if err != nil {
		t.Fatal(err)
	}
	if string(ca) == string(cc) {
		t.Error("different bodies must not canonicalise identically")
	}
}

func TestRateLimiterWindow(t *testing.T) {
	r := NewRateLimiter(3, time.Minute)
	now := time.Now()
	r.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if ok, _ := r.Allow("1.2.3.4"); !ok {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	ok, retryAfter := r.Allow("1.2.3.4")
	if ok {
		t.Fatal("the fourth request must be limited")
	}
	if retryAfter < 1 || retryAfter > 60 {
		t.Errorf("retryAfter = %d, want 1..60", retryAfter)
	}

	// A different key has its own budget: one IP being limited must not lock out others.
	if ok, _ := r.Allow("5.6.7.8"); !ok {
		t.Error("a different key must have its own budget")
	}

	// The window resets.
	now = now.Add(61 * time.Second)
	if ok, _ := r.Allow("1.2.3.4"); !ok {
		t.Error("the window must reset")
	}
}

func TestMetricsRender(t *testing.T) {
	m := NewMetrics()
	m.Observe("/api/v1/products", http.MethodGet, 200, 12*time.Millisecond)
	m.Observe("/api/v1/products", http.MethodGet, 200, 30*time.Millisecond)
	m.Observe("/api/v1/products", http.MethodGet, 500, 3*time.Millisecond)
	m.SetGauge("build_info", 1)
	m.RegisterGaugeFunc("db_pool_total_conns", func() float64 { return 7 })

	out := m.Render()
	for _, want := range []string{
		`senjapos_http_requests_total{route="/api/v1/products",method="GET",status="200"} 2`,
		`status="500"} 1`,
		"senjapos_http_request_duration_seconds_count",
		"senjapos_uptime_seconds",
		"senjapos_build_info 1.000",
		"senjapos_db_pool_total_conns 7.000",
	} {
		if !contains(out, want) {
			t.Errorf("metrics output missing %q\n%s", want, out)
		}
	}
}

func TestCodeToSlug(t *testing.T) {
	cases := map[string]string{
		CodeValidation:           "validation-error",
		CodeInsufficientStock:    "insufficient-stock",
		CodeIdempotencyKeyReused: "idempotency-key-reused",
		CodeBusinessDateRange:    "business-date-out-of-range",
	}
	for in, want := range cases {
		if got := codeToSlug(in); got != want {
			t.Errorf("codeToSlug(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestNewRequestIDIsV7AndUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		id := NewRequestID()
		if seen[id] {
			t.Fatalf("duplicate request id %s", id)
		}
		seen[id] = true
		if _, err := uuid.Parse(id); err != nil {
			t.Fatalf("request id is not a uuid: %v", err)
		}
		if v := id[14]; v != '7' {
			t.Errorf("request id %s is not UUIDv7 (version nibble = %q)", id, v)
		}
	}
}

func contains(haystack any, needle string) bool {
	s, ok := haystack.(string)
	if !ok {
		s = fmt.Sprint(haystack)
	}
	return len(needle) > 0 && len(s) >= len(needle) && indexOf(s, needle) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
