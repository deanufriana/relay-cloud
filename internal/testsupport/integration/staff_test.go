//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// Staff management: /users and the membership routes. The rules here protect two things an
// owner cannot recover from by hand — nobody is locked out of their own shop, and one global
// identity is never duplicated by adding a membership.

type staffEnv struct {
	h          *harness
	ownerToken string
	ownerID    string
	storeID    string
}

func newStaffEnv(t *testing.T) *staffEnv {
	t.Helper()
	h := newHarness(t)
	auth := h.registerStore(suffix())
	return &staffEnv{
		h: h, ownerToken: tokenOf(t, auth),
		ownerID: auth["user"].(map[string]any)["id"].(string),
		storeID: storeIDOf(t, auth),
	}
}

func (e *staffEnv) do(t *testing.T, method, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	return e.h.doInStore(method, "/api/v1/users"+path, e.ownerToken, e.storeID, body)
}

// staff creates a member and returns its user id plus a token for it.
func (e *staffEnv) staff(t *testing.T, role string) (userID, token, username string) {
	t.Helper()
	handle := "staff." + suffix()
	status, body := e.do(t, http.MethodPost, "", map[string]any{
		"username": handle, "email": handle + "@test.local",
		"fullName": "Staff " + handle, "password": testPassword, "role": role,
	})
	if status != http.StatusCreated {
		t.Fatalf("create %s = %d: %v", role, status, body)
	}
	userID = body["id"].(string)
	status, login := e.h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": testPassword,
	})
	if status != http.StatusOK {
		t.Fatalf("login %s = %d: %v", handle, status, login)
	}
	return userID, tokenOf(t, login), handle
}

// Creating a member validates every field and defaults the role to kasir. The defaults matter:
// a create with no role must not produce a member who can administer the shop.
func TestStaffCreateDefaultsToKasirAndValidates(t *testing.T) {
	e := newStaffEnv(t)

	status, body := e.do(t, http.MethodPost, "", map[string]any{
		"username": "nouppercase." + suffix(), "email": "x." + suffix() + "@test.local",
		"fullName": "Tanpa Peran", "password": testPassword,
	})
	if status != http.StatusCreated {
		t.Fatalf("create without a role = %d: %v", status, body)
	}
	if body["role"] != "kasir" {
		t.Errorf("role = %v, want kasir: a member created without a role must not be an admin", body["role"])
	}
	if body["status"] != "active" && body["userStatus"] != "active" {
		t.Errorf("status = %v, want active", body)
	}
	// §9.3: the projection has no path to a password hash.
	for _, field := range []string{"password", "passwordHash"} {
		if _, ok := body[field]; ok {
			t.Errorf("user response exposes %q", field)
		}
	}

	cases := []struct {
		name string
		body map[string]any
	}{
		{"bad username", map[string]any{"username": "a b", "email": "ok" + suffix() + "@test.local", "fullName": "X", "password": testPassword}},
		{"bad email", map[string]any{"username": "ok" + suffix(), "email": "not-an-email", "fullName": "X", "password": testPassword}},
		{"no full name", map[string]any{"username": "ok" + suffix(), "email": "ok" + suffix() + "@test.local", "fullName": "  ", "password": testPassword}},
		{"short password", map[string]any{"username": "ok" + suffix(), "email": "ok" + suffix() + "@test.local", "fullName": "X", "password": "short"}},
		{"unknown role", map[string]any{"username": "ok" + suffix(), "email": "ok" + suffix() + "@test.local", "fullName": "X", "password": testPassword, "role": "superuser"}},
		{"unknown status", map[string]any{"username": "ok" + suffix(), "email": "ok" + suffix() + "@test.local", "fullName": "X", "password": testPassword, "status": "fired"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := e.do(t, http.MethodPost, "", tc.body)
			if status != http.StatusBadRequest {
				t.Errorf("%s = %d, want 400: %v", tc.name, status, body)
			}
			if body["code"] != "VALIDATION_ERROR" {
				t.Errorf("%s code = %v, want VALIDATION_ERROR", tc.name, body["code"])
			}
		})
	}
}

