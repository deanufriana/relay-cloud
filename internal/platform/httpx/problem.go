// Package httpx holds transport-level helpers shared by the http adapter: the RFC 9457
// problem document, the success envelope, pagination, idempotency hashing, rate limiting
// and a minimal Prometheus registry (PRD §8, §11.3).
package httpx

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/domain"
)

// Problem is the RFC 9457 body of §8.2. `code` is the stable machine-readable contract
// the frontend codes against, so it is the field that matters most.
type Problem struct {
	Type      string              `json:"type"`
	Title     string              `json:"title"`
	Status    int                 `json:"status"`
	Code      string              `json:"code"`
	Detail    string              `json:"detail,omitempty"`
	Instance  string              `json:"instance,omitempty"`
	Errors    []domain.FieldError `json:"errors,omitempty"`
	RequestID string              `json:"requestId,omitempty"`

	// Extra carries the machine-readable payload specific to a code, e.g. currentPrice
	// on PRICE_CHANGED or the offending products on INSUFFICIENT_STOCK.
	Extra map[string]any `json:"-"`
}

// MarshalJSON flattens the code-specific payload into the same object, so the frontend
// reads one shape rather than nesting.
func (p Problem) MarshalJSON() ([]byte, error) {
	base := map[string]any{
		"type":   p.Type,
		"title":  p.Title,
		"status": p.Status,
		"code":   p.Code,
	}
	if p.Detail != "" {
		base["detail"] = p.Detail
	}
	if p.Instance != "" {
		base["instance"] = p.Instance
	}
	if len(p.Errors) > 0 {
		base["errors"] = p.Errors
	}
	if p.RequestID != "" {
		base["requestId"] = p.RequestID
	}
	for k, v := range p.Extra {
		if _, clash := base[k]; !clash {
			base[k] = v
		}
	}
	return json.Marshal(base, json.Deterministic(true))
}

// Code catalogue from §8.3. Keep in sync with api/openapi.yaml.
const (
	CodeValidation            = "VALIDATION_ERROR"
	CodeUnauthenticated       = "UNAUTHENTICATED"
	CodeInvalidCredentials    = "INVALID_CREDENTIALS"
	CodeForbidden             = "FORBIDDEN"
	CodeStoreAccessDenied     = "STORE_ACCESS_DENIED"
	CodeSeatExhausted         = "SEAT_EXHAUSTED"
	CodeNotFound              = "NOT_FOUND"
	CodeDuplicate             = "DUPLICATE"
	CodeInsufficientStock     = "INSUFFICIENT_STOCK"
	CodePriceChanged          = "PRICE_CHANGED"
	CodeIdempotencyKeyReused  = "IDEMPOTENCY_KEY_REUSED"
	CodeStateConflict         = "STATE_CONFLICT"
	CodeInvoiceFormatConflict = "INVOICE_FORMAT_CONFLICT"
	CodePayloadTooLarge       = "PAYLOAD_TOO_LARGE"
	CodeUnsupportedMediaType  = "UNSUPPORTED_MEDIA_TYPE"
	CodeInsufficientPayment   = "INSUFFICIENT_PAYMENT"
	CodeProductInactive       = "PRODUCT_INACTIVE"
	CodeBusinessDateRange     = "BUSINESS_DATE_OUT_OF_RANGE"
	CodeBizRuleViolation      = "BIZ_RULE_VIOLATION"
	CodeRateLimited           = "RATE_LIMITED"
	CodeNotImplemented        = "NOT_IMPLEMENTED"
	CodeInternal              = "INTERNAL_ERROR"
	CodeServiceUnavailable    = "SERVICE_UNAVAILABLE"
)

