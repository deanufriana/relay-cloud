//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// Reporting, second pass: the branches the first file did not reach. Most of these are about
// what a report says when there is nothing to report, which is the state a new shop is in.

// A brand-new store reports zeros rather than failing: an empty shop is the first thing every
// owner sees, and an error page on day one reads as a broken product.
func TestReportsOnAnEmptyStoreReturnZeros(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)

	paths := []string{
		"/dashboard", "/sales-trend?days=7", "/profit", "/payment-breakdown",
		"/expense-breakdown", "/top-products", "/cashier-performance",
		"/inventory-value", "/inventory-alerts", "/multi-store/dashboard",
		"/multi-store/sales-trend", "/device-performance",
	}
	for _, path := range paths {
		status, body := h.doInStore(http.MethodGet, "/api/v1/reports"+path, token, storeID, nil)
		if status != http.StatusOK {
			t.Errorf("empty-store %s = %d: %v", path, status, body)
		}
	}

	// The dashboard's cards are zeros, not nulls: a client formatting null crashes.
	status, dashboard := h.doInStore(http.MethodGet, "/api/v1/reports/dashboard", token, storeID, nil)
	if status != http.StatusOK {
		t.Fatalf("dashboard = %d: %v", status, dashboard)
	}
	cards, _ := dashboard["summaryCards"].(map[string]any)
	for _, field := range []string{"todaySales", "todaySalesCount", "todayItemsSold", "avgTransaction", "salesTrendPct"} {
		if _, ok := cards[field]; !ok {
			t.Errorf("summaryCards is missing %q: %v", field, cards)
		}
	}
	if dashboard["lowStockItems"] == nil || dashboard["recentTransactions"] == nil {
		t.Errorf("dashboard lists must be arrays, not null: %v", dashboard)
	}
}

// The trend accepts exactly three windows and refuses anything else, because the query is
// bounded by the enum.
func TestSalesTrendOnlyAcceptsItsThreeWindows(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)

	for _, days := range []string{"7", "30", "90"} {
		status, body := h.doInStore(http.MethodGet, "/api/v1/reports/sales-trend?days="+days, token, storeID, nil)
		if status != http.StatusOK {
			t.Errorf("days=%s = %d: %v", days, status, body)
			continue
		}
		points, _ := body["data"].([]any)
		want := map[string]int{"7": 7, "30": 30, "90": 90}[days]
		if len(points) != want {
			t.Errorf("days=%s returned %d points, want %d", days, len(points), want)
		}
	}
	// No days parameter is the 30-day default.
	status, body := h.doInStore(http.MethodGet, "/api/v1/reports/sales-trend", token, storeID, nil)
	if status != http.StatusOK {
		t.Fatalf("default trend = %d: %v", status, body)
	}
	if points, _ := body["data"].([]any); len(points) != 30 {
		t.Errorf("default window returned %d points, want 30", len(points))
	}
	// A window outside the enum is a 400. Zero and negative mean "not specified" and take the
	// default, because a client that omits the field and one that sends 0 mean the same thing.
	for _, bad := range []string{"14", "abc", "365", "6"} {
		if status, body := h.doInStore(http.MethodGet, "/api/v1/reports/sales-trend?days="+bad, token, storeID, nil); status != http.StatusBadRequest {
			t.Errorf("days=%s = %d, want 400: %v", bad, status, body)
		}
	}
	for _, zero := range []string{"0", "-1"} {
		status, body := h.doInStore(http.MethodGet, "/api/v1/reports/sales-trend?days="+zero, token, storeID, nil)
		if status != http.StatusOK {
			t.Errorf("days=%s = %d, want the default window: %v", zero, status, body)
			continue
		}
		if points, _ := body["data"].([]any); len(points) != 30 {
			t.Errorf("days=%s returned %d points, want the 30-day default", zero, len(points))
		}
	}
}

