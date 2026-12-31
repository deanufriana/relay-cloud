package usecase

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/pkg/money"
	"tunaique-cloud/internal/repository"
)

// The §6.1 pricing step, exercised without a database. Every case here is a decision that
// would otherwise only be observable through a live checkout, and each one has a failure mode
// that looks like nothing at all: a receipt that does not add up, a stale price, stock sold
// twice.

// fixed IDs so the tests are readable.
var (
	testStore   = uuid.MustParse("00000000-0000-7000-8000-000000000001")
	testCashier = uuid.MustParse("00000000-0000-7000-8000-000000000002")
	testDevice  = uuid.MustParse("00000000-0000-7000-8000-000000000003")
	testTxn     = uuid.MustParse("00000000-0000-7000-8000-000000000004")

	prodA = uuid.MustParse("00000000-0000-7000-8000-00000000000a")
	prodB = uuid.MustParse("00000000-0000-7000-8000-00000000000b")
)

// basePlan is a store with 11% VAT, no rounding, and a walk-in cashier.
func basePlan() planInput {
	return planInput{
		StoreID:       testStore,
		CashierID:     testCashier,
		CashierName:   "Kasir Satu",
		CustomerName:  "Pelanggan Umum",
		TxnID:         testTxn,
		PaymentMethod: domain.PaymentCash,
		PaidAmount:    10_000_000,
		TaxRateBP:     1100,
	}
}

// stocked builds a locked product row, which is exactly what the repository hands the pricing
// function.
func stocked(id uuid.UUID, name string, buy, sell int64, stock int) repository.LockedProduct {
	return repository.LockedProduct{
		ID: id, Name: name, Code: name[:1], BuyPrice: buy, SellPrice: sell,
		Stock: stock, IsActive: true,
	}
}

func wantItem(productID uuid.UUID, qty int) domain.CheckoutItem {
	return domain.CheckoutItem{ProductID: productID, Qty: qty}
}

// The §9.7 worked example, end to end through the pricing step.
func TestBuildCheckoutPlanWorkedExample(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 2), wantItem(prodB, 1)}
	in.DiscountType = "percent"
	in.DiscountValue = 10
	in.PaidAmount = 60000

	locked := []repository.LockedProduct{
		stocked(prodA, "Kopi", 4000, 8000, 10),
		stocked(prodB, "Roti", 12000, 30000, 5),
	}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)

	// subtotal 8000*2 + 30000 = 46000; 10% off = 4600; taxable 41400; PPN 4554.
	require.Equal(t, int64(46000), plan.Txn.Subtotal)
	require.Equal(t, int64(4600), plan.Txn.DiscountAmount)
	require.Equal(t, int64(4554), plan.Txn.TaxAmount)
	require.Equal(t, int64(45954), plan.Txn.Total)
	require.Equal(t, int64(60000), plan.Txn.PaidAmount)
	require.Equal(t, int64(14046), plan.Txn.ChangeAmount)

	// The identity a printed receipt depends on.
	require.Equal(t, plan.Txn.Total, plan.Txn.Subtotal-plan.Txn.DiscountAmount+plan.Txn.TaxAmount)

	require.Equal(t, domain.TxnPaid, plan.Txn.Status)
	require.Equal(t, "percent", plan.Txn.DiscountType)
	require.Equal(t, int64(1100), plan.Txn.TaxRateBP)
	require.Equal(t, "Kasir Satu", plan.Txn.CashierName)

	// Line items carry the snapshots, in the order requested.
	require.Len(t, plan.Items, 2)
	require.Equal(t, prodA, *plan.Items[0].ProductID)
	require.Equal(t, int64(8000), plan.Items[0].Price)
	require.Equal(t, int64(4000), plan.Items[0].BuyPrice, "buy price must be snapshotted for COGS")
	require.Equal(t, int64(16000), plan.Items[0].LineTotal)
	require.Equal(t, int64(30000), plan.Items[1].LineTotal)

	// Movements are negative sales, in ASCENDING product id order regardless of basket order.
	require.Len(t, plan.Movements, 2)
	require.True(t, uuidLess(plan.Movements[0].ProductID, plan.Movements[1].ProductID),
		"movements must be sorted by product id so concurrent checkouts cannot deadlock")
	require.Equal(t, -2, plan.Movements[0].QtyDelta)
	require.Equal(t, -1, plan.Movements[1].QtyDelta)
	require.Equal(t, domain.MovementSale, plan.Movements[0].Type)
	require.Equal(t, domain.MovementOnline, plan.Movements[0].Mode,
		"an online sale must never take the offline branch that permits negative stock")
}

