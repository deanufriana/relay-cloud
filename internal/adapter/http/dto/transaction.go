package dto

import (
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/pkg/money"
)

// ------------------------------------------------------------ checkout --

// CheckoutItemRequest is one basket line.
type CheckoutItemRequest struct {
	ProductID uuid.UUID `json:"productId" binding:"required"`
	Qty       int       `json:"qty"       binding:"required,min=1"`
	// Price is optional. When sent it must equal the product's current sell_price, else the
	// sale is refused with 409 PRICE_CHANGED so the UI can say "harga berubah".
	Price *int64 `json:"price"`
}

// CheckoutRequest is POST /transactions/checkout.
//
// There is deliberately no total, subtotal or tax field: the client sends intent and the
// server computes all money (§6.1). A client that sends one is ignored.
type CheckoutRequest struct {
	Items []CheckoutItemRequest `json:"items" binding:"required,min=1"`
	// DiscountType is "percent" or "fixed".
	DiscountType string `json:"discountType"`
	// DiscountValue is 10 for "10%" or 10000 for Rp 10.000.
	DiscountValue   int64      `json:"discountValue"`
	CustomerID      *uuid.UUID `json:"customerId"`
	PaymentMethod   string     `json:"paymentMethod" binding:"required,oneof=cash qris"`
	PaidAmount      int64      `json:"paidAmount"`
	Note            string     `json:"note"`
	ClientCreatedAt *string    `json:"clientCreatedAt"`
	DeviceID        *uuid.UUID `json:"deviceId"`
	// ID is the client-generated UUIDv7 for the transaction, so an offline terminal's id is
	// already the sync key (§7.2).
	ID *uuid.UUID `json:"id"`
	// OfflineSync marks a sale replayed from a terminal's outbox. §7.7: it is applied even when
	// it oversells, and the row is flagged is_synced_offline + sync_warning for the owner.
	// Honoured only alongside clientCreatedAt; see the usecase for why that gate exists.
	OfflineSync bool `json:"offlineSync"`
}

// VoidRequest is POST /transactions/:id/void.
type VoidRequest struct {
	Reason string `json:"reason"`
}

// RefundRequest is POST /transactions/:id/refund. Omit items for a full refund.
type RefundRequest struct {
	Reason string `json:"reason" binding:"required"`
	Items  []struct {
		ItemID uuid.UUID `json:"itemId" binding:"required"`
		Qty    int       `json:"qty"    binding:"required,min=1"`
	} `json:"items"`
}

// --------------------------------------------------------- projections --

// TransactionItemResponse is a receipt line with its snapshots.
type TransactionItemResponse struct {
	ID          string  `json:"id"`
	ProductID   *string `json:"productId,omitempty"`
	ProductCode string  `json:"productCode"`
	ProductName string  `json:"productName"`
	Price       int64   `json:"price"`
	BuyPrice    int64   `json:"buyPrice"`
	Qty         int     `json:"qty"`
	LineTotal   int64   `json:"lineTotal"`
	RefundedQty int     `json:"refundedQty"`
}

// TransactionAdjustmentResponse is a void or refund shown as "happened on 8 Oct" (§6.2).
type TransactionAdjustmentResponse struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	AtBusinessDate string `json:"atBusinessDate"`
	Amount         int64  `json:"amount"`
	Reason         string `json:"reason,omitempty"`
	Actor          string `json:"actor,omitempty"`
}

