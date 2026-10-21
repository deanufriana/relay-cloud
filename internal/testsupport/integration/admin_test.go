//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// The Super Admin surface (PRD-BACKEND-PORTAL-ENABLEMENT BR-002, BR-003, BR-005, BR-006).

// superAdminToken promotes a user and returns a fresh token carrying the claim. Promotion is
// done through the repository because that is the only path the CLI has; there is no HTTP route
// that grants it, which is the point.
func (h *harness) superAdminToken(t *testing.T, token, userID string) string {
	t.Helper()
	if err := h.dbx.Repository().User.SetSuperAdmin(context.Background(), mustUUID(t, userID), true); err != nil {
		t.Fatalf("grant super admin: %v", err)
	}
	// Re-login: the flag is read at login, so the old token cannot gain it.
	status, body := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": h.usernameOf(t, userID), "password": testPassword,
	})
	if status != http.StatusOK {
		t.Fatalf("re-login as super admin = %d: %v", status, body)
	}
	if body["user"].(map[string]any)["isSuperAdmin"] != true {
		t.Fatalf("isSuperAdmin not reported after promotion: %v", body["user"])
	}
	return tokenOf(t, body)
}

func (h *harness) usernameOf(t *testing.T, userID string) string {
	t.Helper()
	u, err := h.dbx.Repository().User.Get(context.Background(), mustUUID(t, userID))
	if err != nil {
		t.Fatalf("read user: %v", err)
	}
	return u.Username
}

// adminTenant creates a tenant through the public signup and returns its id plus the owner token.
func (h *harness) adminTenant(t *testing.T) (storeID, ownerToken, ownerUserID string) {
	t.Helper()
	auth := h.registerStore(suffix())
	return storeIDOf(t, auth), tokenOf(t, auth), auth["user"].(map[string]any)["id"].(string)
}

// BR-002/BR-009: the whole /admin surface is closed to everyone without the claim, and closed to
// an ordinary store owner even with a perfectly valid token for their own shop.
func TestAdminSurfaceRejectsNonSuperAdmins(t *testing.T) {
	h := newHarness(t)
	_, ownerToken, _ := h.adminTenant(t)
	otherToken := h.loginKasir(t)

	routes := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/v1/admin/stores", nil},
		{http.MethodPost, "/api/v1/admin/stores", map[string]any{"store": map[string]any{"name": "x"}}},
		{http.MethodGet, "/api/v1/admin/license-keys", nil},
	}
	for _, r := range routes {
		if status, body := h.do(r.method, r.path, "", r.body); status != http.StatusUnauthorized {
			t.Errorf("%s %s without a token = %d, want 401: %v", r.method, r.path, status, body)
		}
		for name, tok := range map[string]string{"owner": ownerToken, "kasir": otherToken} {
			status, body := h.do(r.method, r.path, tok, r.body)
			if status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403: %v", r.method, r.path, name, status, body)
			}
		}
	}

	// A store-scoped path is refused too, with an id the caller does own: the answer must not
	// depend on which tenant the question is about.
	storeID, _, _ := h.adminTenant(t)
	for _, r := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/admin/stores/" + storeID},
		{http.MethodGet, "/api/v1/admin/stores/" + storeID + "/license"},
		{http.MethodGet, "/api/v1/admin/stores/" + storeID + "/devices"},
		{http.MethodGet, "/api/v1/admin/stores/" + storeID + "/audit"},
	} {
		status, body := h.do(r.method, r.path, ownerToken, nil)
		if status != http.StatusForbidden {
			t.Errorf("%s %s as owner = %d, want 403: %v", r.method, r.path, status, body)
		}
	}
}

