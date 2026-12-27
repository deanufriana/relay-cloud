package money

import (
	"errors"
	"testing"
)

// TestPricePipeline is the §6.1 money pipeline, step by step. Every case states which step
// it pins, because a reorder of these steps changes what a customer is charged and none of
// the failures would look like an error.
func TestPricePipeline(t *testing.T) {
	const (
		taxBP   = 1100 // 0.1100
		noRound = 0
	)

	tests := []struct {
		name  string
		in    PriceInput
		check func(t *testing.T, p Pricing)
	}{
		{
			name: "the §9.7 worked example",
			in: PriceInput{
				Subtotal: 26000, DiscountType: DiscountPercent, DiscountValue: 10,
				TaxRateBP: taxBP, RoundingStep: noRound,
				PaymentMethod: Cash, PaidAmount: 30000,
			},
			check: func(t *testing.T, p Pricing) {
				// steps 1..3
				equal(t, p.Subtotal, 26000)
				equal(t, p.DiscountAmount, 2600)
				equal(t, p.AfterDiscount, 23400)
				// step 6: half-up of 23400 × 11%
				equal(t, p.TaxAmount, 2574)
				// steps 7 and 10
				equal(t, p.Total, 25974)
				equal(t, p.ChangeAmount, 4026)
			},
		},
		{
			name: "step 2: a percentage discount is applied to the PRE-tax subtotal",
			in: PriceInput{
				Subtotal: 100000, DiscountType: DiscountPercent, DiscountValue: 25,
				TaxRateBP: taxBP, PaymentMethod: QRIS,
			},
			check: func(t *testing.T, p Pricing) {
				equal(t, p.DiscountAmount, 25000)
				equal(t, p.AfterDiscount, 75000)
				// Tax is computed on the DISCOUNTED base, not the original. This is the
				// frontend defect in §12.1, where a tax-inclusive figure was discounted.
				equal(t, p.TaxAmount, 8250)
				equal(t, p.Total, 83250)
			},
		},
		{
			name: "step 2: a fixed discount is capped at the subtotal",
			in: PriceInput{
				Subtotal: 5000, DiscountType: DiscountFixed, DiscountValue: 99999,
				PaymentMethod: QRIS,
			},
			check: func(t *testing.T, p Pricing) {
				equal(t, p.DiscountAmount, 5000)
				equal(t, p.AfterDiscount, 0)
				equal(t, p.TaxAmount, 0)
				equal(t, p.Total, 0)
			},
		},
		{
			name: "step 4: 100% discount is legal and yields a zero total",
			in: PriceInput{
				Subtotal: 12000, DiscountType: DiscountPercent, DiscountValue: 100,
				TaxRateBP: taxBP, PaymentMethod: Cash, PaidAmount: 0,
			},
			check: func(t *testing.T, p Pricing) {
				equal(t, p.AfterDiscount, 0)
				equal(t, p.TaxAmount, 0)
				equal(t, p.Total, 0)
				equal(t, p.ChangeAmount, 0)
			},
		},
		{
			name: "step 6: a zero tax rate means no tax, with no separate flag",
			in: PriceInput{
				Subtotal: 20000, DiscountType: DiscountPercent, DiscountValue: 0,
				TaxRateBP: 0, PaymentMethod: Cash, PaidAmount: 20000,
			},
			check: func(t *testing.T, p Pricing) {
				equal(t, p.TaxAmount, 0)
				equal(t, p.Total, 20000)
			},
		},
		{
			name: "step 8: rounding gives back a discount and never touches tax",
			in: PriceInput{
				Subtotal: 25975, DiscountType: DiscountPercent, DiscountValue: 0,
				TaxRateBP: taxBP, RoundingStep: 100,
				PaymentMethod: Cash, PaidAmount: 30000,
			},
			check: func(t *testing.T, p Pricing) {
				// Tax is half-up of 25975 x 11% = 2857.75, so 2857. That figure is FINAL. It is
				// not re-derived from the rounded total, which is the entire reason rounding is
				// modelled as a discount.
				equal(t, p.TaxAmount, 2857)
				// Total 28832 rounds DOWN to 28800, so 32 comes back as a discount.
				equal(t, p.RoundingDiscount, 32)
				equal(t, p.Total, 28800)
				equal(t, p.Subtotal-p.DiscountAmount+p.TaxAmount-p.RoundingDiscount, p.Total)
			},
		},
		{
			name: "step 8: rounding always goes down, never up",
			in: PriceInput{
				Subtotal: 25990, DiscountType: DiscountPercent, DiscountValue: 0,
				TaxRateBP: taxBP, RoundingStep: 100,
				PaymentMethod: Cash, PaidAmount: 40000,
			},
			check: func(t *testing.T, p Pricing) {
				// 28899 is nearer 28900 than 28800. Rounding up would overcharge the customer,
				// so it always rounds down and the difference is given back.
				if p.RoundingDiscount < 0 {
					t.Fatalf("rounding increased the total: %+v", p)
				}
				if p.Total%100 != 0 {
					t.Errorf("total %d is not on the step", p.Total)
				}
				equal(t, p.RoundingDiscount, p.Subtotal+p.TaxAmount-p.Total)
			},
		},
		{
			name: "step 8: rounding is skipped when it would fall under the pre-tax amount",
			in: PriceInput{
				Subtotal: 145, DiscountType: DiscountPercent, DiscountValue: 0,
				RoundingStep:  100,
				PaymentMethod: Cash, PaidAmount: 1000,
			},
			check: func(t *testing.T, p Pricing) {
				// 145 would round down to 100, giving away 45 on goods priced at 145. That is
				// an undercharge dressed up as a discount, so it does not happen.
				equal(t, p.RoundingDiscount, 0)
				equal(t, p.Total, 145)
			},
		},
		{
			name: "step 9: QRIS ignores the client's paid amount",
			in: PriceInput{
				Subtotal: 30000, DiscountType: DiscountPercent, DiscountValue: 0,
				TaxRateBP: taxBP, PaymentMethod: QRIS, PaidAmount: 999999,
			},
			check: func(t *testing.T, p Pricing) {
				equal(t, p.PaidAmount, p.Total)
				equal(t, p.ChangeAmount, 0)
			},
		},
		{
			name: "step 10: cash change is exact, including on a large tender",
			in: PriceInput{
				Subtotal: 8500, DiscountType: DiscountPercent, DiscountValue: 5,
				TaxRateBP: taxBP, PaymentMethod: Cash, PaidAmount: 100000,
			},
			check: func(t *testing.T, p Pricing) {
				equal(t, p.ChangeAmount, p.PaidAmount-p.Total)
			},
		},
		{
			name: "step 9: exact tender yields zero change",
			in: PriceInput{
				Subtotal: 11100, DiscountType: DiscountPercent, DiscountValue: 0,
				TaxRateBP: taxBP, PaymentMethod: Cash, PaidAmount: 12321,
			},
			check: func(t *testing.T, p Pricing) {
				equal(t, p.Total, 12321)
				equal(t, p.ChangeAmount, 0)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Price(tc.in)
			if err != nil {
				t.Fatalf("Price: %v", err)
			}
			tc.check(t, got)
		})
	}
}

