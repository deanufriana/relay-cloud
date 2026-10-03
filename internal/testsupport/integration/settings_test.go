//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// Settings is where the owner configures tax (§9.9), so it is the endpoint that decides what
// every future sale costs. These tests pin the shape of that decision, in particular that
// there is exactly ONE tax knob.

func TestSettingsGetIsComposedFromBothSources(t *testing.T) {
	e := newTxnEnv(t)

	status, body := e.h.do(http.MethodGet, "/api/v1/settings", e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("get settings = %d: %v", status, body)
	}

	// Every group the frontend reads must be present, even when empty. A missing group would
	// make the settings screen render undefined rather than a default.
	for _, group := range []string{"store", "tax", "receipt", "printer", "offline"} {
		if _, ok := body[group].(map[string]any); !ok {
			t.Errorf("group %q missing from %v", group, body)
		}
	}

	tax, _ := body["tax"].(map[string]any)
	// The tax rate is an exact decimal string, not a float: 0.11 is not representable in
	// binary, and a round-tripped 0.11000000000000001 would surface in the owner's tax report.
	if tax["taxRate"] != "0.1100" {
		t.Errorf("taxRate = %v, want the exact string \"0.1100\"", tax["taxRate"])
	}

	// There must be no separate on/off flag. Two fields for one decision is how a store ends
	// up believing tax is off while charging it.
	if _, present := tax["taxEnabled"]; present {
		t.Error("tax.taxEnabled exists; a zero taxRate is the only way to turn tax off")
	}
	if tax["maxDiscount"] != nil {
		t.Errorf("maxDiscount = %v, want null by default (no cap)", tax["maxDiscount"])
	}

	store, _ := body["store"].(map[string]any)
	if store["timezone"] != "Asia/Jakarta" {
		t.Errorf("store.timezone = %v", store["timezone"])
	}
}

func TestSettingsTaxSetupAffectsCheckout(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 10000, "openingStock": 50})
	id := productID(t, p)

	// Turn VAT off with a single field.
	status, updated := e.h.do(http.MethodPatch, "/api/v1/settings", e.token,
		map[string]any{"taxRate": "0"})
	if status != http.StatusOK {
		t.Fatalf("set taxRate=0 = %d: %v", status, updated)
	}
	tax, _ := updated["tax"].(map[string]any)
	if tax["taxRate"] != "0.0000" {
		t.Errorf("taxRate = %v, want \"0.0000\"", tax["taxRate"])
	}

	body := basket(line{productID: id, qty: 2})
	body["paidAmount"] = 100000
	status, txn := e.checkout(t, e.token, body)
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}
	// No tax at all: 10000 + 10000 = 20000, and not one rupiah more.
	assertFields(t, "untaxed sale", txn, map[string]float64{
		"subtotal": 20000, "taxAmount": 0, "total": 20000, "changeAmount": 80000,
	})

	// Turning it back on must take effect for the NEXT sale, not the stored one.
	if status, _ := e.h.do(http.MethodPatch, "/api/v1/settings", e.token,
		map[string]any{"taxRate": "0.0750"}); status != http.StatusOK {
		t.Fatalf("set taxRate=0.0750 = %d", status)
	}
	body = basket(line{productID: id, qty: 1})
	body["paidAmount"] = 100000
	status, txn = e.checkout(t, e.token, body)
	if status != http.StatusCreated {
		t.Fatalf("second checkout = %d: %v", status, txn)
	}
	// 7.5% of 10000 is exactly 750.
	assertFields(t, "7.5% sale", txn, map[string]float64{"taxAmount": 750, "total": 10750})

	// The earlier untaxed sale keeps its own figure: the tax rate is a snapshot, not a view.
	gstatus, detail := e.h.do(http.MethodGet, "/api/v1/transactions", e.token, nil)
	if gstatus != http.StatusOK {
		t.Fatalf("list = %d: %v", gstatus, detail)
	}
	data, _ := detail["data"].([]any)
	if len(data) != 2 {
		t.Fatalf("expected two sales, got %d", len(data))
	}
	for _, row := range data {
		m, _ := row.(map[string]any)
		// Each row must carry the rate that applied when it was taken.
		// taxRate is an exact decimal STRING on the wire, never a JSON number: 0.11 has no
		// exact binary representation, and a round-tripped float is how a tax rate drifts.
		switch m["total"].(float64) {
		case 20000:
			if m["taxRate"] != "0.0000" {
				t.Errorf("the untaxed sale now reports taxRate %v", m["taxRate"])
			}
		case 10750:
			if m["taxRate"] != "0.0750" {
				t.Errorf("the 7.5%% sale now reports taxRate %v", m["taxRate"])
			}
		}
	}
}

