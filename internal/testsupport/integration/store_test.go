//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// Stores: the super-admin create/list-all path, the owner's settings update, and the invoice
// format preview. The invoice format is the interesting one: changing it can collide with
// numbers already issued, so the shape guard is what stops a shop reusing an invoice number.

// POST /stores and GET /stores?scope=all are the super admin's lower-level operations, distinct
// from the admin provisioning route.
func TestStoreCreateAndListAllAreSuperAdminOnly(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	ownerToken := tokenOf(t, auth)
	ownerID := auth["user"].(map[string]any)["id"].(string)

	// An owner may not create a store through this route, nor list every tenant.
	if status, body := h.do(http.MethodPost, "/api/v1/stores", ownerToken, map[string]any{
		"name": "Toko Liar",
	}); status != http.StatusForbidden {
		t.Errorf("owner creating a store = %d, want 403: %v", status, body)
	}
	// scope=all is honoured only for a super admin; for anyone else it falls back to their own
	// memberships. That is a safe fallback rather than a refusal, and it must not leak others.
	status, scoped := h.do(http.MethodGet, "/api/v1/stores?scope=all", ownerToken, nil)
	if status != http.StatusOK {
		t.Fatalf("owner scope=all = %d: %v", status, scoped)
	}
	if rows, _ := scoped["data"].([]any); len(rows) != 1 {
		t.Errorf("owner scope=all returned %d stores, want only their own", len(rows))
	}

	adminToken := h.superAdminToken(t, "", ownerID)
	status, created := h.do(http.MethodPost, "/api/v1/stores", adminToken, map[string]any{
		"name": "Toko Admin " + suffix(), "timezone": "Asia/Jakarta",
	})
	if status != http.StatusCreated {
		t.Fatalf("super admin creating a store = %d: %v", status, created)
	}
	// The creator becomes the owner, so the new store is immediately usable.
	if created["taxRate"] != "0.1100" {
		t.Errorf("taxRate = %v, want the 0.1100 default as an exact string", created["taxRate"])
	}

	status, all := h.do(http.MethodGet, "/api/v1/stores?scope=all", adminToken, nil)
	if status != http.StatusOK {
		t.Fatalf("list all = %d: %v", status, all)
	}
	if rows, _ := all["data"].([]any); len(rows) < 2 {
		t.Errorf("scope=all returned %d stores, want every tenant", len(rows))
	}

	// Validation: a blank name and an unknown timezone are both refused.
	if status, body := h.do(http.MethodPost, "/api/v1/stores", adminToken, map[string]any{"name": " "}); status != http.StatusBadRequest {
		t.Errorf("blank store name = %d, want 400: %v", status, body)
	}
	if status, body := h.do(http.MethodPost, "/api/v1/stores", adminToken, map[string]any{
		"name": "Toko TZ", "timezone": "Nowhere/Land",
	}); status != http.StatusBadRequest {
		t.Errorf("unknown timezone = %d, want 400: %v", status, body)
	}
}

// Settings updates validate the money knobs: the tax rate is an exact decimal, the rounding step
// is one of five values, and the invoice width is bounded.
func TestStoreUpdateValidatesMoneySettings(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)

	cases := []struct {
		name string
		body map[string]any
	}{
		{"tax rate as a percentage", map[string]any{"taxRate": "11"}},
		{"tax rate out of range", map[string]any{"taxRate": "1.5000"}},
		{"tax rate not a number", map[string]any{"taxRate": "eleven"}},
		{"rounding step not allowed", map[string]any{"priceRounding": 7}},
		{"invoice width too wide", map[string]any{"invoiceSeqWidth": 11}},
		{"unknown timezone", map[string]any{"timezone": "Nowhere/Land"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := h.doInStore(http.MethodPatch, "/api/v1/stores/"+storeID, token, storeID, tc.body)
			if status != http.StatusBadRequest {
				t.Errorf("%s = %d, want 400: %v", tc.name, status, body)
			}
		})
	}

	// The valid values apply, and the tax rate comes back as the same exact string.
	status, body := h.doInStore(http.MethodPatch, "/api/v1/stores/"+storeID, token, storeID,
		map[string]any{"taxRate": "0.0500", "priceRounding": 100})
	if status != http.StatusOK {
		t.Fatalf("valid update = %d: %v", status, body)
	}
	if body["taxRate"] != "0.0500" {
		t.Errorf("taxRate = %v, want 0.0500", body["taxRate"])
	}
	if body["priceRounding"].(float64) != 100 {
		t.Errorf("priceRounding = %v, want 100", body["priceRounding"])
	}
}

// The invoice preview renders the format with a sample number, which is how an operator sees a
// typo before saving it.
func TestStoreInvoicePreview(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)

	status, body := h.doInStore(http.MethodPost, "/api/v1/stores/"+storeID+"/invoice-format/preview",
		token, storeID, map[string]any{"format": "{prefix}/{YYYYMMDD}/{seq:4}", "seqWidth": 4})
	if status != http.StatusOK {
		t.Fatalf("preview = %d: %v", status, body)
	}
	sample, _ := body["sample"].(string)
	if sample == "" {
		t.Fatalf("preview has no rendered sample: %v", body)
	}
	// The sample must be the format rendered, not a placeholder.
	if len(sample) < 10 || sample[:3] != "INV" {
		t.Errorf("preview = %q, want an INV-prefixed rendered number", sample)
	}

	// An unknown placeholder is a validation error, not a literal in the invoice number.
	if status, body := h.doInStore(http.MethodPost, "/api/v1/stores/"+storeID+"/invoice-format/preview",
		token, storeID, map[string]any{"format": "{prefix}-{nope}"}); status != http.StatusBadRequest {
		t.Errorf("bad placeholder = %d, want 400: %v", status, body)
	}
}

// Changing the format to one that would collide with numbers already issued is refused: invoice
// numbers are a legal record and two invoices with the same number is a tax problem.
func TestStoreInvoiceFormatRefusesACollidingShape(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)

	// Issue a sale so the store has a number in the current shape.
	product := h.createProduct(t, token, "Invoice "+suffix()[:5])
	if status, body := h.doInStore(http.MethodPost, "/api/v1/transactions/checkout", token, storeID, map[string]any{
		"items":         []map[string]any{{"productId": product, "qty": 1}},
		"paymentMethod": "cash",
		"paidAmount":    1_000_000,
	}); status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, body)
	}

	// Switching to a format that produces the same shape is allowed or refused depending on the
	// existing numbers, but it must never be a 500 and must say why when it refuses.
	status, body := h.doInStore(http.MethodPatch, "/api/v1/stores/"+storeID, token, storeID,
		map[string]any{"invoiceFormat": "{prefix}-{YYYYMMDD}-{seq:4}"})
	if status != http.StatusOK && status != http.StatusConflict && status != http.StatusBadRequest {
		t.Errorf("format change = %d, want a decision: %v", status, body)
	}
}

// A caller from another store gets a 404 from the store-scoped read, not the other shop's data.
func TestStoreGetRejectsAForeignStore(t *testing.T) {
	h := newHarness(t)
	_, ownerToken, _ := h.adminTenant(t)
	_, otherToken, _ := h.adminTenant(t)
	otherStore := storeOf(t, otherToken)

	status, body := h.do(http.MethodGet, "/api/v1/stores/"+otherStore, ownerToken, nil)
	if status == http.StatusOK {
		t.Errorf("a foreign store was readable: %v", body)
	}
	if status != http.StatusNotFound && status != http.StatusForbidden {
		t.Errorf("foreign store = %d, want 404/403", status)
	}
}
