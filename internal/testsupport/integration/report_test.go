//go:build integration

package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// Reporting (PRD-BACKEND-PORTAL-ENABLEMENT BR-007). The numbers here are checked against what
// the checkout path actually wrote, because a report that disagrees with the sale it is reporting
// on is the failure this whole phase exists to prevent.

// reportEnv is one store with a known catalogue and a known day's takings.
type reportEnv struct {
	h        *harness
	token    string
	storeID  string
	cashier  string
	products map[string]uuid.UUID
	// foreignStoreID is a tenant this caller does not own, for scope probes.
	foreignStoreID string
}

func newReportEnv(t *testing.T) *reportEnv {
	t.Helper()
	h := newHarness(t)
	auth := h.registerStore(suffix())
	e := &reportEnv{
		h: h, token: tokenOf(t, auth), storeID: storeIDOf(t, auth),
		cashier:  auth["user"].(map[string]any)["username"].(string),
		products: map[string]uuid.UUID{},
	}
	for _, spec := range []struct {
		name, code string
		buy, sell  int64
	}{
		{"Kopi", "KOP", 8_000, 15_000},
		{"Roti", "ROT", 5_000, 12_000},
	} {
		e.products[spec.name] = e.createProduct(t, spec.name, spec.code, spec.buy, spec.sell, 50)
	}
	return e
}

// newProduct creates a product and registers it in the basket map, so a test can sell it.
func (e *reportEnv) newProduct(
	t *testing.T, name, code string, buy, sell int64, stock int,
) uuid.UUID {
	t.Helper()
	id := e.createProduct(t, name, code, buy, sell, stock)
	e.products[name] = id
	return id
}

func (e *reportEnv) createProduct(
	t *testing.T, name, code string, buy, sell int64, stock int,
) uuid.UUID {
	t.Helper()
	status, body := e.h.doInStore(http.MethodPost, "/api/v1/products", e.token, e.storeID, map[string]any{
		"name": name, "code": code, "buyPrice": buy, "sellPrice": sell,
		"openingStock": stock, "minStock": 5,
	})
	if status != http.StatusCreated {
		t.Fatalf("create product %s = %d: %v", name, status, body)
	}
	return mustUUID(t, body["id"].(string))
}

// sell checks out one basket today.
func (e *reportEnv) sell(t *testing.T, payment string, lines map[string]int) map[string]any {
	t.Helper()
	items := make([]map[string]any, 0, len(lines))
	subtotal := int64(0)
	for name, qty := range lines {
		id, ok := e.products[name]
		if !ok {
			t.Fatalf("unknown product %q in basket", name)
		}
		items = append(items, map[string]any{"productId": id.String(), "qty": qty})
		subtotal += int64(qty) * e.sellPrice(t, id)
	}
	// Tender must cover the total, which is the subtotal plus tax.
	paid := subtotal + subtotal*e.taxBP(t)/10_000
	body := map[string]any{
		"items": items, "paymentMethod": payment, "paidAmount": paid,
	}
	status, resp := e.checkout(t, body)
	if status != http.StatusCreated {
		t.Fatalf("checkout = %d: %v", status, resp)
	}
	return resp
}

// offlineSell posts a basket claiming it came from a terminal that has been offline, which is
// the one path allowed to take stock negative (§7.7).
func (e *reportEnv) offlineSell(t *testing.T, item map[string]any) (int, map[string]any) {
	t.Helper()
	loc := e.location(t)
	now := time.Now().In(loc)
	when := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, loc)
	return e.checkout(t, map[string]any{
		"items": []map[string]any{item}, "paymentMethod": "cash", "paidAmount": 10_000_000,
		"offlineSync": true, "clientCreatedAt": when.Format(time.RFC3339),
	})
}

// taxBP is the store's tax rate in basis points, read from the store rather than assumed: a test
// that hardcodes 11% stops testing the report the day the default changes.
func (e *reportEnv) taxBP(t *testing.T) int64 {
	t.Helper()
	store, err := e.h.dbx.Repository().Store.Get(context.Background(), mustUUID(t, e.storeID))
	if err != nil {
		t.Fatalf("read store: %v", err)
	}
	return store.TaxRateBP
}