// Rounding is a DISCOUNT, so the tax figure on the receipt is the exact tax and the total is
// reduced afterwards. This is the behaviour that replaced re-deriving tax from a rounded total.
func TestSettingsPriceRoundingIsADiscountNotTaxAdjustment(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 25975, "openingStock": 10})
	id := productID(t, p)

	status, updated := e.h.do(http.MethodPatch, "/api/v1/settings", e.token,
		map[string]any{"priceRounding": 100})
	if status != http.StatusOK {
		t.Fatalf("set priceRounding = %d: %v", status, updated)
	}
	tax, _ := updated["tax"].(map[string]any)
	if tax["priceRounding"] != float64(100) {
		t.Errorf("priceRounding = %v", tax["priceRounding"])
	}

	body := basket(line{productID: id, qty: 1})
	body["paidAmount"] = 100000
	status, txn := e.checkout(t, e.token, body)
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}

	// Tax is the exact 11% of 25975 = 2857.75, so 2857. It is NOT adjusted to fit the rounded
	// total, which is the whole point of modelling rounding as a discount.
	assertFields(t, "rounded sale", txn, map[string]float64{
		"subtotal": 25975, "taxAmount": 2857, "roundingDiscount": 32, "total": 28800,
	})
	// And the receipt identity holds with all four terms.
	if got := 25975 - 0 + 2857 - 32; got != 28800 {
		t.Errorf("identity: 25975 - 0 + 2857 - 32 = %d, want 28800", got)
	}

	// No staff discount was involved, so discountAmount stays separate from the rounding.
	assertFields(t, "discount split", txn, map[string]float64{"discountAmount": 0})
}

// A partial PATCH must not reset the groups it does not mention. A settings screen that saves
// the whole document on every keystroke would otherwise wipe the printer config.
func TestSettingsPatchIsPartial(t *testing.T) {
	e := newTxnEnv(t)

	if status, body := e.h.do(http.MethodPatch, "/api/v1/settings", e.token,
		map[string]any{"paperSize": "thermal-58", "footerNote": "Terima kasih"}); status != http.StatusOK {
		t.Fatalf("set printer/receipt = %d: %v", status, body)
	}

	// Now change ONLY the tax rate.
	status, body := e.h.do(http.MethodPatch, "/api/v1/settings", e.token,
		map[string]any{"taxRate": "0.1000"})
	if status != http.StatusOK {
		t.Fatalf("set taxRate = %d: %v", status, body)
	}

	printer, _ := body["printer"].(map[string]any)
	if printer["paperSize"] != "thermal-58" {
		t.Errorf("paperSize = %v; a partial patch reset an unrelated group", printer["paperSize"])
	}
	receipt, _ := body["receipt"].(map[string]any)
	if receipt["footerNote"] != "Terima kasih" {
		t.Errorf("footerNote = %v; a partial patch reset an unrelated group", receipt["footerNote"])
	}
	tax, _ := body["tax"].(map[string]any)
	if tax["taxRate"] != "0.1000" {
		t.Errorf("taxRate = %v", tax["taxRate"])
	}
}

