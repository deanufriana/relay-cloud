package domain

import (
	"time"
	"uuid"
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
	SyncWarningOversell            = "oversell"
	SyncWarningPriceChangedOffline = "price_changed_offline"
	SyncWarningQRISUnverified      = "qris_offline_unverified"
	SyncWarningProductDeleted      = "product_deleted"
	SyncWarningSessionRecon        = "session_reconciliation"
	SyncWarningBusinessDateClamp   = "business_date_clamped"
)

// Transaction is a recorded sale with server-computed money (§6.1).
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
	// RoundingDiscount rounds total down as a discount so TaxAmount stays exact.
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

// TransactionItem snapshots price and buy_price at sale time (§5.4, §12.3).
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

// TransactionAdjustment records a void or refund without rewriting the original row (§6.2).
type TransactionAdjustment struct {
	ID             uuid.UUID
	Type           string // "void" | "refund"
	AtBusinessDate time.Time
	Amount         int64
	Reason         string
	Actor          string
}

type CheckoutItem struct {
	ProductID uuid.UUID
	Qty       int
	Price     *int64 // optional; when set, must match sell_price or ErrPriceChanged (§6.1)
}

// CheckoutInput carries client intent only; totals are computed server-side (§6.1).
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
	ClientID        *uuid.UUID // optional client UUIDv7 for offline sync (§7.2)
	OfflineSync     bool       // allows and flags oversells on replayed sales (§7.7)
	InvoiceNo       string     // optional block-allocated invoice number when OfflineSync (§7.3)
}

type VoidInput struct {
	StoreID uuid.UUID
	TxnID   uuid.UUID
	Actor   Actor
	Reason  string
}

type RefundLine struct {
	ItemID uuid.UUID
	Qty    int
}

type RefundInput struct {
	StoreID      uuid.UUID
	TxnID        uuid.UUID
	Actor        Actor
	ActorName    string
	Items        []RefundLine // empty means a full refund
	Reason       string
	BusinessDate time.Time // refund posting date (today in store tz), never original sale date (§6.2)
}

// TxnFilter uses keyset pagination (§8.4).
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

type CheckoutResult struct {
	Transaction Transaction
	Pricing     Pricing
}

// Pricing mirrors money.Pricing so domain avoids importing internal/pkg/money.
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

func (t Transaction) Refundable() bool {
	return t.Status == TxnPaid || t.Status == TxnPartialRefund
}

func (t Transaction) Voidable() bool { return t.Status == TxnPaid }

func (t Transaction) Item(id uuid.UUID) (TransactionItem, bool) {
	for _, it := range t.Items {
		if it.ID == id {
			return it, true
		}
	}
	return TransactionItem{}, false
}
