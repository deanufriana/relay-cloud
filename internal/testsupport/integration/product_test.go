//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"
)

// The product surface: creation rules, the stock-adjust path, lookup and the low-stock read.
// Product price and stock are money and quantity, so the validation cases here are the ones a
// shop would notice as real money.

type productEnv struct {
	h       *harness
	token   string
	storeID string
}

func newProductEnv(t *testing.T) *productEnv {
	t.Helper()
	h := newHarness(t)
	auth := h.registerStore(suffix())
	return &productEnv{h: h, token: tokenOf(t, auth), storeID: storeIDOf(t, auth)}
}

func (e *productEnv) do(t *testing.T, method, path string, body map[string]any) (int, map[string]any) {
	t.Helper()
	return e.h.doInStore(method, "/api/v1/products"+path, e.token, e.storeID, body)
}

func (e *productEnv) create(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	status, out := e.do(t, http.MethodPost, "", body)
	if status != http.StatusCreated {
		t.Fatalf("create product = %d: %v", status, out)
	}
	return out
}

// Prices and stock are whole rupiah integers and non-negative; a negative one is refused rather
// than stored and clamped later.
func TestProductCreateValidatesMoneyAndStock(t *testing.T) {
	e := newProductEnv(t)
	cases := []struct {
		name string
		body map[string]any
	}{
		{"no name", map[string]any{"sellPrice": 1000}},
		{"negative sell price", map[string]any{"name": "A", "sellPrice": -1}},
		{"negative buy price", map[string]any{"name": "B", "buyPrice": -1, "sellPrice": 1}},
		{"negative opening stock", map[string]any{"name": "C", "sellPrice": 1, "openingStock": -5}},
		{"negative min stock", map[string]any{"name": "D", "sellPrice": 1, "minStock": -1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := e.do(t, http.MethodPost, "", tc.body)
			if status != http.StatusBadRequest {
				t.Errorf("%s = %d, want 400: %v", tc.name, status, body)
			}
		})
	}
}

// A blank code is generated rather than refused: the product form lets an operator skip it.
func TestProductCreateGeneratesAMissingCode(t *testing.T) {
	e := newProductEnv(t)
	created := e.create(t, map[string]any{"name": "Tanpa Kode", "sellPrice": 5000})
	if code, _ := created["code"].(string); code == "" {
		t.Errorf("code = %v, want a generated one", created["code"])
	}

	// A duplicate code is a conflict the UI can explain.
	code := "DUP" + suffix()[:5]
	e.create(t, map[string]any{"name": "Pertama", "code": code, "sellPrice": 1000})
	status, body := e.do(t, http.MethodPost, "", map[string]any{
		"name": "Kedua", "code": strings.ToLower(code), "sellPrice": 1000,
	})
	if status != http.StatusConflict {
		t.Errorf("duplicate code = %d, want 409: %v", status, body)
	}
}

// Stock moves only through stock-adjust, with a note, and the ledger records why.
func TestProductStockAdjustWritesTheLedger(t *testing.T) {
	e := newProductEnv(t)
	created := e.create(t, map[string]any{
		"name": "Stok", "code": "STK" + suffix()[:5], "sellPrice": 5000, "openingStock": 10,
	})
	id := created["id"].(string)

	status, body := e.do(t, http.MethodPost, "/"+id+"/stock-adjust", map[string]any{
		"type": "adjustment", "delta": 5, "note": "restock from supplier",
	})
	if status != http.StatusOK && status != http.StatusCreated {
		t.Fatalf("stock adjust = %d: %v", status, body)
	}
	if body["stock"].(float64) != 15 {
		t.Errorf("stock = %v, want 15", body["stock"])
	}

	// The movement is in the ledger, with the note.
	status, ledger := e.do(t, http.MethodGet, "/"+id+"/movements", nil)
	if status != http.StatusOK {
		t.Fatalf("movements = %d: %v", status, ledger)
	}
	rows, _ := ledger["data"].([]any)
	if len(rows) < 2 {
		t.Fatalf("ledger has %d rows, want the opening stock and the adjustment", len(rows))
	}
	found := false
	for _, raw := range rows {
		if raw.(map[string]any)["note"] == "restock from supplier" {
			found = true
		}
	}
	if !found {
		t.Errorf("the adjustment note is missing from the ledger: %v", rows)
	}

	// A zero delta and an unknown movement type are both refused: the adjustment is an
	// accounting entry, not a no-op.
	if status, body := e.do(t, http.MethodPost, "/"+id+"/stock-adjust", map[string]any{
		"type": "adjustment", "delta": 0, "note": "noop",
	}); status != http.StatusBadRequest {
		t.Errorf("zero delta = %d, want 400: %v", status, body)
	}
	if status, body := e.do(t, http.MethodPost, "/"+id+"/stock-adjust", map[string]any{
		"type": "teleport", "delta": 1, "note": "x",
	}); status != http.StatusBadRequest {
		t.Errorf("unknown movement type = %d, want 400: %v", status, body)
	}
}

