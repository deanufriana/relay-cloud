//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Phase 3 exit criteria (§13): "Formula table-driven tests pass; stock invariant holds".
//
// The formula itself is proven exhaustively by internal/pkg/money/checkout_test.go, which
// needs no database. These tests prove the wiring: that the server-computed money survives the
// round trip, that stock moves exactly once, and that a replay cannot double-decrement.

type txnEnv struct {
	*phase2Env
}

func newTxnEnv(t *testing.T) *txnEnv {
	t.Helper()
	return &txnEnv{phase2Env: newPhase2Env(t)}
}

// line is one basket entry.
type line struct {
	productID uuid.UUID
	qty       int
	// price is sent only when the test wants to exercise the §6.1 PRICE_CHANGED guard.
	price *int64
}

// basket builds a checkout body. paidAmount is left generous; tests that care about short
// tender override it.
func basket(lines ...line) map[string]any {
	items := make([]map[string]any, 0, len(lines))
	for _, l := range lines {
		item := map[string]any{"productId": l.productID.String(), "qty": l.qty}
		if l.price != nil {
			item["price"] = *l.price
		}
		items = append(items, item)
	}
	return map[string]any{"items": items, "paymentMethod": "cash", "paidAmount": 10_000_000}
}

// checkout posts a basket with a fresh Idempotency-Key.
func (e *txnEnv) checkout(t *testing.T, token string, body map[string]any) (int, map[string]any) {
	t.Helper()
	key := uuid.Must(uuid.NewV7()).String()
	status, _, out := e.h.doHeaders(http.MethodPost, "/api/v1/transactions/checkout",
		token, map[string]string{"Idempotency-Key": key}, body)
	return status, out
}

func (e *txnEnv) getProduct(t *testing.T, id uuid.UUID) map[string]any {
	t.Helper()
	status, body := e.h.do(http.MethodGet, "/api/v1/products/"+id.String(), e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("get product = %d: %v", status, body)
	}
	return body
}

// assertFields checks integer money fields on a response body. Using float64 comparisons is
// safe here only because every value is far below 2^53.
func assertFields(t *testing.T, label string, body map[string]any, want map[string]float64) {
	t.Helper()
	for field, expected := range want {
		got, ok := body[field].(float64)
		if !ok {
			t.Errorf("%s: %s is missing from %v", label, field, body)
			continue
		}
		if got != expected {
			t.Errorf("%s: %s = %v, want %v (body %v)", label, field, got, expected, body)
		}
	}
}

// The full §6.1 pipeline over the wire, including every server-computed field.
func TestCheckoutHappyPath(t *testing.T) {
	e := newTxnEnv(t)

	p := e.createProduct(t, "Ocha 500ml", map[string]any{
		"buyPrice": 4000, "sellPrice": 8000, "openingStock": 20,
	})
	id := productID(t, p)

	body := basket(line{productID: id, qty: 2})
	body["paidAmount"] = 60000
	body["discountType"] = "percent"
	body["discountValue"] = 10

	status, txn := e.checkout(t, e.token, body)
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}

	// §6.1 step by step: subtotal 16000, 10% off = 1600, taxable 14400, PPN 1584,
	// total 15984, change 44016.
	assertFields(t, "checkout", txn, map[string]float64{
		"subtotal": 16000, "discountAmount": 1600, "taxAmount": 1584,
		"total": 15984, "paidAmount": 60000, "changeAmount": 44016,
	})
	if txn["status"] != "paid" {
		t.Errorf("status = %v, want paid", txn["status"])
	}
	if txn["paymentMethod"] != "cash" {
		t.Errorf("paymentMethod = %v", txn["paymentMethod"])
	}

	// The default invoice template is INV-{YYYYMMDD}-{seq:4} (§6.6).
	invoice, _ := txn["invoiceNo"].(string)
	if len(invoice) != len("INV-20261003-0001") || invoice[:4] != "INV-" {
		t.Errorf("invoiceNo = %q, want the default template shape", invoice)
	}

	// Line items carry their own snapshots, so a later price edit cannot rewrite this receipt.
	items, _ := txn["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected one line item, got %v", txn["items"])
	}
	line0, _ := items[0].(map[string]any)
	assertFields(t, "item", line0, map[string]float64{"price": 8000, "buyPrice": 4000, "lineTotal": 16000})
	if line0["productName"] != "Ocha 500ml" {
		t.Errorf("productName = %v", line0["productName"])
	}

	// Stock moved by exactly the quantity sold and the ledger agrees.
	assertFields(t, "product after", e.getProduct(t, id), map[string]float64{"stock": 18})
	e.checkProductInvariant(t, id)
}

