package dto

import (
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/pkg/money"
)

type CheckoutItemRequest struct {
	ProductID uuid.UUID `json:"productId" binding:"required"`
	Qty       int       `json:"qty"       binding:"required,min=1"`
	Price     *int64    `json:"price"` // optional; checked against sell_price (409 PRICE_CHANGED)
}

// CheckoutRequest accepts intent only; totals are computed server-side (§6.1).
type CheckoutRequest struct {
	Items           []CheckoutItemRequest `json:"items" binding:"required,min=1"`
	DiscountType    string                `json:"discountType"`  // "percent" | "fixed"
	DiscountValue   int64                 `json:"discountValue"` // 10 for 10% or 10000 for Rp 10.000
	CustomerID      *uuid.UUID            `json:"customerId"`
	PaymentMethod   string                `json:"paymentMethod" binding:"required,oneof=cash qris"`
	PaidAmount      int64                 `json:"paidAmount"`
	Note            string                `json:"note"`
	ClientCreatedAt *string               `json:"clientCreatedAt"`
	DeviceID        *uuid.UUID            `json:"deviceId"`
	ID              *uuid.UUID            `json:"id"`          // optional client UUIDv7 (§7.2)
	OfflineSync     bool                  `json:"offlineSync"` // honoured only with clientCreatedAt (§7.7)
	InvoiceNo       string                `json:"invoiceNo"`   // optional block-allocated number when offlineSync (§7.3)
}

type VoidRequest struct {
	Reason string `json:"reason"`
}

// RefundRequest omits items for a full refund.
type RefundRequest struct {
	Reason string `json:"reason" binding:"required"`
	Items  []struct {
		ItemID uuid.UUID `json:"itemId" binding:"required"`
		Qty    int       `json:"qty"    binding:"required,min=1"`
	} `json:"items"`
}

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

type TransactionAdjustmentResponse struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	AtBusinessDate string `json:"atBusinessDate"`
	Amount         int64  `json:"amount"`
	Reason         string `json:"reason,omitempty"`
	Actor          string `json:"actor,omitempty"`
}

// TransactionResponse (§9.7).
type TransactionResponse struct {
	ID           string `json:"id"`
	InvoiceNo    string `json:"invoiceNo"`
	StoreID      string `json:"storeId"`
	CustomerID   string `json:"customerId"`
	CustomerName string `json:"customerName"`
	CashierID    string `json:"cashierId"`
	CashierName  string `json:"cashierName"`
	DeviceID     string `json:"deviceId,omitempty"`

	Subtotal         int64  `json:"subtotal"`
	DiscountType     string `json:"discountType"`
	DiscountValue    int64  `json:"discountValue"`
	DiscountAmount   int64  `json:"discountAmount"`
	TaxRate          string `json:"taxRate"` // exact decimal string to avoid float drift
	TaxAmount        int64  `json:"taxAmount"`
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

	Items       []TransactionItemResponse       `json:"items,omitempty"`
	Adjustments []TransactionAdjustmentResponse `json:"adjustments,omitempty"` // detail/receipt only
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