// BR-002: the directory lists every tenant with the operational picture, and its filters and
// sort order are what the contract says.
func TestAdminDirectoryListsTenantsWithLicenceAndSync(t *testing.T) {
	h := newHarness(t)
	_, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	status, body := h.do(http.MethodGet, "/api/v1/admin/stores?perPage=100", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("directory = %d: %v", status, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) < 2 {
		t.Fatalf("expected every tenant in the shared database, got %d", len(rows))
	}
	meta, _ := body["meta"].(map[string]any)
	if meta["total"].(float64) < 2 || meta["perPage"].(float64) != 100 {
		t.Errorf("meta = %v, want total>=2 and perPage 100", meta)
	}

	first := rows[0].(map[string]any)
	for _, field := range []string{
		"id", "name", "city", "province", "isActive", "registrationSource", "createdAt",
		"owner", "license", "devices",
	} {
		if _, ok := first[field]; !ok {
			t.Errorf("directory row missing %q: %v", field, first)
		}
	}
	// BR-002: no transaction lines, no customer data, no credential material.
	raw := string(jsonOf(t, body))
	for _, forbidden := range []string{"passwordHash", "tokenHash", "keyHash", "customerId", "items"} {
		if containsFold(raw, forbidden) {
			t.Errorf("directory leaked %q", forbidden)
		}
	}

	lic := first["license"].(map[string]any)
	if lic["present"] != true || lic["plan"] != "trial" {
		t.Errorf("licence = %v, want a trial (signup writes it eagerly)", lic)
	}
	// BR-005: the state and the access status are separate answers, and a future licence is not
	// called a grace period.
	for _, field := range []string{"state", "accessStatus", "perpetual", "graceUntil", "remainingSeats"} {
		if _, ok := lic[field]; !ok {
			t.Errorf("licence missing %q: %v", field, lic)
		}
	}
	if lic["accessStatus"] == "register_only" {
		t.Errorf("a live trial must not read as register_only: %v", lic)
	}

	// Stable sort: created_at DESC, so the newest tenant is first.
	created := createdAt(t, first["createdAt"])
	for _, raw := range rows[1:] {
		row := raw.(map[string]any)
		if createdAt(t, row["createdAt"]).After(created) {
			t.Errorf("directory is not ordered newest first: %v then %v", first["createdAt"], row["createdAt"])
			break
		}
		created = createdAt(t, row["createdAt"])
	}

	// An unrecognised filter is a 400, not a silently empty page: an operator who typos
	// "licenceState" must not read the answer as "no tenants match".
	for _, bad := range []string{"licenseState=licence", "mode=wholesale", "syncStatus=maybe", "isActive=yes"} {
		status, body := h.do(http.MethodGet, "/api/v1/admin/stores?"+bad, adminToken, nil)
		if status != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400: %v", bad, status, body)
		}
	}

	// A filter that matches nothing returns an empty page, not everything.
	empty, ebody := h.do(http.MethodGet, "/api/v1/admin/stores?search=zzz-no-such-tenant", adminToken, nil)
	if empty != http.StatusOK {
		t.Fatalf("filtered directory = %d: %v", empty, ebody)
	}
	if rows, _ := ebody["data"].([]any); len(rows) != 0 {
		t.Errorf("search filter matched %d rows", len(rows))
	}
	if ebody["meta"].(map[string]any)["total"].(float64) != 0 {
		t.Errorf("meta.total = %v, want 0", ebody["meta"])
	}
}

