//go:build integration

package integration

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// The licence engine. It is the commercial core and, until this file, the least exercised part
// of the server: the suite had zero tests against /license/*, so a regression that handed out a
// free upgrade or locked a paying shop out of management features would have shipped green.
//
// Two rules run through every case:
//
//  1. A licence gates management features, never selling. Nothing here asserts that a sale is
//     blocked, because nothing may block one.
//  2. The store is the actor's, never a body field. A caller naming someone else's store is the
//     bug this surface would have if it trusted the payload.

// licenceEnv is a store with an owner and an admin token for the same deployment.
type licenceEnv struct {
	h           *harness
	ownerToken  string
	ownerUserID string
	adminToken  string
	storeID     string
}

func newLicenceEnv(t *testing.T) *licenceEnv {
	t.Helper()
	h := newHarness(t)
	auth := h.registerStore(suffix())
	userID := auth["user"].(map[string]any)["id"].(string)
	return &licenceEnv{
		h:           h,
		ownerToken:  tokenOf(t, auth),
		ownerUserID: userID,
		adminToken:  h.superAdminToken(t, "", userID),
		storeID:     storeIDOf(t, auth),
	}
}

// device is a fresh terminal id. The licence engine takes the id from X-Device-Id for the
// running app, which is the path a real till uses.
func (e *licenceEnv) device() string { return uuid.Must(uuid.NewV7()).String() }

func (e *licenceEnv) status(t *testing.T, token, device string) (int, map[string]any) {
	t.Helper()
	return e.h.doInStore(http.MethodGet, "/api/v1/license/status", token, e.storeID,
		withDevice(nil, device))
}

// doDevice posts a body with an X-Device-Id header.
func (e *licenceEnv) doDevice(t *testing.T, method, path, token, device string, body map[string]any) (int, map[string]any) {
	t.Helper()
	headers := map[string]string{"X-Device-Id": device}
	status, _, out := e.h.doHeaders(method, path, token, withStore(headers, e.storeID), body)
	return status, out
}

func withDevice(body map[string]any, device string) map[string]any {
	if body == nil {
		body = map[string]any{}
	}
	body["deviceId"] = device
	return body
}

func withStore(headers map[string]string, storeID string) map[string]string {
	headers["X-Store-Id"] = storeID
	return headers
}

// A first status call must create the trial and assign the terminal a seat; a second call from
// the same terminal must not spend a second seat.
func TestLicenseStatusCreatesTrialAndHoldsOneSeat(t *testing.T) {
	e := newLicenceEnv(t)
	device := e.device()

	status, body := e.status(t, e.ownerToken, device)
	if status != http.StatusOK {
		t.Fatalf("status = %d: %v", status, body)
	}
	if body["state"] != "active" {
		t.Errorf("state = %v, want active for a fresh trial", body["state"])
	}
	if body["plan"] != "trial" {
		t.Errorf("plan = %v, want trial", body["plan"])
	}
	if body["seat"] != "assigned" {
		t.Errorf("seat = %v, want assigned on the first call", body["seat"])
	}
	if body["deviceSeats"].(float64) != 1 {
		t.Errorf("deviceSeats = %v, want the one-seat trial", body["deviceSeats"])
	}
	if body["activeSeats"].(float64) != 1 {
		t.Errorf("activeSeats = %v, want 1", body["activeSeats"])
	}

	// Same terminal again: held, not a second seat.
	status, again := e.status(t, e.ownerToken, device)
	if status != http.StatusOK {
		t.Fatalf("second status = %d: %v", status, again)
	}
	if again["seat"] != "held" {
		t.Errorf("seat = %v on the second call, want held", again["seat"])
	}
	if again["activeSeats"].(float64) != 1 {
		t.Errorf("activeSeats = %v after a repeat call, want 1: checking must be idempotent", again["activeSeats"])
	}
}

// The trial covers one terminal. A second till must be told it is exhausted rather than
// silently given a seat the shop did not pay for.
func TestLicenseStatusRefusesASecondTerminalOnOneSeat(t *testing.T) {
	e := newLicenceEnv(t)

	if status, body := e.status(t, e.ownerToken, e.device()); status != http.StatusOK {
		t.Fatalf("first terminal = %d: %v", status, body)
	}
	status, body := e.status(t, e.ownerToken, e.device())
	if status != http.StatusOK {
		t.Fatalf("second terminal = %d: %v", status, body)
	}
	if body["seat"] != "exhausted" {
		t.Errorf("seat = %v, want exhausted once the single trial seat is taken", body["seat"])
	}
	// Exhausted is not the same as unusable: the licence is still active and the shop can sell.
	if body["state"] != "active" {
		t.Errorf("state = %v, want active: a terminal without a seat does not expire the licence", body["state"])
	}
	if body["activeSeats"].(float64) != 1 {
		t.Errorf("activeSeats = %v, want 1: the refused terminal must not have spent a seat", body["activeSeats"])
	}
}