// The lock-order guarantee is only meaningful if it is asserted against a REVERSED basket.
func TestBuildCheckoutPlanSortsMovementsAscending(t *testing.T) {
	in := basePlan()
	// prodB sorts after prodA, but is requested first.
	in.Items = []domain.CheckoutItem{wantItem(prodB, 1), wantItem(prodA, 2)}

	locked := []repository.LockedProduct{
		stocked(prodB, "Roti", 12000, 30000, 5),
		stocked(prodA, "Kopi", 4000, 8000, 10),
	}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.Len(t, plan.Movements, 2)
	require.Equal(t, prodA, plan.Movements[0].ProductID)
	require.Equal(t, prodB, plan.Movements[1].ProductID)

	// The LINES stay in basket order; only the movements are reordered. A receipt must print
	// what the cashier scanned.
	require.Equal(t, prodB, *plan.Items[0].ProductID)
	require.Equal(t, prodA, *plan.Items[1].ProductID)
}

// §6.1: a stale client price is refused, and the response carries both figures so the UI can
// show "harga berubah".
func TestBuildCheckoutPlanRejectsStalePrice(t *testing.T) {
	in := basePlan()
	stale := int64(7500)
	in.Items = []domain.CheckoutItem{{ProductID: prodA, Qty: 1, Price: &stale}}

	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 10)}

	_, err := buildCheckoutPlan(in, locked)
	require.Error(t, err)

	var priceErr *domain.PriceChangedError
	require.ErrorAs(t, err, &priceErr)
	require.Equal(t, int64(7500), priceErr.SentPrice)
	require.Equal(t, int64(8000), priceErr.CurrentPrice)

	// The exact price is accepted: an off-by-one comparison here would reject every sale.
	fresh := int64(8000)
	in.Items = []domain.CheckoutItem{{ProductID: prodA, Qty: 1, Price: &fresh}}
	_, err = buildCheckoutPlan(in, locked)
	require.NoError(t, err)

	// Omitting the price is allowed, which is what self-checkout terminals do.
	in.Items = []domain.CheckoutItem{{ProductID: prodA, Qty: 1}}
	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.Equal(t, int64(8000), plan.Items[0].Price, "the locked price wins, not the client's")
}

// §5.5 / §6.1: every shortfall is reported at once, with the available figure.
func TestBuildCheckoutPlanReportsEveryShortfall(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{
		wantItem(prodA, 5),
		wantItem(prodB, 9),
	}
	locked := []repository.LockedProduct{
		stocked(prodA, "Kopi", 4000, 8000, 3),
		stocked(prodB, "Roti", 12000, 30000, 4),
	}

	_, err := buildCheckoutPlan(in, locked)
	require.Error(t, err)

	var stockErr *domain.StockError
	require.ErrorAs(t, err, &stockErr)
	require.Len(t, stockErr.Items, 2, "a cashier must see every shortfall, not just the first")
	require.Equal(t, prodA.String(), stockErr.Items[0].ProductID)
	require.Equal(t, 5, stockErr.Items[0].Requested)
	require.Equal(t, 3, stockErr.Items[0].Available)
	require.Equal(t, 9, stockErr.Items[1].Requested)
	require.Equal(t, 4, stockErr.Items[1].Available)

	// Selling exactly what is in stock is allowed; the check is `available < requested`.
	in.Items = []domain.CheckoutItem{wantItem(prodA, 3)}
	_, err = buildCheckoutPlan(in, locked)
	require.NoError(t, err)
}

// §7.7: an offline replay is applied even when it oversells, because refusing it discards a
// real sale. The cost is that stock goes negative, so the row must be flagged for the owner,
// that is the whole trade, and it is only acceptable if the flag is actually written.
func TestBuildCheckoutPlanAppliesOfflineOversell(t *testing.T) {
	in := basePlan()
	in.OfflineSync = true
	in.Items = []domain.CheckoutItem{wantItem(prodA, 5)}
	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 3)}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err, "an offline sale that oversold must still be recorded")

	require.Len(t, plan.Movements, 1)
	require.Equal(t, domain.MovementOfflineSync, plan.Movements[0].Mode,
		"the stock writer only tolerates negative stock in offline mode")
	require.Equal(t, -5, plan.Movements[0].QtyDelta)

	require.True(t, plan.Txn.IsSyncedOffline)
	require.Equal(t, domain.SyncWarningOversell, plan.Txn.SyncWarning,
		"the owner has to be able to find this, or the permissiveness is invisible")

	// The money is untouched by the offline flag: same qty, same locked price, same total.
	require.Equal(t, int64(40_000), plan.Txn.Subtotal)
	require.Equal(t, 5, plan.Items[0].Qty)
	require.Equal(t, int64(8000), plan.Items[0].Price)
}