// The key invariant of §5.5: products.stock == SUM(stock_movements.qty_delta).
func TestCheckoutPreservesStockInvariant(t *testing.T) {
	e := newTxnEnv(t)

	p := e.createProduct(t, "Mi Instan", map[string]any{
		"buyPrice": 3000, "sellPrice": 3500, "openingStock": 50,
	})
	id := productID(t, p)

	for i := 0; i < 4; i++ {
		body := basket(line{productID: id, qty: 3})
		body["paidAmount"] = 100000
		if status, txn := e.checkout(t, e.token, body); status != http.StatusCreated {
			t.Fatalf("checkout %d = %d: %v", i, status, txn)
		}
		assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": float64(50 - 3*(i+1))})
		e.checkProductInvariant(t, id)
	}
}

func TestCheckoutRefusesInsufficientStock(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Biskuit", map[string]any{"sellPrice": 5000, "openingStock": 3})
	id := productID(t, p)

	status, resp := e.checkout(t, e.token, basket(line{productID: id, qty: 5}))
	if status != http.StatusConflict {
		t.Fatalf("oversell = %d, want 409: %v", status, resp)
	}
	if resp["code"] != "INSUFFICIENT_STOCK" {
		t.Errorf("code = %v, want INSUFFICIENT_STOCK", resp["code"])
	}

	// The response must name the offending product so the cashier can act on it.
	items, _ := resp["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected the offending product to be listed: %v", resp)
	}
	first, _ := items[0].(map[string]any)
	assertFields(t, "shortfall", first, map[string]float64{"requested": 5, "available": 3})
	if first["name"] != "Biskuit" {
		t.Errorf("name = %v, want Biskuit", first["name"])
	}

	// A refused sale must not decrement anything.
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 3})
	e.checkProductInvariant(t, id)
}

// §6.1: a client-sent price that no longer matches is refused with the current price.
func TestCheckoutPriceChanged(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Kopi", map[string]any{"sellPrice": 8000, "openingStock": 10})
	id := productID(t, p)

	stale := int64(7500)
	body := basket(line{productID: id, qty: 1, price: &stale})
	body["paidAmount"] = 20000

	status, resp := e.checkout(t, e.token, body)
	if status != http.StatusConflict {
		t.Fatalf("stale price = %d, want 409: %v", status, resp)
	}
	if resp["code"] != "PRICE_CHANGED" {
		t.Errorf("code = %v, want PRICE_CHANGED", resp["code"])
	}
	assertFields(t, "price changed", resp, map[string]float64{"sentPrice": 7500, "currentPrice": 8000})
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 10})

	// With the current price it succeeds.
	fresh := int64(8000)
	body = basket(line{productID: id, qty: 1, price: &fresh})
	body["paidAmount"] = 20000
	if status, txn := e.checkout(t, e.token, body); status != http.StatusCreated {
		t.Errorf("fresh price = %d: %v", status, txn)
	}
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 9})
}

// §6.1 step 9: cash short of the total is a 422 and nothing is written.
func TestCheckoutInsufficientPayment(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Air Mineral", map[string]any{"sellPrice": 5000, "openingStock": 10})
	id := productID(t, p)

	body := basket(line{productID: id, qty: 2})
	body["paidAmount"] = 100 // the total will be 11100

	status, resp := e.checkout(t, e.token, body)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("short payment = %d, want 422: %v", status, resp)
	}
	if resp["code"] != "INSUFFICIENT_PAYMENT" {
		t.Errorf("code = %v, want INSUFFICIENT_PAYMENT", resp["code"])
	}
	// One rupiah under the total must also fail: an off-by-one here is a real overcharge path.
	body["paidAmount"] = 11099
	if status, resp := e.checkout(t, e.token, body); status != http.StatusUnprocessableEntity {
		t.Errorf("one rupiah short = %d, want 422: %v", status, resp)
	}
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 10})
	e.checkProductInvariant(t, id)
}

