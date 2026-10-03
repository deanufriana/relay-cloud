// Package validation holds primitive input rules shared across layers. Handlers bind and
// shape-check DTOs (PRD §14.2); this package enforces the rules that are business meaning
// rather than transport shape, so a usecase called from a non-HTTP path is still guarded.
//
// It must not import usecase: composite validation that needs a usecase input struct
// lives next to that struct instead.
package validation

import (
	"fmt"
	"strings"
	"unicode"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// MinPasswordLength is §11.2.
const MinPasswordLength = 8

// MaxPasswordLength guards bcrypt: input longer than 72 bytes is silently truncated by
// bcrypt, which would make two different passwords equivalent.
const MaxPasswordLength = 72

// ValidatePassword enforces §11.2 and the bcrypt 72-byte rule.
//
// The two rules are mutually exclusive, so at most one FieldError is ever produced. The
// message must carry the rule itself, not a summary: Register and CreateUser flatten this
// with err.Error() into a parent ValidationError, and a summary ("invalid password") throws
// away the constraint the client needs to fix the field. Unwrap still yields ErrValidation,
// so the endpoints that return this error directly stay 400 with the field detail attached.
func ValidatePassword(pw string) error {
	switch {
	case len(pw) < MinPasswordLength:
		msg := fmt.Sprintf("must be at least %d characters", MinPasswordLength)
		return domain.NewValidation(msg, domain.FieldError{Field: "password", Message: msg})
	case len(pw) > MaxPasswordLength:
		msg := fmt.Sprintf("must be at most %d bytes", MaxPasswordLength)
		return domain.NewValidation(msg, domain.FieldError{Field: "password", Message: msg})
	}
	return nil
}

// ValidateUsername keeps handles to characters that survive a URL and a spreadsheet.
func ValidateUsername(u string) error {
	u = strings.TrimSpace(u)
	if u == "" {
		return fmt.Errorf("is required")
	}
	if len(u) < 3 || len(u) > 64 {
		return fmt.Errorf("must be 3..64 characters")
	}
	for _, r := range u {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '_' && r != '-' && r != '@' {
			return fmt.Errorf("may contain letters, digits and . _ - @ only")
		}
	}
	return nil
}

// ValidateEmail is a pragmatic check, not RFC 5322.
func ValidateEmail(e string) error {
	e = strings.TrimSpace(e)
	if e == "" {
		return fmt.Errorf("is required")
	}
	at := strings.IndexByte(e, '@')
	if at <= 0 || at == len(e)-1 {
		return fmt.Errorf("must be a valid email address")
	}
	if strings.Count(e, "@") != 1 {
		return fmt.Errorf("must be a valid email address")
	}
	domain := e[at+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return fmt.Errorf("must be a valid email address")
	}
	if len(e) > 254 {
		return fmt.Errorf("is too long")
	}
	return nil
}
