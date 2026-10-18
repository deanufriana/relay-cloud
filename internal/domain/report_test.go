package domain

import (
	"testing"
	"time"
)

// BR-007.2: the documented formula, pinned. grossProfit = (revenue - taxTotal) - cogs, and
// netProfit = grossProfit - opex. Nothing rounds and nothing clamps: a shop that lost money
// reports a loss, because a clamped zero is a number an owner will make a decision on.
func TestComputeProfitAppliesTheDocumentedFormula(t *testing.T) {
	cases := []struct {
		name string
		in   ProfitInput
		want ProfitReport
	}{
		{
			name: "tax is not the shop's money",
			in: ProfitInput{
				Revenue: 110_000, TaxTotal: 10_000, COGS: 60_000,
				TransactionCount: 2, ItemsSold: 3, Opex: 20_000,
			},
			want: ProfitReport{Subtotal: 100_000, Revenue: 110_000, TaxTotal: 10_000, COGS: 60_000, GrossProfit: 40_000, Opex: 20_000, NetProfit: 20_000, TransactionCount: 2, ItemsSold: 3, AvgTransaction: 55_000},
		},
		{
			name: "a refund nets the revenue, tax and cogs it reversed",
			in: ProfitInput{
				Revenue: 110_000, TaxTotal: 10_000, COGS: 60_000,
				RefundedAmount: 55_000, RefundedTax: 5_000, RefundedCOGS: 30_000,
				Opex: 10_000, TransactionCount: 1,
			},
			want: ProfitReport{Subtotal: 50_000, Revenue: 55_000, TaxTotal: 5_000, COGS: 30_000, RefundTotal: 55_000, RefundCOGS: 30_000, GrossProfit: 20_000, Opex: 10_000, NetProfit: 10_000, TransactionCount: 1, AvgTransaction: 55_000},
		},
		{
			name: "a losing period stays negative",
			in: ProfitInput{
				Revenue: 100_000, COGS: 120_000, Opex: 30_000, TransactionCount: 1,
			},
			want: ProfitReport{Subtotal: 100_000, Revenue: 100_000, COGS: 120_000, GrossProfit: -20_000, Opex: 30_000, NetProfit: -50_000, TransactionCount: 1, AvgTransaction: 100_000},
		},
		{
			name: "an empty period is zero, not a division by zero",
			in:   ProfitInput{},
			want: ProfitReport{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeProfit(tc.in, "2026-10-01", "2026-10-31", nowForTest)
			compare(t, got, tc.want)
		})
	}
}

// The subtotal is derived, never stored: it is revenue less the tax and less the discount, both
// of which are already out of `total`. Subtracting them again would double-count the discount.
func TestComputeProfitSubtotalIsNotDoubleCounted(t *testing.T) {
	got := ComputeProfit(ProfitInput{
		Revenue: 100_000, TaxTotal: 10_000, DiscountTotal: 20_000,
	}, "2026-10-01", "2026-10-01", nowForTest)
	if got.Subtotal != 70_000 {
		t.Errorf("subtotal = %d, want 70000 (100000 - 10000 tax - 20000 discount)", got.Subtotal)
	}
	if got.Revenue != 100_000 {
		t.Errorf("revenue = %d, want the gross figure untouched", got.Revenue)
	}
}

// BR-007.4: a timeline with a missing day is worse than no timeline, because a chart draws a
// straight line through the gap and reads as a trend that did not happen.
func TestGapFillIncludesDaysWithNoSales(t *testing.T) {
	from := dateForTest(t, "2026-10-01")
	to := dateForTest(t, "2026-10-05")
	data := map[string]TrendPoint{
		"2026-10-01": {Revenue: 100_000, TransactionCount: 2},
		"2026-10-04": {Revenue: 50_000, TransactionCount: 1},
	}

	points := GapFill(from, to, data)
	if len(points) != 5 {
		t.Fatalf("got %d points, want 5 (one per day inclusive)", len(points))
	}
	for i, p := range points {
		want := []string{"2026-10-01", "2026-10-02", "2026-10-03", "2026-10-04", "2026-10-05"}[i]
		if p.Date != want {
			t.Errorf("point %d date = %s, want %s", i, p.Date, want)
		}
	}
	if points[1].Revenue != 0 || points[1].TransactionCount != 0 {
		t.Errorf("a quiet day must be a zero, not a gap: %+v", points[1])
	}
	if points[3].Revenue != 50_000 {
		t.Errorf("a day with data lost its data: %+v", points[3])
	}
	if points[4].Revenue != 0 {
		t.Errorf("the last day, also empty, was not filled: %+v", points[4])
	}
}

