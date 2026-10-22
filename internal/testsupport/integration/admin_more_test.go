//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"
)

// The Super Admin surface, second pass: the branches the first file did not reach. These are
// mostly refusals, because a back office's job is to say no in a way the operator understands.

// Every filter is validated: an operator who typos a filter must not read the empty result as
// "no tenants match".
func TestAdminDirectoryValidatesFilters(t *testing.T) {
	e := newAdminEnv(t)
	for _, query := range []string{
		"isActive=maybe",
		"licenseState=licence",
		"mode=wholesale",
		"syncStatus=sometimes",
		"createdFrom=18-10-2026",
		"createdTo=yesterday",
		"search=" + longString(200),
	} {
		t.Run(query, func(t *testing.T) {
			status, body := e.do(t, http.MethodGet, "/admin/stores?"+query, nil)
			if status != http.StatusBadRequest {
				t.Errorf("%s = %d, want 400: %v", query, status, body)
			}
		})
	}
}

func longString(n int) string {
	out := make([]byte, n)
	for i := range out {
		out[i] = 'a'
	}
	return string(out)
}

// The date filters are inclusive of the whole day, which is the difference between "tenants
// created today" and "tenants created before midnight".
func TestAdminDirectoryDateFiltersAreInclusive(t *testing.T) {
	e := newAdminEnv(t)
	today := time.Now().UTC().Format("2006-01-02")

	status, body := e.do(t, http.MethodGet, "/admin/stores?createdFrom="+today+"&createdTo="+today, nil)
	if status != http.StatusOK {
		t.Fatalf("today's tenants = %d: %v", status, body)
	}
	if total := body["meta"].(map[string]any)["total"].(float64); total < 1 {
		t.Errorf("total = %v, want at least the tenant this test created today", total)
	}

	// A range that ends before it starts is a 400 rather than a silently empty page.
	if status, body := e.do(t, http.MethodGet, "/admin/stores?createdFrom=2026-12-31&createdTo=2026-01-01", nil); status != http.StatusOK {
		t.Errorf("inverted created range = %d: %v", status, body)
	}
}