// The flag must not turn into a blanket licence to sell stock that is not there: the online
// path keeps its guard. This is the regression that would matter most, because it turns a
// reconnect bug into unlimited overselling on a live till.
func TestBuildCheckoutPlanOnlineOversellStillRejected(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 5)}
	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 3)}

	_, err := buildCheckoutPlan(in, locked)

	var stockErr *domain.StockError
	require.ErrorAs(t, err, &stockErr, "an online sale must still be refused for insufficient stock")
	require.Len(t, stockErr.Items, 1)
}

// A replay that stayed within stock is a normal sale recorded late. Labelling it "oversell"
// would make the owner's review queue lie about what needs attention.
func TestBuildCheckoutPlanOfflineWithinStockIsNotFlagged(t *testing.T) {
	in := basePlan()
	in.OfflineSync = true
	in.Items = []domain.CheckoutItem{wantItem(prodA, 3)}
	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 3)}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.True(t, plan.Txn.IsSyncedOffline, "it still came from an outbox")
	require.Empty(t, plan.Txn.SyncWarning, "nothing went wrong, so there is nothing to review")
	require.Equal(t, domain.MovementOfflineSync, plan.Movements[0].Mode)
}

// Offline outage replays accept a stale client price (what the customer actually paid)
// and flag the transaction for owner review rather than losing the completed sale.
func TestBuildCheckoutPlanOfflineAcceptsStalePriceWithWarning(t *testing.T) {
	stale := int64(7000)
	in := basePlan()
	in.OfflineSync = true
	in.Items = []domain.CheckoutItem{{ProductID: prodA, Qty: 5, Price: &stale}}
	in.PaidAmount = 40000
	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 1)}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.Equal(t, int64(7000), plan.Items[0].Price)
	require.Equal(t, int64(35000), plan.Txn.Subtotal)
	require.Equal(
		t,
		domain.SyncWarningOversell+","+domain.SyncWarningPriceChangedOffline,
		plan.Txn.SyncWarning,
	)
}

func TestBuildCheckoutPlanRejectsUnsellableProducts(t *testing.T) {
	cases := []struct {
		name   string
		items  []domain.CheckoutItem
		locked []repository.LockedProduct
	}{
		{
			name:   "unknown product id",
			items:  []domain.CheckoutItem{wantItem(uuid.MustParse("00000000-0000-7000-8000-0000000000ff"), 1)},
			locked: []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 10)},
			// A missing row is a 409 state conflict, not a 404: the store exists, the product
			// id in the basket does not resolve to anything sellable.
		},
		{
			name:  "soft-deleted product",
			items: []domain.CheckoutItem{wantItem(prodA, 1)},
			locked: []repository.LockedProduct{
				func() repository.LockedProduct {
					p := stocked(prodA, "Kopi", 4000, 8000, 10)
					p.Deleted = true
					return p
				}(),
			},
		},
		{
			name:  "inactive product",
			items: []domain.CheckoutItem{wantItem(prodA, 1)},
			locked: []repository.LockedProduct{
				func() repository.LockedProduct {
					p := stocked(prodA, "Kopi", 4000, 8000, 10)
					p.IsActive = false
					return p
				}(),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := basePlan()
			in.Items = tc.items
			_, err := buildCheckoutPlan(in, tc.locked)
			require.Error(t, err)
			// The sentinel is what the HTTP layer switches on, so assert on the unwrap chain
			// rather than on the rendered code, which lives in the transport.
			_, isState := errors.AsType[*domain.StateConflictError](err)
			_, isInactive := errors.AsType[*domain.InactiveProductError](err)
			require.True(t, isState || isInactive, "unexpected error type: %v", err)
		})
	}
}

// An inactive product is refused even with stock available, and its history stays intact (§6.3).
func TestBuildCheckoutPlanInactiveBeatsStockCheck(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 1)}

	p := stocked(prodA, "Kopi", 4000, 8000, 0)
	p.IsActive = false

	_, err := buildCheckoutPlan(in, []repository.LockedProduct{p})
	var inactiveErr *domain.InactiveProductError
	require.ErrorAs(t, err, &inactiveErr,
		"an inactive product must report PRODUCT_INACTIVE, not a misleading stock shortage")
}

// §6.1 step 4: max_discount is a rupiah cap, whatever the discount type.
func TestBuildCheckoutPlanEnforcesMaxDiscount(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 10)}
	in.DiscountType = "percent"
	in.DiscountValue = 50 // 40000 off an 80000 subtotal
	in.PaidAmount = 1_000_000
	in.MaxDiscount = 20000

	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 50)}

	_, err := buildCheckoutPlan(in, locked)
	require.ErrorIs(t, err, domain.ErrMaxDiscount, "§6.1 step 4 makes this a 409")

	// A cap of zero means no cap.
	in.MaxDiscount = 0
	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.Equal(t, int64(40000), plan.Txn.DiscountAmount)
}