func TestPriceRejections(t *testing.T) {
	base := func() PriceInput {
		return PriceInput{
			Subtotal: 10000, DiscountType: DiscountPercent, DiscountValue: 0,
			TaxRateBP: 1100, PaymentMethod: Cash, PaidAmount: 20000,
		}
	}

	t.Run("step 9: cash short of the total is refused", func(t *testing.T) {
		in := base()
		in.PaidAmount = 9999
		_, err := Price(in)
		if !errors.Is(err, ErrPaymentShort) {
			t.Fatalf("err = %v, want ErrPaymentShort", err)
		}
		// One rupiah under the total must still fail.
		in.Subtotal = 11000
		in.PaidAmount = 12099
		if _, err := Price(in); !errors.Is(err, ErrPaymentShort) {
			t.Fatalf("exact shortfall err = %v, want ErrPaymentShort", err)
		}
	})

	t.Run("step 4: percent above 100 is refused", func(t *testing.T) {
		in := base()
		in.DiscountValue = 101
		if _, err := Price(in); !errors.Is(err, ErrBadDiscount) {
			t.Fatalf("err = %v, want ErrBadDiscount", err)
		}
	})

	t.Run("step 4: a negative discount is refused", func(t *testing.T) {
		in := base()
		in.DiscountType = DiscountFixed
		in.DiscountValue = -100
		if _, err := Price(in); !errors.Is(err, ErrBadDiscount) {
			t.Fatalf("err = %v, want ErrBadDiscount", err)
		}
	})

	t.Run("step 4: max_discount is a rupiah cap", func(t *testing.T) {
		in := base()
		in.Subtotal = 100000
		in.DiscountType = DiscountPercent
		in.DiscountValue = 50 // 50000 rupiah, over the cap
		in.MaxDiscount = 20000

		_, err := Price(in)
		if !errors.Is(err, ErrDiscountTooLarge) {
			t.Fatalf("err = %v, want ErrDiscountTooLarge", err)
		}

		// The cap applies to a FIXED discount too, not only percentages.
		in.DiscountType = DiscountFixed
		in.DiscountValue = 30000
		if _, err := Price(in); !errors.Is(err, ErrDiscountTooLarge) {
			t.Fatalf("fixed discount err = %v, want ErrDiscountTooLarge", err)
		}

		// Exactly at the cap is allowed. The tender is raised too, because a 100000-rupiah
		// basket with 20000 off still costs 88800 with tax.
		in.DiscountValue = 20000
		in.PaidAmount = 200000
		if _, err := Price(in); err != nil {
			t.Fatalf("a discount exactly at the cap must be allowed: %v", err)
		}

		// A cap of zero means "no cap".
		in.DiscountValue = 30000
		in.MaxDiscount = 0
		in.PaidAmount = 200000
		if _, err := Price(in); err != nil {
			t.Fatalf("MaxDiscount=0 must mean no cap: %v", err)
		}
	})

	t.Run("unknown payment method is refused", func(t *testing.T) {
		in := base()
		in.PaymentMethod = "ewallet"
		if _, err := Price(in); !errors.Is(err, ErrBadPaymentMethod) {
			t.Fatalf("err = %v, want ErrBadPaymentMethod", err)
		}
	})

	t.Run("negative subtotal is refused", func(t *testing.T) {
		in := base()
		in.Subtotal = -1
		if _, err := Price(in); !errors.Is(err, ErrBadDiscount) {
			t.Fatalf("err = %v, want ErrBadDiscount", err)
		}
	})
}

