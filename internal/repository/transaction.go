package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// TxnRepo is the sales ledger (§6.1, §6.2).
type TxnRepo interface {
	// Checkout is ONE transactional method, not a sequence of repository calls.
	//
	// §4.1.2 is explicit that the usecase must not be able to interleave anything between
	// the money computation and the stock decrement. Invoice allocation, the transaction
	// row, the line items and every stock movement either all land or none do.
	//
	// The lock-then-price ordering is why Price is a callback rather than a pre-computed
	// value: the product rows must stay locked FOR UPDATE from before the money is computed
	// until after the stock has moved. A caller that priced first would have read the price
	// and stock outside the transaction, and any concurrent edit or sale committing in
	// between would be written over without notice.
	Checkout(ctx context.Context, in CheckoutInput) (domain.Transaction, error)

	Get(ctx context.Context, storeID, id uuid.UUID) (domain.Transaction, error)
	GetByInvoice(ctx context.Context, storeID uuid.UUID, invoice string) (domain.Transaction, error)
	List(ctx context.Context, storeID uuid.UUID, f domain.TxnFilter) (domain.Page[domain.Transaction], error)
	ListRecent(ctx context.Context, storeID uuid.UUID, limit int) ([]domain.Transaction, error)

	// Void restores stock and marks the sale voided. The stock movements carry TODAY's
	// business date; the transaction row keeps its original one (§6.2).
	Void(ctx context.Context, in domain.VoidInput) (domain.Transaction, error)

	// Refund restores the refunded quantities and records a refund row carrying its own
	// business date and COGS reversal, so profit nets the refund in the period where it
	// happened rather than restating the original one (§6.2).
	Refund(ctx context.Context, in domain.RefundInput) (domain.Transaction, error)

	// Adjustments returns the void/refund history shown to the user as "voided on 8 Oct".
	Adjustments(ctx context.Context, storeID, txnID uuid.UUID) ([]domain.TransactionAdjustment, error)

	// NextInvoiceNo allocates the next number for a period. Called INSIDE Checkout.
	NextInvoiceNo(ctx context.Context, storeID uuid.UUID, periodKey, prefix string) (int64, error)
	// AllocateInvoiceBlock is §7.3 step 2, used by the offline sync phase.
	AllocateInvoiceBlock(ctx context.Context, storeID uuid.UUID, periodKey, prefix string, count int) (int64, error)

	DayTotals(ctx context.Context, storeID uuid.UUID, day string) (int64, int64, error)
}

// CheckoutInput is everything the single checkout transaction needs.
type CheckoutInput struct {
	StoreID uuid.UUID
	// Items is the raw basket. The repository does not trust it beyond product ids and
	// quantities: everything else comes back through Price from the locked rows.
	Items []RequestedLine
	// Price is evaluated INSIDE the transaction while the product rows are locked. It must
	// be pure: no clock, no database, no network. Everything it needs is in the locked
	// products, and everything it produces is what gets written.
	Price func([]LockedProduct) (CheckoutPlan, error)

	PeriodKey    string
	Prefix       string
	Format       string
	SeqWidth     int
	BusinessDate time.Time
}

// RequestedLine is one basket entry as the client sent it.
type RequestedLine struct {
	ProductID uuid.UUID
	Qty       int
	// Price is the client's view of the sell price. When set it must still match the
	// locked row, else §6.1 refuses the sale with PRICE_CHANGED.
	Price *int64
}

// CheckoutPlan is what Price returns: the complete, final shape of the sale.
type CheckoutPlan struct {
	// Txn carries every money figure and the header fields. ID, InvoiceNo and BusinessDate
	// are filled in by the repository, which owns the id and the counter.
	Txn       domain.Transaction
	Items     []CheckoutItem
	Movements []domain.Movement
}

// CheckoutItem is a line to insert, with the snapshot taken under the lock.
type CheckoutItem struct {
	ID          uuid.UUID
	ProductID   *uuid.UUID
	ProductCode string
	ProductName string
	Price       int64
	BuyPrice    int64
	Qty         int
	LineTotal   int64
}
