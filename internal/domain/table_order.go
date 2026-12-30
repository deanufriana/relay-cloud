package domain

import (
	"time"
	"uuid"
)

// TableOrder status lifecycle (online mode only).
// Kept separate from transactions until checkout settles payment.
const (
	TableOrderPending   = "pending"
	TableOrderConfirmed = "confirmed"
	TableOrderReady     = "ready"
	TableOrderPaid      = "paid"
	TableOrderCancelled = "cancelled"
)

// DiningTable represents a physical table with an opaque QR token.
type DiningTable struct {
	ID        uuid.UUID
	StoreID   uuid.UUID
	Label     string
	QRToken   string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableOrder represents a customer-submitted order from a dining table QR code.
type TableOrder struct {
	ID            uuid.UUID
	StoreID       uuid.UUID
	TableID       uuid.UUID
	TableLabel    string
	OrderNo       string
	Status        string
	CustomerName  string
	Note          string
	Subtotal      int64
	TransactionID *uuid.UUID
	Items         []TableOrderItem
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// TableOrderItem snapshots product info and server-verified price at order time.
type TableOrderItem struct {
	ID          uuid.UUID
	StoreID     uuid.UUID
	OrderID     uuid.UUID
	ProductID   *uuid.UUID
	ProductCode string
	ProductName string
	Price       int64
	Qty         int
	Note        string
	CreatedAt   time.Time
}

// CanTransitionTableOrder enforces valid order status transitions.
func CanTransitionTableOrder(from, to string) bool {
	switch from {
	case TableOrderPending:
		return to == TableOrderConfirmed || to == TableOrderPaid || to == TableOrderCancelled
	case TableOrderConfirmed:
		return to == TableOrderReady || to == TableOrderPaid || to == TableOrderCancelled
	case TableOrderReady:
		return to == TableOrderPaid || to == TableOrderCancelled
	default:
		return false
	}
}

// IsValidTableOrderStatus reports whether s is a known table order status.
func IsValidTableOrderStatus(s string) bool {
	switch s {
	case TableOrderPending, TableOrderConfirmed, TableOrderReady, TableOrderPaid, TableOrderCancelled:
		return true
	default:
		return false
	}
}