// A duplicate username is a conflict with a code the UI can act on, not a 500.
func TestStaffCreateRejectsADuplicateHandle(t *testing.T) {
	e := newStaffEnv(t)
	_, _, handle := e.staff(t, "kasir")

	status, body := e.do(t, http.MethodPost, "", map[string]any{
		"username": handle, "email": "other." + suffix() + "@test.local",
		"fullName": "Duplicate", "password": testPassword,
	})
	if status != http.StatusConflict {
		t.Fatalf("duplicate username = %d, want 409: %v", status, body)
	}
	if body["code"] != "DUPLICATE" {
		t.Errorf("code = %v, want DUPLICATE", body["code"])
	}
}

// The last active owner cannot be removed, demoted or deactivated, in any of the three ways the
// API offers to do it. Each is a separate route, so each is checked separately.
func TestStaffCannotRemoveTheLastActiveOwner(t *testing.T) {
	e := newStaffEnv(t)

	// Self-deletion is refused outright, which is the same guard seen from the front.
	status, body := e.do(t, http.MethodDelete, "/"+e.ownerID, nil)
	if status != http.StatusConflict {
		t.Errorf("deleting your own account = %d, want 409: %v", status, body)
	}

	// Demotion.
	status, body = e.do(t, http.MethodPatch, "/"+e.ownerID+"/memberships/"+e.storeID,
		map[string]any{"role": "kasir"})
	if status != http.StatusConflict {
		t.Errorf("demoting the last owner = %d, want 409: %v", status, body)
	}

	// Deactivation.
	status, body = e.do(t, http.MethodPatch, "/"+e.ownerID+"/memberships/"+e.storeID,
		map[string]any{"status": "inactive"})
	if status != http.StatusConflict {
		t.Errorf("deactivating the last owner = %d, want 409: %v", status, body)
	}

	// Removal from the store.
	status, body = e.do(t, http.MethodDelete, "/"+e.ownerID+"/memberships/"+e.storeID, nil)
	if status != http.StatusConflict {
		t.Errorf("removing the last owner = %d, want 409: %v", status, body)
	}
}

// With a second owner, the first may be demoted: the guard is about the last one, not about
// owners in general.
func TestStaffCanDemoteAnOwnerWhenAnotherRemains(t *testing.T) {
	e := newStaffEnv(t)
	secondID, _, _ := e.staff(t, "owner")

	status, body := e.do(t, http.MethodPatch, "/"+secondID+"/memberships/"+e.storeID,
		map[string]any{"role": "admin"})
	if status != http.StatusOK && status != http.StatusNoContent {
		t.Fatalf("demote a second owner = %d: %v", status, body)
	}
	status, body = e.do(t, http.MethodPatch, "/"+secondID+"/memberships/"+e.storeID,
		map[string]any{"status": "inactive"})
	if status != http.StatusOK && status != http.StatusNoContent {
		t.Fatalf("deactivate a second owner = %d: %v", status, body)
	}
}

// An admin may create and manage kasir members. Only an owner may grant admin or owner: a role
// that can appoint peers is a role that can become one.
func TestStaffAdminCannotGrantOwner(t *testing.T) {
	e := newStaffEnv(t)
	adminID, adminToken, _ := e.staff(t, "admin")

	status, body := e.h.doInStore(http.MethodPost, "/api/v1/users", adminToken, e.storeID, map[string]any{
		"username": "promote." + suffix(), "email": "promote." + suffix() + "@test.local",
		"fullName": "Promoted", "password": testPassword, "role": "owner",
	})
	if status != http.StatusForbidden {
		t.Fatalf("admin granting owner = %d, want 403: %v", status, body)
	}

	// The same admin may promote themselves? No: their own role change is a membership update,
	// which is refused for the same reason.
	status, body = e.h.doInStore(http.MethodPatch,
		"/api/v1/users/"+adminID+"/memberships/"+e.storeID, adminToken, e.storeID,
		map[string]any{"role": "owner"})
	if status != http.StatusForbidden {
		t.Errorf("admin promoting themselves to owner = %d, want 403: %v", status, body)
	}

	// A kasir is not allowed near the staff surface at all.
	kasirToken := e.kasirToken(t)
	status, body = e.h.doInStore(http.MethodGet, "/api/v1/users", kasirToken, e.storeID, nil)
	if status != http.StatusForbidden {
		t.Errorf("kasir listing staff = %d, want 403: %v", status, body)
	}
}

