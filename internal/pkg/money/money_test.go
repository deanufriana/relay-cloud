package money

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// §5.1 normative test vectors. Rows 4 and 5 are the ones that fail under half-even
// rounding or math.Round semantics, so they are asserted explicitly.
func TestPercent(t *testing.T) {
	tests := []struct {
		name   string
		amount int64
		rate   int64
		want   int64
		note   string
	}{
		{"exact", 26000, 11, 2860, "§5.1 row 1"},
		{"exact worked example", 26000, 10, 2600, "§5.1 row 2, the §9.7 example"},
		{"exact half", 100, 50, 50, "§5.1 row 3"},
		{"half-up", 101, 50, 51, "§5.1 row 4, half-even would give 50"},
		{"half-up smallest", 1, 50, 1, "§5.1 row 5, half-even would give 0"},
		{"half-up not truncation", 250, 1, 3, "§5.1 row 6, 2.5 -> 3"},
		{"no half", 249, 1, 2, "§5.1 row 7, 2.49 -> 2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, Percent(tc.amount, tc.rate), tc.note)
		})
	}
}

func TestPercentNeverUsesFloatSemantics(t *testing.T) {
	// These three are the classic float/banker's-rounding traps, pinned so a future
	// refactor to math.Round or a decimal library fails loudly.
	require.Equal(t, int64(1), Percent(1, 50))
	require.Equal(t, int64(51), Percent(101, 50))
	require.Equal(t, int64(3), Percent(250, 1))
}

func TestRoundTo(t *testing.T) {
	tests := []struct {
		name   string
		amount int64
		step   int64
		want   int64
	}{
		{"below half rounds down", 1249, 100, 1200},
		{"exact half rounds up", 1250, 100, 1300},
		{"step 10 below half", 1244, 10, 1240},
		{"step 10 exact half", 1245, 10, 1250},
		{"just below half to 100", 49999, 100, 50000},
		{"already aligned", 50000, 100, 50000},
		{"rounding disabled", 12345, 0, 12345},
		{"negative step disables", 12345, -1, 12345},
		{"1000 step", 1499, 1000, 1000},
		{"1000 step exact half", 1500, 1000, 2000},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, RoundTo(tc.amount, tc.step))
		})
	}
}

// The §5.1 prose lists one RoundTo vector that contradicts the normative formula in
// the same section: it claims 1249 -> 1000 with step=100, but
// ((1249 + 50) / 100) * 100 == 1200. The formula is normative Go code and half-up is
// the stated rule, so 1200 is correct and the table entry is a typo. This test exists
// to document the discrepancy rather than let someone "fix" the code to match it.
func TestRoundToPRDVectorDiscrepancyDocumented(t *testing.T) {
	require.Equal(t, int64(1200), RoundTo(1249, 100),
		"§5.1 prose says 1000; the normative formula in §5.1 and half-up rounding both say 1200")
}

func TestTax(t *testing.T) {
	// §9.7 worked example: subtotal 26000, 10% discount -> 23400 taxable,
	// 11% tax -> 2574, total 25974.
	const taxable = 23400
	const rateBP = 1100

	require.Equal(t, int64(2574), Tax(taxable, rateBP))
	require.Equal(t, int64(25974), taxable+Tax(taxable, rateBP))

	// Half-up on a tax boundary: 1 at 50% must be 1, not 0.
	require.Equal(t, int64(1), Tax(1, 5000))
	require.Equal(t, int64(51), Tax(101, 5000))
}

