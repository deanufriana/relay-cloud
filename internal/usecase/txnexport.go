package usecase

import (
	"context"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
)

// Transaction export columns.
//
// §10.1 pins the PRODUCT export to match BarangStock.tsx byte for byte. The PRD does not pin
// the transaction export, so these are chosen for what a store owner does with a sales
// spreadsheet: identify the sale, say who took it and when, and reconcile the money.
const (
	TxnColInvoice   = "No. Invoice"
	TxnColDate      = "Tanggal"
	TxnColTime      = "Jam"
	TxnColCashier   = "Kasir"
	TxnColCustomer  = "Pelanggan"
	TxnColProduct   = "Produk"
	TxnColQty       = "Qty"
	TxnColPrice     = "Harga Satuan"
	TxnColSubtotal  = "Subtotal"
	TxnColDiscount  = "Diskon"
	TxnColTax       = "PPN"
	TxnColTotal     = "Total"
	TxnColPaid      = "Dibayar"
	TxnColChange    = "Kembali"
	TxnColMethod    = "Metode"
	TxnColStatus    = "Status"
	TxnColInvoiceNb = "Catatan"
)

// TxnExportColumns is the ordered header row.
var TxnExportColumns = []string{
	TxnColInvoice, TxnColDate, TxnColTime, TxnColCashier, TxnColCustomer,
	TxnColProduct, TxnColQty, TxnColPrice, TxnColSubtotal, TxnColDiscount,
	TxnColTax, TxnColTotal, TxnColPaid, TxnColChange, TxnColMethod,
	TxnColStatus, TxnColInvoiceNb,
}

// txnExportRowLimit bounds a single export. Past this the sheet is both slow to open and
// useless to read; a store that needs more should use the reports endpoints, which aggregate.
const txnExportRowLimit = 20_000

// ExportTxnBytes renders the filtered sales ledger as XLSX.
//
// One row per LINE ITEM, not per transaction, with the header money repeated on every line.
// A single flat row per sale would have to either lose the items or put them in a joined blob,
// and the first makes reconciliation impossible while the second cannot be summed in a
// spreadsheet.
func (s *txnService) ExportTxnBytes(
	ctx context.Context, actor domain.Actor, f domain.TxnFilter,
) ([]byte, string, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return nil, "", err
	}
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return nil, "", domain.NewValidation("invalid range",
			domain.FieldError{Field: "from", Message: "must not be after to"})
	}

	// Export pages through the same keyset path the list endpoint uses, so a sale written
	// mid-export cannot shift rows under the cursor. Reading one extra header detects an
	// oversized export before doing any line-item work.
	f.Limit = 500
	txns := make([]domain.Transaction, 0, f.Limit)
	for len(txns) <= txnExportRowLimit {
		if remaining := txnExportRowLimit + 1 - len(txns); remaining < f.Limit {
			f.Limit = remaining
		}
		page, err := s.repos.Txn.List(ctx, actor.StoreID, f)
		if err != nil {
			return nil, "", err
		}
		txns = append(txns, page.Items...)
		if len(txns) > txnExportRowLimit {
			return nil, "", domain.NewValidation("terlalu banyak transaksi untuk diekspor",
				domain.FieldError{Field: "to", Message: "persempit rentang tanggal menjadi maksimal 20.000 transaksi"})
		}
		if !page.HasMore || page.NextCursor == "" {
			break
		}
		cursorDate, cursorID, err := domain.DecodeCursor(page.NextCursor)
		if err != nil {
			return nil, "", err
		}
		f.CursorDate = &cursorDate
		f.CursorID = &cursorID
	}

	// A list response has no items; fetch all lines in one query because an export without
	// line items cannot be reconciled against the stock ledger.
	ids := make([]uuid.UUID, 0, len(txns))
	for _, txn := range txns {
		ids = append(ids, txn.ID)
	}
	items, err := s.repos.Txn.ListItemsByTransactionIDs(ctx, actor.StoreID, ids)
	if err != nil {
		return nil, "", err
	}
	itemsByTxn := make(map[uuid.UUID][]domain.TransactionItem, len(txns))
	for _, item := range items {
		itemsByTxn[item.TransactionID] = append(itemsByTxn[item.TransactionID], item)
	}
	rows := make([]exportRow, 0, len(txns))
	for _, txn := range txns {
		txn.Items = itemsByTxn[txn.ID]
		rows = append(rows, exportRowsFor(txn)...)
	}

	data, err := txnsToXLSX(rows)
	if err != nil {
		return nil, "", err
	}
	return data, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
}

// exportRow is one line of the sheet, already flattened.
type exportRow struct {
	Invoice  string
	Date     string
	Time     string
	Cashier  string
	Customer string
	Product  string
	Qty      int
	Price    int64
	Subtotal int64
	Discount int64
	Tax      int64
	Total    int64
	Paid     int64
	Change   int64
	Method   string
	Status   string
	Note     string
}

func exportRowsFor(txn domain.Transaction) []exportRow {
	when := txn.BusinessDate
	// business_date is a DATE column, so created_at is the only source for the clock time.
	stamp := txn.CreatedAt
	if stamp.IsZero() {
		stamp = when
	}

	base := exportRow{
		Invoice:  txn.InvoiceNo,
		Date:     when.Format(time.DateOnly),
		Time:     stamp.Format("15:04:05"),
		Cashier:  txn.CashierName,
		Customer: txn.CustomerName,
		Subtotal: txn.Subtotal,
		Discount: txn.DiscountAmount,
		Tax:      txn.TaxAmount,
		Total:    txn.Total,
		Paid:     txn.PaidAmount,
		Change:   txn.ChangeAmount,
		Method:   txn.PaymentMethod,
		Status:   txn.Status,
		Note:     txn.Note,
	}

	if len(txn.Items) == 0 {
		// A sale with no lines cannot happen today, but a voided or migrated row must still
		// appear in the sheet rather than vanish from the owner's reconciliation.
		return []exportRow{base}
	}

	out := make([]exportRow, 0, len(txn.Items))
	for _, item := range txn.Items {
		row := base
		row.Product = item.ProductName
		row.Qty = item.Qty
		row.Price = item.Price
		out = append(out, row)
	}
	return out
}

func txnsToXLSX(rows []exportRow) ([]byte, error) {
	body := make([][]any, 0, len(rows))
	for _, r := range rows {
		body = append(body, []any{
			r.Invoice, r.Date, r.Time, r.Cashier, r.Customer,
			r.Product, r.Qty, r.Price, r.Subtotal, r.Discount,
			r.Tax, r.Total, r.Paid, r.Change, r.Method,
			r.Status, r.Note,
		})
	}
	// The header is bolded so the first row reads as a header in Excel.
	return writeSheet("Transaksi", TxnExportColumns, body, true)
}
