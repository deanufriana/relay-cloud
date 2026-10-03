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
func ValidatePassword(pw string) error {
	var fields []domain.FieldError
	if len(pw) < MinPasswordLength {
		fields = append(fields, domain.FieldError{
			Field: "password", Message: fmt.Sprintf("must be at least %d characters", MinPasswordLength),
		})
	}
	if len(pw) > MaxPasswordLength {
		fields = append(fields, domain.FieldError{
			Field: "password", Message: fmt.Sprintf("must be at most %d bytes", MaxPasswordLength),
		})
	}
	if len(fields) > 0 {
		return domain.NewValidation("invalid password", fields...)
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

// asValidation is a tiny errors.As helper kept local so this package does not import
// the usecase package's error plumbing.
func asValidation(err error, target **domain.ValidationError) bool {
	ve, ok := err.(*domain.ValidationError)
	if ok {
		*target = ve
	}
	return ok
}
