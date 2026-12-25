package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/pkg/invoice"
	"gitlab.com/pos-system3031735/server/internal/platform/db"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// txnRepo owns the sales ledger.
type txnRepo struct {
	q      *dbgen.Queries
	pool   *db.Pool
	stocks *stockRepo
}

var _ repository.TxnRepo = (*txnRepo)(nil)

// newTxnRepo builds the repository. The pool is needed because Checkout runs its own
// transaction: it must be atomic, and the caller may already hold an unrelated one.
func newTxnRepo(pool *db.Pool, queries *dbgen.Queries) *txnRepo {
	return &txnRepo{q: queries, pool: pool, stocks: &stockRepo{q: queries}}
}

// Checkout is the single most important method in this codebase.
//
// Everything happens in ONE transaction, in this order:
//
//  1. Lock every product row, in ASCENDING id order (§5.5.3)
//  2. Run the caller's pricing function against those locked rows
//  3. Allocate an invoice number (locks the counter row, so two cashiers cannot collide)
//  4. Insert the transaction with the server-computed money
//  5. Insert the line items with their snapshots
//  6. Apply each stock movement through the single writer
//  7. Insert the audit row
//
// Step 1 has to come first, and step 2 has to sit between it and step 6. A caller that read
// the price and stock outside the transaction and passed the results in would have a window
// in which a concurrent price edit or sale commits; the sale would then be written from a
// snapshot that never existed as a consistent state. Because Price is a callback, that
// window does not exist, and §4.1.2 still holds: the usecase decides money, but it cannot
// interleave anything between pricing and decrementing.
//
// If any step fails, none of it happened.
func (r *txnRepo) Checkout(ctx context.Context, in repository.CheckoutInput) (domain.Transaction, error) {
	var created domain.Transaction

	if r.pool == nil {
		// Reached only if a caller tries to check out from inside a transaction-bound
		// repository set. Checkout is the outermost operation for a sale by definition.
		return domain.Transaction{}, fmt.Errorf(
			"%w: checkout must not run inside an existing transaction", domain.ErrStateConflict)
	}
	if in.Price == nil {
		return domain.Transaction{}, fmt.Errorf("%w: checkout requires a pricing function",
			domain.ErrStateConflict)
	}

	err := db.RetryTx(ctx, r.pool, func(tx pgx.Tx) error {
		txRepos := NewRepos(tx)
		queries := dbgen.New(tx)

		// 1. lock the products. LockProductsForUpdate sorts in SQL, so the row locks are
		//    taken in ascending id order and two cashiers with overlapping baskets queue
		//    behind each other instead of deadlocking (§5.5.3).
		ids := make([]uuid.UUID, 0, len(in.Items))
		for _, item := range in.Items {
			ids = append(ids, item.ProductID)
		}
		locked, err := txRepos.Stock.Lock(ctx, in.StoreID, ids)
		if err != nil {
			return err
		}

		// 2. the money, computed against the locked rows and nowhere else.
		plan, err := in.Price(locked)
		if err != nil {
			return err
		}

		// 3. invoice number. The counter row lock is taken here and held to commit.
		seq, err := txRepos.Txn.NextInvoiceNo(ctx, in.StoreID, in.PeriodKey, in.Prefix)
		if err != nil {
			return err
		}
		invoiceNo, err := invoice.Render(in.Format, in.BusinessDate, seq, in.SeqWidth)
		if err != nil {
			return err
		}

		txn := plan.Txn
		txn.StoreID = in.StoreID
		txn.InvoiceNo = invoiceNo
		txn.BusinessDate = in.BusinessDate

		// 4. the transaction row
		row, err := queries.CreateTransaction(ctx, transactionInsertParams(txn))
		if err != nil {
			return toDBErr(err)
		}
		created = transactionFrom(row)

		// 5. line items, carrying their own snapshots
		items := make([]domain.TransactionItem, 0, len(plan.Items))
		for _, item := range plan.Items {
			itemRow, err := queries.CreateTransactionItem(ctx, transactionItemParams(
				item, in.StoreID, txn.ID,
			))
			if err != nil {
				return toDBErr(err)
			}
			items = append(items, transactionItemFrom(itemRow))
		}
		created.Items = items
		for _, it := range items {
			created.ItemsSold += int64(it.Qty)
		}

		// 6. stock, through the single writer. The rows are already locked by step 1, so the
		//    re-lock inside ApplyStockChange is a no-op and the projected values are the ones
		//    Price validated against.
		for _, m := range plan.Movements {
			if _, err := txRepos.Stock.ApplyStockChange(ctx, m); err != nil {
				return err
			}
		}

		// 7. audit (§5.4 requires one for every meaningful mutation)
		userID := txn.CashierID
		storeID := in.StoreID
		if err := txRepos.Audit.Create(ctx, repository.AuditEntry{
			ID:         uuid.Must(uuid.NewV7()),
			StoreID:    &storeID,
			ActorID:    &userID,
			Action:     "transaction.create",
			EntityType: "transaction",
			EntityID:   &txn.ID,
			After:      auditJSON(txn, invoiceNo),
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return domain.Transaction{}, err
	}
	return created, nil
}

func (r *txnRepo) Get(ctx context.Context, storeID, id uuid.UUID) (domain.Transaction, error) {
	row, err := r.q.GetTransaction(ctx, dbgen.GetTransactionParams{
		StoreID: toUUID(storeID),
		TxnID:   toUUID(id),
	})
	if err != nil {
		return domain.Transaction{}, toDBErr(err)
	}
	txn := transactionFrom(row)
	items, err := r.items(ctx, storeID, id)
	if err != nil {
		return domain.Transaction{}, err
	}
	txn.Items = items
	for _, it := range items {
		txn.ItemsSold += int64(it.Qty)
	}
	return txn, nil
}

func (r *txnRepo) GetByInvoice(ctx context.Context, storeID uuid.UUID, invoice string) (domain.Transaction, error) {
	row, err := r.q.GetTransactionByInvoice(ctx, dbgen.GetTransactionByInvoiceParams{
		StoreID:   toUUID(storeID),
		InvoiceNo: invoice,
	})
	if err != nil {
		return domain.Transaction{}, toDBErr(err)
	}
	return transactionFrom(row), nil
}

func (r *txnRepo) items(ctx context.Context, storeID, txnID uuid.UUID) ([]domain.TransactionItem, error) {
	rows, err := r.q.ListTransactionItems(ctx, dbgen.ListTransactionItemsParams{
		StoreID:       toUUID(storeID),
		TransactionID: toUUID(txnID),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.TransactionItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, transactionItemFrom(row))
	}
	return out, nil
}

// List is keyset paginated (§8.4). It reports hasMore by fetching one extra row.
func (r *txnRepo) List(ctx context.Context, storeID uuid.UUID, f domain.TxnFilter) (domain.Page[domain.Transaction], error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}

	rows, err := r.q.ListTransactions(ctx, dbgen.ListTransactionsParams{
		StoreID:       toUUID(storeID),
		From:          dateOrNil(f.From),
		To:            dateOrNil(f.To),
		Status:        textOrNil(f.Status),
		PaymentMethod: textOrNil(f.PaymentMethod),
		Invoice:       textOrNil(f.Invoice),
		CustomerID:    uuidOrNil(deref(f.CustomerID)),
		CashierID:     uuidOrNil(deref(f.CashierID)),
		AfterDate:     dateOrNil(f.CursorDate),
		AfterID:       uuidOrNil(deref(f.CursorID)),
		Limit:         int32(limit + 1), // one extra row tells us whether more exist
	})
	if err != nil {
		return domain.Page[domain.Transaction]{}, toDBErr(err)
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]domain.Transaction, 0, len(rows))
	for _, row := range rows {
		items = append(items, transactionListFrom(row))
	}

	next := ""
	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		next = domain.EncodeCursor(last.BusinessDate.Time.UTC(), mustUUID(last.ID))
	}
	return domain.NewCursorPage(items, hasMore, next), nil
}