func (e *reportEnv) sellPrice(t *testing.T, id uuid.UUID) int64 {
	t.Helper()
	p, err := e.h.dbx.Repository().Product.Get(context.Background(), mustUUID(t, e.storeID), id)
	if err != nil {
		t.Fatalf("read product: %v", err)
	}
	return p.SellPrice
}

func (e *reportEnv) checkout(t *testing.T, body map[string]any) (int, map[string]any) {
	t.Helper()
	status, _, out := e.h.doHeaders(http.MethodPost, "/api/v1/transactions/checkout", e.token,
		map[string]string{"Idempotency-Key": uuid.Must(uuid.NewV7()).String()}, body)
	return status, out
}

func (e *reportEnv) report(t *testing.T, path string) map[string]any {
	t.Helper()
	status, body := e.h.doInStore(http.MethodGet, "/api/v1/reports"+path, e.token, e.storeID, nil)
	if status != http.StatusOK {
		t.Fatalf("GET %s = %d: %v", path, status, body)
	}
	return body
}

func (e *reportEnv) today(t *testing.T) string {
	t.Helper()
	return e.storeDay(t, 0)
}

// storeDay is a business date offset from today, in the store's own timezone.
func (e *reportEnv) storeDay(t *testing.T, offset int) string {
	t.Helper()
	today := domain.BusinessDateNow(e.location(t), time.Now())
	return today.AddDate(0, 0, offset).Format("2006-01-02")
}

func (e *reportEnv) location(t *testing.T) *time.Location {
	t.Helper()
	store, err := e.h.dbx.Repository().Store.Get(context.Background(), mustUUID(t, e.storeID))
	if err != nil {
		t.Fatalf("read store: %v", err)
	}
	return store.Location()
}

// BR-007.2: the profit report follows the documented formula on real data, and voids are out.
func TestProfitReportUsesTheDocumentedFormula(t *testing.T) {
	e := newReportEnv(t)
	today := e.today(t)

	// 2 x Kopi at 15.000 and 1 x Roti at 12.000, then 3 x Kopi.
	first := e.sell(t, "cash", map[string]int{"Kopi": 2, "Roti": 1})
	second := e.sell(t, "qris", map[string]int{"Kopi": 3})

	// Every expected figure comes from the checkout responses, never from the prices the test
	// assumed: the store's tax rate is whatever it is, and hardcoding it here would make the
	// test pass or fail with the default rather than with the code.
	var revenue, taxTotal, itemsCogs int64
	for _, txn := range []map[string]any{first, second} {
		revenue += money(t, txn)
		taxTotal += int64(txn["taxAmount"].(float64))
		for _, raw := range txn["items"].([]any) {
			line := raw.(map[string]any)
			itemsCogs += int64(line["buyPrice"].(float64)) * int64(line["qty"].(float64))
		}
	}
	// `total` is what the customer handed over, so it carries the tax. The gross-profit
	// formula subtracts that tax back out; this asserts the two are present and separate.
	var lineRevenue int64
	for _, txn := range []map[string]any{first, second} {
		for _, raw := range txn["items"].([]any) {
			line := raw.(map[string]any)
			lineRevenue += int64(line["lineTotal"].(float64))
		}
	}
	if lineRevenue != 87_000 {
		t.Fatalf("line revenue = %d, want 87000 before tax", lineRevenue)
	}
	if revenue != lineRevenue+taxTotal {
		t.Fatalf("total %d is not the %d of lines plus the %d of tax", revenue, lineRevenue, taxTotal)
	}

	body := e.report(t, "/profit?from="+today+"&to="+today)
	wantGross := revenue - taxTotal - itemsCogs

	assertFields(t, "profit", body, map[string]float64{
		"revenue":          float64(revenue),
		"taxTotal":         float64(taxTotal),
		"cogs":             float64(itemsCogs),
		"grossProfit":      float64(wantGross),
		"transactionCount": 2,
	})
	// No expenses in this test, so net equals gross. A clamped zero would hide a loss here.
	if got, want := int64(body["netProfit"].(float64)), wantGross; got != want {
		t.Errorf("netProfit = %d, want %d with no expenses", got, want)
	}
	if got := int64(body["revenue"].(float64)); got != revenue {
		t.Errorf("report revenue = %d, want the %d the tills actually took", got, revenue)
	}
	// The window is part of the answer and is echoed back.
	if body["from"] != today || body["to"] != today {
		t.Errorf("window = %v..%v, want %s twice", body["from"], body["to"], today)
	}
}