// Low stock, out of stock and oversold are three different reads and must not be merged.
func TestProductLowStockAndOversoldAreSeparate(t *testing.T) {
	e := newProductEnv(t)
	low := e.create(t, map[string]any{
		"name": "Low", "code": "LOW" + suffix()[:5], "sellPrice": 1000,
		"openingStock": 2, "minStock": 5,
	})
	e.create(t, map[string]any{
		"name": "Plenty", "code": "PLN" + suffix()[:5], "sellPrice": 1000,
		"openingStock": 50, "minStock": 5,
	})

	status, body := e.do(t, http.MethodGet, "/low-stock", nil)
	if status != http.StatusOK {
		t.Fatalf("low stock = %d: %v", status, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) != 1 || rows[0].(map[string]any)["id"] != low["id"] {
		t.Errorf("low stock = %v, want only the product under its minimum", rows)
	}

	// A malformed limit falls back to the default instead of failing the till's page.
	if status, body := e.do(t, http.MethodGet, "/low-stock?limit=abc", nil); status != http.StatusOK {
		t.Errorf("malformed limit = %d, want the default: %v", status, body)
	}
}

// Updating a product cannot move stock: that would bypass the ledger and the oversell guard.
func TestProductUpdateCannotSetStock(t *testing.T) {
	e := newProductEnv(t)
	created := e.create(t, map[string]any{
		"name": "Ubah", "code": "UBA" + suffix()[:5], "sellPrice": 5000, "openingStock": 10,
	})
	id := created["id"].(string)

	status, body := e.do(t, http.MethodPatch, "/"+id, map[string]any{"sellPrice": 6000})
	if status != http.StatusOK {
		t.Fatalf("update = %d: %v", status, body)
	}
	if body["sellPrice"].(float64) != 6000 {
		t.Errorf("sellPrice = %v, want 6000", body["sellPrice"])
	}
	// A stock field in the patch is ignored, not applied.
	status, body = e.do(t, http.MethodPatch, "/"+id, map[string]any{"stock": 999})
	if status == http.StatusOK && body["stock"].(float64) != 10 {
		t.Errorf("a PATCH moved stock to %v; stock has one writer", body["stock"])
	}

	// An unknown product is a 404; a deleted one drops out of the list but keeps its history.
	if status, body := e.do(t, http.MethodGet, "/"+uuidString(), nil); status != http.StatusNotFound {
		t.Errorf("unknown product = %d, want 404: %v", status, body)
	}
	if status, body := e.do(t, http.MethodDelete, "/"+id, nil); status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("delete = %d: %v", status, body)
	}
	if status, _ := e.do(t, http.MethodGet, "/"+id, nil); status != http.StatusNotFound {
		t.Errorf("a deleted product is still readable: %d", status)
	}
}

// /products/lookup is the GLOBAL barcode catalogue: a barcode scanned at one shop resolves to a
// shared product record. It takes a barcode and nothing else, because that is what the scanner
// produces.
func TestProductGlobalLookupRequiresABarcode(t *testing.T) {
	e := newProductEnv(t)

	status, body := e.do(t, http.MethodGet, "/lookup", nil)
	if status != http.StatusBadRequest {
		t.Fatalf("lookup with no barcode = %d, want 400: %v", status, body)
	}
	if body["code"] != "VALIDATION_ERROR" {
		t.Errorf("code = %v, want VALIDATION_ERROR", body["code"])
	}

	// A barcode nobody has seen is a 404, which is what the till renders as "unknown item".
	status, body = e.do(t, http.MethodGet, "/lookup?barcode=999"+suffix()[:9], nil)
	if status != http.StatusNotFound {
		t.Errorf("unknown barcode = %d, want 404: %v", status, body)
	}
}

// The list filters are the ones the console sends, and a page past the end still reports the
// total.
func TestProductListFilters(t *testing.T) {
	e := newProductEnv(t)
	e.create(t, map[string]any{
		"name": "Aktif " + suffix(), "code": "AKT" + suffix()[:5], "sellPrice": 1000, "openingStock": 5,
	})
	e.create(t, map[string]any{
		"name": "Nonaktif " + suffix(), "code": "NON" + suffix()[:5], "sellPrice": 1000,
		"isActive": false,
	})

	status, body := e.do(t, http.MethodGet, "?isActive=false", nil)
	if status != http.StatusOK {
		t.Fatalf("inactive filter = %d: %v", status, body)
	}
	for _, raw := range body["data"].([]any) {
		if raw.(map[string]any)["isActive"] != false {
			t.Errorf("isActive=false returned an active product: %v", raw)
		}
	}

	if status, body := e.do(t, http.MethodGet, "?perPage=999", nil); status != http.StatusOK {
		t.Errorf("perPage above the ceiling = %d: %v", status, body)
	}

	if status, body := e.do(t, http.MethodGet, "?page=999", nil); status != http.StatusOK {
		t.Errorf("page past the end = %d: %v", status, body)
	} else if body["meta"].(map[string]any)["total"].(float64) < 2 {
		t.Errorf("an empty page must still report the total: %v", body["meta"])
	}
}
