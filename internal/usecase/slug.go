package usecase

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

// Slugify turns a display name into a URL and database safe slug.
//
// The frontend is Indonesian and product names are things like "Ocha 500ml" or
// "Roti Bakar Koklat", so this must handle spaces, digits, and mixed case, and it must
// produce something a human recognises rather than a hash.
func Slugify(s string) string {
	var b strings.Builder
	lastDash := true // suppress a leading dash
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		default:
			// Everything else - spaces, punctuation, slashes - becomes a single dash.
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

var (
	invalidCodeChars = regexp.MustCompile(`[^a-z0-9._@-]`)
	repeatDash       = regexp.MustCompile(`-{2,}`)
)

// NormaliseCode prepares a user-supplied product code.
//
// Uniqueness is enforced by the database, case-insensitively (§5.4), so the code is stored
// lower-cased to keep the printed receipt and the stored value identical.
//
// Non-ASCII characters are REPLACED, not transliterated: "Café" becomes "caf-" rather than
// "cafe". Codes are typed by an operator into a Latin keyboard, so transliteration would
// be machinery for a case that barely occurs, and silently guessing at a user's intent in
// a UNIQUE column is worse than producing a visibly wrong code that returns a clear 409.
func NormaliseCode(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = invalidCodeChars.ReplaceAllString(s, "-")
	// Collapse the runs that replacing adjacent non-ASCII characters can produce, so
	// "Ação" yields "a-o" rather than "a--o".
	s = repeatDash.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 64 {
		s = strings.Trim(s[:64], "-")
	}
	return s
}

// FormatGeneratedCode is the §6.3 auto-code: BRG-001.
func FormatGeneratedCode(n int64) string {
	if n < 1 {
		n = 1
	}
	// %03d means at least three digits, and longer numbers grow rather than wrap.
	digits := itoa64(n)
	for len(digits) < 3 {
		digits = "0" + digits
	}
	return "BRG-" + digits
}

// UniqueSlug appends a numeric suffix until the slug is not taken. §9.4 requires a
// collision suffix rather than an error: two cashiers naming things the same is routine.
func UniqueSlug(base string, exists func(slug string) (bool, error)) (string, error) {
	if base == "" {
		base = "item"
	}
	taken, err := exists(base)
	if err != nil {
		return "", err
	}
	if !taken {
		return base, nil
	}
	for i := 2; i < 1000; i++ {
		candidate := base + "-" + itoa64(int64(i))
		taken, err := exists(candidate)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
	return "", errors.New("could not derive a unique slug")
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}