func TestParseRateBP(t *testing.T) {
	tests := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{in: "0.1100", want: 1100},
		{in: "0.11", want: 1100},
		{in: "0.110", want: 1100},
		{in: "0", want: 0},
		{in: "0.0000", want: 0},
		{in: "1", want: 10000},
		{in: "1.0000", want: 10000},
		{in: " 0.0750 ", want: 750},
		// A percent stored by mistake would be a 100x tax error, so it is rejected.
		{in: "11", wantErr: true},
		{in: "1.5", wantErr: true},
		{in: "-0.11", wantErr: true},
		{in: "0.11001", wantErr: true},
		{in: "abc", wantErr: true},
		{in: "", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseRateBP(tc.in)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestFormatRateBPRoundTrip(t *testing.T) {
	for _, s := range []string{"0.0000", "0.1100", "0.0750", "1.0000"} {
		bp, err := ParseRateBP(s)
		require.NoError(t, err)
		require.Equal(t, s, FormatRateBP(bp))
	}
}

func TestDiscount(t *testing.T) {
	tests := []struct {
		name     string
		subtotal int64
		kind     DiscountKind
		value    int64
		want     int64
	}{
		{"percent", 26000, DiscountPercent, 10, 2600},
		{"percent half-up", 101, DiscountPercent, 50, 51},
		{"percent 100", 26000, DiscountPercent, 100, 26000},
		{"percent capped at 100", 26000, DiscountPercent, 150, 26000},
		{"fixed", 26000, DiscountFixed, 5000, 5000},
		{"fixed capped at subtotal", 26000, DiscountFixed, 99999, 26000},
		{"fixed zero", 26000, DiscountFixed, 0, 0},
		{"negative value ignored", 26000, DiscountFixed, -5, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, Discount(tc.subtotal, tc.kind, tc.value))
		})
	}
}

// §6.1 step 3 depends on this: after_discount is always >= 0.
func TestDiscountNeverExceedsSubtotal(t *testing.T) {
	for _, subtotal := range []int64{0, 1, 99, 100, 26000, 999999} {
		for _, value := range []int64{1, 10, 50, 100, 101, 26000, 1_000_000} {
			got := Discount(subtotal, DiscountPercent, value)
			require.LessOrEqual(t, got, subtotal)
			require.GreaterOrEqual(t, got, int64(0))

			got = Discount(subtotal, DiscountFixed, value)
			require.LessOrEqual(t, got, subtotal)
			require.GreaterOrEqual(t, got, int64(0))
		}
	}
}

func TestAverageAndPercentage(t *testing.T) {
	require.Equal(t, int64(0), Average(1000, 0))
	require.Equal(t, int64(500), Average(1000, 2))
	require.Equal(t, int64(333), Average(1000, 3))
	require.Equal(t, int64(1), Average(1000, 999))

	require.Equal(t, int64(0), Percentage(5, 0))
	require.Equal(t, int64(50), Percentage(50, 100))
	require.Equal(t, int64(33), Percentage(1, 3))
	require.Equal(t, int64(100), Percentage(100, 100))
}

func TestPercentToBP(t *testing.T) {
	require.Equal(t, int64(1100), PercentToBP(11))
	require.Equal(t, int64(0), PercentToBP(0))
}

func TestCheckedMulDivHalfUp(t *testing.T) {
	got, err := CheckedMulDivHalfUp(26000, 10, 100)
	require.NoError(t, err)
	require.Equal(t, int64(2600), got)

	_, err = CheckedMulDivHalfUp(MaxAmount+1, 10, 100)
	require.ErrorIs(t, err, ErrTooLarge)

	_, err = CheckedMulDivHalfUp(-1, 10, 100)
	require.Error(t, err)

	_, err = CheckedMulDivHalfUp(100, 10, 0)
	require.Error(t, err)
}

// Cross-checks the full §9.7 worked example end to end, driving tax from the value a
// database would actually return for stores.tax_rate. This is what proves no float
// crept into the chain: subtotal -> discount -> tax -> total -> change.
func TestWorkedExampleEndToEnd(t *testing.T) {
	const (
		subtotal      = 26000
		discountRate  = 10
		cashTendered  = 30000
		dbTaxRateText = "0.1100" // stores.tax_rate as numeric(5,4) comes back as text
	)

	rateBP, err := ParseRateBP(dbTaxRateText)
	require.NoError(t, err)

	discountAmount := Discount(subtotal, DiscountPercent, discountRate)
	afterDiscount := subtotal - discountAmount
	taxAmount := Tax(afterDiscount, rateBP)
	total := afterDiscount + taxAmount
	change := cashTendered - total

	require.Equal(t, int64(2600), discountAmount)
	require.Equal(t, int64(23400), afterDiscount)
	require.Equal(t, int64(2574), taxAmount)
	require.Equal(t, int64(25974), total)
	require.Equal(t, int64(4026), change)

	// §6.1 step 8 with rounding enabled keeps the identity total == after_discount + tax
	// exact by recomputing tax from the rounded total.
	roundedTotal := RoundTo(total, 100)
	roundedTax := roundedTotal - afterDiscount
	require.Equal(t, roundedTotal, afterDiscount+roundedTax)
	require.GreaterOrEqual(t, roundedTax, int64(0))
}
