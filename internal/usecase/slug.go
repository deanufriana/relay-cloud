package usecase

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func Slugify(s string) string {
	var b strings.Builder
	lastDash := true // suppress a leading dash
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		default:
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

// NormaliseCode lower-cases and strips non-ASCII/invalid chars (no transliteration, §5.4).
func NormaliseCode(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = invalidCodeChars.ReplaceAllString(s, "-")
	s = repeatDash.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 64 {
		s = strings.Trim(s[:64], "-")
	}
	return s
}

// FormatGeneratedCode formats auto-generated product codes as BRG-001 (§6.3).
func FormatGeneratedCode(n int64) string {
	if n < 1 {
		n = 1
	}
	return fmt.Sprintf("BRG-%03d", n)
}

// UniqueSlug appends a numeric suffix on collision (§9.4).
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
		candidate := base + "-" + strconv.Itoa(i)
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
