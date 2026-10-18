//go:build integration

package integration

import (
	"context"
	"net/http"
	"testing"

	"gitlab.com/pos-system3031735/server/internal/config"
)

// registerBody builds a valid public-signup body with unique handles.
func registerBody(suffix string) map[string]any {
	return map[string]any{
		"store": map[string]any{
			"name":     "Toko " + suffix,
			"address":  "Jl. Test " + suffix,
			"phone":    "022-000000",
			"whatsapp": "08120000",
			"city":     "Bandung",
			"province": "Jawa Barat",
			"timezone": "Asia/Jakarta",
		},
		"owner": map[string]any{
			"username": "owner." + suffix,
			"email":    "owner." + suffix + "@test.local",
			"fullName": "Owner " + suffix,
			"password": testPassword,
		},
	}
}

// BR-001.3/4: one transaction, all of it. A store that exists without its owner, its
// catalogue or its trial is the failure this guards.
func TestRegistrationProvisionsStoreOwnerAndTrial(t *testing.T) {
	h := newHarness(t)
	handle := suffix()

	status, body := h.do(http.MethodPost, "/api/v1/auth/register", "", registerBody(handle))
	if status != http.StatusCreated {
		t.Fatalf("register = %d: %v", status, body)
	}

	// The response is an AuthResult with the authorized store list and a next step.
	stores, _ := body["stores"].([]any)
	if len(stores) != 1 {
		t.Fatalf("expected exactly one authorized store, got %d: %v", len(stores), body)
	}
	if body["nextStep"] != "open_console" {
		t.Errorf("nextStep = %v, want open_console for a single-store signup: %v", body["nextStep"], body)
	}
	if body["accessToken"] == nil || body["refreshToken"] == nil {
		t.Fatalf("signup must auto-login: %v", body)
	}

	token := tokenOf(t, body)
	storeID := storeIDOf(t, body)

	// The trial is written eagerly, not lazily on the first licence read.
	lic, err := h.dbx.Repository().License.GetLive(context.Background(), mustUUID(t, storeID))
	if err != nil {
		t.Fatalf("trial licence missing after signup: %v", err)
	}
	if string(lic.Plan) != "trial" {
		t.Errorf("plan = %s, want trial", lic.Plan)
	}
	if string(lic.Mode) != "online" {
		t.Errorf("mode = %s, want online", lic.Mode)
	}
	if lic.DeviceSeats != 1 {
		t.Errorf("deviceSeats = %d, want 1 (TrialSeats)", lic.DeviceSeats)
	}
	if lic.ExpiresAt == nil {
		t.Fatal("trial has no expiry")
	}
	if got := lic.ExpiresAt.Sub(lic.StartsAt); got.Hours() != 30*24 {
		t.Errorf("trial length = %v, want exactly 30x24h", got)
	}
	if lic.GraceDeadline() == nil {
		t.Error("trial should carry a grace deadline")
	}

	// Seeded catalogue and the owner membership exist.
	if status, _ := h.doInStore(http.MethodGet, "/api/v1/categories", token, storeID, nil); status != http.StatusOK {
		t.Errorf("categories unreadable after signup: %d", status)
	}
	me, mbody := h.do(http.MethodGet, "/api/v1/auth/me", token, nil)
	if me != http.StatusOK {
		t.Fatalf("auth/me = %d: %v", me, mbody)
	}
	memberships, _ := mbody["memberships"].([]any)
	if len(memberships) != 1 || memberships[0].(map[string]any)["role"] != "owner" {
		t.Errorf("owner membership missing after signup: %v", mbody)
	}

	// BR-001.2: the collected location is persisted, not dropped.
	st, sbody := h.doInStore(http.MethodGet, "/api/v1/stores/"+storeID, token, storeID, nil)
	if st != http.StatusOK {
		t.Fatalf("read store = %d: %v", st, sbody)
	}
	if sbody["city"] != "Bandung" || sbody["province"] != "Jawa Barat" {
		t.Errorf("city/province not persisted: city=%v province=%v", sbody["city"], sbody["province"])
	}
}