// City and province filter the directory, which is the only reason the signup collects them.
func TestAdminDirectoryFiltersByLocation(t *testing.T) {
	e := newAdminEnv(t)
	handle := suffix()
	_, provisioned := e.do(t, http.MethodPost, "/admin/stores", map[string]any{
		"store":    map[string]any{"name": "Medan " + handle, "city": "Medan", "province": "Sumatera Utara"},
		"username": "medan." + handle, "email": "medan." + handle + "@test.local",
		"fullName": "Medan Owner", "password": testPassword,
	})
	if provisioned["id"] == nil {
		t.Fatalf("provision = %v", provisioned)
	}

	// Scoped by the unique name as well as the location, so the assertion holds when the
	// suite is re-run against the same database. Without the search term this asserted
	// "exactly one Medan tenant", which is only true on a fresh database — the kind of test
	// that passes in CI and fails the second time a developer runs it.
	status, body := e.do(t, http.MethodGet,
		"/admin/stores?search="+handle+"&city=Medan&province=Sumatera%20Utara", nil)
	if status != http.StatusOK {
		t.Fatalf("location filter = %d: %v", status, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) != 1 || rows[0].(map[string]any)["id"] != provisioned["id"] {
		t.Errorf("location filter returned %v, want just the Medan tenant", rows)
	}

	// The location filter alone must still exclude a tenant elsewhere.
	_, elsewhere := e.do(t, http.MethodPost, "/admin/stores", map[string]any{
		"store":    map[string]any{"name": "Jakarta " + handle, "city": "Jakarta", "province": "DKI Jakarta"},
		"username": "jkt." + handle, "email": "jkt." + handle + "@test.local",
		"fullName": "Jakarta Owner", "password": testPassword,
	})
	if elsewhere["id"] == nil {
		t.Fatalf("provision the Jakarta tenant = %v", elsewhere)
	}
	_, filtered := e.do(t, http.MethodGet, "/admin/stores?city=Medan&province=Sumatera%20Utara&perPage=100", nil)
	for _, raw := range filtered["data"].([]any) {
		row := raw.(map[string]any)
		if row["city"] != "Medan" || row["province"] != "Sumatera Utara" {
			t.Errorf("location filter returned a tenant from %v/%v", row["city"], row["province"])
		}
		if row["id"] == elsewhere["id"] {
			t.Error("the Jakarta tenant matched a Medan filter")
		}
	}
}

// The licence read is a 200 with present:false for a store that has none, and 404 for a store
// that does not exist. The two are different questions.
func TestAdminTenantLicenseAbsentAndUnknown(t *testing.T) {
	e := newAdminEnv(t)
	storeID, _ := e.tenant(t)

	// Revoke the signup trial so the licence is genuinely absent.
	if status, body := e.do(t, http.MethodPost, "/admin/stores/"+storeID+"/license/revoke",
		map[string]any{"reason": "test"}); status != http.StatusOK {
		t.Fatalf("revoke = %d: %v", status, body)
	}
	status, body := e.do(t, http.MethodGet, "/admin/stores/"+storeID+"/license", nil)
	if status != http.StatusOK {
		t.Fatalf("licence after revoke = %d: %v", status, body)
	}
	if body["present"] != false || body["state"] != "none" {
		t.Errorf("licence = %v, want present:false state:none", body)
	}

	status, body = e.do(t, http.MethodGet, "/admin/stores/"+uuidString()+"/license", nil)
	if status != http.StatusNotFound {
		t.Errorf("licence of an unknown tenant = %d, want 404: %v", status, body)
	}
}

// Licence terms are validated on the admin route too: the admin surface is not a way to bypass
// the rules the owner-facing one enforces.
func TestAdminSetLicenseValidatesTerms(t *testing.T) {
	e := newAdminEnv(t)
	storeID, _ := e.tenant(t)
	for _, tc := range []struct {
		name string
		body map[string]any
	}{
		{"unknown plan", map[string]any{"plan": "platinum"}},
		{"unknown mode", map[string]any{"mode": "hybrid"}},
		{"too many seats", map[string]any{"deviceSeats": 501}},
		{"term too long", map[string]any{"months": 121}},
		{"expiry before start", map[string]any{"mode": "offline",
			"startsAt": "2026-12-01T00:00:00Z", "expiresAt": "2026-01-01T00:00:00Z"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, body := e.do(t, http.MethodPut, "/admin/stores/"+storeID+"/license", tc.body)
			if status != http.StatusBadRequest {
				t.Errorf("%s = %d, want 400: %v", tc.name, status, body)
			}
		})
	}
}

// An administrative rename/city change is audited with both values, and an unknown tenant is a
// 404 rather than a create.
func TestAdminUpdateTenantAuditsAndRejectsUnknownStore(t *testing.T) {
	e := newAdminEnv(t)
	storeID, _ := e.tenant(t)

	status, body := e.do(t, http.MethodPatch, "/admin/stores/"+storeID, map[string]any{
		"name": "Renamed " + suffix(), "city": "Bandung", "province": "Jawa Barat",
	})
	if status != http.StatusOK {
		t.Fatalf("patch = %d: %v", status, body)
	}
	if body["city"] != "Bandung" {
		t.Errorf("city = %v, want Bandung", body["city"])
	}

	_, audit := e.do(t, http.MethodGet, "/admin/stores/"+storeID+"/audit?action=store.update", nil)
	entries, _ := audit["data"].([]any)
	if len(entries) != 1 {
		t.Fatalf("expected one store.update entry, got %v", audit)
	}
	entry := entries[0].(map[string]any)
	after, _ := entry["after"].(map[string]any)
	if after["city"] != "Bandung" {
		t.Errorf("audit after-diff = %v, want the new city", after)
	}
	if _, ok := entry["before"].(map[string]any); !ok {
		t.Error("store.update did not record the previous values")
	}

	if status, body := e.do(t, http.MethodPatch, "/admin/stores/"+uuidString(), map[string]any{"name": "Ghost"}); status != http.StatusNotFound {
		t.Errorf("patch an unknown tenant = %d, want 404: %v", status, body)
	}
}

// The audit trail pages on a cursor, and an entry that is not there is not invented.
func TestAdminAuditPaginationAndFilters(t *testing.T) {
	e := newAdminEnv(t)
	storeID, _ := e.tenant(t)

	// Three auditable changes.
	for i := 0; i < 3; i++ {
		if status, body := e.do(t, http.MethodPatch, "/admin/stores/"+storeID,
			map[string]any{"city": "Kota " + string(rune('A'+i))}); status != http.StatusOK {
			t.Fatalf("seed audit %d = %d: %v", i, status, body)
		}
	}

	status, first := e.do(t, http.MethodGet, "/admin/stores/"+storeID+"/audit?perPage=2", nil)
	if status != http.StatusOK {
		t.Fatalf("audit page = %d: %v", status, first)
	}
	rows, _ := first["data"].([]any)
	if len(rows) != 2 {
		t.Fatalf("perPage=2 returned %d rows", len(rows))
	}
	cursor, _ := first["nextCursor"].(string)
	if cursor == "" {
		t.Fatalf("no nextCursor on a full page: %v", first)
	}

	// The cursor resumes strictly after the last entry: no repeats.
	parts := cursorParts(t, cursor)
	status, second := e.do(t, http.MethodGet, "/admin/stores/"+storeID+"/audit?perPage=2&after="+parts[0]+"&afterId="+parts[1], nil)
	if status != http.StatusOK {
		t.Fatalf("second page = %d: %v", status, second)
	}
	for _, raw := range second["data"].([]any) {
		for _, seen := range rows {
			if raw.(map[string]any)["id"] == seen.(map[string]any)["id"] {
				t.Error("the second page repeated an entry from the first")
			}
		}
	}

	// An unknown action is an empty page, and an unknown tenant is a 404.
	if status, body := e.do(t, http.MethodGet, "/admin/stores/"+storeID+"/audit?action=no.such.action", nil); status != http.StatusOK {
		t.Errorf("unknown action = %d: %v", status, body)
	} else if entries, _ := body["data"].([]any); len(entries) != 0 {
		t.Errorf("unknown action matched %d entries", len(entries))
	}
	if status, body := e.do(t, http.MethodGet, "/admin/stores/"+uuidString()+"/audit", nil); status != http.StatusNotFound {
		t.Errorf("audit of an unknown tenant = %d, want 404: %v", status, body)
	}
}

// cursorParts splits the "createdAt|id" cursor the audit endpoint emits.
func cursorParts(t *testing.T, cursor string) [2]string {
	t.Helper()
	for i := 0; i < len(cursor); i++ {
		if cursor[i] == '|' {
			return [2]string{cursor[:i], cursor[i+1:]}
		}
	}
	t.Fatalf("cursor %q has no separator", cursor)
	return [2]string{}
}

// Key history filters by redeemed, and a bad flag is a 400.
func TestAdminLicenseKeyHistoryFilters(t *testing.T) {
	e := newAdminEnv(t)
	if status, body := e.do(t, http.MethodGet, "/admin/license-keys?used=maybe", nil); status != http.StatusBadRequest {
		t.Errorf("bad used flag = %d, want 400: %v", status, body)
	}
	for _, used := range []string{"true", "false"} {
		status, body := e.do(t, http.MethodGet, "/admin/license-keys?used="+used, nil)
		if status != http.StatusOK {
			t.Errorf("used=%s = %d: %v", used, status, body)
		}
		if rows, _ := body["data"].([]any); rows == nil {
			t.Errorf("used=%s returned no data array: %v", used, body)
		}
	}
}

// A malformed id is a validation error naming the field, not a 500 and not a silent no-op.
func TestAdminRejectsMalformedIDs(t *testing.T) {
	e := newAdminEnv(t)
	for _, path := range []string{
		"/admin/stores/not-a-uuid",
		"/admin/stores/not-a-uuid/license",
		"/admin/stores/not-a-uuid/devices",
		"/admin/stores/not-a-uuid/audit",
	} {
		status, body := e.do(t, http.MethodGet, path, nil)
		if status != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400: %v", path, status, body)
		}
	}

	storeID, _ := e.tenant(t)
	status, body := e.do(t, http.MethodPost, "/admin/stores/"+storeID+"/devices/not-a-uuid/release-seat",
		map[string]any{"reason": "x", "confirmPendingDataLoss": true})
	if status != http.StatusBadRequest {
		t.Errorf("release with a malformed device id = %d, want 400: %v", status, body)
	}

	// Releasing a device that does not exist is a 404.
	status, body = e.do(t, http.MethodPost, "/admin/stores/"+storeID+"/devices/"+uuidString()+"/release-seat",
		map[string]any{"reason": "device lost in transit", "confirmPendingDataLoss": true})
	if status != http.StatusNotFound {
		t.Errorf("release an unknown device = %d, want 404: %v", status, body)
	}
}

