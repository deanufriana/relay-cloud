package usecase

import (
	"bytes"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/pkg/money"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// planInput is everything the pricing step needs. It is deliberately a flat struct of values
// with no repository and no context: buildCheckoutPlan is the §6.1 pipeline, and it has to be
// testable without a database, because it is the code that decides what a customer is charged.
//
// Every field is captured BEFORE the products are locked. See Checkout for why.
type planInput struct {
	Items []domain.CheckoutItem

	StoreID      uuid.UUID
	CashierID    uuid.UUID
	CashierName  string
	CustomerID   *uuid.UUID
	CustomerName string
	DeviceID     *uuid.UUID

	// TxnID is the transaction's id, minted by the caller so an offline terminal's id can be
	// the sync key (§7.2).
	TxnID uuid.UUID
	// BusinessDate is the store-local day the sale happened on (§6.5).
	BusinessDate    time.Time
	ClientCreatedAt *time.Time

	DiscountType  string
	DiscountValue int64
	PaymentMethod string
	PaidAmount    int64
	Note          string

	// Store settings that affect the money.
	TaxEnabled   bool
	TaxRateBP    int64
	RoundingStep int64
	MaxDiscount  int64

	// OfflineSync is §7.7. It changes exactly two things: an oversell no longer fails the plan,
	// and the movements carry MovementOfflineSync so the single stock writer allows negative
	// stock and records the note. Every money figure is computed identically either way.
	OfflineSync bool
}

// buildCheckoutPlan is §6.1 steps 4b through 4d: validate the basket against the locked
// products, then compute every money figure. It is pure.
//
// The separation matters for more than testability: because this function cannot touch the
// database, it cannot run for longer than the caller holds the product locks in a way that
// would block a second cashier. The only thing it is allowed to do with the locked rows is
// read them.
//
// The returned plan is the complete shape of the sale. The repository fills in the invoice
// number and writes it.
func buildCheckoutPlan(in planInput, locked []repository.LockedProduct) (repository.CheckoutPlan, error) {
	byID := make(map[uuid.UUID]repository.LockedProduct, len(locked))
	for _, p := range locked {
		byID[p.ID] = p
	}

	lines := make([]money.Line, 0, len(in.Items))
	checkoutItems := make([]repository.CheckoutItem, 0, len(in.Items))
	var shortfalls []domain.StockShortfall
	var oversold bool

	for _, item := range in.Items {
		product, ok := byID[item.ProductID]
		if !ok || product.Deleted {
			return repository.CheckoutPlan{}, &domain.StateConflictError{
				Message: fmt.Sprintf("produk tidak ditemukan: %s", item.ProductID),
				Current: "missing",
			}
		}
		if !product.IsActive {
			return repository.CheckoutPlan{}, &domain.InactiveProductError{
				ProductID:   product.ID.String(),
				ProductName: product.Name,
			}
		}

		// §6.1: a client-sent price must still match, or the sale is refused so the UI can say
		// "harga berubah". Self-checkout terminals may omit it and get the locked price.
		if item.Price != nil && *item.Price != product.SellPrice {
			return repository.CheckoutPlan{}, &domain.PriceChangedError{
				ProductID:    product.ID.String(),
				ProductName:  product.Name,
				SentPrice:    *item.Price,
				CurrentPrice: product.SellPrice,
			}
		}

		if product.Stock < item.Qty {
			oversold = true
			if !in.OfflineSync {
				shortfalls = append(shortfalls, domain.StockShortfall{
					ProductID: product.ID.String(),
					Name:      product.Name,
					Requested: item.Qty,
					Available: product.Stock,
				})
			}
		}

		sellPrice := product.SellPrice
		lines = append(lines, money.Line{Price: sellPrice, Qty: item.Qty})
		checkoutItems = append(checkoutItems, repository.CheckoutItem{
			ID:          uuid.Must(uuid.NewV7()),
			ProductID:   &product.ID,
			ProductCode: product.Code,
			ProductName: product.Name,
			Price:       sellPrice,
			// buy_price is snapshotted under the lock so last month's profit stays true after
			// today's price edit (§12.3).
			BuyPrice:  product.BuyPrice,
			Qty:       item.Qty,
			LineTotal: money.LineTotal(sellPrice, item.Qty),
		})
	}

	// Every shortfall is reported at once. Failing on the first would make a cashier fix a
	// basket only to hit the next problem on the next scan.
	if len(shortfalls) > 0 {
		return repository.CheckoutPlan{}, &domain.StockError{Items: shortfalls}
	}

	pricing, err := money.Price(money.PriceInput{
		Subtotal: money.SumSubtotal(lines),
		// One integer serves both discount types: 10 means 10% for percent, 10000 means
		// Rp 10.000 for fixed. money.Discount does the disambiguation.
		DiscountType:  money.DiscountKind(in.DiscountType),
		DiscountValue: in.DiscountValue,
		MaxDiscount:   in.MaxDiscount,
		// A client-supplied tax flag is never consulted: the store's setting wins, or a
		// client could turn off tax on its own sale.
		TaxRateBP:     in.TaxRateBP,
		RoundingStep:  in.RoundingStep,
		PaymentMethod: money.PaymentMethod(in.PaymentMethod),
		PaidAmount:    in.PaidAmount,
	})
	if err != nil {
		return repository.CheckoutPlan{}, translateMoneyError(err)
	}

	// A replayed offline sale keeps its own mode so the single stock writer tolerates the
	// oversell and appends the note (§7.7). An online sale is unchanged and still refused, which
	// is the whole point: only the path that is provably a replay loses the stock guard.
	mode := domain.MovementOnline
	if in.OfflineSync {
		mode = domain.MovementOfflineSync
	}

	movements := make([]domain.Movement, 0, len(checkoutItems))
	for _, item := range checkoutItems {
		if item.ProductID == nil {
			continue
		}
		movements = append(movements, domain.Movement{
			ID:        uuid.Must(uuid.NewV7()),
			StoreID:   in.StoreID,
			ProductID: *item.ProductID,
			Type:      domain.MovementSale,
			QtyDelta:  -item.Qty,
			RefType:   "transaction",
			Note:      "sale",
			CreatedBy: &in.CashierID,
			DeviceID:  in.DeviceID,
			Mode:      mode,
		})
	}
	// Ascending product id order, so the re-lock inside ApplyStockChange walks the rows in the
	// order the repository already locked them (§5.5.3). Two checkouts touching the same pair
	// of products must not take them in opposite orders.
	slices.SortFunc(movements, func(a, b domain.Movement) int {
		return bytes.Compare(a.ProductID[:], b.ProductID[:])
	})

	// sync_warning is only meaningful when something actually went wrong: an offline replay
	// that stayed within stock is a normal sale that happened to be recorded late, and labelling
	// it "oversell" would make the owner's review queue lie.
	syncWarning := ""
	if in.OfflineSync && oversold {
		syncWarning = domain.SyncWarningOversell
	}

	return repository.CheckoutPlan{
		Txn: domain.Transaction{
			ID:               in.TxnID,
			StoreID:          in.StoreID,
			CustomerID:       in.CustomerID,
			CustomerName:     in.CustomerName,
			CashierID:        in.CashierID,
			CashierName:      in.CashierName,
			DeviceID:         in.DeviceID,
			Subtotal:         pricing.Subtotal,
			DiscountType:     normaliseDiscountType(in.DiscountType),
			DiscountValue:    in.DiscountValue,
			DiscountAmount:   pricing.DiscountAmount,
			TaxRateBP:        in.TaxRateBP,
			TaxAmount:        pricing.TaxAmount,
			RoundingDiscount: pricing.RoundingDiscount,
			Total:            pricing.Total,
			PaidAmount:       pricing.PaidAmount,
			ChangeAmount:     pricing.ChangeAmount,
			PaymentMethod:    in.PaymentMethod,
			Status:           domain.TxnPaid,
			Note:             in.Note,
			BusinessDate:     in.BusinessDate,
			ClientCreatedAt:  in.ClientCreatedAt,
			IsSyncedOffline:  in.OfflineSync,
			SyncWarning:      syncWarning,
		},
		Items:     checkoutItems,
		Movements: movements,
	}, nil
}