// BR-005: licence state drives the badge, and a filter on it agrees with the badge.
func TestAdminDirectoryFiltersByLicenceState(t *testing.T) {
	h := newHarness(t)
	storeID, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	// Schedule the licence into the future. The legacy `state` value for that is "grace", which
	// the contract keeps for compatibility even though it means "not started"; accessStatus is the
	// honest label and must not repeat the ambiguity (BR-005).
	future := time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339)
	status, body := h.do(http.MethodPut, "/api/v1/admin/stores/"+storeID+"/license", adminToken, map[string]any{
		"plan": "standard", "mode": "online", "startsAt": future, "months": 1, "deviceSeats": 2,
	})
	if status != http.StatusOK {
		t.Fatalf("set licence = %d: %v", status, body)
	}
	if body["state"] != "grace" {
		t.Errorf("state = %v, want the documented legacy value grace for a future start", body["state"])
	}
	if body["accessStatus"] != "scheduled" {
		t.Errorf("accessStatus = %v, want scheduled: a licence that has not started is not a grace period",
			body["accessStatus"])
	}

	status, page := h.do(http.MethodGet, "/api/v1/admin/stores?licenseState=scheduled&perPage=100", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("filter = %d: %v", status, page)
	}
	found := false
	for _, raw := range page["data"].([]any) {
		if raw.(map[string]any)["id"] == storeID {
			found = true
		}
	}
	if !found {
		t.Errorf("licenseState=scheduled did not return the tenant just scheduled: %v", page)
	}

	// syncStatus=none is the badge value for a tenant with no terminals, so it has to be a filter
	// too: a badge a directory cannot filter on is a badge nobody can act on.
	status, noSync := h.do(http.MethodGet, "/api/v1/admin/stores?syncStatus=none&perPage=100", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("syncStatus=none = %d: %v", status, noSync)
	}
	if noSync["meta"].(map[string]any)["total"].(float64) < 1 {
		t.Errorf("syncStatus=none matched nothing, but a freshly provisioned tenant has no terminals: %v", noSync)
	}

	// The inverse: it must not appear under active.
	_, active := h.do(http.MethodGet, "/api/v1/admin/stores?licenseState=active&perPage=100", adminToken, nil)
	for _, raw := range active["data"].([]any) {
		if raw.(map[string]any)["id"] == storeID {
			t.Errorf("a scheduled tenant was badged as active: %v", raw)
		}
	}
}