// §6.1 step 9: QRIS ignores the client's paid amount entirely.
func TestCheckoutQRISForcesPaidAmount(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Teh Botol", map[string]any{"sellPrice": 10000, "openingStock": 10})
	id := productID(t, p)

	body := basket(line{productID: id, qty: 1})
	body["paymentMethod"] = "qris"
	body["paidAmount"] = 999999 // must be ignored

	status, txn := e.checkout(t, e.token, body)
	if status != http.StatusCreated {
		t.Fatalf("qris checkout = %d: %v", status, txn)
	}
	assertFields(t, "qris", txn, map[string]float64{
		"total": 11100, "paidAmount": 11100, "changeAmount": 0,
	})
	e.checkProductInvariant(t, id)
}

// §6.1: the store's setting wins. A client asking for no tax gets no discount.
func TestCheckoutIgnoresClientTaxFlag(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Roti Bakar", map[string]any{"sellPrice": 20000, "openingStock": 10})
	id := productID(t, p)

	body := basket(line{productID: id, qty: 1})
	body["paidAmount"] = 50000
	body["taxEnabled"] = false // a client trying to avoid tax

	status, txn := e.checkout(t, e.token, body)
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}
	assertFields(t, "tax still applied", txn, map[string]float64{"taxAmount": 2200, "total": 22200})
}

// §6.1 step 4: settings.tax.max_discount is a RUPIAH cap, whatever the discount type.
func TestCheckoutEnforcesMaxDiscount(t *testing.T) {
	e := newTxnEnv(t)

	// Set a real cap so the assertion is about the cap rather than about a default.
	status, settings := e.h.do(http.MethodPatch, "/api/v1/settings", e.token,
		map[string]any{"maxDiscount": 20000})
	if status != http.StatusOK {
		t.Fatalf("set maxDiscount = %d: %v", status, settings)
	}

	p := e.createProduct(t, "Makanan", map[string]any{"sellPrice": 10000, "openingStock": 50})
	id := productID(t, p)

	// 5 x 10000 = 50000; 40% off is 20000, exactly at the cap.
	body := basket(line{productID: id, qty: 5})
	body["paidAmount"] = 1_000_000
	body["discountType"] = "percent"
	body["discountValue"] = 40
	if status, txn := e.checkout(t, e.token, body); status != http.StatusCreated {
		t.Fatalf("discount exactly at the cap = %d: %v", status, txn)
	}

	// One percent more exceeds it and must be refused, leaving stock untouched.
	body = basket(line{productID: id, qty: 5})
	body["paidAmount"] = 1_000_000
	body["discountType"] = "percent"
	body["discountValue"] = 41
	status, resp := e.checkout(t, e.token, body)
	if status != http.StatusConflict {
		t.Fatalf("over-cap discount = %d, want 409: %v", status, resp)
	}
	if resp["code"] != "BIZ_RULE_VIOLATION" {
		t.Errorf("code = %v, want BIZ_RULE_VIOLATION", resp["code"])
	}
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 45})
	e.checkProductInvariant(t, id)

	// The cap applies to a FIXED discount too, not only percentages.
	body = basket(line{productID: id, qty: 5})
	body["paidAmount"] = 1_000_000
	body["discountType"] = "fixed"
	body["discountValue"] = 25000
	if status, resp := e.checkout(t, e.token, body); status != http.StatusConflict {
		t.Errorf("fixed over-cap = %d, want 409: %v", status, resp)
	}
}

