//go:build integration

package integration

import (
	"net/http"
	"testing"
	"uuid"
)

// BR-007 and BR-009 together: a report is the most dangerous read in the system, because it
// aggregates a shop's whole financial history. It must be exactly as scoped as everything else.

// Every report route refuses a caller who is not a member of the store in the header.
func TestReportsRejectForeignStore(t *testing.T) {
	h := newHarness(t)
	// Two shops, two unrelated owners.
	_, ownerToken, _ := h.adminTenant(t)
	ownerStore := storeOf(t, ownerToken)
	_, foreignToken, _ := h.adminTenant(t)

	paths := []string{
		"/dashboard", "/sales-trend?days=7", "/profit", "/payment-breakdown",
		"/expense-breakdown", "/top-products", "/cashier-performance",
		"/inventory-value", "/inventory-alerts", "/device-performance",
	}
	for _, path := range paths {
		// The header names a store the caller has nothing to do with. The store-scoped reads
		// already guard this everywhere else in the API; a report is the one place a bug here
		// would leak a competitor's books, so it is asserted per route.
		status, body := h.doInStore(http.MethodGet, "/api/v1/reports"+path, foreignToken, ownerStore, nil)
		if status == http.StatusOK {
			t.Errorf("GET %s for a foreign store = %d, want a refusal: %v", path, status, body)
		}
		// And the same route for the caller's own store works, so the refusal above is not
		// passing for the wrong reason.
		if status, own := h.doInStore(http.MethodGet, "/api/v1/reports"+path, ownerToken, ownerStore, nil); status != http.StatusOK {
			t.Errorf("GET %s for the caller's own store = %d, want 200: %v", path, status, own)
		}
	}
}

// A suspended membership has no store to report on, and the answer is a refusal rather than an
// empty report: an empty report reads like "you have no sales", which is a different fact.
func TestReportsRequireAnActiveMembership(t *testing.T) {
	h := newHarness(t)
	_, ownerToken, _ := h.adminTenant(t)
	storeID := storeOf(t, ownerToken)

	handle := "kasir." + suffix()
	status, created := h.doInStore(http.MethodPost, "/api/v1/users", ownerToken, storeID, map[string]any{
		"username": handle, "email": handle + "@test.local",
		"fullName": "Kasir Sementara", "password": testPassword, "role": "kasir",
	})
	if status != http.StatusCreated {
		t.Fatalf("create kasir = %d: %v", status, created)
	}
	kasirID, _ := created["id"].(string)
	if kasirID == "" {
		t.Fatalf("created member has no id: %v", created)
	}

	status, login := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": testPassword,
	})
	if status != http.StatusOK {
		t.Fatalf("kasir login = %d: %v", status, login)
	}
	kasirToken := tokenOf(t, login)

	// Before the suspension the report is readable.
	if status, body := h.doInStore(http.MethodGet, "/api/v1/reports/dashboard", kasirToken, storeID, nil); status != http.StatusOK {
		t.Fatalf("active member reading the dashboard = %d: %v", status, body)
	}

	// The membership endpoint answers 204, which is the whole point of this test: after it,
	// the same token must stop being able to read the shop's books.
	suspend, body := h.doInStore(http.MethodPatch,
		"/api/v1/users/"+kasirID+"/memberships/"+storeID,
		ownerToken, storeID, map[string]any{"status": "inactive"})
	if suspend != http.StatusNoContent {
		t.Fatalf("suspend membership = %d: %v", suspend, body)
	}

	report, rbody := h.doInStore(http.MethodGet, "/api/v1/reports/dashboard", kasirToken, storeID, nil)
	if report == http.StatusOK {
		t.Errorf("a suspended member still read a report: %v", rbody)
	}
}