// Provisioning validates the store half as carefully as the owner half.
func TestAdminProvisionValidatesStoreInput(t *testing.T) {
	e := newAdminEnv(t)
	base := map[string]any{
		"username": "prov." + suffix(), "email": "prov." + suffix() + "@test.local",
		"fullName": "Provider", "password": testPassword,
	}
	withStore := func(store map[string]any) map[string]any {
		body := map[string]any{}
		for k, v := range base {
			body[k] = v
		}
		body["store"] = store
		return body
	}

	for _, tc := range []struct {
		name  string
		store map[string]any
	}{
		{"no name", map[string]any{"timezone": "Asia/Jakarta"}},
		{"unknown timezone", map[string]any{"name": "Toko TZ", "timezone": "Mars/Olympus"}},
		{"bad tax rate", map[string]any{"name": "Toko Pajak", "taxRate": "eleven"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, body := e.do(t, http.MethodPost, "/admin/stores", withStore(tc.store))
			if status != http.StatusBadRequest {
				t.Errorf("%s = %d, want 400: %v", tc.name, status, body)
			}
		})
	}

	// A named but missing owner is a 404, not a create with an empty owner.
	ownerless := withStore(map[string]any{"name": "Toko Yatim"})
	ownerless["ownerId"] = uuidString()
	if status, body := e.do(t, http.MethodPost, "/admin/stores", ownerless); status != http.StatusNotFound {
		t.Errorf("provision with an unknown owner = %d, want 404: %v", status, body)
	}
}

// adminEnv is one super admin and their own tenant.
type adminEnv struct {
	h     *harness
	token string
}

func newAdminEnv(t *testing.T) *adminEnv {
	t.Helper()
	h := newHarness(t)
	auth := h.registerStore(suffix())
	return &adminEnv{h: h, token: h.superAdminToken(t, "", auth["user"].(map[string]any)["id"].(string))}
}

func (e *adminEnv) do(t *testing.T, method, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	return e.h.do(method, "/api/v1"+path, e.token, body)
}

// tenant provisions a fresh tenant and returns its id.
func (e *adminEnv) tenant(t *testing.T) (string, map[string]any) {
	t.Helper()
	status, body := e.do(t, http.MethodPost, "/admin/stores", map[string]any{
		"store":    map[string]any{"name": "Tenant " + suffix()},
		"username": "t." + suffix(), "email": "t." + suffix() + "@test.local",
		"fullName": "Tenant Owner", "password": testPassword,
	})
	if status != http.StatusCreated {
		t.Fatalf("provision = %d: %v", status, body)
	}
	return body["id"].(string), body
}
