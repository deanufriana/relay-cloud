// Package domain holds pure entities, value objects and error sentinels.
//
// Layering rule (PRD §4.1): this package must not import net/http, gin or pgx. The one
// deliberate exception is github.com/google/uuid, which is a dependency-free [16]byte
// value type with no I/O; every repository and usecase signature needs an ID type, and
// inventing a second one would only add conversion noise.
package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors. Every cross-package failure is one of these (PRD §8.6); the http
// layer maps them to status codes and never inspects driver errors directly.
var (
	// ErrUnauthenticated -> 401 UNAUTHENTICATED
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrInvalidCredentials -> 401 INVALID_CREDENTIALS. Deliberately vague so the
	// response cannot reveal whether a username exists.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrForbidden -> 403 FORBIDDEN
	ErrForbidden = errors.New("forbidden")
	// ErrStoreAccessDenied -> 403 STORE_ACCESS_DENIED
	ErrStoreAccessDenied = errors.New("store access denied")
	// ErrNotFound -> 404 NOT_FOUND. Also returned for "exists but not yours", to
	// prevent enumeration (§8.3).
	ErrNotFound = errors.New("not found")
	// ErrValidation -> 400 VALIDATION_ERROR
	ErrValidation = errors.New("validation failed")
	// ErrDuplicate -> 409 DUPLICATE
	ErrDuplicate = errors.New("duplicate")
	// ErrInsufficientStock -> 409 INSUFFICIENT_STOCK
	ErrInsufficientStock = errors.New("insufficient stock")
	// ErrPriceChanged -> 409 PRICE_CHANGED
	ErrPriceChanged = errors.New("price changed")
	// ErrIdempotencyMismatch -> 409 IDEMPOTENCY_KEY_REUSED
	ErrIdempotencyMismatch = errors.New("idempotency key reused with a different body")
	// ErrStateConflict -> 409 STATE_CONFLICT
	ErrStateConflict = errors.New("state conflict")
	// ErrInvoiceFormatConflict -> 409 INVOICE_FORMAT_CONFLICT
	ErrInvoiceFormatConflict = errors.New("invoice format change conflicts with issued numbers")
	// ErrInsufficientPayment -> 422 INSUFFICIENT_PAYMENT
	ErrInsufficientPayment = errors.New("insufficient payment")
	// ErrInactiveProduct -> 422 PRODUCT_INACTIVE
	ErrInactiveProduct = errors.New("product is inactive")
	// ErrBusinessDateOutOfRange -> 422 BUSINESS_DATE_OUT_OF_RANGE
	ErrBusinessDateOutOfRange = errors.New("business date out of range")
	// ErrBizRule -> 422 BIZ_RULE_VIOLATION
	ErrBizRule = errors.New("business rule violation")
	// ErrMaxDiscount -> 409 with code BIZ_RULE_VIOLATION (§6.1 step 4). The PRD mandates the
	// 409 status but §8.3 lists no matching code, so the status follows §6.1 and the code
	// follows §8.3. Recorded as a spec conflict in the README.
	ErrMaxDiscount = errors.New("discount exceeds the configured maximum")
	// ErrPayloadTooLarge -> 413 PAYLOAD_TOO_LARGE
	ErrPayloadTooLarge = errors.New("payload too large")
	// ErrUnsupportedMediaType -> 415 UNSUPPORTED_MEDIA_TYPE
	ErrUnsupportedMediaType = errors.New("unsupported media type")
	// ErrRateLimited -> 429 RATE_LIMITED
	ErrRateLimited = errors.New("rate limited")
	// ErrSyncBlocked -> 403, the owner kill switch in §7.12
	ErrSyncBlocked = errors.New("device is blocked from syncing")
	// ErrServiceUnavailable -> 503, safe to retry
	ErrServiceUnavailable = errors.New("service unavailable")
	// ErrInternal -> 500, never leak internals
	ErrInternal = errors.New("internal error")
	// ErrNotImplemented -> 501 NOT_IMPLEMENTED. Used where a capability is deliberately
	// absent rather than broken, e.g. PDF receipts and password reset without SMTP. Saying
	// so is better than a 200 with an empty body.
	ErrNotImplemented = errors.New("not implemented")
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