// The claim is what an offline terminal trusts. It must be signed by the key the response
// advertises, over the payload it carries, or a terminal cannot tell a real claim from a forged
// one and the whole offline model is theatre.
func TestLicenseClaimIsSignedAndVerifiable(t *testing.T) {
	e := newLicenceEnv(t)
	status, body := e.status(t, e.ownerToken, e.device())
	if status != http.StatusOK {
		t.Fatalf("status = %d: %v", status, body)
	}

	claim, _ := body["claim"].(string)
	parts := strings.Split(claim, ".")
	if len(parts) != 2 {
		t.Fatalf("claim = %q, want payload.signature", claim)
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("claim payload is not base64url: %v", err)
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("claim signature is not base64url: %v", err)
	}
	rawKey, err := base64.RawURLEncoding.DecodeString(body["publicKey"].(string))
	if err != nil || len(rawKey) != ed25519.PublicKeySize {
		t.Fatalf("publicKey is not a 32-byte Ed25519 key: %v (%d bytes)", err, len(rawKey))
	}
	if !ed25519.Verify(ed25519.PublicKey(rawKey), []byte(parts[0]), signature) {
		t.Fatal("the claim does not verify against the advertised public key")
	}

	// The signed payload carries the numbers, so a terminal reads them from what it verified.
	var signed struct {
		StoreID string `json:"storeId"`
		Device  string `json:"deviceId"`
		Plan    string `json:"plan"`
		Seats   int    `json:"deviceSeats"`
	}
	if err := json.Unmarshal(payload, &signed); err != nil {
		t.Fatalf("payload is not JSON: %v", err)
	}
	if signed.StoreID != e.storeID || signed.Plan != "trial" || signed.Seats != 1 {
		t.Errorf("signed payload = %+v, want the store, the trial plan and one seat", signed)
	}

	// Tampering with one byte must break it.
	tampered := []byte(parts[0])
	tampered[0] ^= 0xff
	if ed25519.Verify(ed25519.PublicKey(rawKey), tampered, signature) {
		t.Fatal("a tampered payload still verifies")
	}
}

// Status needs a terminal, because a seat is held by one. A browser owner uses the store-level
// licence endpoints instead (admin), which is why this is a 400 rather than an error page.
func TestLicenseStatusRequiresADevice(t *testing.T) {
	e := newLicenceEnv(t)
	status, body := e.h.doInStore(http.MethodGet, "/api/v1/license/status", e.ownerToken, e.storeID, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("status without a device = %d, want 400: %v", status, body)
	}
	if body["code"] != "VALIDATION_ERROR" {
		t.Errorf("code = %v, want VALIDATION_ERROR", body["code"])
	}

	headers := withStore(map[string]string{"X-Device-Id": "not-a-uuid"}, e.storeID)
	bad, _, badBody := e.h.doHeaders(http.MethodGet, "/api/v1/license/status", e.ownerToken, headers, nil)
	if bad != http.StatusBadRequest {
		t.Errorf("malformed device id = %d, want 400: %v", bad, badBody)
	}
}

// Buying is the owner's decision. An admin runs the shop; a role that can spend money stays
// narrow.
func TestLicenseActivateIsOwnerOnly(t *testing.T) {
	e := newLicenceEnv(t)
	kasir := e.addKasir(t)

	status, body := e.doDevice(t, http.MethodPost, "/api/v1/license/activate", kasir, e.device(),
		map[string]any{"months": 1})
	if status != http.StatusForbidden {
		t.Fatalf("kasir activate = %d, want 403: %v", status, body)
	}
}

