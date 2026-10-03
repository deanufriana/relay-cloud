// Package money holds the only money arithmetic in the codebase (PRD §5.1).
//
// Rules that are MUSTs, not style:
//
//   - Amounts are int64 whole rupiah. float64 must never appear in a money path.
//   - Rounding is half-up to whole rupiah, never banker's rounding and never
//     math.Round (which rounds half away from zero).
//   - Formatting is a frontend concern; the API never emits "Rp 12.000".
package money

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// RateScale is the fixed-point scale for tax rates. stores.tax_rate is numeric(5,4),
// so 0.1100 is carried in memory as 1100 basis points. Keeping the rate in integers
// is what lets tax stay exact: 23400 * 1100 / 10000 is 2574 with no rounding drift.
const RateScale = 10_000

// MaxAmount guards against untrusted magnitudes reaching the multiplication paths.
// Real IDR turnover tops out around 9e12 for any real store, so this leaves three
// orders of magnitude of headroom while keeping amount*rate far inside int64.
const MaxAmount int64 = 9_000_000_000_000

var (
	ErrTooLarge     = errors.New("money: amount exceeds the supported maximum")
	ErrBadRate      = errors.New("money: rate must be a fraction between 0 and 1 with at most 4 decimals")
	ErrBadRateScale = errors.New("money: basis-point rate out of range")
)

// Percent returns round_half_up(amount * rate / 100).
//
// Rows 4 and 5 of the §5.1 table (101*50% → 51, 1*50% → 1) are the cases that fail
// under half-even rounding, which is why the remainder bump is explicit.
func Percent(amount, rate int64) int64 {
	return (amount*rate + 50) / 100
}

// RoundTo rounds half-up to the nearest multiple of step. step <= 0 disables
// rounding, matching price_rounding = 0 ("none").
func RoundTo(amount, step int64) int64 {
	if step <= 0 {
		return amount
	}
	return ((amount + step/2) / step) * step
}

// Tax returns round_half_up(amount * rateBP / 10000) for a numeric(5,4) tax rate
// carried as basis points.
func Tax(amount, rateBP int64) int64 {
	return (amount*rateBP + RateScale/2) / RateScale
}

// Average returns round_half_up(total / count), and 0 when count is zero. Used for
// avg_transaction (§6.4), which must not divide by zero on a quiet day.
func Average(total, count int64) int64 {
	if count <= 0 {
		return 0
	}
	return (total + count/2) / count
}

// Percentage returns round_half_up(part / whole * 100), 0 when whole is 0. Used for
// report percentages that the frontend currently hardcodes (§12.5).
func Percentage(part, whole int64) int64 {
	if whole <= 0 {
		return 0
	}
	return (part*100 + whole/2) / whole
}

// DiscountKind enumerates the only two discount types v1 supports (§2.2).
type DiscountKind string

const (
	DiscountPercent DiscountKind = "percent"
	DiscountFixed   DiscountKind = "fixed"
)

// Discount implements §6.1 step 2: a percentage discount rounds half-up, a fixed
// discount is capped at the subtotal so the result can never go negative.
func Discount(subtotal int64, kind DiscountKind, value int64) int64 {
	if value <= 0 {
		return 0
	}
	switch kind {
	case DiscountPercent:
		if value > 100 {
			value = 100
		}
		return Percent(subtotal, value)
	default: // fixed
		if value > subtotal {
			return subtotal
		}
		return value
	}
}

// PercentToBP converts a whole-number percentage (10 for "10%") into basis points
// (1000), so a discount and a tax rate share one arithmetic path.
func PercentToBP(percent int64) int64 { return percent * (RateScale / 100) }

// CheckedMulDivHalfUp is Percent with an explicit overflow guard, for values that
// arrive from an untrusted client. It fails loudly instead of silently wrapping.
func CheckedMulDivHalfUp(amount, mul, div int64) (int64, error) {
	if amount < 0 || mul < 0 || div <= 0 {
		return 0, fmt.Errorf("money: invalid operands amount=%d mul=%d div=%d", amount, mul, div)
	}
	if amount > MaxAmount {
		return 0, ErrTooLarge
	}
	if mul != 0 && amount > math.MaxInt64/mul {
		return 0, ErrTooLarge
	}
	return (amount*mul + div/2) / div, nil
}

// ParseRateBP reads a numeric(5,4) decimal string such as "0.1100" into basis
// points. Only fractions in [0,1] are accepted: stores.tax_rate is a fraction, and
// silently accepting 11 as "11%" would be a 100x tax error.
func ParseRateBP(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrBadRate
	}
	neg := false
	if s[0] == '-' {
		neg, s = true, s[1:]
	}
	intPart, fracPart, _ := strings.Cut(s, ".")
	if intPart == "" {
		return 0, ErrBadRate
	}
	whole := int64(0)
	for _, r := range intPart {
		if r < '0' || r > '9' {
			return 0, ErrBadRate
		}
		whole = whole*10 + int64(r-'0')
		if whole > MaxAmount {
			return 0, ErrBadRate
		}
	}
	if len(fracPart) > 4 {
		return 0, ErrBadRate
	}
	frac := int64(0)
	for i := 0; i < 4; i++ {
		frac *= 10
		if i < len(fracPart) {
			c := fracPart[i]
			if c < '0' || c > '9' {
				return 0, ErrBadRate
			}
			frac += int64(c - '0')
		}
	}
	bp := whole*RateScale + frac
	if neg {
		bp = -bp
	}
	if bp < 0 || bp > RateScale {
		return 0, ErrBadRateScale
	}
	return bp, nil
}

// FormatRateBP renders basis points back as a numeric(5,4) literal for the API and
// for INSERT ... ::numeric casts. Keeps the wire value exact and stable-width.
func FormatRateBP(bp int64) string {
	return fmt.Sprintf("%d.%04d", bp/RateScale, bp%RateScale)
}
