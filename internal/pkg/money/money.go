// Package money holds the only money arithmetic in the codebase (§5.1).
// All amounts are int64 whole rupiah with explicit half-up rounding (never float64 or math.Round).
package money

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// RateScale scales numeric(5,4) tax rates to basis points (0.1100 -> 1100).
const RateScale = 10_000

const MaxAmount int64 = 9_000_000_000_000

var (
	ErrTooLarge     = errors.New("money: amount exceeds the supported maximum")
	ErrBadRate      = errors.New("money: rate must be a fraction between 0 and 1 with at most 4 decimals")
	ErrBadRateScale = errors.New("money: basis-point rate out of range")
)

// Percent returns round_half_up(amount * rate / 100) (§5.1: 101*50% -> 51, 1*50% -> 1).
func Percent(amount, rate int64) int64 {
	return (amount*rate + 50) / 100
}

// RoundTo rounds half-up to step; step <= 0 disables rounding.
func RoundTo(amount, step int64) int64 {
	if step <= 0 {
		return amount
	}
	return ((amount + step/2) / step) * step
}

func Tax(amount, rateBP int64) int64 {
	return (amount*rateBP + RateScale/2) / RateScale
}

// Average returns round_half_up(total / count), or 0 when count <= 0 (§6.4).
func Average(total, count int64) int64 {
	if count <= 0 {
		return 0
	}
	return (total + count/2) / count
}

// Percentage returns round_half_up(part / whole * 100), or 0 when whole <= 0 (§12.5).
func Percentage(part, whole int64) int64 {
	if whole <= 0 {
		return 0
	}
	return (part*100 + whole/2) / whole
}

// DiscountKind (§2.2).
type DiscountKind string

const (
	DiscountPercent DiscountKind = "percent"
	DiscountFixed   DiscountKind = "fixed"
)

// Discount rounds percent half-up and caps fixed at subtotal (§6.1 step 2).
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

func PercentToBP(percent int64) int64 { return percent * (RateScale / 100) }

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

// ParseRateBP parses a decimal fraction in [0,1] (e.g. "0.1100") to basis points.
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
	for i := range 4 {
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

func FormatRateBP(bp int64) string {
	return fmt.Sprintf("%d.%04d", bp/RateScale, bp%RateScale)
}
