package postgres

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// transactionListFrom maps a ListTransactions row, which carries an extra items_sold
// aggregate the plain model does not have.
func transactionListFrom(row dbgen.ListTransactionsRow) domain.Transaction {
	return domain.Transaction{
		ID:               mustUUID(row.ID),
		StoreID:          mustUUID(row.StoreID),
		InvoiceNo:        row.InvoiceNo,
		CustomerID:       uuidPtr(row.CustomerID),
		CustomerName:     row.CustomerName,
		CashierID:        mustUUID(row.CashierID),
		CashierName:      row.CashierName,
		DeviceID:         uuidPtr(row.DeviceID),
		Subtotal:         row.Subtotal,
		DiscountType:     row.DiscountType,
		DiscountValue:    row.DiscountValue,
		DiscountAmount:   row.DiscountAmount,
		TaxRateBP:        bpOf(row.TaxRate),
		TaxAmount:        row.TaxAmount,
		RoundingDiscount: row.RoundingDiscount,
		Total:            row.Total,
		PaidAmount:       row.PaidAmount,
		ChangeAmount:     row.ChangeAmount,
		PaymentMethod:    row.PaymentMethod,
		Status:           row.Status,
		Note:             row.Note,
		BusinessDate:     row.BusinessDate.Time.UTC(),
		ClientCreatedAt:  tsPtr(row.ClientCreatedAt),
		CreatedAt:        row.CreatedAt.Time.UTC(),
		ServerSeq:        row.ServerSeq,
		IsSyncedOffline:  row.IsSyncedOffline,
		SyncWarning:      row.SyncWarning,
	}
}

// transactionInsertParams builds the INSERT for a checkout. Every money field comes from
// the server-side pipeline; nothing here is client-supplied.
func transactionInsertParams(t domain.Transaction) dbgen.CreateTransactionParams {
	// The tax rate is snapshotted on the sale, so a later change to the store's rate cannot
	// rewrite what this customer was charged. numericFromBP renders it as exact decimal text.
	rate, _ := numericFromBP(t.TaxRateBP)
	return dbgen.CreateTransactionParams{
		ID:               toUUID(t.ID),
		StoreID:          toUUID(t.StoreID),
		InvoiceNo:        t.InvoiceNo,
		CustomerID:       uuidOrNil(deref(t.CustomerID)),
		CustomerName:     t.CustomerName,
		CashierID:        toUUID(t.CashierID),
		CashierName:      t.CashierName,
		DeviceID:         uuidOrNil(deref(t.DeviceID)),
		Subtotal:         t.Subtotal,
		DiscountType:     t.DiscountType,
		DiscountValue:    t.DiscountValue,
		DiscountAmount:   t.DiscountAmount,
		TaxRate:          rate,
		TaxAmount:        t.TaxAmount,
		RoundingDiscount: t.RoundingDiscount,
		Total:            t.Total,
		PaidAmount:       t.PaidAmount,
		ChangeAmount:     t.ChangeAmount,
		PaymentMethod:    t.PaymentMethod,
		Status:           t.Status,
		Note:             t.Note,
		BusinessDate:     toDate(t.BusinessDate),
		ClientCreatedAt:  tsOrNil(t.ClientCreatedAt),
		IsSyncedOffline:  t.IsSyncedOffline,
		SyncWarning:      t.SyncWarning,
	}
}

func transactionItemParams(item repository.CheckoutItem, storeID, txnID uuid.UUID) dbgen.CreateTransactionItemParams {
	return dbgen.CreateTransactionItemParams{
		ID:            toUUID(item.ID),
		StoreID:       toUUID(storeID),
		TransactionID: toUUID(txnID),
		ProductID:     uuidOrNil(deref(item.ProductID)),
		ProductCode:   item.ProductCode,
		ProductName:   item.ProductName,
		Price:         item.Price,
		BuyPrice:      item.BuyPrice,
		Qty:           int32(item.Qty),
		LineTotal:     item.LineTotal,
	}
}

func bpFloat(n pgtype.Numeric) float32 {
	bp := bpOf(n)
	return float32(bp) / 10000
}

// bpOf is the forgiving variant used on read paths: a tax rate that somehow failed to parse
// must not take down a whole list response.
func bpOf(n pgtype.Numeric) int64 {
	bp, _ := numericToBP(n)
	return bp
}