// BR-007.2 again, the rule that is easiest to get wrong: a voided sale leaves the reports
// completely, not just the count.
func TestVoidedSalesAreExcludedFromEveryReport(t *testing.T) {
	e := newReportEnv(t)
	today := e.today(t)

	e.sell(t, "cash", map[string]int{"Kopi": 2})
	doomed := e.sell(t, "cash", map[string]int{"Roti": 5})
	txnID := mustUUID(t, doomed["id"].(string))

	before := e.report(t, "/profit?from="+today+"&to="+today)
	if int64(before["revenue"].(float64)) == 0 {
		t.Fatal("no revenue before the void; the test setup is wrong")
	}

	status, body := e.h.doInStore(http.MethodPost, "/api/v1/transactions/"+txnID.String()+"/void",
		e.token, e.storeID, map[string]any{"reason": "test void"})
	if status != http.StatusOK {
		t.Fatalf("void = %d: %v", status, body)
	}

	after := e.report(t, "/profit?from="+today+"&to="+today)
	revenueBefore := int64(before["revenue"].(float64))
	revenueAfter := int64(after["revenue"].(float64))
	wantRevenue := revenueBefore - money(t, doomed)
	if revenueAfter != wantRevenue {
		t.Errorf("revenue = %d, want %d: the voided sale's %d is still counted",
			revenueAfter, wantRevenue, money(t, doomed))
	}
	if got := int64(after["transactionCount"].(float64)); got != 1 {
		t.Errorf("transactionCount = %d, want 1 after the void", got)
	}
	if got := int64(after["cogs"].(float64)); got != 16_000 {
		t.Errorf("cogs = %d, want 16000 (2 x Kopi at 8000): the voided COGS is still counted", got)
	}
	// The voided sale must be gone from the trend too, not just from the period total.
	trend := e.report(t, "/sales-trend?days=7")
	found := false
	for _, raw := range trend["data"].([]any) {
		point := raw.(map[string]any)
		if point["date"] != today {
			continue
		}
		found = true
		if int64(point["revenue"].(float64)) != wantRevenue {
			t.Errorf("trend revenue = %v, want %d: the voided sale is still in the timeline", point["revenue"], wantRevenue)
		}
	}
	if !found {
		t.Error("today is missing from a 7 day timeline")
	}
}

// BR-007.4: the timeline has a row for every day, including the ones with nothing on them.
func TestSalesTrendIsGapFilled(t *testing.T) {
	e := newReportEnv(t)
	e.sell(t, "cash", map[string]int{"Kopi": 1})

	body := e.report(t, "/sales-trend?days=7")
	points, _ := body["data"].([]any)
	if len(points) != 7 {
		t.Fatalf("got %d points for a 7 day window, want 7 with no gaps", len(points))
	}
	seen := map[string]bool{}
	for _, raw := range points {
		point := raw.(map[string]any)
		day := point["date"].(string)
		if seen[day] {
			t.Errorf("day %s appears twice", day)
		}
		seen[day] = true
		for _, field := range []string{"revenue", "expense", "transactionCount"} {
			if _, ok := point[field]; !ok {
				t.Errorf("point %s is missing %q: %v", day, field, point)
			}
		}
	}
	// Only today can have revenue in a test that just made its first sale.
	empty := 0
	for _, raw := range points {
		if raw.(map[string]any)["revenue"].(float64) == 0 {
			empty++
		}
	}
	if empty != 6 {
		t.Errorf("%d empty days, want 6 (the window is gap-filled, not sparse)", empty)
	}
}

// BR-007.1: an inverted range is refused rather than silently answered with the ends swapped.
func TestReportsRefuseAnInvertedRange(t *testing.T) {
	e := newReportEnv(t)
	today := e.today(t)
	yesterday := e.storeDay(t, -1)
	status, body := e.h.doInStore(http.MethodGet,
		"/api/v1/reports/profit?from="+today+"&to="+yesterday, e.token, e.storeID, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("inverted range = %d, want 400: %v", status, body)
	}
	status, body = e.h.doInStore(http.MethodGet, "/api/v1/reports/profit?from=nonsense", e.token, e.storeID, nil)
	if status != http.StatusBadRequest {
		t.Errorf("unparseable date = %d, want 400: %v", status, body)
	}
	// An absent range is the trailing 30 days ending today, and the report says so.
	view := e.report(t, "/profit")
	if view["to"] != today || view["from"] == "" || view["from"] == view["to"] {
		t.Errorf("default window = %v..%v, want the trailing 30 days ending %s",
			view["from"], view["to"], today)
	}
}