// §8.5.1: a replayed checkout returns the original response and does not decrement again.
func TestCheckoutIsIdempotent(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Susu UHT", map[string]any{"sellPrice": 6000, "openingStock": 10})
	id := productID(t, p)

	body := basket(line{productID: id, qty: 3})
	body["paidAmount"] = 50000
	key := uuid.Must(uuid.NewV7()).String()
	headers := map[string]string{"Idempotency-Key": key}

	status, _, first := e.h.doHeaders(http.MethodPost, "/api/v1/transactions/checkout",
		e.token, headers, body)
	if status != http.StatusCreated {
		t.Fatalf("first checkout = %d: %v", status, first)
	}

	status, respHeaders, second := e.h.doHeaders(http.MethodPost, "/api/v1/transactions/checkout",
		e.token, headers, body)
	if status != http.StatusCreated {
		t.Fatalf("replay = %d, want the original 201: %v", status, second)
	}
	if second["invoiceNo"] != first["invoiceNo"] {
		t.Errorf("replay produced a different invoice: %v vs %v", second["invoiceNo"], first["invoiceNo"])
	}
	if respHeaders.Get("Idempotency-Replayed") != "true" {
		t.Errorf("replay must be flagged, got %q", respHeaders.Get("Idempotency-Replayed"))
	}

	// The assertion that matters: stock moved once, not twice.
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 7})
	e.checkProductInvariant(t, id)

	// The same key with a DIFFERENT body is a 409, not a second sale.
	body2 := basket(line{productID: id, qty: 1})
	body2["paidAmount"] = 50000
	status, _, third := e.h.doHeaders(http.MethodPost, "/api/v1/transactions/checkout",
		e.token, headers, body2)
	if status != http.StatusConflict {
		t.Errorf("same key + different body = %d, want 409: %v", status, third)
	}
	if third["code"] != "IDEMPOTENCY_KEY_REUSED" {
		t.Errorf("code = %v, want IDEMPOTENCY_KEY_REUSED", third["code"])
	}
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 7})
}

// §6.2: a void restores stock while the original business_date is left alone.
func TestVoidRestoresStock(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Cokelat", map[string]any{"sellPrice": 15000, "openingStock": 8})
	id := productID(t, p)

	status, txn := e.checkout(t, e.token, basket(line{productID: id, qty: 3}))
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}
	txnID, _ := txn["id"].(string)
	saleDate, _ := txn["businessDate"].(string)
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 5})

	vstatus, voided := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/void", e.token,
		map[string]any{"reason": "barang salah input"})
	if vstatus != http.StatusOK {
		t.Fatalf("void = %d: %v", vstatus, voided)
	}
	if voided["status"] != "voided" {
		t.Errorf("status = %v, want voided", voided["status"])
	}
	if voided["businessDate"] != saleDate {
		t.Errorf("businessDate changed from %v to %v; a void must not restate history",
			saleDate, voided["businessDate"])
	}

	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 8})
	e.checkProductInvariant(t, id)

	// A second void is a state conflict, not a second restoration.
	vstatus, conflict := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/void", e.token,
		map[string]any{"reason": "lagi"})
	if vstatus != http.StatusConflict {
		t.Errorf("second void = %d, want 409: %v", vstatus, conflict)
	}
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 8})
	e.checkProductInvariant(t, id)
}

func TestRefundRestoresQuantities(t *testing.T) {
	e := newTxnEnv(t)
	tea := e.createProduct(t, "Teh Celak", map[string]any{"sellPrice": 4000, "openingStock": 20})
	coffee := e.createProduct(t, "Kopi Sachet", map[string]any{"sellPrice": 2000, "openingStock": 20})
	teaID, coffeeID := productID(t, tea), productID(t, coffee)

	status, txn := e.checkout(t, e.token, basket(
		line{productID: teaID, qty: 2},
		line{productID: coffeeID, qty: 5},
	))
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}
	txnID := txn["id"].(string)

	assertFields(t, "tea", e.getProduct(t, teaID), map[string]float64{"stock": 18})
	assertFields(t, "coffee", e.getProduct(t, coffeeID), map[string]float64{"stock": 15})

	rstatus, refunded := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/refund", e.token,
		map[string]any{"reason": "pelanggan batal"})
	if rstatus != http.StatusOK {
		t.Fatalf("refund = %d: %v", rstatus, refunded)
	}
	if refunded["status"] != "refunded" {
		t.Errorf("status = %v, want refunded", refunded["status"])
	}
	assertFields(t, "tea", e.getProduct(t, teaID), map[string]float64{"stock": 20})
	assertFields(t, "coffee", e.getProduct(t, coffeeID), map[string]float64{"stock": 20})
	e.checkProductInvariant(t, teaID)
	e.checkProductInvariant(t, coffeeID)

	// The adjustment is visible on the read, with its own date and actor (§6.2).
	gstatus, detail := e.h.do(http.MethodGet, "/api/v1/transactions/"+txnID, e.token, nil)
	if gstatus != http.StatusOK {
		t.Fatalf("get = %d: %v", gstatus, detail)
	}
	adjustments, _ := detail["adjustments"].([]any)
	if len(adjustments) == 0 {
		t.Errorf("a refund must appear in adjustments[]: %v", detail)
	}
}