// An inverted range must not spin: a caller that sends from > to gets an empty timeline, and the
// usecase refuses the range before it ever gets here.
func TestGapFillOnAnInvertedRangeTerminates(t *testing.T) {
	from := dateForTest(t, "2026-10-05")
	to := dateForTest(t, "2026-10-01")
	// Zero points, not one and certainly not an endless loop: there is no day in an inverted
	// range, and the usecase refuses the range long before this.
	if points := GapFill(from, to, nil); len(points) != 0 {
		t.Errorf("inverted range produced %d points, want none", len(points))
	}
}

// BR-007.4 again, for the timezone: "today" is the shop's today, not the server's.
func TestBusinessDateNowUsesTheStoreTimezone(t *testing.T) {
	// 2026-10-18T20:00Z is already the 19th in Jakarta (UTC+7).
	instant := mustTime(t, "2026-10-18T20:00:00Z")

	jakarta := BusinessDateNow(mustLocation(t, "Asia/Jakarta"), instant)
	if got := jakarta.Format("2006-01-02"); got != "2026-10-19" {
		t.Errorf("Jakarta business date = %s, want 2026-10-19", got)
	}
	utc := BusinessDateNow(mustLocation(t, "UTC"), instant)
	if got := utc.Format("2006-01-02"); got != "2026-10-18" {
		t.Errorf("UTC business date = %s, want 2026-10-18", got)
	}
}

// ------------------------------------------------------------------ helpers

var nowForTest = time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC)

func mustTime(t *testing.T, raw string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return parsed
}

func dateForTest(t *testing.T, raw string) time.Time {
	t.Helper()
	parsed, err := time.ParseInLocation("2006-01-02", raw, time.UTC)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return parsed
}

func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Skipf("timezone %s is not installed: %v", name, err)
	}
	return loc
}

// compare asserts the money fields. The dates and generatedAt are checked separately because a
// report's window is part of its answer.
func compare(t *testing.T, got, want ProfitReport) {
	t.Helper()
	for _, f := range []struct {
		name      string
		got, want int64
	}{
		{"subtotal", got.Subtotal, want.Subtotal},
		{"revenue", got.Revenue, want.Revenue},
		{"discountTotal", got.DiscountTotal, want.DiscountTotal},
		{"taxTotal", got.TaxTotal, want.TaxTotal},
		{"cogs", got.COGS, want.COGS},
		{"refundTotal", got.RefundTotal, want.RefundTotal},
		{"refundCOGS", got.RefundCOGS, want.RefundCOGS},
		{"grossProfit", got.GrossProfit, want.GrossProfit},
		{"opex", got.Opex, want.Opex},
		{"netProfit", got.NetProfit, want.NetProfit},
		{"transactionCount", got.TransactionCount, want.TransactionCount},
		{"itemsSold", got.ItemsSold, want.ItemsSold},
		{"avgTransaction", got.AvgTransaction, want.AvgTransaction},
	} {
		if f.got != f.want {
			t.Errorf("%s = %d, want %d", f.name, f.got, f.want)
		}
	}
	if want.From != "" && (got.From != want.From || got.To != want.To) {
		t.Errorf("window = %s..%s, want %s..%s", got.From, got.To, want.From, want.To)
	}
	if got.GeneratedAt.IsZero() {
		t.Error("generatedAt was not set")
	}
}