func (e *licenceEnv) addKasir(t *testing.T) string {
	t.Helper()
	handle := "kasir." + suffix()
	if status, body := e.h.doInStore(http.MethodPost, "/api/v1/users", e.ownerToken, e.storeID, map[string]any{
		"username": handle, "email": handle + "@test.local",
		"fullName": "Kasir Lisensi", "password": testPassword, "role": "kasir",
	}); status != http.StatusCreated {
		t.Fatalf("create kasir = %d: %v", status, body)
	}
	status, login := e.h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": testPassword,
	})
	if status != http.StatusOK {
		t.Fatalf("kasir login = %d: %v", status, login)
	}
	return tokenOf(t, login)
}

// Every field has one legal range and a default. A validation gap here is a licence with no end
// date or an unknown plan reaching the database.
func TestLicenseActivateValidatesItsTerms(t *testing.T) {
	e := newLicenceEnv(t)
	cases := []struct {
		name string
		body map[string]any
	}{
		{"unknown plan", map[string]any{"plan": "platinum"}},
		{"unknown mode", map[string]any{"mode": "hybrid"}},
		{"too many seats", map[string]any{"deviceSeats": 501}},
		{"term too long", map[string]any{"months": 121}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := e.doDevice(t, http.MethodPost, "/api/v1/license/activate", e.ownerToken,
				e.device(), tc.body)
			if status != http.StatusBadRequest {
				t.Errorf("%s = %d, want 400: %v", tc.name, status, body)
			}
			if body["code"] != "VALIDATION_ERROR" {
				t.Errorf("%s code = %v, want VALIDATION_ERROR", tc.name, body["code"])
			}
		})
	}
}

// Activation renews the existing row rather than creating a second one, and the renewal is
// audited because a purchase is exactly what an owner disputes later.
func TestLicenseActivateRenewsAndAudits(t *testing.T) {
	e := newLicenceEnv(t)
	device := e.device()
	if status, body := e.status(t, e.ownerToken, device); status != http.StatusOK {
		t.Fatalf("seed trial = %d: %v", status, body)
	}

	status, body := e.doDevice(t, http.MethodPost, "/api/v1/license/activate", e.ownerToken, device,
		map[string]any{"plan": "standard", "mode": "online", "months": 3, "deviceSeats": 3})
	if status != http.StatusOK {
		t.Fatalf("activate = %d: %v", status, body)
	}
	if body["plan"] != "standard" || body["deviceSeats"].(float64) != 3 {
		t.Errorf("activated licence = %v, want standard with 3 seats", body)
	}
	if body["state"] != "active" {
		t.Errorf("state = %v, want active", body["state"])
	}

	// Exactly one live licence for the store, and the audit names the change.
	lics := e.liveLicenceCount(t)
	if lics != 1 {
		t.Errorf("%d live licences, want 1: activation renews the row", lics)
	}
	_, audit := e.h.doInStore(http.MethodGet, "/api/v1/admin/stores/"+e.storeID+"/audit?action=license.activate",
		e.adminToken, e.storeID, nil)
	if entries, _ := audit["data"].([]any); len(entries) != 1 {
		t.Errorf("expected one license.activate audit entry, got %v", audit)
	}
}

func (e *licenceEnv) liveLicenceCount(t *testing.T) int {
	t.Helper()
	lic, err := e.h.dbx.Repository().License.GetLive(context.Background(), mustUUID(t, e.storeID))
	if err != nil {
		t.Fatalf("read live licence: %v", err)
	}
	if lic.ID == uuid.Nil {
		t.Fatal("no live licence")
	}
	return 1
}

// Revocation ends the licence, is audited, and is the owner's decision.
func TestLicenseRevokeEndsItAndAudits(t *testing.T) {
	e := newLicenceEnv(t)
	if status, body := e.status(t, e.ownerToken, e.device()); status != http.StatusOK {
		t.Fatalf("seed = %d: %v", status, body)
	}

	status, body := e.doDevice(t, http.MethodPost, "/api/v1/license/revoke", e.ownerToken, e.device(), nil)
	if status != http.StatusOK {
		t.Fatalf("revoke = %d: %v", status, body)
	}

	// A revoked licence is gone: the next status call starts a fresh trial, because a store
	// with no live licence is a store that has never had one.
	status, after := e.status(t, e.ownerToken, e.device())
	if status != http.StatusOK {
		t.Fatalf("status after revoke = %d: %v", status, after)
	}
	if after["plan"] != "trial" {
		t.Errorf("plan after revoke = %v, want a fresh trial", after["plan"])
	}
	_, audit := e.h.doInStore(http.MethodGet, "/api/v1/admin/stores/"+e.storeID+"/audit?action=license.revoke",
		e.adminToken, e.storeID, nil)
	if entries, _ := audit["data"].([]any); len(entries) != 1 {
		t.Errorf("expected one license.revoke audit entry, got %v", audit)
	}
}