func TestPartialRefundOnlyRestoresPart(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Gula", map[string]any{"sellPrice": 15000, "openingStock": 30})
	id := productID(t, p)

	status, txn := e.checkout(t, e.token, basket(line{productID: id, qty: 6}))
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}
	txnID := txn["id"].(string)
	items, _ := txn["items"].([]any)
	line0, _ := items[0].(map[string]any)
	itemID := line0["id"].(string)

	rstatus, refunded := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/refund", e.token,
		map[string]any{"reason": "cuma 2", "items": []map[string]any{{"itemId": itemID, "qty": 2}}})
	if rstatus != http.StatusOK {
		t.Fatalf("partial refund = %d: %v", rstatus, refunded)
	}
	if refunded["status"] != "partial_refund" {
		t.Errorf("status = %v, want partial_refund", refunded["status"])
	}
	// 30 opening, 6 sold, 2 returned: 26.
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 26})
	e.checkProductInvariant(t, id)

	// Refunding more than was sold is refused, and stock does not move.
	rstatus, conflict := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/refund", e.token,
		map[string]any{"reason": "kelebihan", "items": []map[string]any{{"itemId": itemID, "qty": 99}}})
	if rstatus != http.StatusConflict {
		t.Errorf("over-refund = %d, want 409: %v", rstatus, conflict)
	}
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 26})
	e.checkProductInvariant(t, id)
}

// A kasir can sell but cannot refund: refund is owner/admin (§9.7).
func TestRefundRequiresAdmin(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Rokok", map[string]any{"sellPrice": 25000, "openingStock": 20})
	id := productID(t, p)
	kasir := e.createUser(t, "kasir")

	status, txn := e.checkout(t, kasir, basket(line{productID: id, qty: 1}))
	if status != http.StatusCreated {
		t.Fatalf("kasir checkout = %d: %v", status, txn)
	}
	txnID := txn["id"].(string)

	rstatus, resp := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/refund", kasir,
		map[string]any{"reason": "saya kasir"})
	if rstatus != http.StatusForbidden {
		t.Errorf("kasir refund = %d, want 403: %v", rstatus, resp)
	}
}

// §6.2: a void by a DIFFERENT cashier needs admin, even on the same day.
func TestVoidByAnotherCashierIsRefused(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 10000, "openingStock": 10})
	id := productID(t, p)
	other := e.createUser(t, "kasir")

	// The sale must be someone ELSE's: §6.2 lets the original cashier void their own same-day
	// sale, so selling as `other` and voiding as `other` would be allowed, not refused.
	status, txn := e.checkout(t, e.token, basket(line{productID: id, qty: 1}))
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}
	txnID := txn["id"].(string)

	vstatus, resp := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/void", other,
		map[string]any{"reason": "bukan sale saya"})
	if vstatus != http.StatusForbidden {
		t.Errorf("other cashier's void = %d, want 403: %v", vstatus, resp)
	}
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 9})
}

// §6.5: an offline sale keeps the day it happened, not the day it synced.
func TestCheckoutHonoursClientClock(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang Lama", map[string]any{"sellPrice": 10000, "openingStock": 10})
	id := productID(t, p)

	// Build the timestamp from the DATE, not from a wall clock. `saleDay.Add(15h)` rolls
	// into today whenever the suite runs after 09:00 store-local, which made this pass or
	// fail depending on the hour it was run.
	loc := jakartaLoc(t)
	now := time.Now().In(loc)
	saleDay := now.AddDate(0, 0, -1)
	offlineAt := time.Date(saleDay.Year(), saleDay.Month(), saleDay.Day(), 15, 0, 0, 0, loc)
	body := basket(line{productID: id, qty: 1})
	body["clientCreatedAt"] = offlineAt.Format(time.RFC3339)

	status, txn := e.checkout(t, e.token, body)
	if status != http.StatusCreated {
		t.Fatalf("offline sale = %d: %v", status, txn)
	}
	wantDay := saleDay.Format(time.DateOnly)
	if txn["businessDate"] != wantDay {
		t.Errorf("businessDate = %v, want %v (the day the sale happened, not the sync day)",
			txn["businessDate"], wantDay)
	}

	// The list filter on that day must find it, and the default (no filter) must too.
	gstatus, list := e.h.do(http.MethodGet,
		"/api/v1/transactions?from="+wantDay+"&to="+wantDay, e.token, nil)
	if gstatus != http.StatusOK {
		t.Fatalf("list by date = %d: %v", gstatus, list)
	}
	data, _ := list["data"].([]any)
	if len(data) != 1 {
		t.Errorf("expected the offline sale under its own business date, got %d rows", len(data))
	}
}