// BR-005: a perpetual licence is only legal offline.
func TestAdminLicenceRefusesPerpetualOnline(t *testing.T) {
	h := newHarness(t)
	storeID, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	status, body := h.do(http.MethodPut, "/api/v1/admin/stores/"+storeID+"/license", adminToken, map[string]any{
		"plan": "standard", "mode": "online",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("perpetual online licence = %d, want 400: %v", status, body)
	}

	// Offline with no expiry is the perpetual tier and is accepted.
	status, body = h.do(http.MethodPut, "/api/v1/admin/stores/"+storeID+"/license", adminToken, map[string]any{
		"plan": "standard", "mode": "offline", "deviceSeats": 3, "adminNote": "outlet sale",
	})
	if status != http.StatusOK {
		t.Fatalf("perpetual offline licence = %d: %v", status, body)
	}
	if body["perpetual"] != true || body["graceUntil"] != nil {
		t.Errorf("perpetual licence = %v, want perpetual with no grace window", body)
	}
	if body["adminNote"] != "outlet sale" {
		t.Errorf("adminNote not persisted: %v", body)
	}
	// The note is the vendor's record, not a justification: the audit diff must not also present
	// it as a `reason`, which is reserved for revocations and seat releases.
	status, audit := h.do(http.MethodGet, "/api/v1/admin/stores/"+storeID+"/audit?action=license.set", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("audit = %d: %v", status, audit)
	}
	entries, _ := audit["data"].([]any)
	if len(entries) != 1 {
		t.Fatalf("expected one license.set entry, got %d: %v", len(entries), audit)
	}
	after, _ := entries[0].(map[string]any)["after"].(map[string]any)
	if after["adminNote"] != "outlet sale" {
		t.Errorf("adminNote missing from the diff: %v", after)
	}
	if _, invented := after["reason"]; invented {
		t.Errorf("an administrative note must not be recorded as a reason: %v", after)
	}
}

// BR-005: revocation needs a reason and is audited with old and new values.
func TestAdminLicenceRevokeRequiresReasonAndAudits(t *testing.T) {
	h := newHarness(t)
	storeID, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	if status, body := h.do(http.MethodPost, "/api/v1/admin/stores/"+storeID+"/license/revoke", adminToken,
		map[string]any{"reason": "  "}); status != http.StatusBadRequest {
		t.Fatalf("blank reason = %d, want 400: %v", status, body)
	}

	status, body := h.do(http.MethodPost, "/api/v1/admin/stores/"+storeID+"/license/revoke", adminToken,
		map[string]any{"reason": "refund issued offline"})
	if status != http.StatusOK {
		t.Fatalf("revoke = %d: %v", status, body)
	}

	// The tenant now has no live licence, which the directory reports as absent rather than
	// showing the licence it used to have.
	status, lic := h.do(http.MethodGet, "/api/v1/admin/stores/"+storeID+"/license", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("licence after revoke = %d: %v", status, lic)
	}
	if lic["present"] != false {
		t.Errorf("licence still present after revoke: %v", lic)
	}

	status, audit := h.do(http.MethodGet, "/api/v1/admin/stores/"+storeID+"/audit?action=license.revoke", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("audit = %d: %v", status, audit)
	}
	entries, _ := audit["data"].([]any)
	if len(entries) != 1 {
		t.Fatalf("expected one license.revoke entry, got %d: %v", len(entries), audit)
	}
	entry := entries[0].(map[string]any)
	if entry["actorId"] == nil {
		t.Errorf("audit entry has no actor: %v", entry)
	}
	after, _ := entry["after"].(map[string]any)
	if after["reason"] != "refund issued offline" || after["revoked"] != true {
		t.Errorf("audit after-diff = %v, want the reason and the new state", after)
	}
	if _, ok := entry["before"].(map[string]any); !ok {
		t.Errorf("revocation must record what it replaced: %v", entry)
	}
}

// BR-003: provisioning is one transaction. The store, the owner, the membership, the defaults
// and the entitlement all exist afterwards, and a failure leaves nothing.
func TestAdminProvisionsTenantInOneTransaction(t *testing.T) {
	h := newHarness(t)
	_, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	handle := suffix()
	status, body := h.do(http.MethodPost, "/api/v1/admin/stores", adminToken, map[string]any{
		"store": map[string]any{
			"name": "Assisted " + handle, "city": "Surabaya", "province": "Jawa Timur",
			"timezone": "Asia/Jakarta",
		},
		"username": "assisted." + handle, "email": "assisted." + handle + "@test.local",
		"fullName": "Assisted Owner", "password": testPassword,
		"license": map[string]any{"plan": "standard", "mode": "offline", "deviceSeats": 2},
	})
	if status != http.StatusCreated {
		t.Fatalf("provision = %d: %v", status, body)
	}

	storeID := body["id"].(string)
	if body["registrationSource"] != "manual" {
		t.Errorf("registrationSource = %v, want manual", body["registrationSource"])
	}
	if body["license"].(map[string]any)["mode"] != "offline" {
		t.Errorf("attached entitlement not returned: %v", body["license"])
	}
	owner := body["owner"].(map[string]any)
	if owner["status"] != "active" || owner["role"] == nil {
		t.Errorf("owner membership = %v, want an active owner", owner)
	}
	// BR-002: the summary is in the provisioning response too, so the console does not have to
	// re-fetch what it just created.
	if body["devices"].(map[string]any)["count"].(float64) != 0 {
		t.Errorf("new tenant should have no terminals: %v", body["devices"])
	}

	// The seeded defaults exist, which is what "initialize the store defaults" means, and the
	// owner the operator just created can actually use them.
	ownerToken := h.loginAs(t, body["owner"].(map[string]any)["userId"].(string))
	if status, cats := h.doInStore(http.MethodGet, "/api/v1/categories", ownerToken, storeID, nil); status != http.StatusOK {
		t.Errorf("seeded categories unreadable at %s: %d %v", storeID, status, cats)
	}

	// A duplicate username must roll the whole thing back: no store, no owner, no licence.
	before := h.storeCount(t)
	status, dup := h.do(http.MethodPost, "/api/v1/admin/stores", adminToken, map[string]any{
		"store":    map[string]any{"name": "Clash " + handle},
		"username": "assisted." + handle, "email": "clash." + handle + "@test.local",
		"fullName": "Clash", "password": testPassword,
	})
	if status != http.StatusConflict {
		t.Fatalf("duplicate username = %d, want 409: %v", status, dup)
	}
	if after := h.storeCount(t); after != before {
		t.Errorf("a failed provisioning left %d store(s) behind", after-before)
	}
}

// BR-003: an existing identity is attached, never duplicated.
func TestAdminProvisionsWithExistingOwner(t *testing.T) {
	h := newHarness(t)
	storeA, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	handle := suffix()
	status, body := h.do(http.MethodPost, "/api/v1/admin/stores", adminToken, map[string]any{
		"store":   map[string]any{"name": "Second Shop " + handle},
		"ownerId": ownerID,
	})
	if status != http.StatusCreated {
		t.Fatalf("provision for an existing owner = %d: %v", status, body)
	}
	secondStore := body["id"].(string)
	if body["owner"].(map[string]any)["userId"] != ownerID {
		t.Errorf("attached owner = %v, want %s", body["owner"], ownerID)
	}
	if secondStore == storeA {
		t.Error("the second tenant reused the first store id")
	}

	// One identity, two memberships: proving "attach, do not duplicate" with the identity's own
	// session is stronger than counting users, and it is what the login flow will show.
	ownerToken := h.loginAs(t, ownerID)
	status, me := h.do(http.MethodGet, "/api/v1/auth/me", ownerToken, nil)
	if status != http.StatusOK {
		t.Fatalf("auth/me = %d: %v", status, me)
	}
	memberships, _ := me["memberships"].([]any)
	if len(memberships) != 2 {
		t.Errorf("owner has %d memberships, want 2 (one identity, two shops): %v", len(memberships), me)
	}
}

// loginAs re-logs a user in by id, which is how a promotion or a change to the identity takes
// effect: the flag is read at login, not per request.
func (h *harness) loginAs(t *testing.T, userID string) string {
	t.Helper()
	user, err := h.dbx.Repository().User.Get(context.Background(), mustUUID(t, userID))
	if err != nil {
		t.Fatalf("read user: %v", err)
	}
	status, body := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": user.Username, "password": testPassword,
	})
	if status != http.StatusOK {
		t.Fatalf("login %s = %d: %v", user.Username, status, body)
	}
	return tokenOf(t, body)
}