// TransactionResponse is the checkout and list projection (§9.7's example body).
type TransactionResponse struct {
	ID           string `json:"id"`
	InvoiceNo    string `json:"invoiceNo"`
	StoreID      string `json:"storeId"`
	CustomerID   string `json:"customerId"`
	CustomerName string `json:"customerName"`
	CashierID    string `json:"cashierId"`
	CashierName  string `json:"cashierName"`
	DeviceID     string `json:"deviceId,omitempty"`

	Subtotal       int64  `json:"subtotal"`
	DiscountType   string `json:"discountType"`
	DiscountValue  int64  `json:"discountValue"`
	DiscountAmount int64  `json:"discountAmount"`
	// TaxRate is the exact decimal string, e.g. "0.1100". A JSON number would be a float on
	// the wire, and 0.11 has no exact binary representation: the value the frontend re-sends
	// could come back subtly different, and the owner would find out in a tax return.
	TaxRate   string `json:"taxRate"`
	TaxAmount int64  `json:"taxAmount"`
	// RoundingDiscount is separate from discountAmount because it is not a staff decision: it
	// is the mechanical result of the store's rounding preference, and a receipt that lumps the
	// two together hides how much the shop actually gave away.
	RoundingDiscount int64  `json:"roundingDiscount"`
	Total            int64  `json:"total"`
	PaidAmount       int64  `json:"paidAmount"`
	ChangeAmount     int64  `json:"changeAmount"`
	PaymentMethod    string `json:"paymentMethod"`
	Status           string `json:"status"`
	Note             string `json:"note"`

	BusinessDate string `json:"businessDate"`

	IsSyncedOffline bool   `json:"isSyncedOffline"`
	SyncWarning     string `json:"syncWarning,omitempty"`
	CreatedAt       string `json:"createdAt"`
	ItemsSold       int64  `json:"itemsSold"`

	Items []TransactionItemResponse `json:"items,omitempty"`
	// Adjustments is populated by GET /transactions/:id and the receipt, not by the list.
	Adjustments []TransactionAdjustmentResponse `json:"adjustments,omitempty"`
}

func TransactionFrom(t domain.Transaction) TransactionResponse {
	resp := TransactionResponse{
		ID:               t.ID.String(),
		InvoiceNo:        t.InvoiceNo,
		StoreID:          t.StoreID.String(),
		CustomerName:     t.CustomerName,
		CashierID:        t.CashierID.String(),
		CashierName:      t.CashierName,
		Subtotal:         t.Subtotal,
		DiscountType:     t.DiscountType,
		DiscountValue:    t.DiscountValue,
		DiscountAmount:   t.DiscountAmount,
		TaxRate:          money.FormatRateBP(t.TaxRateBP),
		TaxAmount:        t.TaxAmount,
		RoundingDiscount: t.RoundingDiscount,
		Total:            t.Total,
		PaidAmount:       t.PaidAmount,
		ChangeAmount:     t.ChangeAmount,
		PaymentMethod:    t.PaymentMethod,
		Status:           t.Status,
		Note:             t.Note,
		BusinessDate:     t.BusinessDate.Format(rfc3339DateOnly),
		IsSyncedOffline:  t.IsSyncedOffline,
		SyncWarning:      t.SyncWarning,
		CreatedAt:        t.CreatedAt.Format(rfc3339),
		ItemsSold:        t.ItemsSold,
	}
	// Nulls are emitted as empty strings rather than null so the frontend can treat every
	// id as a string without a null check.
	if t.CustomerID != nil {
		resp.CustomerID = t.CustomerID.String()
	}
	if t.DeviceID != nil {
		resp.DeviceID = t.DeviceID.String()
	}
	if len(t.Items) > 0 {
		resp.Items = make([]TransactionItemResponse, 0, len(t.Items))
		for _, it := range t.Items {
			resp.Items = append(resp.Items, TransactionItemFrom(it))
		}
	}
	if len(t.Adjustments) > 0 {
		resp.Adjustments = make([]TransactionAdjustmentResponse, 0, len(t.Adjustments))
		for _, adj := range t.Adjustments {
			resp.Adjustments = append(resp.Adjustments, TransactionAdjustmentResponse{
				ID:             adj.ID.String(),
				Type:           adj.Type,
				AtBusinessDate: adj.AtBusinessDate.Format(rfc3339DateOnly),
				Amount:         adj.Amount,
				Reason:         adj.Reason,
				Actor:          adj.Actor,
			})
		}
	}
	return resp
}

func TransactionItemFrom(it domain.TransactionItem) TransactionItemResponse {
	id := it.ID.String()
	resp := TransactionItemResponse{
		ID:          id,
		ProductCode: it.ProductCode,
		ProductName: it.ProductName,
		Price:       it.Price,
		BuyPrice:    it.BuyPrice,
		Qty:         it.Qty,
		LineTotal:   it.LineTotal,
		RefundedQty: it.RefundedQty,
	}
	if it.ProductID != nil {
		productID := it.ProductID.String()
		resp.ProductID = &productID
	}
	return resp
}

func TransactionsFrom(items []domain.Transaction) []TransactionResponse {
	out := make([]TransactionResponse, 0, len(items))
	for _, t := range items {
		out = append(out, TransactionFrom(t))
	}
	return out
}
