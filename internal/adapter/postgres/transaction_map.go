package postgres

import (
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

type (
	dbUUID        = pgtype.UUID
	dbTimestamptz = pgtype.Timestamptz
)

// transactionInsertParams builds the INSERT for a checkout. Every money field comes from
// the server-side pipeline; nothing here is client-supplied.
func transactionInsertParams(t domain.Transaction, itemsSold int32, totalCOGS int64) dbgen.CreateTransactionParams {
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
		ItemsSold:        itemsSold,
		TotalCogs:        totalCOGS,
		PaymentMethod:    t.PaymentMethod,
		Status:           t.Status,
		Note:             t.Note,
		BusinessDate:     toDate(t.BusinessDate),
		ClientCreatedAt:  tsOrNil(t.ClientCreatedAt),
		IsSyncedOffline:  t.IsSyncedOffline,
		SyncWarning:      t.SyncWarning,
	}
}

func transactionItemsBatchParams(items []repository.CheckoutItem, storeID, txnID uuid.UUID) dbgen.CreateTransactionItemsBatchParams {
	n := len(items)
	storeUUID := toUUID(storeID)
	txnUUID := toUUID(txnID)
	p := dbgen.CreateTransactionItemsBatchParams{
		Ids:            make([]pgtype.UUID, n),
		StoreIds:       make([]pgtype.UUID, n),
		TransactionIds: make([]pgtype.UUID, n),
		ProductIds:     make([]pgtype.UUID, n),
		ProductCodes:   make([]string, n),
		ProductNames:   make([]string, n),
		Prices:         make([]int64, n),
		BuyPrices:      make([]int64, n),
		Qtys:           make([]int32, n),
		LineTotals:     make([]int64, n),
	}
	for i, item := range items {
		p.Ids[i] = toUUID(item.ID)
		p.StoreIds[i] = storeUUID
		p.TransactionIds[i] = txnUUID
		p.ProductIds[i] = uuidOrNil(deref(item.ProductID))
		p.ProductCodes[i] = item.ProductCode
		p.ProductNames[i] = item.ProductName
		p.Prices[i] = item.Price
		p.BuyPrices[i] = item.BuyPrice
		p.Qtys[i] = int32(item.Qty)
		p.LineTotals[i] = item.LineTotal
	}
	return p
}
