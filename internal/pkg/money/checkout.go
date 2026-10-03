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

// PriceInput is everything the §6.1 pipeline needs. It is deliberately primitive-only: no
// domain types, no database, no clock.
//
// This function is the single place checkout math exists. Phase 6 replays it for offline
// sales, so an offline device's arithmetic cannot drift from the server's.
type PriceInput struct {
	// Subtotal is Σ (price × qty), summed by the caller from the line items.
	Subtotal int64

	DiscountType  DiscountKind
	DiscountValue int64
	// MaxDiscount, when positive, caps discount_amount in rupiah.
	MaxDiscount int64

	// TaxRateBP is stores.tax_rate as basis points: 0.1100 -> 1100. Zero means the store
	// charges no tax; there is deliberately no separate on/off flag, because two knobs for one
	// decision is how a store ends up believing tax is off while charging it.
	TaxRateBP int64
	// RoundingStep is stores.price_rounding: 0 disables, otherwise 10/50/100/1000.
	RoundingStep int64

	PaymentMethod PaymentMethod
	PaidAmount    int64
}

// Pricing is the result. The identity
//
//	total == subtotal - discountAmount + taxAmount - roundingDiscount
//
// holds exactly, always, and taxAmount is the true tax on the discounted base with no
// adjustment applied to it afterwards. That is what makes rounding safe to express as a
// discount rather than a pipeline stage.
type Pricing struct {
	Subtotal       int64
	DiscountAmount int64
	AfterDiscount  int64
	TaxAmount      int64
	// RoundingDiscount is the amount removed to round the total down to the store's step.
	RoundingDiscount int64
	Total            int64
	PaidAmount       int64
	ChangeAmount     int64
	TaxEnabled       bool
	TaxRateBP        int64
	PaymentMethod    PaymentMethod
}

// Errors from the pricing pipeline. Each maps to one §8.3 code.
var (
	// ErrPaymentShort is returned when cash tendered is less than the total (§6.1 step 9).
	ErrPaymentShort = errors.New("money: cash tendered is less than the total")
	// ErrDiscountTooLarge is returned when max_discount is exceeded (§6.1 step 4).
	ErrDiscountTooLarge = errors.New("money: discount exceeds the configured maximum")
	// ErrBadDiscount is returned for a malformed discount (§6.1 step 4).
	ErrBadDiscount = errors.New("money: discount value is out of range")
	// ErrBadPaymentMethod is returned for anything but cash or qris.
	ErrBadPaymentMethod = errors.New("money: unknown payment method")
)

// Price runs §6.1 in exactly the documented order. The step numbers in the comments are the
// PRD's, because a reorder here silently changes what a customer is charged.
func Price(in PriceInput) (Pricing, error) {
	if in.Subtotal < 0 {
		return Pricing{}, fmt.Errorf("%w: subtotal must not be negative", ErrBadDiscount)
	}

	// Step 1: subtotal = Σ (price × qty). Already summed by the caller.

	// Step 2 + 4: discount_amount, and validate the discount itself.
	discountAmount, err := discountFor(in)
	if err != nil {
		return Pricing{}, err
	}

	// Step 3: after_discount. Guaranteed >= 0 because step 2 caps a fixed discount at the
	// subtotal and a percentage at 100%.
	afterDiscount := in.Subtotal - discountAmount
	if afterDiscount < 0 {
		return Pricing{}, fmt.Errorf("%w: discount exceeds subtotal", ErrBadDiscount)
	}

	// Step 5: taxable_base = after_discount. An order-level discount therefore reduces tax
	// too, which is the correct treatment for Indonesian VAT on a reduced taxable base.
	taxableBase := afterDiscount

	// Step 6: tax_amount = half-up of taxable_base × rate. A rate of zero is the only way to
	// turn tax off, so there is nothing that can disagree with itself.
	var taxAmount int64
	if in.TaxRateBP > 0 {
		taxAmount = Tax(taxableBase, in.TaxRateBP)
	}

	// Step 7: total = after_discount + tax_amount. Tax is final at this point and is never
	// adjusted again.
	total := afterDiscount + taxAmount

	// Step 8: round the TOTAL DOWN to the nearest step, and record the difference as a
	// discount.
	//
	// Rounding is a discount, not a money-pipeline stage, and that distinction is the whole
	// point. An earlier implementation rounded the total and then re-derived tax as
	// total - after_discount to keep the receipt adding up, which meant tax could be
	// distorted (a 60-rupiah sale charged 100 turned 7 rupiah of tax into 40) and needed two
	// guards to stop it undercharging. Here the tax figure is untouched and exact, and the
	// round-down is an explicit, separately-reported number.
	//
	// It only ever rounds DOWN, so it can never overcharge. And it is skipped when the rounded
	// figure would fall below the pre-tax amount, because rounding a sale down past what the
	// goods are worth is an undercharge dressed up as a discount.
	var roundingDiscount int64
	if in.RoundingStep > 0 && total >= in.RoundingStep {
		if rounded := total - total%in.RoundingStep; rounded >= afterDiscount {
			roundingDiscount = total - rounded
			total = rounded
		}
	}

	// Step 9: paid_amount. QRIS is forced to the total because the customer pays the
	// scanned amount exactly; the client's figure is ignored rather than trusted.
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

	// Step 10: change_amount. Always zero for QRIS: there is no drawer to hand back from.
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

	// §6.1 step 4: the cap is expressed in RUPIAH, not percent, whatever the discount type.
	if in.MaxDiscount > 0 && amount > in.MaxDiscount {
		return 0, fmt.Errorf("%w: %d exceeds max %d", ErrDiscountTooLarge, amount, in.MaxDiscount)
	}
	return amount, nil
}

// LineTotal is price × qty for one line item (§6.1 step 1).
func LineTotal(price int64, qty int) int64 { return price * int64(qty) }

// SumSubtotal totals the line items. It is separate from Price so the caller can reuse the
// same arithmetic when re-deriving a transaction from stored items.
func SumSubtotal(lines []Line) int64 {
	var sum int64
	for _, l := range lines {
		sum += LineTotal(l.Price, l.Qty)
	}
	return sum
}

// Line is one priced basket line.
type Line struct {
	Price int64
	Qty   int
}