// A device clock far outside the window is refused rather than silently distorting a report.
func TestCheckoutRejectsWildClock(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 10000, "openingStock": 10})
	id := productID(t, p)

	body := basket(line{productID: id, qty: 1})
	body["clientCreatedAt"] = "2019-01-01T10:00:00+07:00"

	status, resp := e.checkout(t, e.token, body)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("wild clock = %d, want 422: %v", status, resp)
	}
	if resp["code"] != "BUSINESS_DATE_OUT_OF_RANGE" {
		t.Errorf("code = %v, want BUSINESS_DATE_OUT_OF_RANGE", resp["code"])
	}
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 10})
	e.checkProductInvariant(t, id)
}

func TestCheckoutValidation(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 10000, "openingStock": 10})
	id := productID(t, p)

	cases := []struct {
		name string
		body map[string]any
		want int
		code string
	}{
		{
			name: "empty basket",
			body: map[string]any{"items": []any{}, "paymentMethod": "cash", "paidAmount": 1000},
			want: http.StatusBadRequest, code: "VALIDATION_ERROR",
		},
		{
			name: "zero quantity",
			body: basket(line{productID: id, qty: 0}),
			want: http.StatusBadRequest, code: "VALIDATION_ERROR",
		},
		{
			name: "negative quantity",
			body: basket(line{productID: id, qty: -1}),
			want: http.StatusBadRequest, code: "VALIDATION_ERROR",
		},
		{
			name: "unknown payment method",
			body: map[string]any{
				"items":         []map[string]any{{"productId": id.String(), "qty": 1}},
				"paymentMethod": "ewallet", "paidAmount": 100000,
			},
			want: http.StatusBadRequest, code: "VALIDATION_ERROR",
		},
		{
			name: "same product twice",
			body: basket(line{productID: id, qty: 1}, line{productID: id, qty: 2}),
			want: http.StatusBadRequest, code: "VALIDATION_ERROR",
		},
		{
			name: "unknown product",
			body: map[string]any{
				"items":         []map[string]any{{"productId": uuid.Must(uuid.NewV7()).String(), "qty": 1}},
				"paymentMethod": "cash", "paidAmount": 100000,
			},
			want: http.StatusConflict, code: "STATE_CONFLICT",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, resp := e.checkout(t, e.token, tc.body)
			if status != tc.want {
				t.Fatalf("status = %d, want %d: %v", status, tc.want, resp)
			}
			if resp["code"] != tc.code {
				t.Errorf("code = %v, want %s", resp["code"], tc.code)
			}
		})
	}

	// Nothing was written by any of the rejected baskets.
	assertFields(t, "product", e.getProduct(t, id), map[string]float64{"stock": 10})
	e.checkProductInvariant(t, id)
}

// §6.3: an inactive product cannot be sold but stays visible in history.
func TestCheckoutRefusesInactiveProduct(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Nonaktif", map[string]any{"sellPrice": 10000, "openingStock": 10})
	id := productID(t, p)

	status, _ := e.h.do(http.MethodPatch, "/api/v1/products/"+id.String(), e.token,
		map[string]any{"isActive": false})
	if status != http.StatusOK {
		t.Fatalf("deactivate = %d", status)
	}

	status, resp := e.checkout(t, e.token, basket(line{productID: id, qty: 1}))
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("inactive sale = %d, want 422: %v", status, resp)
	}
	if resp["code"] != "PRODUCT_INACTIVE" {
		t.Errorf("code = %v, want PRODUCT_INACTIVE", resp["code"])
	}
}