// BR-007.5: payment amounts and counts stay apart.
func TestPaymentBreakdownKeepsAmountAndCountSeparate(t *testing.T) {
	e := newReportEnv(t)
	today := e.today(t)
	cash1 := e.sell(t, "cash", map[string]int{"Kopi": 1})
	cash2 := e.sell(t, "cash", map[string]int{"Roti": 1})
	qr := e.sell(t, "qris", map[string]int{"Kopi": 4})
	cashTotal := money(t, cash1) + money(t, cash2)
	qrisTotal := money(t, qr)

	body := e.report(t, "/payment-breakdown?from="+today+"&to="+today)
	rows, _ := body["data"].([]any)
	if len(rows) != 2 {
		t.Fatalf("got %d payment rows, want 2: %v", len(rows), body)
	}
	byMethod := map[string]map[string]any{}
	for _, raw := range rows {
		row := raw.(map[string]any)
		byMethod[row["method"].(string)] = row
	}
	cash, qr := byMethod["cash"], byMethod["qris"]
	if cash == nil || qr == nil {
		t.Fatalf("expected both methods: %v", body)
	}
	// Amount and count are separate numbers and both are checked against the tills' own answers.
	if int(cash["transactionCount"].(float64)) != 2 || int64(cash["amount"].(float64)) != cashTotal {
		t.Errorf("cash = %v, want 2 sales totalling %d", cash, cashTotal)
	}
	if int(qr["transactionCount"].(float64)) != 1 || int64(qr["amount"].(float64)) != qrisTotal {
		t.Errorf("qris = %v, want 1 sale totalling %d", qr, qrisTotal)
	}
	if want := cashTotal + qrisTotal; int64(body["total"].(float64)) != want {
		t.Errorf("total = %v, want %d", body["total"], want)
	}
	// The average is derived, not stored: one number for both questions.
	if got, want := int64(cash["avgAmount"].(float64)), cashTotal/2; got != want {
		t.Errorf("cash avgAmount = %d, want %d", got, want)
	}
}

// BR-007.6: the three alert families are separate, and an oversold product is not also "low".
//
// The three states are produced through real flows rather than by writing stock directly:
// products.stock has exactly one writer (§5.5) and a report fed by a hand-edited row would be
// testing a database that cannot exist.
func TestInventoryAlertsAreThreeDisjointBuckets(t *testing.T) {
	e := newReportEnv(t)
	ctx := context.Background()
	storeID := mustUUID(t, e.storeID)

	// oversold: an offline terminal sells more than the shop had, which §7.7 allows and
	// records as a warning.
	over := e.products["Kopi"]
	// 60 against 50 on hand: the offline terminal oversold by ten.
	status, body := e.offlineSell(t, map[string]any{"productId": over.String(), "qty": 60})
	if status != http.StatusCreated {
		t.Fatalf("offline oversell = %d: %v", status, body)
	}
	if _, err := e.h.dbx.Repository().Product.Update(ctx, storeID, over,
		domain.ProductPatch{MinStock: intPtr(1)}); err != nil {
		t.Fatalf("set min stock: %v", err)
	}

	// out of stock: sell the last of it. low: leave a positive remainder under min.
	out := e.newProduct(t, "Gula", "GUL", 6_000, 11_000, 3)
	low := e.newProduct(t, "Teh", "TEH", 4_000, 9_000, 2)
	e.sell(t, "cash", map[string]int{"Gula": 3, "Teh": 1})
	if _, err := e.h.dbx.Repository().Product.Update(ctx, storeID, low,
		domain.ProductPatch{MinStock: intPtr(5)}); err != nil {
		t.Fatalf("set min stock: %v", err)
	}

	view := e.report(t, "/inventory-alerts")
	oversold, _ := view["oversold"].([]any)
	outOfStock, _ := view["outOfStock"].([]any)
	lowStock, _ := view["lowStock"].([]any)

	if len(oversold) != 1 || oversold[0].(map[string]any)["id"] != over.String() {
		t.Errorf("oversold = %v, want exactly the oversold product", view["oversold"])
	}
	if len(outOfStock) != 1 || outOfStock[0].(map[string]any)["id"] != out.String() {
		t.Errorf("outOfStock = %v, want exactly the emptied product", view["outOfStock"])
	}
	if len(lowStock) != 1 || lowStock[0].(map[string]any)["id"] != low.String() {
		t.Errorf("lowStock = %v, want exactly the product under its minimum", view["lowStock"])
	}

	row := oversold[0].(map[string]any)
	if row["alertKind"] != "oversold" {
		t.Errorf("alertKind = %v, want oversold", row["alertKind"])
	}
	// Negative stock is a real gap (§7.7). Clamping it to zero here would hide a debt.
	if row["stock"].(float64) >= 0 {
		t.Errorf("stock = %v, want the real negative number", row["stock"])
	}
	if outOfStock[0].(map[string]any)["alertKind"] != "out_of_stock" {
		t.Errorf("alertKind = %v, want out_of_stock", outOfStock[0])
	}

	// Inventory value carries the negative stock through and counts the oversold item.
	value := e.report(t, "/inventory-value")
	if value["oversoldCount"].(float64) != 1 {
		t.Errorf("oversoldCount = %v, want 1", value["oversoldCount"])
	}
}