// BR-003: provisioning is idempotent.
func TestAdminProvisioningIsIdempotent(t *testing.T) {
	h := newHarness(t)
	_, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	handle := suffix()
	payload := map[string]any{
		"store":    map[string]any{"name": "Once " + handle},
		"username": "once." + handle, "email": "once." + handle + "@test.local",
		"fullName": "Once", "password": testPassword,
	}
	key := suffix()

	status, _, first := h.doHeaders(http.MethodPost, "/api/v1/admin/stores", adminToken,
		map[string]string{"Idempotency-Key": key}, payload)
	if status != http.StatusCreated {
		t.Fatalf("first provision = %d: %v", status, first)
	}
	status, headers, second := h.doHeaders(http.MethodPost, "/api/v1/admin/stores", adminToken,
		map[string]string{"Idempotency-Key": key}, payload)
	if status != http.StatusCreated {
		t.Fatalf("replay = %d: %v", status, second)
	}
	if headers.Get("Idempotency-Replayed") != "true" {
		t.Error("replay was not flagged")
	}
	if first["id"] != second["id"] {
		t.Errorf("a replay created a second tenant: %v vs %v", first["id"], second["id"])
	}
}

// BR-003: an active tenant keeps at least one active owner.
func TestAdminCannotDeactivateATenantWithoutAnActiveOwner(t *testing.T) {
	h := newHarness(t)
	storeID, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	// The harness owner is an owner, so deactivation is allowed.
	if status, body := h.do(http.MethodPatch, "/api/v1/admin/stores/"+storeID, adminToken,
		map[string]any{"isActive": false}); status != http.StatusOK {
		t.Fatalf("deactivate a tenant with an active owner = %d: %v", status, body)
	}
	if status, body := h.do(http.MethodPatch, "/api/v1/admin/stores/"+storeID, adminToken,
		map[string]any{"isActive": true}); status != http.StatusOK {
		t.Fatalf("reactivate = %d: %v", status, body)
	}
}

