// Package domain holds pure entities, value objects and error sentinels (§4.1).
// Must not import net/http, gin or pgx.
package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors mapped to HTTP statuses in httpx (§8.6).
var (
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrInvalidCredentials     = errors.New("invalid credentials") // vague to avoid user enumeration
	ErrEmailNotVerified       = errors.New("email not verified")
	ErrForbidden              = errors.New("forbidden")
	ErrStoreAccessDenied      = errors.New("store access denied")
	ErrSeatExhausted          = errors.New("license terminal seats exhausted")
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

// FieldError is one entry of RFC 9457 `errors[]` (§8.2).
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Message string
	Fields  []FieldError
}

func (e *ValidationError) Error() string { return e.Message }
func (e *ValidationError) Unwrap() error { return ErrValidation }

func NewValidation(msg string, fields ...FieldError) *ValidationError {
	return &ValidationError{Message: msg, Fields: fields}
}

type StockShortfall struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Requested int    `json:"requested"`
	Available int    `json:"available"`
}

type StockError struct {
	Items []StockShortfall
}

func (e *StockError) Error() string { return "insufficient stock" }
func (e *StockError) Unwrap() error { return ErrInsufficientStock }

// InactiveProductError wraps ErrInactiveProduct (§6.3).
type InactiveProductError struct {
	ProductID   string
	ProductName string
}

func (e *InactiveProductError) Error() string { return "product is inactive: " + e.ProductName }
func (e *InactiveProductError) Unwrap() error { return ErrInactiveProduct }

// PriceChangedError wraps ErrPriceChanged (§6.1).
type PriceChangedError struct {
	ProductID    string
	ProductName  string
	SentPrice    int64
	CurrentPrice int64
}

func (e *PriceChangedError) Error() string { return "price changed" }
func (e *PriceChangedError) Unwrap() error { return ErrPriceChanged }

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

// InvoiceFormatError wraps ErrInvoiceFormatConflict (§6.6 guard 2).
type InvoiceFormatError struct {
	Format      string
	Sample      string
	CurrentForm string
}

func (e *InvoiceFormatError) Error() string {
	return "invoice format change conflicts with issued numbers"
}
func (e *InvoiceFormatError) Unwrap() error { return ErrInvoiceFormatConflict }

// BusinessDateError wraps ErrBusinessDateOutOfRange (§6.5).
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

type StateConflictError struct {
	Message string
	Current string
}

func (e *StateConflictError) Error() string { return e.Message }
func (e *StateConflictError) Unwrap() error { return ErrStateConflict }