// A refund belongs to the period it happened in, not to the period of the sale. "Top products
// this month" must not show units refunded last month against this month's sales.
func TestTopProductsScopesRefundsToTheReportedPeriod(t *testing.T) {
	e := newReportEnv(t)
	loc := e.location(t)
	oldDay := time.Now().In(loc).AddDate(0, 0, -40)
	saleAt := time.Date(oldDay.Year(), oldDay.Month(), oldDay.Day(), 11, 0, 0, 0, loc)
	saleDay := saleAt.Format("2006-01-02")

	// A sale dated 40 days ago, then a refund today.
	status, txn := e.checkout(t, map[string]any{
		"items":           []map[string]any{{"productId": e.products["Kopi"].String(), "qty": 3}},
		"paymentMethod":   "cash",
		"paidAmount":      1_000_000,
		"offlineSync":     true,
		"clientCreatedAt": saleAt.Format(time.RFC3339),
	})
	if status != http.StatusCreated {
		t.Fatalf("backdated sale = %d: %v", status, txn)
	}
	if txn["businessDate"] != saleDay {
		t.Fatalf("sale landed on %v, want %s", txn["businessDate"], saleDay)
	}
	itemID := txn["items"].([]any)[0].(map[string]any)["id"].(string)
	status, refunded := e.h.doInStore(http.MethodPost,
		"/api/v1/transactions/"+txn["id"].(string)+"/refund", e.token, e.storeID,
		map[string]any{"reason": "test refund", "items": []map[string]any{{"itemId": itemID, "qty": 1}}})
	if status != http.StatusOK {
		t.Fatalf("refund = %d: %v", status, refunded)
	}

	// The old window sees the sale but none of the refund.
	old := e.report(t, "/top-products?from="+saleDay+"&to="+saleDay+"&limit=10")
	rows, _ := old["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("top products for the sale day = %v, want one row", old)
	}
	row := rows[0].(map[string]any)
	if row["qtySold"].(float64) != 3 || row["qtyRefunded"].(float64) != 0 {
		t.Errorf("old window: qtySold=%v qtyRefunded=%v, want 3 and 0: the refund happened today",
			row["qtySold"], row["qtyRefunded"])
	}

	// Today's window has the refund but no sale, so the product must not appear at all: a row
	// with zero sold and one refunded is not a best seller.
	today := e.report(t, "/top-products?from="+e.today(t)+"&to="+e.today(t))
	if rows, _ := today["data"].([]any); len(rows) != 0 {
		t.Errorf("today's top products = %v, want none: no sales happened today", today)
	}
}

func intPtr(v int) *int { return &v }

func money(t *testing.T, txn map[string]any) int64 {
	t.Helper()
	value, ok := txn["total"].(float64)
	if !ok {
		t.Fatalf("transaction has no total: %v", txn)
	}
	return int64(value)
}