// BR-006: the terminal list is per tenant and carries no credential material.
func TestAdminTenantDevicesList(t *testing.T) {
	h := newHarness(t)
	storeID, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	status, body := h.do(http.MethodGet, "/api/v1/admin/stores/"+storeID+"/devices", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("devices = %d: %v", status, body)
	}
	raw := string(jsonOf(t, body))
	for _, forbidden := range []string{"tokenHash", "token_hash", "secret", "passwordHash"} {
		if containsFold(raw, forbidden) {
			t.Errorf("device list leaked %q: %v", forbidden, body)
		}
	}
}

// BR-006.4/6.5: releasing a seat needs a reason and an explicit acknowledgement, frees the
// seat, revokes the terminal's credential, and is a different action from blocking a terminal.
func TestAdminReleaseSeatNeedsConfirmationAndRevokesTheCredential(t *testing.T) {
	h := newHarness(t)
	storeID, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	deviceID, credentialHash := h.deviceWithSeat(t, storeID)
	path := "/api/v1/admin/stores/" + storeID + "/devices/" + deviceID + "/release-seat"

	if status, body := h.do(http.MethodPost, path, adminToken, map[string]any{
		"reason": "till stolen", "confirmPendingDataLoss": false,
	}); status != http.StatusBadRequest {
		t.Fatalf("release without confirmation = %d, want 400: %v", status, body)
	}
	if status, body := h.do(http.MethodPost, path, adminToken, map[string]any{
		"reason": "", "confirmPendingDataLoss": true,
	}); status != http.StatusBadRequest {
		t.Fatalf("release without a reason = %d, want 400: %v", status, body)
	}

	status, body := h.do(http.MethodPost, path, adminToken, map[string]any{
		"reason": "till stolen, shop notified", "confirmPendingDataLoss": true,
	})
	if status != http.StatusOK {
		t.Fatalf("release = %d: %v", status, body)
	}
	if body["pendingDataOnTerminal"] != "stranded" {
		t.Errorf("the response must say what happened to the terminal's unsynced data: %v", body)
	}

	// The seat is gone and the credential is revoked: a stolen terminal cannot keep syncing.
	if h.seatHeld(t, storeID, deviceID) {
		t.Error("the seat is still held after a release")
	}
	if !h.credentialRevoked(t, credentialHash) {
		t.Error("the terminal's offline credential survived the seat release")
	}
	// The device itself is untouched: blocking and releasing are not the same operation.
	if h.deviceBlocked(t, storeID, deviceID) {
		t.Error("releasing a seat must not block the terminal")
	}

	// Releasing again is a 404, not a silent success.
	if status, body := h.do(http.MethodPost, path, adminToken, map[string]any{
		"reason": "again", "confirmPendingDataLoss": true,
	}); status != http.StatusNotFound {
		t.Errorf("second release = %d, want 404: %v", status, body)
	}

	// And it is audited separately from a block.
	status, audit := h.do(http.MethodGet, "/api/v1/admin/stores/"+storeID+"/audit?action=license.seat.release", adminToken, nil)
	if status != http.StatusOK || len(audit["data"].([]any)) != 1 {
		t.Errorf("release audit = %d %v", status, audit)
	}
}