// BR-007: cashier performance and device performance rank people and tills by money, so a
// cashier cannot read them. The rule lives in the usecase; the route agrees with it.
func TestCashierAndDevicePerformanceAreNotReadableByACashier(t *testing.T) {
	h := newHarness(t)
	_, ownerToken, _ := h.adminTenant(t)
	storeID := storeOf(t, ownerToken)

	kasirHandle := "kasir." + suffix()
	if status, body := h.doInStore(http.MethodPost, "/api/v1/users", ownerToken, storeID, map[string]any{
		"username": kasirHandle, "email": kasirHandle + "@test.local",
		"fullName": "Kasir Laporan", "password": testPassword, "role": "kasir",
	}); status != http.StatusCreated {
		t.Fatalf("create kasir = %d: %v", status, body)
	}
	status, login := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": kasirHandle, "password": testPassword,
	})
	if status != http.StatusOK {
		t.Fatalf("kasir login = %d: %v", status, login)
	}
	kasirToken := tokenOf(t, login)
	kasirStore := storeIDOf(t, login)

	for _, path := range []string{"/profit", "/inventory-value", "/cashier-performance", "/device-performance"} {
		if status, body := h.doInStore(http.MethodGet, "/api/v1/reports"+path, kasirToken, kasirStore, nil); status != http.StatusForbidden {
			t.Errorf("kasir reading %s = %d, want 403: %v", path, status, body)
		}
		if status, body := h.doInStore(http.MethodGet, "/api/v1/reports"+path, ownerToken, storeID, nil); status != http.StatusOK {
			t.Errorf("owner reading %s = %d, want 200: %v", path, status, body)
		}
	}
	// A kasir may read the shop's ordinary reports: asking what you sold today is legitimate.
	for _, path := range []string{"/dashboard", "/sales-trend?days=7", "/inventory-alerts"} {
		if status, body := h.doInStore(http.MethodGet, "/api/v1/reports"+path, kasirToken, kasirStore, nil); status != http.StatusOK {
			t.Errorf("kasir reading %s = %d, want 200: %v", path, status, body)
		}
	}
}

// BR-007 addendum: the multi-store aggregate reads only the shops the caller is an active OWNER
// of. A store list in the query cannot widen that.
func TestMultiStoreReportsOnlyAggregateOwnedStores(t *testing.T) {
	h := newHarness(t)
	_, ownerToken, ownerUserID := h.adminTenant(t)
	ownerStore := storeOf(t, ownerToken)
	// Somebody else's shop, which must never appear in this owner's aggregate.
	_, _, otherUserID := h.adminTenant(t)

	// The owner gets a second shop of their own, provisioned through the admin route.
	adminToken := h.superAdminToken(t, "", ownerUserID)
	status, provisioned := h.do(http.MethodPost, "/api/v1/admin/stores", adminToken, map[string]any{
		"store":   map[string]any{"name": "Second Shop " + suffix()},
		"ownerId": ownerUserID,
	})
	if status != http.StatusCreated {
		t.Fatalf("provision a second shop = %d: %v", status, provisioned)
	}
	secondShop := provisioned["id"].(string)

	// A sale in the owner's own first shop, so the aggregate has something to count.
	e := &reportEnv{
		h: h, token: ownerToken, storeID: ownerStore, products: map[string]uuid.UUID{},
		foreignStoreID: foreignStoreIDFor(t, otherUserID),
	}
	e.products["Kopi"] = e.newProduct(t, "Kopi", "KOP"+suffix()[:4], 8_000, 15_000, 50)
	e.sell(t, "cash", map[string]int{"Kopi": 1})

	body := e.report(t, "/multi-store/dashboard")
	if int(body["storeCount"].(float64)) != 2 {
		t.Errorf("storeCount = %v, want the two shops this owner owns", body["storeCount"])
	}
	if body["total"].(float64) == 0 {
		t.Error("the aggregate total is zero despite a sale in an owned shop")
	}
	rows, _ := body["stores"].([]any)
	if len(rows) != 1 {
		t.Errorf("got %d trading stores, want 1: a quiet shop has no row but still counts: %v", len(rows), body)
	}
	for _, raw := range rows {
		row := raw.(map[string]any)
		id, _ := row["storeId"].(string)
		if id != ownerStore {
			t.Errorf("aggregate includes %s, which is not one of the two owned shops", id)
		}
		// The rollup computes gross profit with the single-store report's formula, tax
		// included. `revenue - cogs` alone would overstate it by exactly the tax, on the same
		// screen as the report that gets it right.
		want := row["revenue"].(float64) - row["taxTotal"].(float64) - row["cogs"].(float64)
		if got := row["grossProfit"].(float64); got != want {
			t.Errorf("store rollup grossProfit = %v, want %v ((revenue - tax) - cogs)", got, want)
		}
	}
	_ = secondShop

	// A store id in the query is a filter on what the caller may see, never a way into more.
	// The endpoint does not accept one at all, so naming a foreign shop changes nothing.
	foreign := e.otherTenantID(t)
	probed := e.report(t, "/multi-store/dashboard?storeIds="+foreign)
	if int(probed["storeCount"].(float64)) != 2 {
		t.Errorf("a supplied storeIds widened the view: storeCount = %v", probed["storeCount"])
	}
	for _, raw := range probed["stores"].([]any) {
		if raw.(map[string]any)["storeId"] == foreign {
			t.Error("the aggregate included a shop named in the query but not owned")
		}
	}

	// The multi-store timeline is gap-filled over the union of owned shops.
	trend := e.report(t, "/multi-store/sales-trend?from="+e.storeDay(t, -6)+"&to="+e.today(t))
	timeline, _ := trend["timeline"].([]any)
	if len(timeline) != 7 {
		t.Errorf("multi-store timeline has %d points, want 7 with no gaps", len(timeline))
	}
}