// BR-001.7/8: a replayed signup returns the first response and creates nothing new.
func TestRegistrationIsIdempotent(t *testing.T) {
	h := newHarness(t)
	body := registerBody(suffix())
	key := suffix()

	status, headers, first := h.doHeaders(http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"Idempotency-Key": key}, body)
	if status != http.StatusCreated {
		t.Fatalf("first register = %d: %v", status, first)
	}
	if headers.Get("Idempotency-Replayed") != "" {
		t.Error("the first request must not be flagged as a replay")
	}

	status2, headers2, second := h.doHeaders(http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"Idempotency-Key": key}, body)
	if status2 != http.StatusCreated {
		t.Fatalf("replay = %d, want the original 201: %v", status2, second)
	}
	if headers2.Get("Idempotency-Replayed") != "true" {
		t.Error("replay header missing")
	}
	if second["user"].(map[string]any)["id"] != first["user"].(map[string]any)["id"] {
		t.Errorf("replay created a second owner: %v vs %v", first["user"], second["user"])
	}

	// The same key with a different body is a conflict, not a second tenant.
	other := registerBody(suffix() + "other")
	other["owner"].(map[string]any)["fullName"] = "Someone Else"
	status3, _, third := h.doHeaders(http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"Idempotency-Key": key}, other)
	if status3 != http.StatusConflict {
		t.Fatalf("same key + different body = %d, want 409: %v", status3, third)
	}
	if third["code"] != "IDEMPOTENCY_KEY_REUSED" {
		t.Errorf("code = %v, want IDEMPOTENCY_KEY_REUSED", third["code"])
	}
}

// BR-001.4: a forced failure rolls the whole thing back. The username below already exists,
// so the user insert fails after the store insert inside the same transaction.
func TestRegistrationRollsBackOnFailure(t *testing.T) {
	h := newHarness(t)
	existing := suffix()
	if status, body := h.do(http.MethodPost, "/api/v1/auth/register", "", registerBody(existing)); status != http.StatusCreated {
		t.Fatalf("seed register = %d: %v", status, body)
	}
	before := h.storeCount(t)

	clash := registerBody(suffix())
	clash["owner"].(map[string]any)["username"] = "owner." + existing
	status, body := h.do(http.MethodPost, "/api/v1/auth/register", "", clash)
	if status != http.StatusConflict {
		t.Fatalf("duplicate username = %d, want 409: %v", status, body)
	}
	if body["code"] != "DUPLICATE" {
		t.Errorf("code = %v, want DUPLICATE", body["code"])
	}
	if after := h.storeCount(t); after != before {
		t.Errorf("a failed signup left %d extra store(s) behind", after-before)
	}
}

// BR-001.10: signup is a browser identity, so it must not need or consume a terminal seat.
func TestRegistrationDoesNotNeedADevice(t *testing.T) {
	h := newHarness(t)
	status, body := h.do(http.MethodPost, "/api/v1/auth/register", "", registerBody(suffix()))
	if status != http.StatusCreated {
		t.Fatalf("register without X-Device-Id = %d: %v", status, body)
	}
	storeID := storeIDOf(t, body)
	if seats := h.deviceCount(t, storeID); seats != 0 {
		t.Errorf("signup created %d device seat(s); a browser is not a terminal", seats)
	}
}

// BR-001.1: registration is closed unless the deployment explicitly enables it. The shared
// test database is populated by the time this runs, which is exactly the "live deployment"
// case the rule exists for.
func TestRegistrationIsClosedUnlessExplicitlyEnabled(t *testing.T) {
	// No ALLOW_REGISTRATION in the environment: the operator said nothing, so the default is
	// bootstrap-only and a populated database refuses signups.
	t.Run("closed by default on a populated database", func(t *testing.T) {
		// newHarnessWith, not newHarness: this case must NOT set ALLOW_REGISTRATION.
		h := newHarnessWith(t, nil)
		before := h.storeCount(t)

		status, body := h.do(http.MethodPost, "/api/v1/auth/register", "", registerBody(suffix()))

		if status != http.StatusBadRequest {
			t.Fatalf("signup with registration disabled = %d, want 400: %v", status, body)
		}
		if detail, _ := body["detail"].(string); detail != "registration is closed" {
			t.Errorf("detail = %q, want the documented closed message", detail)
		}
		if after := h.storeCount(t); after != before {
			t.Errorf("a refused signup created %d store(s)", after-before)
		}
	})

	// The operator turns it on: signups work again on a populated database.
	t.Run("open when ALLOW_REGISTRATION is set", func(t *testing.T) {
		t.Setenv("ALLOW_REGISTRATION", "true")
		h := newHarnessWith(t, func(c *config.Config) { c.Auth.AllowRegistration = true })

		status, body := h.do(http.MethodPost, "/api/v1/auth/register", "", registerBody(suffix()))
		if status != http.StatusCreated {
			t.Fatalf("signup with registration enabled = %d, want 201: %v", status, body)
		}
	})
}

// storeCount is the number of live stores, used to prove a refused signup wrote nothing.
func (h *harness) storeCount(t *testing.T) int64 {
	t.Helper()
	n, err := h.dbx.Repository().Store.Count(context.Background())
	if err != nil {
		t.Fatalf("count stores: %v", err)
	}
	return n
}

// deviceCount is the number of registered terminals in a store.
func (h *harness) deviceCount(t *testing.T, storeID string) int {
	t.Helper()
	devices, err := h.dbx.Repository().Device.List(context.Background(), mustUUID(t, storeID))
	if err != nil {
		t.Fatalf("list devices: %v", err)
	}
	return len(devices)
}