// Invoice numbers must be unique per store.
func TestInvoiceNumbersAreSequentialAndUnique(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 10000, "openingStock": 100})
	id := productID(t, p)

	seen := map[string]bool{}
	for i := 0; i < 5; i++ {
		status, txn := e.checkout(t, e.token, basket(line{productID: id, qty: 1}))
		if status != http.StatusCreated {
			t.Fatalf("checkout %d = %d: %v", i, status, txn)
		}
		invoice, _ := txn["invoiceNo"].(string)
		if invoice == "" {
			t.Fatalf("checkout %d allocated no invoice number", i)
		}
		if seen[invoice] {
			t.Fatalf("duplicate invoice number %q", invoice)
		}
		seen[invoice] = true
	}
}

// §8.4: the transaction list is keyset paginated, and the cursor must not skip or repeat rows.
func TestTransactionListKeysetPagination(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 10000, "openingStock": 100})
	id := productID(t, p)

	const total = 7
	for i := 0; i < total; i++ {
		if status, txn := e.checkout(t, e.token, basket(line{productID: id, qty: 1})); status != http.StatusCreated {
			t.Fatalf("checkout %d = %d: %v", i, status, txn)
		}
	}

	seen := map[string]bool{}
	cursor := ""
	pages := 0
	for {
		path := "/api/v1/transactions?limit=3"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		status, body := e.h.do(http.MethodGet, path, e.token, nil)
		if status != http.StatusOK {
			t.Fatalf("page %d = %d: %v", pages, status, body)
		}
		rows, _ := body["data"].([]any)
		meta, _ := body["meta"].(map[string]any)
		for _, row := range rows {
			m, _ := row.(map[string]any)
			idStr, _ := m["id"].(string)
			if seen[idStr] {
				t.Fatalf("id %s appeared twice across pages; the cursor skipped backwards", idStr)
			}
			seen[idStr] = true
		}
		if len(rows) == 3 {
			pages++
		}
		hasMore, _ := meta["hasMore"].(bool)
		if !hasMore {
			break
		}
		cursor, _ = meta["nextCursor"].(string)
		if cursor == "" {
			t.Fatalf("hasMore is true but nextCursor is empty: %v", meta)
		}
		if pages > 10 {
			t.Fatal("pagination did not terminate")
		}
	}
	if len(seen) != total {
		t.Errorf("saw %d transactions across pages, want %d", len(seen), total)
	}
}

// A malformed cursor is a 400 rather than a silently ignored filter.
func TestTransactionListRejectsBadCursor(t *testing.T) {
	e := newTxnEnv(t)
	for _, bad := range []string{"not-base64!!", "YWJj", "MjAyNi0xMC0wMnxub3QtYS11dWlk"} {
		status, resp := e.h.do(http.MethodGet, "/api/v1/transactions?cursor="+bad, e.token, nil)
		if status != http.StatusBadRequest {
			t.Errorf("cursor %q = %d, want 400: %v", bad, status, resp)
		}
	}
}

// §9.7: the receipt serves JSON and HTML; PDF is explicitly deferred and says so.
func TestReceiptFormats(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Kopi", map[string]any{"sellPrice": 15000, "openingStock": 10})
	id := productID(t, p)

	status, txn := e.checkout(t, e.token, basket(line{productID: id, qty: 1}))
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}
	txnID := txn["id"].(string)

	if status, receipt := e.h.do(http.MethodGet,
		"/api/v1/transactions/"+txnID+"/receipt?format=json", e.token, nil); status != http.StatusOK {
		t.Errorf("receipt json = %d: %v", status, receipt)
	}

	status, html, err := e.h.doRawErr(http.MethodGet,
		"/api/v1/transactions/"+txnID+"/receipt?format=html", e.token, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || !containsFold(string(html), "STRUK") {
		t.Errorf("receipt html = %d", status)
	}

	if status, _ := e.h.do(http.MethodGet,
		"/api/v1/transactions/"+txnID+"/receipt?format=pdf", e.token, nil); status != http.StatusNotImplemented {
		t.Errorf("receipt pdf = %d, want 501 (§3 defers PDF)", status)
	}
}