// An unbounded date range is an unbounded allocation: the timeline builds one point per day, so
// a 200-year window is 73,000 objects from one request. The single-store trend is bounded by its
// 7/30/90 enum; the range-based one has to say no.
func TestMultiStoreTrendRefusesAnUnboundedRange(t *testing.T) {
	h := newHarness(t)
	_, ownerToken, _ := h.adminTenant(t)
	e := &reportEnv{
		h: h, token: ownerToken, storeID: storeOf(t, ownerToken),
		products: map[string]uuid.UUID{},
	}

	status, body := h.doInStore(http.MethodGet,
		"/api/v1/reports/multi-store/sales-trend?from=1900-01-01&to=2100-01-01",
		ownerToken, e.storeID, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("a 200-year timeline = %d, want 400: %v", status, body)
	}

	// A range an owner would actually ask for still works.
	status, body = h.doInStore(http.MethodGet,
		"/api/v1/reports/multi-store/sales-trend?from="+e.storeDay(t, -30)+"&to="+e.today(t),
		ownerToken, e.storeID, nil)
	if status != http.StatusOK {
		t.Fatalf("a 31-day timeline = %d, want 200: %v", status, body)
	}
	if points, _ := body["timeline"].([]any); len(points) != 31 {
		t.Errorf("timeline has %d points, want 31", len(points))
	}
}

// otherTenantID returns a store id that exists in the shared database and that this caller does
// not own: the second tenant this test created.
func (e *reportEnv) otherTenantID(t *testing.T) string {
	t.Helper()
	if e.foreignStoreID == "" {
		t.Skip("no foreign tenant recorded for this environment")
	}
	return e.foreignStoreID
}

// foreignStoreIDFor reads a tenant that belongs to somebody else, through the admin directory
// this very test has promoted.
func foreignStoreIDFor(t *testing.T, otherOwnerUserID string) string {
	t.Helper()
	h := newHarness(t)
	token := h.superAdminToken(t, "", otherOwnerUserID)
	status, body := h.do(http.MethodGet, "/api/v1/admin/stores?perPage=100", token, nil)
	if status != http.StatusOK {
		t.Fatalf("directory = %d: %v", status, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) < 2 {
		t.Skipf("the shared database has %d tenants; this probe needs 2", len(rows))
	}
	return rows[1].(map[string]any)["id"].(string)
}

// storeOf is the store a token is scoped to, read from its own session.
func storeOf(t *testing.T, token string) string {
	t.Helper()
	h := newHarness(t)
	id, _ := h.storeIDOfToken(t, token)
	return id
}