func TestSettingsRejectsBadValues(t *testing.T) {
	e := newTxnEnv(t)

	cases := []struct {
		name  string
		patch map[string]any
		want  int
	}{
		{"tax rate above 1", map[string]any{"taxRate": "1.5000"}, http.StatusBadRequest},
		{"tax rate is not a decimal", map[string]any{"taxRate": "eleven"}, http.StatusBadRequest},
		{"unsupported rounding step", map[string]any{"priceRounding": 7}, http.StatusBadRequest},
		{"negative max discount", map[string]any{"maxDiscount": -1}, http.StatusBadRequest},
		{"unknown discount type", map[string]any{"discountType": "loyalty"}, http.StatusBadRequest},
		{"unknown paper size", map[string]any{"paperSize": "a3"}, http.StatusBadRequest},
		{"unknown offline policy", map[string]any{"onExceed": "explode"}, http.StatusBadRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := e.h.do(http.MethodPatch, "/api/v1/settings", e.token, tc.patch)
			if status != tc.want {
				t.Fatalf("status = %d, want %d: %v", status, tc.want, body)
			}
			if body["code"] != "VALIDATION_ERROR" {
				t.Errorf("code = %v, want VALIDATION_ERROR", body["code"])
			}
		})
	}

	// A rejected patch changes nothing.
	status, body := e.h.do(http.MethodGet, "/api/v1/settings", e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("get = %d: %v", status, body)
	}
	tax, _ := body["tax"].(map[string]any)
	if tax["taxRate"] != "0.1100" {
		t.Errorf("a rejected patch changed the tax rate to %v", tax["taxRate"])
	}
	if tax["priceRounding"] != float64(0) {
		t.Errorf("a rejected patch changed the rounding to %v", tax["priceRounding"])
	}
}

// A cashier may read the settings the till needs, but not change business decisions.
func TestSettingsPatchIsAdminOnly(t *testing.T) {
	e := newTxnEnv(t)
	kasir := e.createUser(t, "kasir")

	if status, body := e.h.do(http.MethodGet, "/api/v1/settings", kasir, nil); status != http.StatusOK {
		t.Errorf("kasir read settings = %d, want 200: %v", status, body)
	}
	status, body := e.h.do(http.MethodPatch, "/api/v1/settings", kasir,
		map[string]any{"taxRate": "0"})
	if status != http.StatusForbidden {
		t.Errorf("kasir set taxRate = %d, want 403: %v", status, body)
	}
}

// One store must never read another's settings.
func TestSettingsAreStoreScoped(t *testing.T) {
	e := newTxnEnv(t)
	if status, _ := e.h.do(http.MethodPatch, "/api/v1/settings", e.token,
		map[string]any{"footerNote": "Toko A"}); status != http.StatusOK {
		t.Fatalf("set footer = %d", status)
	}

	otherAuth := e.h.registerStore(suffix())
	otherToken := tokenOf(t, otherAuth)

	status, body := e.h.do(http.MethodGet, "/api/v1/settings", otherToken, nil)
	if status != http.StatusOK {
		t.Fatalf("other store read = %d: %v", status, body)
	}
	receipt, _ := body["receipt"].(map[string]any)
	if receipt["footerNote"] == "Toko A" {
		t.Error("one store's settings leaked into another")
	}
}

// Password reset has no mail transport, so it says so rather than pretending.
func TestForgotPasswordIsNotImplemented(t *testing.T) {
	h := newHarness(t)
	h.registerStore(suffix())

	status, body := h.do(http.MethodPost, "/api/v1/auth/forgot-password", "", map[string]any{
		"email": "owner@example.test",
	})
	if status != http.StatusNotImplemented {
		t.Errorf("forgot-password = %d, want 501: %v", status, body)
	}
	if body["code"] != "NOT_IMPLEMENTED" {
		t.Errorf("code = %v, want NOT_IMPLEMENTED", body["code"])
	}
}
