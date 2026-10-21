//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// Cross-cutting refusals: the middleware's store resolution, and role checks that exist on a
// route rather than in the resource. These are reachable from a client and are the ones an
// attacker probes first.

// The store resolver reads X-Store-Id and refuses a malformed one, a store the caller is not a
// member of, and an inactive membership. A header selects a context; it never grants one.
func TestStoreResolverRefusesBadContexts(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)

	// A malformed header is a validation error naming the header, not a 500.
	headers := map[string]string{"X-Store-Id": "not-a-uuid"}
	status, _, body := h.doHeaders(http.MethodGet, "/api/v1/products", token, headers, nil)
	if status != http.StatusBadRequest {
		t.Errorf("malformed X-Store-Id = %d, want 400: %v", status, body)
	}

	// A well-formed store the caller does not belong to is a refusal, and the same answer
	// whether or not the store exists: the API must not be a tenant enumeration oracle.
	foreign := uuidString()
	headers = map[string]string{"X-Store-Id": foreign}
	status, _, body = h.doHeaders(http.MethodGet, "/api/v1/products", token, headers, nil)
	if status != http.StatusForbidden && status != http.StatusNotFound {
		t.Errorf("foreign X-Store-Id = %d, want 403/404: %v", status, body)
	}

	// The caller's own store works through the header alone, without the path segment.
	headers = map[string]string{"X-Store-Id": storeID}
	if status, _, body := h.doHeaders(http.MethodGet, "/api/v1/products", token, headers, nil); status != http.StatusOK {
		t.Errorf("own X-Store-Id = %d: %v", status, body)
	}
}

// A path store id wins over the header: a browser that switches store tabs must not be able to
// read one shop while displaying another.
func TestStorePathWinsOverTheHeader(t *testing.T) {
	h := newHarness(t)
	_, ownerToken, _ := h.adminTenant(t)
	ownStore := storeOf(t, ownerToken)
	_, foreignToken, _ := h.adminTenant(t)
	foreignStore := storeOf(t, foreignToken)

	// The header names the caller's own store, the path names a foreign one. The path must win,
	// and the answer must be a refusal.
	headers := map[string]string{"X-Store-Id": ownStore}
	status, _, body := h.doHeaders(http.MethodGet, "/api/v1/stores/"+foreignStore, ownerToken, headers, nil)
	if status == http.StatusOK {
		t.Errorf("a foreign store was readable with a matching header: %v", body)
	}
}

// A bearer token that is expired, malformed or signed with another key is a 401, never a 403 and
// never a partial response.
func TestAuthenticationRejectsBadTokens(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)

	for _, bad := range []string{
		"not-a-jwt",
		"eyJhbGciOiJIUzI1NiJ9.e30.invalid",
		token + "x",
	} {
		if status, body := h.do(http.MethodGet, "/api/v1/auth/me", bad, nil); status != http.StatusUnauthorized {
			t.Errorf("token %.20q… = %d, want 401: %v", bad, status, body)
		}
	}

	// A refresh token is not an access token: the two purposes are distinct claims.
	refresh := auth["refreshToken"].(string)
	if status, body := h.do(http.MethodGet, "/api/v1/auth/me", refresh, nil); status != http.StatusUnauthorized {
		t.Errorf("refresh token used as an access token = %d, want 401: %v", status, body)
	}
}

// The product role boundary: a kasir may read, adjust stock and edit a product, but not delete
// one. §9.5 is explicit that editing is open to kasir and above; deletion is the admin's.
func TestProductPermissionBoundaryForAKasir(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	ownerToken := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)
	kasir := kasirOf(t, h, ownerToken, storeID)

	status, created := h.doInStore(http.MethodPost, "/api/v1/products", ownerToken, storeID, map[string]any{
		"name": "Batas", "code": "BTS" + suffix()[:5], "sellPrice": 5000, "openingStock": 10,
	})
	if status != http.StatusCreated {
		t.Fatalf("seed product = %d: %v", status, created)
	}
	id := created["id"].(string)

	// Reading and adjusting are allowed.
	if status, body := h.doInStore(http.MethodGet, "/api/v1/products/"+id, kasir, storeID, nil); status != http.StatusOK {
		t.Errorf("kasir reading a product = %d: %v", status, body)
	}
	if status, body := h.doInStore(http.MethodPost, "/api/v1/products/"+id+"/stock-adjust", kasir, storeID,
		map[string]any{"type": "adjustment", "delta": -1, "note": "rusak"}); status != http.StatusOK {
		t.Errorf("kasir adjusting stock = %d: %v", status, body)
	}

	// Editing is deliberately open to kasir and above (§9.5): a cashier fixing a price at the
	// till is a normal shop event. Deleting is not — that is the admin's.
	if status, body := h.doInStore(http.MethodPatch, "/api/v1/products/"+id, kasir, storeID,
		map[string]any{"sellPrice": 5000}); status != http.StatusOK {
		t.Errorf("kasir editing a product = %d, want 200: %v", status, body)
	}
	if status, body := h.doInStore(http.MethodDelete, "/api/v1/products/"+id, kasir, storeID, nil); status != http.StatusForbidden {
		t.Errorf("kasir deleting a product = %d, want 403: %v", status, body)
	}
}

// The dashboard compares today with yesterday. A shop that took nothing yesterday has no trend,
// and the card must read flat rather than dividing by zero.
func TestDashboardTrendWithNoYesterday(t *testing.T) {
	e := newReportEnv(t)
	e.sell(t, "cash", map[string]int{"Kopi": 1})

	status, body := e.reportStatus(t, "/dashboard")
	if status != http.StatusOK {
		t.Fatalf("dashboard = %d: %v", status, body)
	}
	cards, _ := body["summaryCards"].(map[string]any)
	pct, ok := cards["salesTrendPct"].(float64)
	if !ok {
		t.Fatalf("salesTrendPct is not a number: %v", cards["salesTrendPct"])
	}
	// Yesterday was empty, so the percentage is 0 rather than NaN or +Inf, which JSON cannot
	// represent and a chart cannot draw.
	if pct != 0 {
		t.Errorf("salesTrendPct = %v, want 0 when yesterday had no sales", pct)
	}
	if cards["todaySales"].(float64) == 0 {
		t.Errorf("todaySales = %v, want the sale just made", cards["todaySales"])
	}
}

// Unauthenticated requests to a store-scoped route are 401 before any tenancy work happens,
// which keeps the store resolver from being an enumeration oracle.
func TestUnauthenticatedIsRefusedBeforeTenancy(t *testing.T) {
	h := newHarness(t)
	for _, path := range []string{
		"/api/v1/products", "/api/v1/users", "/api/v1/reports/dashboard",
		"/api/v1/stores/" + uuidString(), "/api/v1/license/status",
	} {
		status, body := h.do(http.MethodGet, path, "", nil)
		if status != http.StatusUnauthorized {
			t.Errorf("%s without a token = %d, want 401: %v", path, status, body)
		}
	}
}
