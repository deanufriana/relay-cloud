package money

import (
	"errors"
	"fmt"
)

// PaymentMethod is the only two values v1 supports (§5.4).
type PaymentMethod string

const (
	Cash PaymentMethod = "cash"
	QRIS PaymentMethod = "qris"
)

// PriceInput is primitive-only so checkout math stays reusable offline (§6.1).
type PriceInput struct {
	Subtotal int64

	DiscountType  DiscountKind
	DiscountValue int64
	MaxDiscount   int64 // rupiah cap when > 0

	TaxRateBP    int64 // basis points (0.1100 -> 1100); 0 disables tax (no separate flag)
	RoundingStep int64 // 0 disables; otherwise 10/50/100/1000

	PaymentMethod PaymentMethod
	PaidAmount    int64
}

// Pricing satisfies total == subtotal - discountAmount + taxAmount - roundingDiscount.
type Pricing struct {
	Subtotal         int64
	DiscountAmount   int64
	AfterDiscount    int64
	TaxAmount        int64
	RoundingDiscount int64
	Total            int64
	PaidAmount       int64
	ChangeAmount     int64
	TaxRateBP        int64
	PaymentMethod    PaymentMethod
}

var (
	ErrPaymentShort     = errors.New("money: cash tendered is less than the total")
	ErrDiscountTooLarge = errors.New("money: discount exceeds the configured maximum")
	ErrBadDiscount      = errors.New("money: discount value is out of range")
	ErrBadPaymentMethod = errors.New("money: unknown payment method")
)

// Price runs §6.1 in documented order. Do not reorder steps.
func Price(in PriceInput) (Pricing, error) {
	if in.Subtotal < 0 {
		return Pricing{}, fmt.Errorf("%w: subtotal must not be negative", ErrBadDiscount)
	}
	if in.Subtotal > MaxAmount {
		return Pricing{}, ErrTooLarge
	}

	// Step 2 + 4: compute and validate discount.
	discountAmount, err := discountFor(in)
	if err != nil {
		return Pricing{}, err
	}

	// Step 3: after_discount (>= 0).
	afterDiscount := in.Subtotal - discountAmount
	if afterDiscount < 0 {
		return Pricing{}, fmt.Errorf("%w: discount exceeds subtotal", ErrBadDiscount)
	}

	// Step 5–7: tax on discounted base (half-up). Tax is final and never adjusted later.
	taxableBase := afterDiscount
	var taxAmount int64
	if in.TaxRateBP > 0 {
		taxAmount = Tax(taxableBase, in.TaxRateBP)
	}
	total := afterDiscount + taxAmount

	// Step 8: round total down only, recorded as roundingDiscount; never drop below afterDiscount.
	var roundingDiscount int64
	if in.RoundingStep > 0 && total >= in.RoundingStep {
		if rounded := total - total%in.RoundingStep; rounded >= afterDiscount {
			roundingDiscount = total - rounded
			total = rounded
		}
	}

	// Step 9: QRIS always settles at exact total; ignore client-supplied PaidAmount.
	paid := in.PaidAmount
	switch in.PaymentMethod {
	case Cash:
		if paid < total {
			return Pricing{}, fmt.Errorf("%w: tendered %d, total %d", ErrPaymentShort, paid, total)
		}
	case QRIS:
		paid = total
	default:
		return Pricing{}, fmt.Errorf("%w: %q", ErrBadPaymentMethod, in.PaymentMethod)
	}

	// Step 10: change_amount (always 0 for QRIS).
	change := int64(0)
	if in.PaymentMethod == Cash {
		change = paid - total
	}

	return Pricing{
		Subtotal:         in.Subtotal,
		DiscountAmount:   discountAmount,
		AfterDiscount:    afterDiscount,
		TaxAmount:        taxAmount,
		RoundingDiscount: roundingDiscount,
		Total:            total,
		PaidAmount:       paid,
		ChangeAmount:     change,
		TaxRateBP:        in.TaxRateBP,
		PaymentMethod:    in.PaymentMethod,
	}, nil
}

// discountFor implements steps 2 and 4 together, because the cap can only be checked once
// the amount is known.
func discountFor(in PriceInput) (int64, error) {
	switch in.DiscountType {
	case "", DiscountPercent:
		if in.DiscountValue < 0 || in.DiscountValue > 100 {
			return 0, fmt.Errorf("%w: percent must be 0..100", ErrBadDiscount)
		}
	case DiscountFixed:
		if in.DiscountValue < 0 {
			return 0, fmt.Errorf("%w: fixed discount must not be negative", ErrBadDiscount)
		}
	default:
		return 0, fmt.Errorf("%w: unknown discount type %q", ErrBadDiscount, in.DiscountType)
	}

	amount := Discount(in.Subtotal, in.DiscountType, in.DiscountValue)

	// §6.1 step 4: cap is in rupiah regardless of discount type.
	if in.MaxDiscount > 0 && amount > in.MaxDiscount {
		return 0, fmt.Errorf("%w: %d exceeds max %d", ErrDiscountTooLarge, amount, in.MaxDiscount)
	}
	return amount, nil
}

func LineTotal(price int64, qty int) int64 { return price * int64(qty) }

// CheckedLineTotal multiplies while refusing negative input and results above MaxAmount.
func CheckedLineTotal(price int64, qty int) (int64, error) {
	if price < 0 || qty < 0 {
		return 0, fmt.Errorf("%w: negative line total", ErrBadDiscount)
	}
	if price > MaxAmount {
		return 0, ErrTooLarge
	}
	if qty == 0 || price == 0 {
		return 0, nil
	}
	if int64(qty) > MaxAmount/price {
		return 0, ErrTooLarge
	}
	return price * int64(qty), nil
}

// CheckedSumSubtotal sums checked line totals without overflowing int64 or MaxAmount.
func CheckedSumSubtotal(lines []Line) (int64, error) {
	var sum int64
	for _, l := range lines {
		total, err := CheckedLineTotal(l.Price, l.Qty)
		if err != nil {
			return 0, err
		}
		if total > MaxAmount-sum {
			return 0, ErrTooLarge
		}
		sum += total
	}
	return sum, nil
}

func SumSubtotal(lines []Line) int64 {
	var sum int64
	for _, l := range lines {
		sum += LineTotal(l.Price, l.Qty)
	}
	return sum
}

type Line struct {
	Price int64
	Qty   int
}