// The identity must hold across a wide sweep, not just the cases above: a receipt that does
// not add up is the failure mode this whole package exists to prevent.
func TestTotalIdentityAlwaysHolds(t *testing.T) {
	steps := []int64{0, 10, 50, 100, 1000}
	rates := []int64{0, 500, 750, 1100, 2000}

	for _, subtotal := range []int64{0, 1, 99, 100, 101, 1000, 9999, 26000, 123457} {
		for _, pct := range []int64{0, 1, 5, 10, 33, 50, 99, 100} {
			for _, step := range steps {
				for _, rate := range rates {
					p, err := Price(PriceInput{
						Subtotal: subtotal, DiscountType: DiscountPercent, DiscountValue: pct,
						TaxRateBP: rate, RoundingStep: step,
						PaymentMethod: QRIS,
					})
					if err != nil {
						t.Fatalf("sub=%d pct=%d step=%d rate=%d: %v", subtotal, pct, step, rate, err)
					}
					// The identity now has four terms. It is asserted as one expression rather
					// than as a stored column precisely so that adding rounding cannot quietly
					// break a receipt that still prints.
					if p.Subtotal-p.DiscountAmount+p.TaxAmount-p.RoundingDiscount != p.Total {
						t.Fatalf("identity broken at sub=%d pct=%d step=%d rate=%d: %d - %d + %d - %d != %d",
							subtotal, pct, step, rate, p.Subtotal, p.DiscountAmount,
							p.TaxAmount, p.RoundingDiscount, p.Total)
					}
					if p.Total < 0 || p.TaxAmount < 0 || p.ChangeAmount < 0 {
						t.Fatalf("negative figure at sub=%d pct=%d step=%d rate=%d: %+v",
							subtotal, pct, step, rate, p)
					}
					if p.DiscountAmount > p.Subtotal {
						t.Fatalf("discount %d exceeds subtotal %d", p.DiscountAmount, p.Subtotal)
					}
					// Whether rounding actually applied is not observable from the output,
					// so the sweep asserts only what must ALWAYS hold: nobody is undercharged,
					// no figure goes negative, and the receipt adds up. Alignment on the step is
					// covered by the dedicated rounding cases above.
					// total >= after_discount is the no-undercharge rule. It is NOT
					// total >= subtotal: a 100% discount legitimately makes the total zero.
					// Rounding may only reduce the total down to the pre-tax amount, never
					// below it, and it may never be negative.
					if p.Total < p.AfterDiscount {
						t.Fatalf("undercharged: total %d < after-discount %d", p.Total, p.AfterDiscount)
					}
					if p.RoundingDiscount < 0 {
						t.Fatalf("rounding increased the total: %+v", p)
					}
				}
			}
		}
	}
}

