// Package domain holds pure entities, value objects and error sentinels.
//
// Layering rule (PRD §4.1): this package must not import net/http, gin or pgx. IDs use
// Go's standard library uuid package ([16]byte value type with no I/O).
package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors mapped to HTTP statuses in httpx (§8.6).
var (
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrInvalidCredentials     = errors.New("invalid credentials") // vague to avoid user enumeration
	ErrForbidden              = errors.New("forbidden")
	ErrStoreAccessDenied      = errors.New("store access denied")
	ErrNotFound               = errors.New("not found") // also used for cross-tenant (§8.3)
	ErrValidation             = errors.New("validation failed")
	ErrDuplicate              = errors.New("duplicate")
	ErrInsufficientStock      = errors.New("insufficient stock")
	ErrPriceChanged           = errors.New("price changed")
	ErrIdempotencyMismatch    = errors.New("idempotency key reused with a different body")
	ErrStateConflict          = errors.New("state conflict")
	ErrInvoiceFormatConflict  = errors.New("invoice format change conflicts with issued numbers")
	ErrInsufficientPayment    = errors.New("insufficient payment")
	ErrInactiveProduct        = errors.New("product is inactive")
	ErrBusinessDateOutOfRange = errors.New("business date out of range")
	ErrBizRule                = errors.New("business rule violation")
	ErrMaxDiscount            = errors.New("discount exceeds the configured maximum") // 409 BIZ_RULE_VIOLATION (§6.1 step 4)
	ErrPayloadTooLarge        = errors.New("payload too large")
	ErrUnsupportedMediaType   = errors.New("unsupported media type")
	ErrRateLimited            = errors.New("rate limited")
	ErrSyncBlocked            = errors.New("device is blocked from syncing") // 403 (§7.12)
	ErrServiceUnavailable     = errors.New("service unavailable")
	ErrInternal               = errors.New("internal error")
	ErrNotImplemented         = errors.New("not implemented")
)

// FieldError is one entry of the RFC 9457 `errors[]` array (§8.2).
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError carries per-field detail alongside ErrValidation.
type ValidationError struct {
	Message string
	Fields  []FieldError
}

func (e *ValidationError) Error() string { return e.Message }
func (e *ValidationError) Unwrap() error { return ErrValidation }

// NewValidation builds a ValidationError.
func NewValidation(msg string, fields ...FieldError) *ValidationError {
	return &ValidationError{Message: msg, Fields: fields}
}

// StockShortfall names one product that blocked a checkout (§6.1 step 3).
type StockShortfall struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Requested int    `json:"requested"`
	Available int    `json:"available"`
}

// StockError is returned as ErrInsufficientStock with the offending products.
type StockError struct {
	Items []StockShortfall
}

func (e *StockError) Error() string { return "insufficient stock" }
func (e *StockError) Unwrap() error { return ErrInsufficientStock }

// InactiveProductError is returned as ErrInactiveProduct: an inactive product cannot be sold
// but stays visible in reports and history (§6.3).
type InactiveProductError struct {
	ProductID   string
	ProductName string
}

func (e *InactiveProductError) Error() string { return "product is inactive: " + e.ProductName }
func (e *InactiveProductError) Unwrap() error { return ErrInactiveProduct }

// PriceChangedError is returned as ErrPriceChanged and carries the current price so
// the client can show "harga berubah" (§6.1).
type PriceChangedError struct {
	ProductID    string
	ProductName  string
	SentPrice    int64
	CurrentPrice int64
}

func (e *PriceChangedError) Error() string { return "price changed" }
func (e *PriceChangedError) Unwrap() error { return ErrPriceChanged }

// DuplicateError names the field that collided.
type DuplicateError struct {
	Field   string
	Value   string
	Message string
}

func (e *DuplicateError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "duplicate: " + e.Field
}
func (e *DuplicateError) Unwrap() error { return ErrDuplicate }

// InvoiceFormatError is returned as ErrInvoiceFormatConflict. §6.6 guard 2: changing
// the template in a way that re-renders already-issued numbers would eventually produce
// a duplicate invoice_no and trip transactions_store_invoice_key in production.
type InvoiceFormatError struct {
	Format      string
	Sample      string
	CurrentForm string
}

func (e *InvoiceFormatError) Error() string {
	return "invoice format change conflicts with issued numbers"
}
func (e *InvoiceFormatError) Unwrap() error { return ErrInvoiceFormatConflict }

// BusinessDateError is returned as ErrBusinessDateOutOfRange (§6.5). A device clock can
// drift in either direction, so the window is enforced rather than trusted.
type BusinessDateError struct {
	Got      string
	Earliest string
	Latest   string
	Reason   string // "older_than_window" | "in_the_future"
}

func (e *BusinessDateError) Error() string {
	return fmt.Sprintf("business date %s is outside [%s, %s] (%s)",
		e.Got, e.Earliest, e.Latest, e.Reason)
}
func (e *BusinessDateError) Unwrap() error { return ErrBusinessDateOutOfRange }

// StateConflictError describes an illegal transition, e.g. refunding a voided sale.
type StateConflictError struct {
	Message string
	Current string
}

func (e *StateConflictError) Error() string { return e.Message }
func (e *StateConflictError) Unwrap() error { return ErrStateConflict }