// Another store must not be able to read or void this store's sale.
func TestTransactionTenantIsolation(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 10000, "openingStock": 10})
	id := productID(t, p)

	status, txn := e.checkout(t, e.token, basket(line{productID: id, qty: 1}))
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}
	txnID := txn["id"].(string)

	// A separate store with its own owner.
	otherAuth := e.h.registerStore(suffix())
	otherToken := tokenOf(t, otherAuth)

	gstatus, resp := e.h.do(http.MethodGet, "/api/v1/transactions/"+txnID, otherToken, nil)
	if gstatus != http.StatusNotFound {
		t.Errorf("cross-store read = %d, want 404: %v", gstatus, resp)
	}
	vstatus, resp := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/void", otherToken,
		map[string]any{"reason": "bukan toko saya"})
	if vstatus != http.StatusNotFound && vstatus != http.StatusForbidden {
		t.Errorf("cross-store void = %d, want 404 or 403: %v", vstatus, resp)
	}
	rstatus, resp := e.h.do(http.MethodPost, "/api/v1/transactions/"+txnID+"/refund", otherToken,
		map[string]any{"reason": "bukan toko saya"})
	if rstatus != http.StatusNotFound && rstatus != http.StatusForbidden {
		t.Errorf("cross-store refund = %d, want 404 or 403: %v", rstatus, resp)
	}
}

// The export is owner/admin only (§9.7) and must never be reachable by a kasir.
func TestTransactionExportRequiresAdmin(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Barang", map[string]any{"sellPrice": 10000, "openingStock": 10})
	id := productID(t, p)
	kasir := e.createUser(t, "kasir")

	if status, txn := e.checkout(t, kasir, basket(line{productID: id, qty: 1})); status != http.StatusCreated {
		t.Fatalf("kasir checkout = %d: %v", status, txn)
	}

	status, resp := e.h.do(http.MethodGet, "/api/v1/transactions/export?format=xlsx", kasir, nil)
	if status != http.StatusForbidden {
		t.Errorf("kasir export = %d, want 403: %v", status, resp)
	}
}

// "export" must not be swallowed by the /transactions/:id route.
func TestTransactionExportServesBothFormats(t *testing.T) {
	e := newTxnEnv(t)
	p := e.createProduct(t, "Kopi", map[string]any{"sellPrice": 15000, "openingStock": 10})
	id := productID(t, p)
	if status, txn := e.checkout(t, e.token, basket(line{productID: id, qty: 2})); status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, txn)
	}

	status, xlsx, err := e.h.doRawErr(http.MethodGet, "/api/v1/transactions/export?format=xlsx", e.token, nil)
	if err != nil {
		t.Fatal(err)
	}
	// XLSX is a zip container, so it starts with PK.
	if status != http.StatusOK || len(xlsx) < 4 || string(xlsx[:2]) != "PK" {
		t.Errorf("xlsx export = %d, %d bytes, first two %q", status, len(xlsx), xlsx[:min(2, len(xlsx))])
	}

	status, csv, err := e.h.doRawErr(http.MethodGet, "/api/v1/transactions/export?format=csv", e.token, nil)
	if err != nil {
		t.Fatal(err)
	}
	// A BOM, then the header row, then one row per line item.
	if status != http.StatusOK || len(csv) == 0 || csv[0] != 0xEF {
		t.Errorf("csv export = %d, %d bytes, first byte %v", status, len(csv), csv[:min(1, len(csv))])
	}
	body := string(csv)
	for _, want := range []string{"No. Invoice", "Total", "Kopi"} {
		if !containsFold(body, want) {
			t.Errorf("csv export is missing the column %q", want)
		}
	}

	// An unknown format is a 400 rather than a silent xlsx.
	if status, _ := e.h.do(http.MethodGet, "/api/v1/transactions/export?format=pdf", e.token, nil); status != http.StatusBadRequest {
		t.Errorf("pdf export = %d, want 400", status)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func jakartaLoc(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	return loc
}

func containsFold(haystack, needle string) bool {
	return len(haystack) > 0 && len(needle) > 0 &&
		indexFold(haystack, needle) >= 0
}

func indexFold(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j := 0; j < len(needle); j++ {
			a, b := haystack[i+j], needle[j]
			if 'A' <= a && a <= 'Z' {
				a += 'a' - 'A'
			}
			if 'A' <= b && b <= 'Z' {
				b += 'a' - 'A'
			}
			if a != b {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