// statusFor maps a domain sentinel to its HTTP status and machine code (PRD §8.6).
func statusFor(err error) (status int, code, title string) {
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized, CodeInvalidCredentials, "Invalid credentials"
	case errors.Is(err, domain.ErrUnauthenticated):
		return http.StatusUnauthorized, CodeUnauthenticated, "Unauthenticated"
	case errors.Is(err, domain.ErrStoreAccessDenied):
		return http.StatusForbidden, CodeStoreAccessDenied, "Store access denied"
	case errors.Is(err, domain.ErrSeatExhausted):
		return http.StatusForbidden, CodeSeatExhausted, "Terminal seats full"
	case errors.Is(err, domain.ErrEmailNotVerified):
		return http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email not verified"
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, CodeForbidden, "Forbidden"
	case errors.Is(err, domain.ErrSyncBlocked):
		return http.StatusForbidden, CodeForbidden, "Device sync blocked"
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, CodeNotFound, "Not found"
	case errors.Is(err, domain.ErrInsufficientStock):
		return http.StatusConflict, CodeInsufficientStock, "Insufficient stock"
	case errors.Is(err, domain.ErrPriceChanged):
		return http.StatusConflict, CodePriceChanged, "Price changed"
	case errors.Is(err, domain.ErrIdempotencyMismatch):
		return http.StatusConflict, CodeIdempotencyKeyReused, "Idempotency key reused"
	case errors.Is(err, domain.ErrInvoiceFormatConflict):
		return http.StatusConflict, CodeInvoiceFormatConflict, "Invoice format conflict"
	case errors.Is(err, domain.ErrStateConflict):
		return http.StatusConflict, CodeStateConflict, "State conflict"
	case errors.Is(err, domain.ErrDuplicate):
		return http.StatusConflict, CodeDuplicate, "Duplicate"
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest, CodeValidation, "Validation failed"
	case errors.Is(err, domain.ErrPayloadTooLarge):
		return http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Payload too large"
	case errors.Is(err, domain.ErrUnsupportedMediaType):
		return http.StatusUnsupportedMediaType, CodeUnsupportedMediaType, "Unsupported media type"
	case errors.Is(err, domain.ErrInsufficientPayment):
		return http.StatusUnprocessableEntity, CodeInsufficientPayment, "Insufficient payment"
	case errors.Is(err, domain.ErrInactiveProduct):
		return http.StatusUnprocessableEntity, CodeProductInactive, "Product is inactive"
	case errors.Is(err, domain.ErrBusinessDateOutOfRange):
		return http.StatusUnprocessableEntity, CodeBusinessDateRange, "Business date out of range"
	case errors.Is(err, domain.ErrMaxDiscount):
		// 409 per §6.1 step 4, carrying the §8.3 business-rule code.
		return http.StatusConflict, CodeBizRuleViolation, "Discount too large"
	case errors.Is(err, domain.ErrBizRule):
		return http.StatusUnprocessableEntity, CodeBizRuleViolation, "Business rule violation"
	case errors.Is(err, domain.ErrRateLimited):
		return http.StatusTooManyRequests, CodeRateLimited, "Too many requests"
	case errors.Is(err, domain.ErrServiceUnavailable):
		return http.StatusServiceUnavailable, CodeServiceUnavailable, "Service unavailable"
	case errors.Is(err, domain.ErrNotImplemented):
		// A capability that is deliberately absent, not broken. Saying so beats a 200 with
		// an empty body, which reads as success and leaves the caller stuck.
		return http.StatusNotImplemented, CodeNotImplemented, "Not implemented"
	default:
		return http.StatusInternalServerError, CodeInternal, "Internal error"
	}
}

// Fail writes the problem document for err. Internal errors never leak their message.
func Fail(c *gin.Context, err error) {
	status, code, title := statusFor(err)
	p := Problem{
		Type:      "https://tunaique.app/problems/" + codeToSlug(code),
		Title:     title,
		Status:    status,
		Code:      code,
		Instance:  c.FullPath(),
		RequestID: RequestID(c),
	}

	if ve, ok := errors.AsType[*domain.ValidationError](err); ok {
		p.Detail = ve.Message
		p.Errors = ve.Fields
	} else if se, ok := errors.AsType[*domain.StockError](err); ok {
		p.Detail = "Stok tidak mencukupi untuk beberapa produk."
		p.Extra = map[string]any{"items": se.Items}
	} else if pe, ok := errors.AsType[*domain.PriceChangedError](err); ok {
		p.Detail = "Harga produk berubah."
		p.Extra = map[string]any{
			"productId": pe.ProductID, "productName": pe.ProductName,
			"sentPrice": pe.SentPrice, "currentPrice": pe.CurrentPrice,
		}
	} else if de, ok := errors.AsType[*domain.DuplicateError](err); ok {
		p.Detail = de.Error()
		p.Errors = []domain.FieldError{{Field: de.Field, Message: de.Error()}}
	} else if ce, ok := errors.AsType[*domain.StateConflictError](err); ok {
		p.Detail = ce.Message
	} else if fe, ok := errors.AsType[*domain.InvoiceFormatError](err); ok {
		p.Detail = "Perubahan format invoice tidak cocok dengan nomor yang sudah terbit."
		p.Extra = map[string]any{
			"proposedFormat": fe.Format, "sampleInvoiceNo": fe.Sample,
			"currentShape": fe.CurrentForm,
		}
	} else if status == http.StatusInternalServerError {
		// The detail is intentionally generic; the requestId is the only handle an
		// operator has, and it appears in the logs.
		p.Detail = "Terjadi kesalahan pada server."
	} else {
		p.Detail = err.Error()
	}

	c.Header("Content-Type", "application/problem+json")
	// Attach the error so the access log records the cause. Without this a 5xx is
	// unactionable: the response is deliberately masked for the client, so the log is the
	// only place the real failure can be recovered from.
	_ = c.Error(err)
	c.AbortWithStatusJSON(status, p)
}

// codeToSlug turns SCREAMING_SNAKE into a kebab slug for the problem `type` URI:
// VALIDATION_ERROR -> validation-error.
//
// Every Code constant is pure [A-Z_], no digits, lowercase or camel humps, so a plain
// replace of the separator is the whole job. If a code ever grows a digit or a lowercase
// run, this needs the word-boundary logic back rather than silently mis-slugging.
func codeToSlug(code string) string {
	return strings.ToLower(strings.ReplaceAll(code, "_", "-"))
}
