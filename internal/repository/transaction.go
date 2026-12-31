package repository

import (
	"context"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
)

// TxnRepo is the sales ledger (§6.1, §6.2).
type TxnRepo interface {
	// Checkout runs invoice allocation, pricing, row insert, and stock movements inside one
	// transaction while holding FOR UPDATE product locks (§4.1.2).
	Checkout(ctx context.Context, in CheckoutInput) (domain.Transaction, error)

	Get(ctx context.Context, storeID, id uuid.UUID) (domain.Transaction, error)
	GetByInvoice(ctx context.Context, storeID uuid.UUID, invoice string) (domain.Transaction, error)
	List(ctx context.Context, storeID uuid.UUID, f domain.TxnFilter) (domain.Page[domain.Transaction], error)
	ListItemsByTransactionIDs(ctx context.Context, storeID uuid.UUID, transactionIDs []uuid.UUID) ([]domain.TransactionItem, error)
	ListRecent(ctx context.Context, storeID uuid.UUID, limit int) ([]domain.Transaction, error)

	// Void posts stock movements on today's business date; the transaction keeps its own (§6.2).
	Void(ctx context.Context, in domain.VoidInput) (domain.Transaction, error)
	// Refund records a refund row with its own business date and COGS reversal (§6.2).
	Refund(ctx context.Context, in domain.RefundInput) (domain.Transaction, error)
	Adjustments(ctx context.Context, storeID, txnID uuid.UUID) ([]domain.TransactionAdjustment, error)

	// NextInvoiceNo must be called inside Checkout.
	NextInvoiceNo(ctx context.Context, storeID uuid.UUID, periodKey, prefix string) (int64, error)
	// AllocateInvoiceBlock is used by offline sync (§7.3 step 2).
	AllocateInvoiceBlock(ctx context.Context, storeID uuid.UUID, periodKey, prefix string, count int) (int64, error)

	DayTotals(ctx context.Context, storeID uuid.UUID, day string) (int64, int64, error)
}

type CheckoutInput struct {
	StoreID uuid.UUID
	Items   []RequestedLine
	// Price runs inside the lock; keep it pure (no DB, clock, or network).
	Price func([]LockedProduct) (CheckoutPlan, error)

	PeriodKey    string
	Prefix       string
	Format       string
	SeqWidth     int
	BusinessDate time.Time
	// InvoiceNo uses a client-supplied block number when set (already validated by usecase).
	InvoiceNo string
}

type RequestedLine struct {
	ProductID uuid.UUID
	Qty       int
	Price     *int64 // when set, must match locked row or §6.1 fails with PRICE_CHANGED
}

type CheckoutPlan struct {
	Txn       domain.Transaction // ID, InvoiceNo, BusinessDate filled by the repo
	Items     []CheckoutItem
	Movements []domain.Movement
}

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