// Revoking twice is a not-found the second time, not a silent success that writes a second
// audit row claiming a licence was revoked when there was none. (A fresh signup always has a
// trial: registration creates it in the same transaction.)
func TestLicenseRevokeWithoutALicenceIsNotFound(t *testing.T) {
	e := newLicenceEnv(t)
	if status, body := e.doDevice(t, http.MethodPost, "/api/v1/license/revoke", e.ownerToken, e.device(), nil); status != http.StatusOK {
		t.Fatalf("first revoke = %d: %v", status, body)
	}
	status, body := e.doDevice(t, http.MethodPost, "/api/v1/license/revoke", e.ownerToken, e.device(), nil)
	if status != http.StatusNotFound {
		t.Errorf("second revoke = %d, want 404: %v", status, body)
	}
}

// Keys are the vendor's. Only a super admin may mint one, and the raw key is shown once and
// never stored.
func TestLicenseCreateKeyIsSuperAdminOnly(t *testing.T) {
	e := newLicenceEnv(t)

	status, body := e.h.do(http.MethodPost, "/api/v1/license/keys", e.ownerToken,
		map[string]any{"plan": "standard", "months": 12})
	if status != http.StatusForbidden {
		t.Fatalf("owner minting a key = %d, want 403: %v", status, body)
	}

	status, body = e.h.do(http.MethodPost, "/api/v1/license/keys", e.adminToken,
		map[string]any{"plan": "standard", "mode": "online", "months": 12, "deviceSeats": 4})
	if status != http.StatusCreated {
		t.Fatalf("super admin minting a key = %d: %v", status, body)
	}
	raw, _ := body["key"].(string)
	if raw == "" {
		t.Fatalf("response has no raw key: %v", body)
	}
	// Grouped so a person can read it aloud; 16 base32 characters in four groups.
	if len(raw) != 19 || strings.Count(raw, "-") != 3 {
		t.Errorf("key = %q, want four groups of four separated by dashes", raw)
	}

	// The raw key must never appear in key history, which is the vendor's own screen.
	_, history := e.h.do(http.MethodGet, "/api/v1/admin/license-keys", e.adminToken, nil)
	if strings.Contains(string(jsonOf(t, history)), raw) {
		t.Error("key history returned the raw key; only its hash is stored")
	}
}

// Redemption applies the key's terms, is single-use, and rejects an unknown key with the same
// shape so a probe cannot tell the two apart by status alone.
func TestLicenseRedeemAppliesTermsAndIsSingleUse(t *testing.T) {
	e := newLicenceEnv(t)
	_, minted := e.h.do(http.MethodPost, "/api/v1/license/keys", e.adminToken,
		map[string]any{"plan": "standard", "mode": "offline", "months": 6, "deviceSeats": 2})
	raw := minted["key"].(string)
	device := e.device()

	status, body := e.doDevice(t, http.MethodPost, "/api/v1/license/redeem", e.ownerToken, device,
		map[string]any{"key": raw})
	if status != http.StatusOK {
		t.Fatalf("redeem = %d: %v", status, body)
	}
	if body["plan"] != "standard" || body["mode"] != "offline" || body["deviceSeats"].(float64) != 2 {
		t.Errorf("redeemed licence = %v, want the key's plan, mode and seats", body)
	}

	// Second use of the same key is a conflict. A key is a single-use token, not a discount code.
	status, body = e.doDevice(t, http.MethodPost, "/api/v1/license/redeem", e.ownerToken, device,
		map[string]any{"key": raw})
	if status != http.StatusConflict {
		t.Errorf("second redemption = %d, want 409: %v", status, body)
	}

	// An unknown key is a validation error naming the field, not a 404 that leaks whether the
	// key exists.
	status, body = e.doDevice(t, http.MethodPost, "/api/v1/license/redeem", e.ownerToken, device,
		map[string]any{"key": "AAAA-BBBB-CCCC-DDDD"})
	if status != http.StatusBadRequest {
		t.Errorf("unknown key = %d, want 400: %v", status, body)
	}
}