func (r *txnRepo) ListRecent(ctx context.Context, storeID uuid.UUID, limit int) ([]domain.Transaction, error) {
	if limit <= 0 {
		limit = 5
	}
	rows, err := r.q.ListRecentTransactions(ctx, dbgen.ListRecentTransactionsParams{
		StoreID: toUUID(storeID),
		Limit:   int32(limit),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.Transaction, 0, len(rows))
	for _, row := range rows {
		out = append(out, transactionFrom(row))
	}
	return out, nil
}

// Void marks the sale voided and restores stock with void_restore movements.
//
// §6.2: the ORIGINAL row keeps its business_date, and the restoration posts to TODAY. A
// report for 3 Oct must not change because someone voided a sale on 8 Oct, while the drawer
// still sees the cash leave.
func (r *txnRepo) Void(ctx context.Context, in domain.VoidInput) (domain.Transaction, error) {
	var out domain.Transaction
	err := db.RetryTx(ctx, r.pool, func(tx pgx.Tx) error {
		txRepos := NewRepos(tx)
		queries := dbgen.New(tx)

		row, err := queries.VoidTransaction(ctx, dbgen.VoidTransactionParams{
			StoreID: toUUID(in.StoreID),
			TxnID:   toUUID(in.TxnID),
		})
		if err != nil {
			// The guard is the WHERE clause (status = 'paid'), so "no row" means the sale is
			// no longer payable. toDBErr turns pgx's ErrNoRows into domain.ErrNotFound; without
			// it this comparison never matches and a business rule becomes a 500.
			if errors.Is(toDBErr(err), domain.ErrNotFound) {
				// Either it does not exist, or it is not `paid` any more. Both are illegal
				// transitions from here, and both are 409 rather than 404 for the caller who
				// can already see the transaction.
				return &domain.StateConflictError{
					Message: "transaksi sudah dibatalkan atau tidak berstatus paid",
					Current: "not_paid",
				}
			}
			return toDBErr(err)
		}
		txn := transactionFrom(row)

		items, err := queries.ListTransactionItems(ctx, dbgen.ListTransactionItemsParams{
			StoreID:       toUUID(in.StoreID),
			TransactionID: toUUID(in.TxnID),
		})
		if err != nil {
			return toDBErr(err)
		}

		for _, item := range items {
			// Restoring cannot fail on stock: adding stock never goes negative.
			if _, err := txRepos.Stock.ApplyStockChange(ctx, domain.Movement{
				ID:        uuid.Must(uuid.NewV7()),
				StoreID:   in.StoreID,
				ProductID: uuid.UUID(item.ProductID.Bytes),
				Type:      domain.MovementVoidRestore,
				QtyDelta:  int(item.Qty),
				RefType:   "transaction",
				Note:      "void " + txn.InvoiceNo,
				CreatedBy: &in.Actor.UserID,
				Mode:      domain.MovementOnline,
			}); err != nil {
				return err
			}
		}

		userID := in.Actor.UserID
		storeID := in.StoreID
		if err := txRepos.Audit.Create(ctx, repository.AuditEntry{
			ID: uuid.Must(uuid.NewV7()), StoreID: &storeID, ActorID: &userID,
			Action: "transaction.void", EntityType: "transaction", EntityID: &in.TxnID,
			Before: auditJSON(txn, ""),
			After:  auditJSON(txn, ""),
		}); err != nil {
			return err
		}

		txn.Items = make([]domain.TransactionItem, 0, len(items))
		for _, item := range items {
			txn.Items = append(txn.Items, transactionItemFrom(item))
		}
		out = txn
		return nil
	})
	if err != nil {
		return domain.Transaction{}, err
	}
	return out, nil
}

// Refund restores the refunded quantities and records a refund row per line.
//
// The refund's amount, tax and COGS are stored explicitly so §6.4's profit report can net
// the refund in the period where it happened without recomputing it, and without restating
// the original period.
func (r *txnRepo) Refund(ctx context.Context, in domain.RefundInput) (domain.Transaction, error) {
	var out domain.Transaction
	err := db.RetryTx(ctx, r.pool, func(tx pgx.Tx) error {
		txRepos := NewRepos(tx)
		queries := dbgen.New(tx)

		txnRow, err := queries.GetTransaction(ctx, dbgen.GetTransactionParams{
			StoreID: toUUID(in.StoreID),
			TxnID:   toUUID(in.TxnID),
		})
		if err != nil {
			return toDBErr(err)
		}
		txn := transactionFrom(txnRow)
		if !txn.Refundable() {
			return &domain.StateConflictError{
				Message: "transaksi tidak dapat direfund karena statusnya " + txn.Status,
				Current: txn.Status,
			}
		}

		items, err := queries.ListTransactionItems(ctx, dbgen.ListTransactionItemsParams{
			StoreID:       toUUID(in.StoreID),
			TransactionID: toUUID(in.TxnID),
		})
		if err != nil {
			return toDBErr(err)
		}

		// Decide which lines to refund: everything when Items is empty.
		wanted := map[uuid.UUID]int{}
		full := len(in.Items) == 0
		for _, l := range in.Items {
			wanted[l.ItemID] = l.Qty
		}

		refundDate := in.BusinessDate

		// Track already-refunded amounts so the final refunded unit absorbs any integer
		// division remainder and SUM(transaction_refunds) reconciles to txn.Total/TaxAmount.
		priorRefunds, err := queries.ListTransactionRefunds(ctx, dbgen.ListTransactionRefundsParams{
			StoreID:       toUUID(in.StoreID),
			TransactionID: toUUID(in.TxnID),
		})
		if err != nil {
			return toDBErr(err)
		}
		var refundedSoFar, refundedTaxSoFar int64
		for _, pr := range priorRefunds {
			refundedSoFar += pr.Amount
			refundedTaxSoFar += pr.TaxAmount
		}
		var remainingUnits int64
		for _, it := range items {
			remainingUnits += int64(it.Qty - it.RefundedQty)
		}

		for _, item := range items {
			itemTxn := transactionItemFrom(item)
			qty := int(item.Qty)
			if !full {
				want, ok := wanted[itemTxn.ID]
				if !ok {
					continue
				}
				if want <= 0 {
					return domain.NewValidation("refund quantity must be positive",
						domain.FieldError{Field: "qty", Message: "must be >= 1"})
				}
				qty = want
			}

			// The WHERE clause on IncrementRefundedQty is the real guard: refunding more than
			// was sold matches no row, so this fails loudly rather than double-refunding.
			if _, err := queries.IncrementRefundedQty(ctx, dbgen.IncrementRefundedQtyParams{
				ItemID: toUUID(itemTxn.ID),
				Qty:    int32(qty),
			}); err != nil {
				// The guard is `refunded_qty + qty <= qty`, so no row means the quantity was
				// already refunded. As above, the raw error is pgx's, not the domain's.
				if errors.Is(toDBErr(err), domain.ErrNotFound) {
					return &domain.StateConflictError{
						Message: fmt.Sprintf("refund melebihi jumlah yang terjual untuk %s", itemTxn.ProductName),
						Current: "already_refunded",
					}
				}
				return toDBErr(err)
			}

			if itemTxn.ProductID != nil {
				if _, err := txRepos.Stock.ApplyStockChange(ctx, domain.Movement{
					ID:        uuid.Must(uuid.NewV7()),
					StoreID:   in.StoreID,
					ProductID: *itemTxn.ProductID,
					Type:      domain.MovementSaleReturn,
					QtyDelta:  qty,
					RefType:   "transaction",
					Note:      "refund " + txn.InvoiceNo,
					CreatedBy: &in.Actor.UserID,
					Mode:      domain.MovementOnline,
				}); err != nil {
					return err
				}
			}

			// Split the transaction's actual total and tax proportionally against subtotal so
			// discounts and rounding are respected, and buy_price × qty for COGS. The final
			// remaining unit receives the leftover rupiah from integer truncation.
			rawLine := itemTxn.Price * int64(qty)
			var lineAmount, lineTax int64
			if remainingUnits == int64(qty) {
				lineAmount = txn.Total - refundedSoFar
				lineTax = txn.TaxAmount - refundedTaxSoFar
			} else if txn.Subtotal > 0 {
				lineAmount = txn.Total * rawLine / txn.Subtotal
				lineTax = txn.TaxAmount * rawLine / txn.Subtotal
			}
			lineCOGS := itemTxn.BuyPrice * int64(qty)
			refundedSoFar += lineAmount
			refundedTaxSoFar += lineTax
			remainingUnits -= int64(qty)

			itemID := itemTxn.ID
			productCode := itemTxn.ProductCode
			if _, err := queries.CreateTransactionRefund(ctx, dbgen.CreateTransactionRefundParams{
				ID:             toUUID(uuid.Must(uuid.NewV7())),
				StoreID:        toUUID(in.StoreID),
				TransactionID:  toUUID(in.TxnID),
				ItemID:         toUUID(itemID),
				ProductCode:    productCode,
				Qty:            int32(qty),
				Amount:         lineAmount,
				TaxAmount:      lineTax,
				CogsAmount:     lineCOGS,
				IsFull:         full,
				Reason:         in.Reason,
				RefundedBy:     toUUID(in.Actor.UserID),
				RefundedByName: in.Actor.FullName(),
				BusinessDate:   toDate(refundDate),
			}); err != nil {
				return toDBErr(err)
			}
		}

		// The status is REFUNDED only when every line is fully returned. Deciding that from
		// the request alone would be wrong: two calls of "1 of 2" fully return the sale but
		// neither looks like a full refund. The authoritative signal is refunded_qty on each
		// line, so it is read back inside the same transaction.
		status, err := queries.RefundCompletionStatus(ctx, dbgen.RefundCompletionStatusParams{
			StoreID: toUUID(in.StoreID),
			TxnID:   toUUID(in.TxnID),
		})
		if err != nil {
			return toDBErr(err)
		}
		updated, err := queries.MarkTransactionRefunded(ctx, dbgen.MarkTransactionRefundedParams{
			StoreID: toUUID(in.StoreID),
			TxnID:   toUUID(in.TxnID),
			Status:  status,
		})
		if err != nil {
			return toDBErr(err)
		}
		out = transactionFrom(updated)

		userID := in.Actor.UserID
		storeID := in.StoreID
		if err := txRepos.Audit.Create(ctx, repository.AuditEntry{
			ID: uuid.Must(uuid.NewV7()), StoreID: &storeID, ActorID: &userID,
			Action: "transaction.refund", EntityType: "transaction", EntityID: &in.TxnID,
			Before: auditJSON(txn, ""),
			After:  auditJSON(out, ""),
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return domain.Transaction{}, err
	}
	return out, nil
}

// Adjustments returns the void/refund history for the receipt view (§6.2).
func (r *txnRepo) Adjustments(ctx context.Context, storeID, txnID uuid.UUID) ([]domain.TransactionAdjustment, error) {
	rows, err := r.q.ListTransactionRefunds(ctx, dbgen.ListTransactionRefundsParams{
		StoreID:       toUUID(storeID),
		TransactionID: toUUID(txnID),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.TransactionAdjustment, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.TransactionAdjustment{
			ID:             mustUUID(row.ID),
			Type:           "refund",
			AtBusinessDate: row.BusinessDate.Time.UTC(),
			Amount:         row.Amount,
			Reason:         row.Reason,
			Actor:          row.RefundedByName,
		})
	}
	return out, nil
}

func (r *txnRepo) NextInvoiceNo(ctx context.Context, storeID uuid.UUID, periodKey, prefix string) (int64, error) {
	n, err := r.q.NextInvoiceNumber(ctx, dbgen.NextInvoiceNumberParams{
		StoreID:   toUUID(storeID),
		PeriodKey: periodKey,
		Prefix:    prefix,
	})
	return n, toDBErr(err)
}

func (r *txnRepo) AllocateInvoiceBlock(ctx context.Context, storeID uuid.UUID, periodKey, prefix string, count int) (int64, error) {
	n, err := r.q.AllocateInvoiceBlock(ctx, dbgen.AllocateInvoiceBlockParams{
		StoreID:    toUUID(storeID),
		PeriodKey:  periodKey,
		Prefix:     prefix,
		LastNumber: int64(count),
	})
	return n, toDBErr(err)
}

func (r *txnRepo) DayTotals(ctx context.Context, storeID uuid.UUID, day string) (int64, int64, error) {
	row, err := r.q.CountTransactionsInDay(ctx, dbgen.CountTransactionsInDayParams{
		StoreID: toUUID(storeID),
		Day:     pgDate(day),
	})
	if err != nil {
		return 0, 0, toDBErr(err)
	}
	return row.Total, row.Revenue, nil
}
