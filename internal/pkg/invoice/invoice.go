// Package invoice renders invoice numbers purely from templates (§6.6).
// Reset period is derived from the template, never stored separately (§15.1).
package invoice

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const DefaultPrefix = "INV"                    // §5.0
const DefaultFormat = "INV-{YYYYMMDD}-{seq:4}" // §5.4, §15.3
const DefaultSeqWidth = 4

var (
	ErrUnknownPlaceholder = errors.New("invoice: unknown placeholder")
	ErrBadPlaceholder     = errors.New("invoice: malformed placeholder")
	ErrBadSeqWidth        = errors.New("invoice: seq width must be 1..10")
	ErrNoSequence         = errors.New("invoice: template must contain {seq} or {seq:N}")
)

var known = map[string]bool{
	"prefix": true, "YYYY": true, "YY": true, "MM": true, "DD": true,
	"YYYYMM": true, "YYYYMMDD": true, "seq": true,
}

// Validate checks a template without rendering it (§6.6).
func Validate(format string) error {
	if strings.TrimSpace(format) == "" {
		return fmt.Errorf("%w: template is empty", ErrBadPlaceholder)
	}
	hasSeq := false
	_, err := walk(format, func(_ *strings.Builder, name, arg string) error {
		if !known[name] {
			return fmt.Errorf("%w: {%s}", ErrUnknownPlaceholder, name)
		}
		if name != "seq" {
			return nil
		}
		hasSeq = true
		if arg != "" {
			w, convErr := strconv.Atoi(arg)
			if convErr != nil || w < 1 || w > 10 {
				return fmt.Errorf("%w: {seq:%s}", ErrBadSeqWidth, arg)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !hasSeq {
		return ErrNoSequence
	}
	return nil
}

// Render expands format at t for 1-based seq.
func Render(format string, t time.Time, seq int64, seqWidth int) (string, error) {
	if err := Validate(format); err != nil {
		return "", err
	}
	if seq < 1 {
		seq = 1
	}
	if seqWidth < 1 || seqWidth > 10 {
		seqWidth = DefaultSeqWidth
	}

	out, err := walk(format, func(b *strings.Builder, name, arg string) error {
		switch name {
		case "prefix":
			b.WriteString(DefaultPrefix)
		case "YYYY":
			b.WriteString(t.Format("2006"))
		case "YY":
			b.WriteString(t.Format("06"))
		case "MM":
			b.WriteString(t.Format("01"))
		case "DD":
			b.WriteString(t.Format("02"))
		case "YYYYMM":
			b.WriteString(t.Format("200601"))
		case "YYYYMMDD":
			b.WriteString(t.Format("20060102"))
		case "seq":
			w := seqWidth
			if arg != "" {
				// {seq:N} overrides the store default, per §6.6.
				n, convErr := strconv.Atoi(arg)
				if convErr != nil {
					return fmt.Errorf("%w: {seq:%s}", ErrBadPlaceholder, arg)
				}
				w = n
			}
			b.WriteString(padSeq(seq, w))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return out, nil
}

// PeriodKey derives the reset bucket; check {YYYYMMDD} before {YYYYMM} and {YYYY} before {YY}.
func PeriodKey(format string, t time.Time) string {
	switch {
	case strings.Contains(format, "{YYYYMMDD}"):
		return t.Format("2006-01-02")
	case strings.Contains(format, "{DD}"):
		return t.Format("2006-01-02")
	case strings.Contains(format, "{YYYYMM}"):
		return t.Format("2006-01")
	case strings.Contains(format, "{MM}"):
		return t.Format("2006-01")
	case strings.Contains(format, "{YYYY}"):
		return t.Format("2006")
	case strings.Contains(format, "{YY}"):
		return t.Format("06")
	default:
		// No date placeholder: the counter never resets.
		return PeriodAll
	}
}

const PeriodAll = "all"

func padSeq(seq int64, width int) string {
	return fmt.Sprintf("%0*d", width, seq)
}

func walk(format string, fn func(b *strings.Builder, name, arg string) error) (string, error) {
	var b strings.Builder
	for i := 0; i < len(format); {
		if format[i] != '{' {
			b.WriteByte(format[i])
			i++
			continue
		}
		end := strings.IndexByte(format[i:], '}')
		if end < 0 {
			return "", fmt.Errorf("%w: unclosed '{'", ErrBadPlaceholder)
		}
		token := format[i+1 : i+end]
		i += end + 1

		name, arg, err := parseToken(token)
		if err != nil {
			return "", err
		}
		if err := fn(&b, name, arg); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}

func parseToken(token string) (name, arg string, err error) {
	switch {
	case token == "":
		return "", "", fmt.Errorf("%w: empty placeholder", ErrBadPlaceholder)
	case strings.ContainsAny(token, "{}"):
		// e.g. "INV-{YYYYMMDD-{seq:4": a nested or unclosed brace.
		return "", "", fmt.Errorf("%w: {%s}", ErrBadPlaceholder, token)
	}
	if head, tail, found := strings.Cut(token, ":"); found {
		// Only {seq:N} takes an argument; {MM:2} is a typo, not a feature.
		if head != "seq" {
			return "", "", fmt.Errorf("%w: {%s}", ErrUnknownPlaceholder, token)
		}
		return "seq", tail, nil
	}
	return token, "", nil
}

// ShapeMarker stands in for a maximal run of digits inside a rendered invoice number.
const ShapeMarker = "\x00"

// Skeleton returns the shape compared against issued numbers by §6.6 guard 2.
func Skeleton(format string) string {
	if err := Validate(format); err != nil {
		return ""
	}
	rendered, err := walk(format, func(b *strings.Builder, name, arg string) error {
		switch name {
		case "YYYY":
			b.WriteString("2026")
		case "YY":
			b.WriteString("26")
		case "MM":
			b.WriteString("10")
		case "DD":
			b.WriteString("03")
		case "YYYYMM":
			b.WriteString("202610")
		case "YYYYMMDD":
			b.WriteString("20261003")
		case "prefix":
			b.WriteString(DefaultPrefix)
		case "seq":
			// dropped: SplitTrailingDigits removes the sequence before comparing.
		}
		return nil
	})
	if err != nil {
		return ""
	}
	return CollapseShape(rendered)
}

func CollapseShape(s string) string {
	var b strings.Builder
	prevDigit := false
	for _, r := range s {
		digit := r >= '0' && r <= '9'
		switch {
		case !digit:
			b.WriteRune(r)
			prevDigit = false
		case !prevDigit:
			b.WriteString(ShapeMarker)
			prevDigit = true
		}
	}
	return b.String()
}

func SplitTrailingDigits(s string) (prefix, digits string) {
	i := len(s)
	for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
		i--
	}
	return s[:i], s[i:]
}
