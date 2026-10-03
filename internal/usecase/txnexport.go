package usecase

import (
	"bytes"
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"gitlab.com/pos-system3031735/server/internal/domain"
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

// ExportTxnBytes renders the filtered sales ledger as XLSX or CSV.
//
// One row per LINE ITEM, not per transaction, with the header money repeated on every line.
// A single flat row per sale would have to either lose the items or put them in a joined blob,
// and the first makes reconciliation impossible while the second cannot be summed in a
// spreadsheet.
func (s *txnService) ExportTxnBytes(
	ctx context.Context, actor domain.Actor, f domain.TxnFilter, format ExportFormat,
) ([]byte, string, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return nil, "", err
	}
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return nil, "", domain.NewValidation("invalid range",
			domain.FieldError{Field: "from", Message: "must not be after to"})
	}

	// Export pages through the same keyset path the list endpoint uses, so a sale written
	// mid-export cannot shift rows under the cursor.
	f.Limit = txnExportRowLimit
	page, err := s.repos.Txn.List(ctx, actor.StoreID, f)
	if err != nil {
		return nil, "", err
	}

	rows := make([]exportRow, 0, len(page.Items))
	for _, txn := range page.Items {
		// A list response has no items; fetch them, because an export without line items
		// cannot be reconciled against the stock ledger.
		full, err := s.repos.Txn.Get(ctx, actor.StoreID, txn.ID)
		if err != nil {
			return nil, "", err
		}
		rows = append(rows, exportRowsFor(full)...)
	}

	switch format {
	case FormatCSV:
		return txnsToCSV(rows), "text/csv; charset=utf-8", nil
	default:
		data, err := txnsToXLSX(rows)
		if err != nil {
			return nil, "", err
		}
		return data, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	}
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

func txnsToCSV(rows []exportRow) []byte {
	var b bytes.Buffer
	// A BOM so Excel on Windows opens the Indonesian text as UTF-8 rather than Latin-1.
	b.Write([]byte{0xEF, 0xBB, 0xBF})
	b.WriteString(strings.Join(TxnExportColumns, ","))
	b.WriteByte('\n')
	for _, r := range rows {
		b.WriteString(strings.Join([]string{
			csvField(r.Invoice),
			r.Date,
			r.Time,
			csvField(r.Cashier),
			csvField(r.Customer),
			csvField(r.Product),
			strconv.Itoa(r.Qty),
			strconv.FormatInt(r.Price, 10),
			strconv.FormatInt(r.Subtotal, 10),
			strconv.FormatInt(r.Discount, 10),
			strconv.FormatInt(r.Tax, 10),
			strconv.FormatInt(r.Total, 10),
			strconv.FormatInt(r.Paid, 10),
			strconv.FormatInt(r.Change, 10),
			csvField(r.Method),
			csvField(r.Status),
			csvField(r.Note),
		}, ","))
		b.WriteByte('\n')
	}
	return b.Bytes()
}

func txnsToXLSX(rows []exportRow) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	const sheet = "Transaksi"
	if _, err := f.NewSheet(sheet); err != nil {
		return nil, err
	}
	f.SetActiveSheet(1)
	f.DeleteSheet("Sheet1")

	for col, header := range TxnExportColumns {
		cell, err := excelize.CoordinatesToCellName(col+1, 1)
		if err != nil {
			return nil, err
		}
		if err := f.SetCellValue(sheet, cell, header); err != nil {
			return nil, err
		}
	}

	// Money columns are written as NUMBERS, not as text. A spreadsheet where "Total" is a
	// string cannot be summed, which defeats the purpose of exporting it at all.
	moneyColumns := map[string]bool{
		TxnColPrice: true, TxnColSubtotal: true, TxnColDiscount: true,
		TxnColTax: true, TxnColTotal: true, TxnColPaid: true, TxnColChange: true,
	}
	for i, r := range rows {
		row := i + 2
		values := []any{
			r.Invoice, r.Date, r.Time, r.Cashier, r.Customer,
			r.Product, r.Qty, r.Price, r.Subtotal, r.Discount,
			r.Tax, r.Total, r.Paid, r.Change, r.Method,
			r.Status, r.Note,
		}
		for col, v := range values {
			header := TxnExportColumns[col]
			if moneyColumns[header] {
				// keep the rupiah integer, not a formatted string
				v = int64(toInt64(v))
			}
			cell, err := excelize.CoordinatesToCellName(col+1, row)
			if err != nil {
				return nil, err
			}
			if err := f.SetCellValue(sheet, cell, v); err != nil {
				return nil, err
			}
		}
	}

	// Bold the header so the first row reads as a header in Excel.
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	lastCol, err := excelize.CoordinatesToCellName(len(TxnExportColumns), 1)
	if err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, "A1", lastCol, bold); err != nil {
		return nil, err
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return 0
	}
}
