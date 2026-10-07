package domain

import (
	"time"

	"github.com/google/uuid"
)

// Transaction status values (§5.4).
const (
	TxnPaid          = "paid"
	TxnVoided        = "voided"
	TxnRefunded      = "refunded"
	TxnPartialRefund = "partial_refund"
)

// Payment methods (§5.4).
const (
	PaymentCash = "cash"
	PaymentQRIS = "qris"
)

// Sync warnings that an owner must be able to spot (§7.7, §7.11, §6.5).
const (
	SyncWarningOversell          = "oversell"
	SyncWarningQRISUnverified    = "qris_offline_unverified"
	SyncWarningProductDeleted    = "product_deleted"
	SyncWarningSessionRecon      = "session_reconciliation"
	SyncWarningBusinessDateClamp = "business_date_clamped"
)

// Transaction is a recorded sale. Money fields are server-computed: the client sends
// intent only (§6.1).
type Transaction struct {
	ID           uuid.UUID
	StoreID      uuid.UUID
	InvoiceNo    string
	CustomerID   *uuid.UUID
	CustomerName string
	CashierID    uuid.UUID
	CashierName  string
	DeviceID     *uuid.UUID

	Subtotal       int64
	DiscountType   string
	DiscountValue  int64
	DiscountAmount int64
	TaxRateBP      int64
	TaxAmount      int64
	// RoundingDiscount is the amount removed to round the total down to the store's step.
	// It is a discount, so TaxAmount is the exact tax and is never adjusted to fit it.
	RoundingDiscount int64
	Total            int64
	PaidAmount       int64
	ChangeAmount     int64
	PaymentMethod    string
	Status           string
	Note             string
	BusinessDate     time.Time
	ClientCreatedAt  *time.Time
	CreatedAt        time.Time
	ServerSeq        int64

	IsSyncedOffline bool
	SyncWarning     string
	ItemsSold       int64

	Items       []TransactionItem
	Adjustments []TransactionAdjustment
}


// TransactionItem is a line with its own snapshots (§5.4). price and buy_price are
// snapshotted so last month's profit survives today's price edit, and so a receipt printed
// today from a six-month-old sale still reads correctly (§12.3).
type TransactionItem struct {
	ID            uuid.UUID
	StoreID       uuid.UUID
	TransactionID uuid.UUID
	ProductID     *uuid.UUID
	ProductCode   string
	ProductName   string
	Price         int64
	BuyPrice      int64
	Qty           int
	LineTotal     int64
	RefundedQty   int
	CreatedAt     time.Time
}

// TransactionAdjustment is a void or refund shown to the user as "happened on 8 Oct"
// (§6.2). The original row is never rewritten, so a report for 3 Oct does not change
// because someone voided a sale on 8 Oct.
type TransactionAdjustment struct {
	ID             uuid.UUID
	Type           string // "void" | "refund"
	AtBusinessDate time.Time
	Amount         int64
	Reason         string
	Actor          string
}

// CheckoutItem is one requested basket line.
type CheckoutItem struct {
	ProductID uuid.UUID
	Qty       int
	// Price is optional. When present it MUST equal the product's current sell_price, else
	// the sale is refused with ErrPriceChanged so the client can show "harga berubah"
	// (§6.1). Self-checkout terminals may omit it.
	Price *int64
}

// CheckoutInput is the checkout request (§6.1). No total is accepted: the server computes
// all money.
type CheckoutInput struct {
	Items           []CheckoutItem
	DiscountType    string
	DiscountValue   int64
	CustomerID      *uuid.UUID
	PaymentMethod   string
	PaidAmount      int64
	Note            string
	ClientCreatedAt *time.Time
	DeviceID        *uuid.UUID
	// ClientID is the client-generated UUIDv7 for the transaction itself, so an offline
	// terminal's id is already the sync key (§7.2).
	ClientID *uuid.UUID
	// OfflineSync marks a sale replayed out of a device's outbox. §7.7: such a sale is applied
	// even when it oversells, because the money already changed hands and refusing it discards a
	// real sale. It is flagged on the row, not silently permitted.
	OfflineSync bool
}

// VoidInput is POST /transactions/:id/void.
type VoidInput struct {
	StoreID uuid.UUID
	TxnID   uuid.UUID
	Actor   Actor
	Reason  string
}

// RefundLine is one item being refunded.
type RefundLine struct {
	ItemID uuid.UUID
	Qty    int
}

// RefundInput is POST /transactions/:id/refund.
type RefundInput struct {
	StoreID uuid.UUID
	TxnID   uuid.UUID
	Actor   Actor
	Items   []RefundLine // empty means a full refund
	Reason  string
	// BusinessDate is the day the REFUND posts to, which is today in the store timezone,
	// never the original sale's date (§6.2).
	BusinessDate time.Time
}

// TxnFilter is the keyset-paginated transaction query (§8.4). Offset pagination on an
// append-only, time-ordered table duplicates and hides rows, so this list takes a cursor.
type TxnFilter struct {
	From          *time.Time
	To            *time.Time
	Status        *string
	PaymentMethod *string
	Invoice       *string
	CustomerID    *uuid.UUID
	CashierID     *uuid.UUID
	CursorDate    *time.Time
	CursorID      *uuid.UUID
	Limit         int
}

// CheckoutResult is what the usecase returns.
type CheckoutResult struct {
	Transaction Transaction
	Pricing     Pricing
}

// Pricing mirrors money.Pricing without importing the money package into domain, so the
// domain stays free of arithmetic.
type Pricing struct {
	Subtotal         int64
	DiscountAmount   int64
	AfterDiscount    int64
	TaxAmount        int64
	RoundingDiscount int64
	Total            int64
	PaidAmount       int64
	ChangeAmount     int64
}

// Refundable reports whether the transaction can still be voided.
func (t Transaction) Refundable() bool {
	return t.Status == TxnPaid || t.Status == TxnPartialRefund
}

// Voids cleanly when it is paid.
func (t Transaction) Voidable() bool { return t.Status == TxnPaid }

// Item returns the line with the given id.
func (t Transaction) Item(id uuid.UUID) (TransactionItem, bool) {
	for _, it := range t.Items {
		if it.ID == id {
			return it, true
		}
	}
	return TransactionItem{}, false
}