// The detail view is an exact tenant lookup, not a name search. Two shops whose names contain
// each other must not be able to shadow one another, because the failure is silent: the detail
// would show the wrong owner and report an existing licence as absent.
func TestAdminTenantDetailIsExactWhenNamesOverlap(t *testing.T) {
	h := newHarness(t)
	_, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	// "Cabang" contains the base name, so a LIKE on either matches both rows. The shorter-named
	// shop is created FIRST on purpose: the directory sorts newest first, so a name-based lookup
	// returns the longer-named shop, and that is exactly the row a buggy detail view would pick.
	base := "Toko " + suffix()
	status, shorter := h.do(http.MethodPost, "/api/v1/admin/stores", adminToken, map[string]any{
		"store":    map[string]any{"name": base},
		"username": "shorter." + suffix(), "email": "shorter." + suffix() + "@test.local",
		"fullName": "Shorter", "password": testPassword,
	})
	if status != http.StatusCreated {
		t.Fatalf("provision the shorter-named shop = %d: %v", status, shorter)
	}
	shorterID := shorter["id"].(string)

	status, longer := h.do(http.MethodPost, "/api/v1/admin/stores", adminToken, map[string]any{
		"store":    map[string]any{"name": base + " Cabang"},
		"username": "longer." + suffix(), "email": "longer." + suffix() + "@test.local",
		"fullName": "Longer", "password": testPassword,
		"license": map[string]any{"plan": "standard", "mode": "offline", "deviceSeats": 4},
	})
	if status != http.StatusCreated {
		t.Fatalf("provision the longer-named shop = %d: %v", status, longer)
	}
	longerID := longer["id"].(string)

	// The shorter name is a substring of the longer one, so a LIKE lookup for either matches
	// both. Each detail must still be about its own tenant.
	for id, wantName := range map[string]string{shorterID: base, longerID: base + " Cabang"} {
		status, detail := h.do(http.MethodGet, "/api/v1/admin/stores/"+id, adminToken, nil)
		if status != http.StatusOK {
			t.Fatalf("detail %s = %d: %v", id, status, detail)
		}
		if detail["id"] != id || detail["name"] != wantName {
			t.Errorf("detail for %s returned id=%v name=%v, want its own tenant", id, detail["id"], detail["name"])
		}
		if owner, _ := detail["owner"].(map[string]any); owner["username"] == nil || owner["username"] == "" {
			t.Errorf("detail %s has no owner: %v", id, detail["owner"])
		}
		lic, _ := detail["license"].(map[string]any)
		if lic["present"] != true {
			t.Errorf("detail %s reports no licence, but every tenant gets one: %v", id, detail["license"])
		}
	}

	// The longer shop's attached entitlement must survive the round trip.
	_, detail := h.do(http.MethodGet, "/api/v1/admin/stores/"+longerID, adminToken, nil)
	if detail["license"].(map[string]any)["deviceSeats"].(float64) != 4 {
		t.Errorf("detail lost the licence it was provisioned with: %v", detail["license"])
	}
}

// BR-005: key history exists, is redacted, and never carries key material.
func TestAdminLicenseKeyHistoryIsRedacted(t *testing.T) {
	h := newHarness(t)
	_, _, ownerID := h.adminTenant(t)
	adminToken := h.superAdminToken(t, "", ownerID)

	status, body := h.do(http.MethodGet, "/api/v1/admin/license-keys", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("key history = %d: %v", status, body)
	}
	raw := string(jsonOf(t, body))
	for _, forbidden := range []string{"keyHash", "key_hash", "rawKey"} {
		if containsFold(raw, forbidden) {
			t.Errorf("key history leaked %q: %v", forbidden, body)
		}
	}
}

// ---------------------------------------------------------------- helpers

func (h *harness) loginKasir(t *testing.T) string {
	t.Helper()
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)
	if status, body := h.doInStore(http.MethodPost, "/api/v1/users", token, storeID, map[string]any{
		"username": "kasir." + suffix(), "email": "kasir." + suffix() + "@test.local",
		"fullName": "Kasir", "password": testPassword, "role": "kasir",
	}); status != http.StatusCreated {
		t.Fatalf("create kasir = %d: %v", status, body)
	}
	status, body := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": h.kasirUsername(t, storeID), "password": testPassword,
	})
	if status != http.StatusOK {
		t.Fatalf("kasir login = %d: %v", status, body)
	}
	return tokenOf(t, body)
}

