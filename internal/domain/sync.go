package domain

import "time"

// SyncStatus reports server clock and latest sequence for a store (§9.11).
type SyncStatus struct {
	ServerTime    time.Time
	LatestSeq     int64
	ServerVersion string
	Maintenance   bool
}

// SyncChanges holds replicated rows changed after a cursor (§7.4, §9.11).
// stock_movements is deliberately excluded: devices derive stock from products.stock + outbox.
type SyncChanges struct {
	Products          []Product
	Categories        []Category
	Units             []Unit
	ExpenseCategories []ExpenseCategory
	Expenses          []Expense
	Transactions      []Transaction
	Cursor            int64
	HasMore           bool
}

// SyncFilter scopes a delta pull request.
type SyncFilter struct {
	Since  int64
	Limit  int
	Full   bool
	Cutoff *time.Time // grace window cutoff; nil when Full=true
}