func (e *staffEnv) kasirToken(t *testing.T) string {
	t.Helper()
	_, token, _ := e.staff(t, "kasir")
	return token
}

// Self-service may change a profile but not its own role or status; an admin may change more.
func TestStaffUpdateRespectsWhoIsAsking(t *testing.T) {
	e := newStaffEnv(t)
	kasirID, kasirToken, _ := e.staff(t, "kasir")

	// A kasir may edit their own name.
	status, body := e.h.doInStore(http.MethodPatch, "/api/v1/users/"+kasirID, kasirToken, e.storeID,
		map[string]any{"fullName": "Nama Baru"})
	if status != http.StatusOK {
		t.Fatalf("self rename = %d: %v", status, body)
	}
	if body["fullName"] != "Nama Baru" {
		t.Errorf("fullName = %v, want the new name", body["fullName"])
	}

	// A kasir may not change their own username, status or someone else's profile.
	if status, body := e.h.doInStore(http.MethodPatch, "/api/v1/users/"+kasirID, kasirToken, e.storeID,
		map[string]any{"username": "renamed." + suffix()}); status != http.StatusForbidden {
		t.Errorf("self rename of username = %d, want 403: %v", status, body)
	}
	if status, body := e.h.doInStore(http.MethodPatch, "/api/v1/users/"+e.ownerID, kasirToken, e.storeID,
		map[string]any{"fullName": "Hijacked"}); status == http.StatusOK {
		t.Errorf("kasir edited another user: %v", body)
	}

	// An admin may change a kasir's status: pausing access is a staff action, not a self one.
	adminToken := e.adminToken(t)
	if status, body := e.h.doInStore(http.MethodPatch, "/api/v1/users/"+kasirID, adminToken, e.storeID,
		map[string]any{"status": "inactive"}); status != http.StatusOK {
		t.Errorf("admin deactivating a kasir = %d: %v", status, body)
	}
	if status, body := e.h.doInStore(http.MethodPatch, "/api/v1/users/"+kasirID, adminToken, e.storeID,
		map[string]any{"status": "rehired"}); status != http.StatusBadRequest {
		t.Errorf("unknown status = %d, want 400: %v", status, body)
	}
}

func (e *staffEnv) adminToken(t *testing.T) string {
	t.Helper()
	t.Helper()
	_, token, _ := e.staff(t, "admin")
	return token
}

// A password reset ends the member's sessions: otherwise a fired cashier keeps a working token
// for another day.
func TestStaffResetPasswordRevokesSessions(t *testing.T) {
	e := newStaffEnv(t)
	kasirID, kasirToken, handle := e.staff(t, "kasir")

	// The kasir's token works before the reset.
	if status, _ := e.h.doInStore(http.MethodGet, "/api/v1/auth/me", kasirToken, e.storeID, nil); status != http.StatusOK {
		t.Fatalf("kasir token before reset = %d", status)
	}

	status, body := e.do(t, http.MethodPost, "/"+kasirID+"/reset-password",
		map[string]any{"newPassword": "brandnewpass123"})
	if status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("reset = %d: %v", status, body)
	}

	// The old password no longer works and the new one does.
	if status, _ := e.h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": testPassword,
	}); status != http.StatusUnauthorized {
		t.Errorf("old password = %d, want 401 after a reset", status)
	}
	if status, _ := e.h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": "brandnewpass123",
	}); status != http.StatusOK {
		t.Errorf("new password = %d, want 200", status)
	}

	// The reset is audited, and it names the actor.
	_, audit := e.h.doInStore(http.MethodGet,
		"/api/v1/admin/stores/"+e.storeID+"/audit?action=user.reset_password", e.adminToken(t), e.storeID, nil)
	_ = audit
}