// Rounding must never reduce the total below what the customer owes without tax.
func TestRoundingNeverUndercharges(t *testing.T) {
	for _, subtotal := range []int64{150, 250, 350, 450, 550, 950, 1450} {
		p, err := Price(PriceInput{
			Subtotal: subtotal, RoundingStep: 100,
			PaymentMethod: QRIS,
		})
		if err != nil {
			t.Fatal(err)
		}
		if p.Total < subtotal {
			t.Fatalf("subtotal %d rounded DOWN to %d; that undercharges", subtotal, p.Total)
		}
		if p.Total > subtotal+100 {
			t.Fatalf("subtotal %d rounded to %d, more than one step up", subtotal, p.Total)
		}
	}
}

func TestLineTotalsAndSubtotal(t *testing.T) {
	lines := []Line{
		{Price: 8000, Qty: 2},  // 16000
		{Price: 4000, Qty: 3},  // 12000
		{Price: 25000, Qty: 1}, // 25000
	}
	equal(t, LineTotal(8000, 2), 16000)
	equal(t, SumSubtotal(lines), 53000)
	equal(t, SumSubtotal(nil), 0)

	// The full worked example, built the way a real basket arrives.
	real := []Line{{Price: 8000, Qty: 2}, {Price: 30000, Qty: 1}}
	p, err := Price(PriceInput{
		Subtotal: SumSubtotal(real), DiscountType: DiscountPercent, DiscountValue: 10,
		TaxRateBP: 1100, PaymentMethod: Cash, PaidAmount: 60000,
	})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, p.Subtotal, 46000)
	equal(t, p.DiscountAmount, 4600)
	equal(t, p.AfterDiscount, 41400)
	equal(t, p.TaxAmount, 4554)
	equal(t, p.Total, 45954)
	equal(t, p.ChangeAmount, 14046)
}

func TestCheckedLineTotalAndSumSubtotal(t *testing.T) {
	got, err := CheckedLineTotal(0, 5)
	if err != nil || got != 0 {
		t.Fatalf("zero price: got (%d, %v), want (0, nil)", got, err)
	}
	got, err = CheckedLineTotal(1000, 0)
	if err != nil || got != 0 {
		t.Fatalf("zero qty: got (%d, %v), want (0, nil)", got, err)
	}
	got, err = CheckedLineTotal(MaxAmount, 1)
	if err != nil || got != MaxAmount {
		t.Fatalf("exact MaxAmount: got (%d, %v), want (%d, nil)", got, err, MaxAmount)
	}
	if _, err := CheckedLineTotal(-1, 2); !errors.Is(err, ErrBadDiscount) {
		t.Fatalf("negative price: got %v, want ErrBadDiscount", err)
	}
	if _, err := CheckedLineTotal(100, -1); !errors.Is(err, ErrBadDiscount) {
		t.Fatalf("negative qty: got %v, want ErrBadDiscount", err)
	}
	if _, err := CheckedLineTotal(MaxAmount+1, 1); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("price > MaxAmount: got %v, want ErrTooLarge", err)
	}
	if _, err := CheckedLineTotal(MaxAmount/2+1, 2); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("product > MaxAmount: got %v, want ErrTooLarge", err)
	}

	got, err = CheckedSumSubtotal([]Line{{Price: MaxAmount / 2, Qty: 1}, {Price: MaxAmount - MaxAmount/2, Qty: 1}})
	if err != nil || got != MaxAmount {
		t.Fatalf("exact sum MaxAmount: got (%d, %v), want (%d, nil)", got, err, MaxAmount)
	}
	if _, err := CheckedSumSubtotal([]Line{{Price: MaxAmount, Qty: 1}, {Price: 1, Qty: 1}}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("sum overflow: got %v, want ErrTooLarge", err)
	}
}

func equal(t *testing.T, got, want int64) {
	t.Helper()
	if got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}