// §6.1 step 9: cash short of the total is a 422.
func TestBuildCheckoutPlanRejectsShortTender(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 2)}
	in.PaidAmount = 17759 // the total is 17760: 16000 + 11%

	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 10)}

	_, err := buildCheckoutPlan(in, locked)
	require.ErrorIs(t, err, domain.ErrInsufficientPayment)

	in.PaidAmount = 17760
	_, err = buildCheckoutPlan(in, locked)
	require.NoError(t, err, "paying the exact total must be accepted")
}

// QRIS forces the paid amount to the total; there is no drawer to give change from.
func TestBuildCheckoutPlanQRISHasNoChange(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 1)}
	in.PaymentMethod = domain.PaymentQRIS
	in.PaidAmount = 0

	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 10)}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.Equal(t, int64(8880), plan.Txn.Total)
	require.Equal(t, plan.Txn.Total, plan.Txn.PaidAmount)
	require.Equal(t, int64(0), plan.Txn.ChangeAmount)
}

// A store with VAT disabled gets no tax, whatever the rate says.
// There is no separate on/off flag any more: a rate of 0 is the only way to charge no tax, so
// the store cannot end up believing tax is off while charging it.
func TestBuildCheckoutPlanZeroRateMeansNoTax(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 1)}
	in.PaidAmount = 10000
	in.TaxRateBP = 0

	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 10)}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.Equal(t, int64(0), plan.Txn.TaxAmount)
	require.Equal(t, int64(8000), plan.Txn.Total)
	require.Equal(t, int64(0), plan.Txn.TaxRateBP)
}

// §6.1 step 8 as amended by deviation #19: price_rounding rounds the total down and books the
// difference as an explicit rounding_discount, so the receipt still adds up and the tax figure
// is never fitted to the rounded total.
func TestBuildCheckoutPlanAppliesRounding(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 1)}
	in.RoundingStep = 100
	in.PaidAmount = 10000

	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 10)}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.Equal(t, int64(0), plan.Txn.Total%100, "a rounded total must land on the step")
	require.Equal(t, plan.Txn.Subtotal-plan.Txn.DiscountAmount+
		plan.Txn.TaxAmount-plan.Txn.RoundingDiscount, plan.Txn.Total,
		"rounding must not break the receipt identity")

	// The tax figure is the exact tax on the discounted base and is never adjusted to fit the
	// rounded total. This is what makes rounding safe: there is no number to distort.
	require.Equal(t, money.Tax(plan.Txn.Subtotal, 1100), plan.Txn.TaxAmount)
}

// The plan carries everything the row needs, so the repository can write it without consulting
// the caller again.
func TestBuildCheckoutPlanCarriesHeaderFields(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 1)}
	in.Note = "s Customers"
	in.DiscountType = ""
	in.DeviceID = &testDevice
	in.CustomerID = &prodB
	businessDate := time.Date(2026, time.October, 3, 0, 0, 0, 0, time.UTC)
	in.BusinessDate = businessDate
	clientAt := businessDate.Add(21 * time.Hour)
	in.ClientCreatedAt = &clientAt

	locked := []repository.LockedProduct{stocked(prodA, "Kopi", 4000, 8000, 10)}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)

	require.Equal(t, testTxn, plan.Txn.ID)
	require.Equal(t, testStore, plan.Txn.StoreID)
	require.Equal(t, testCashier, plan.Txn.CashierID)
	require.Equal(t, &testDevice, plan.Txn.DeviceID)
	require.Equal(t, &prodB, plan.Txn.CustomerID)
	require.Equal(t, "s Customers", plan.Txn.Note)
	require.Equal(t, businessDate, plan.Txn.BusinessDate)
	require.Equal(t, &clientAt, plan.Txn.ClientCreatedAt)

	// An absent discount type normalises to percent rather than storing an empty string,
	// because the column is read back as the type and "" is not a type.
	require.Equal(t, string(money.DiscountPercent), plan.Txn.DiscountType)

	require.Equal(t, testStore, plan.Movements[0].StoreID)
	require.NotNil(t, plan.Movements[0].CreatedBy)
	require.Equal(t, testCashier, *plan.Movements[0].CreatedBy)
	require.Equal(t, "transaction", plan.Movements[0].RefType)
}

// A zero-price product is legal (a giveaway, a sample) and must not be mistaken for missing.
func TestBuildCheckoutPlanAllowsZeroPrice(t *testing.T) {
	in := basePlan()
	in.Items = []domain.CheckoutItem{wantItem(prodA, 3)}
	in.PaidAmount = 0

	locked := []repository.LockedProduct{stocked(prodA, "Sampel", 0, 0, 100)}

	plan, err := buildCheckoutPlan(in, locked)
	require.NoError(t, err)
	require.Equal(t, int64(0), plan.Txn.Total)
	require.Equal(t, -3, plan.Movements[0].QtyDelta, "a free sample still leaves the shelf")
}