// A cashier may read the shop's figures; a caller with no store context gets a clear refusal.
func TestReportRoleMatrix(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	ownerToken := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)
	kasir := kasirOf(t, h, ownerToken, storeID)

	open := []string{"/dashboard", "/sales-trend?days=7", "/profit", "/payment-breakdown",
		"/expense-breakdown", "/top-products", "/inventory-value", "/inventory-alerts"}
	for _, path := range open {
		if status, body := h.doInStore(http.MethodGet, "/api/v1/reports"+path, kasir, storeID, nil); status != http.StatusOK {
			t.Errorf("kasir reading %s = %d: %v", path, status, body)
		}
	}
	restricted := []string{"/cashier-performance", "/device-performance"}
	for _, path := range restricted {
		if status, body := h.doInStore(http.MethodGet, "/api/v1/reports"+path, kasir, storeID, nil); status != http.StatusForbidden {
			t.Errorf("kasir reading %s = %d, want 403: %v", path, status, body)
		}
	}

	// No token at all is a 401, never a report.
	for _, path := range []string{"/dashboard", "/profit"} {
		if status, _ := h.doInStore(http.MethodGet, "/api/v1/reports"+path, "", storeID, nil); status != http.StatusUnauthorized {
			t.Errorf("no token on %s = %d, want 401", path, status)
		}
	}
}

// device-performance reports a sale whose terminal has since been deleted under its own row: an
// owner investigating a till needs to see sales nobody can attribute, not lose them.
func TestDevicePerformanceIncludesUntraceableSales(t *testing.T) {
	e := newReportEnv(t)
	today := e.today(t)
	e.sell(t, "cash", map[string]int{"Kopi": 1})

	// The harness sale carries no X-Device-Id, so it lands in the "no terminal" bucket.
	body := e.report(t, "/device-performance?from="+today+"&to="+today)
	rows, _ := body["data"].([]any)
	if len(rows) == 0 {
		t.Fatalf("device performance dropped an unattributed sale: %v", body)
	}
	row := rows[0].(map[string]any)
	if row["deviceId"] != nil {
		t.Errorf("deviceId = %v, want null for a sale with no terminal", row["deviceId"])
	}
	if row["deviceName"] == "" {
		t.Error("an unattributed sale must still be labelled")
	}
	if row["revenue"].(float64) == 0 {
		t.Errorf("revenue = %v, want the sale's total", row["revenue"])
	}
}

// Multi-store with no owned shops is a well-formed empty report, because "you own no shops" is a
// fact rather than an error.
func TestMultiStoreReportsForANonOwner(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	ownerToken := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)
	kasir := kasirOf(t, h, ownerToken, storeID)

	status, body := h.doInStore(http.MethodGet, "/api/v1/reports/multi-store/dashboard", kasir, storeID, nil)
	if status != http.StatusOK {
		t.Fatalf("multi-store as a kasir = %d: %v", status, body)
	}
	if int(body["storeCount"].(float64)) != 0 {
		t.Errorf("storeCount = %v, want 0: a kasir owns no shops", body["storeCount"])
	}
	if rows, _ := body["stores"].([]any); len(rows) != 0 {
		t.Errorf("a kasir's multi-store report listed %d stores", len(rows))
	}

	status, body = h.doInStore(http.MethodGet, "/api/v1/reports/multi-store/sales-trend", kasir, storeID, nil)
	if status != http.StatusOK {
		t.Fatalf("multi-store trend as a kasir = %d: %v", status, body)
	}
	if points, _ := body["timeline"].([]any); len(points) != 0 {
		t.Errorf("a kasir's timeline has %d points", len(points))
	}
}

// The profit report echoes its window, and a range with only `to` is a refusal: a half-specified
// window is a question nobody asked.
func TestProfitWindowHandling(t *testing.T) {
	e := newReportEnv(t)
	today := e.today(t)
	yesterday := e.storeDay(t, -1)

	status, body := e.reportStatus(t, "/profit?from="+yesterday+"&to="+today)
	if status != http.StatusOK {
		t.Fatalf("explicit window = %d: %v", status, body)
	}
	if body["from"] != yesterday || body["to"] != today {
		t.Errorf("window = %v..%v, want %s..%s", body["from"], body["to"], yesterday, today)
	}

	// Only `from`: the range runs to today.
	status, body = e.reportStatus(t, "/profit?from="+yesterday)
	if status != http.StatusOK {
		t.Fatalf("from-only window = %d: %v", status, body)
	}
	if body["to"] != today {
		t.Errorf("from-only window ends at %v, want today %s", body["to"], today)
	}

	// Only `to` is ambiguous and is refused.
	status, body = e.reportStatus(t, "/profit?to="+yesterday)
	if status != http.StatusBadRequest {
		t.Errorf("to-only window = %d, want 400: %v", status, body)
	}
}

// reportStatus is report() but tolerates a non-200 so a test can assert it.
func (e *reportEnv) reportStatus(t *testing.T, path string) (int, map[string]any) {
	t.Helper()
	return e.h.doInStore(http.MethodGet, "/api/v1/reports"+path, e.token, e.storeID, nil)
}