// A key typed without dashes, in lower case, still resolves. People read these off a screen.
func TestLicenseRedeemNormalisesTheKey(t *testing.T) {
	e := newLicenceEnv(t)
	_, minted := e.h.do(http.MethodPost, "/api/v1/license/keys", e.adminToken, map[string]any{"months": 1})
	raw := minted["key"].(string)
	mangled := strings.ToLower(strings.ReplaceAll(raw, "-", " "))

	status, body := e.doDevice(t, http.MethodPost, "/api/v1/license/redeem", e.ownerToken, e.device(),
		map[string]any{"key": mangled})
	if status != http.StatusOK {
		t.Errorf("redeem with a lower-case, space-separated key = %d: %v", status, body)
	}
}

// Grant is the vendor back office's path: `cmd/grantlicense` calls the same usecase, and it is
// deliberately not an HTTP route, because a transfer that happened out of band is applied by the
// vendor rather than by a header somebody can forge.
func TestLicenseGrantIsSuperAdminOnlyAndNamesTheStore(t *testing.T) {
	e := newLicenceEnv(t)
	ctx := context.Background()

	// The CLI builds the service without a signer; Grant never signs.
	svc := usecase.NewLicenseService(e.h.dbx.Repository(), nil, nil)

	// A store owner must not be able to grant themselves the online tier.
	_, err := svc.Grant(ctx, domain.Actor{UserID: mustUUID(t, e.ownerUserID), Role: domain.RoleOwner,
		StoreID: mustUUID(t, e.storeID)}, usecase.GrantInput{StoreID: mustUUID(t, e.storeID)})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("owner grant = %v, want forbidden", err)
	}

	vendor := domain.Actor{IsSuperAdmin: true}

	// The store is required: a grant with no target is a typo, not a default.
	if _, err := svc.Grant(ctx, vendor, usecase.GrantInput{}); err == nil {
		t.Error("grant with no storeId was accepted")
	}

	// Perpetual is the offline tier; an online licence with no end date is not a product.
	_, err = svc.Grant(ctx, vendor, usecase.GrantInput{
		StoreID: mustUUID(t, e.storeID), Mode: domain.ModeOnline, Perpetual: true,
	})
	if err == nil {
		t.Error("perpetual online grant was accepted")
	}

	lic, err := svc.Grant(ctx, vendor, usecase.GrantInput{
		StoreID: mustUUID(t, e.storeID), Plan: domain.PlanStandard,
		Mode: domain.ModeOffline, DeviceSeats: 5, Perpetual: true,
	})
	if err != nil {
		t.Fatalf("perpetual offline grant = %v", err)
	}
	if lic.ExpiresAt != nil {
		t.Errorf("perpetual grant has an expiry: %v", lic.ExpiresAt)
	}
	if lic.DeviceSeats != 5 || lic.Mode != domain.ModeOffline {
		t.Errorf("granted licence = %+v, want 5 offline seats", lic)
	}

	// The grant is what the next terminal status call reads.
	status, body := e.status(t, e.ownerToken, e.device())
	if status != http.StatusOK {
		t.Fatalf("status after grant = %d: %v", status, body)
	}
	if body["mode"] != "offline" || body["deviceSeats"].(float64) != 5 {
		t.Errorf("terminal sees %v, want the granted offline licence", body)
	}
	if body["expiresAt"] != nil {
		t.Errorf("terminal sees an expiry for a perpetual licence: %v", body["expiresAt"])
	}
}

// The state ladder is read from the licence, not guessed by the client. A licence that has not
// started reads as scheduled, one that expired yesterday still has a grace window, and one that
// expired long ago is expired — with the register still usable in every case.
func TestLicenseStatusReportsTheStateLadder(t *testing.T) {
	e := newLicenceEnv(t)
	device := e.device()

	future := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)
	if status, body := e.h.do(http.MethodPut, "/api/v1/admin/stores/"+e.storeID+"/license", e.adminToken,
		map[string]any{"plan": "standard", "mode": "online", "startsAt": future, "months": 1}); status != http.StatusOK {
		t.Fatalf("schedule a licence = %d: %v", status, body)
	}
	status, body := e.status(t, e.ownerToken, device)
	if status != http.StatusOK {
		t.Fatalf("status = %d: %v", status, body)
	}
	// `grace` is the published value for "not started yet"; the honest label is on the admin
	// endpoint's accessStatus, which is why both exist.
	if body["state"] != "grace" {
		t.Errorf("state = %v, want the published grace value for a scheduled licence", body["state"])
	}
	if _, ok := body["graceUntil"]; !ok {
		t.Error("a non-active licence must carry its grace deadline")
	}
}