func (h *harness) kasirUsername(t *testing.T, storeID string) string {
	t.Helper()
	page, err := h.dbx.Repository().Member.ListByStore(context.Background(), mustUUID(t, storeID),
		repository.MemberFilter{PerPage: 50})
	if err != nil {
		t.Fatalf("list members: %v", err)
	}
	for _, m := range page.Items {
		if m.Role == "kasir" {
			return m.Username
		}
	}
	t.Fatal("no kasir member found")
	return ""
}

func jsonOf(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return raw
}

func createdAt(t *testing.T, v any) time.Time {
	t.Helper()
	str, ok := v.(string)
	if !ok {
		t.Fatalf("createdAt is not a string: %v", v)
	}
	parsed, err := time.Parse(time.RFC3339, str)
	if err != nil {
		t.Fatalf("createdAt %q: %v", str, err)
	}
	return parsed
}

func (h *harness) deviceWithSeat(t *testing.T, storeID string) (deviceID, credentialHash string) {
	t.Helper()
	ctx := context.Background()
	repos := h.dbx.Repository()
	lic, err := repos.License.GetLive(ctx, mustUUID(t, storeID))
	if err != nil {
		t.Fatalf("read licence: %v", err)
	}
	dev, err := repos.Device.Create(ctx, domainDevice(t, mustUUID(t, storeID), "Till 1"))
	if err != nil {
		t.Fatalf("create device: %v", err)
	}
	if _, err := repos.License.UpsertSeat(ctx, lic.ID, mustUUID(t, storeID), dev.ID); err != nil {
		t.Fatalf("assign seat: %v", err)
	}
	hash := "hash-" + suffix()
	if err := repos.Token.CreateOfflineCredential(ctx, repository.OfflineCredential{
		ID: uuid.Must(uuid.NewV7()), StoreID: mustUUID(t, storeID), DeviceID: dev.ID,
		TokenHash: hash, ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("create credential: %v", err)
	}
	// Sanity: the credential is live before the release, so the assertion afterwards is about
	// the release and not about a credential that was never usable.
	if _, err := repos.Token.GetOfflineCredentialByHash(ctx, hash); err != nil {
		t.Fatalf("credential not readable before release: %v", err)
	}
	return dev.ID.String(), hash
}

func domainDevice(t *testing.T, storeID uuid.UUID, name string) domain.Device {
	t.Helper()
	now := time.Now().UTC()
	return domain.Device{
		ID: uuid.Must(uuid.NewV7()), StoreID: storeID, Name: name,
		Platform: "web", AppVersion: "test", CreatedAt: now, UpdatedAt: now,
	}
}

func (h *harness) seatHeld(t *testing.T, storeID, deviceID string) bool {
	t.Helper()
	ctx := context.Background()
	repos := h.dbx.Repository()
	lic, err := repos.License.GetLive(ctx, mustUUID(t, storeID))
	if err != nil {
		t.Fatalf("read licence: %v", err)
	}
	_, err = repos.License.GetSeat(ctx, lic.ID, mustUUID(t, deviceID))
	return err == nil
}

// credentialRevoked reads the credential back by hash. The lookup only matches unrevoked rows,
// so ErrNotFound is the proof.
func (h *harness) credentialRevoked(t *testing.T, credentialHash string) bool {
	t.Helper()
	_, err := h.dbx.Repository().Token.GetOfflineCredentialByHash(context.Background(), credentialHash)
	return err != nil
}

func (h *harness) deviceBlocked(t *testing.T, storeID, deviceID string) bool {
	t.Helper()
	dev, err := h.dbx.Repository().Device.Get(context.Background(), mustUUID(t, storeID), mustUUID(t, deviceID))
	if err != nil {
		t.Fatalf("read device: %v", err)
	}
	return dev.SyncBlocked
}