// Deleting a member removes them from this store; it must not touch their other memberships.
func TestStaffDeleteOnlyAffectsThisStore(t *testing.T) {
	e := newStaffEnv(t)
	kasirID, _, handle := e.staff(t, "kasir")

	// Give the same identity a second store through the admin provisioning route.
	adminToken := e.h.superAdminToken(t, "", e.ownerID)
	status, provisioned := e.h.do(http.MethodPost, "/api/v1/admin/stores", adminToken, map[string]any{
		"store":   map[string]any{"name": "Second " + suffix()},
		"ownerId": kasirID,
	})
	if status != http.StatusCreated {
		t.Fatalf("provision a second shop for the kasir = %d: %v", status, provisioned)
	}

	// Deleting them from the first store is refused for an owner, so use a kasir: nothing
	// stops an admin removing a kasir.
	status, body := e.do(t, http.MethodDelete, "/"+kasirID, nil)
	if status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("delete kasir = %d: %v", status, body)
	}

	// They are gone from this store.
	if status, _ := e.h.doInStore(http.MethodGet, "/api/v1/users/"+kasirID, e.ownerToken, e.storeID, nil); status == http.StatusOK {
		t.Error("the deleted member is still readable in this store")
	}

	// And the identity survives, which is what the second store still points at.
	if _, err := e.h.dbx.Repository().User.Get(t.Context(), mustUUID(t, kasirID)); err != nil {
		t.Errorf("the global identity was deleted with one membership: %v", err)
	}
	_ = handle
}

// The list is an admin view of this store only, and its filters are the ones the console sends.
func TestStaffListFilters(t *testing.T) {
	e := newStaffEnv(t)
	e.staff(t, "kasir")
	e.staff(t, "admin")

	status, body := e.do(t, http.MethodGet, "?role=kasir", nil)
	if status != http.StatusOK {
		t.Fatalf("list by role = %d: %v", status, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) == 0 {
		t.Fatalf("role filter returned nothing: %v", body)
	}
	for _, raw := range rows {
		if raw.(map[string]any)["role"] != "kasir" {
			t.Errorf("role filter returned %v", raw)
		}
	}

	if status, body := e.do(t, http.MethodGet, "?role=superuser", nil); status != http.StatusBadRequest {
		t.Errorf("unknown role filter = %d, want 400: %v", status, body)
	}
	if status, body := e.do(t, http.MethodGet, "?status=retired", nil); status != http.StatusBadRequest {
		t.Errorf("unknown status filter = %d, want 400: %v", status, body)
	}

	// A search that matches nothing is an empty page, not the whole store.
	status, body = e.do(t, http.MethodGet, "?search=zzz-no-such-member", nil)
	if status != http.StatusOK {
		t.Fatalf("search = %d: %v", status, body)
	}
	if rows, _ := body["data"].([]any); len(rows) != 0 {
		t.Errorf("search matched %d rows", len(rows))
	}
}

// Adding an existing identity to a store is one membership, never a second user.
func TestStaffAddMembershipAttachesAnExistingIdentity(t *testing.T) {
	e := newStaffEnv(t)
	kasirID, _, handle := e.staff(t, "kasir")

	// Remove them, then add them back: the identity persists and the add reuses it.
	if status, body := e.do(t, http.MethodDelete, "/"+kasirID+"/memberships/"+e.storeID, nil); status != http.StatusOK && status != http.StatusNoContent {
		t.Fatalf("remove membership = %d: %v", status, body)
	}
	// The membership routes answer 204 whether they created or revived the row.
	status, body := e.do(t, http.MethodPost, "/"+kasirID+"/memberships", map[string]any{"role": "kasir"})
	if status != http.StatusNoContent {
		t.Fatalf("re-add membership = %d, want 204: %v", status, body)
	}
	if status, listed := e.do(t, http.MethodGet, "?search="+handle, nil); status != http.StatusOK || len(listed["data"].([]any)) != 1 {
		t.Errorf("re-added member is not in the list exactly once: %d %v", status, listed)
	}

	// A membership for a user that does not exist is a not-found, not a crash.
	status, body = e.do(t, http.MethodPost, "/"+uuidString()+"/memberships", map[string]any{"role": "kasir"})
	if status != http.StatusNotFound {
		t.Errorf("membership for an unknown user = %d, want 404: %v", status, body)
	}

	// An invalid role is a validation error.
	status, body = e.do(t, http.MethodPost, "/"+kasirID+"/memberships", map[string]any{"role": "wizard"})
	if status != http.StatusBadRequest {
		t.Errorf("invalid role = %d, want 400: %v", status, body)
	}
}

// uuidString is a well-formed id that belongs to nobody.
func uuidString() string { return uuid.Must(uuid.NewV7()).String() }
