package domain

import (
	"time"
)

// Reporting arithmetic (§9.10, PRD-BACKEND-PORTAL-ENABLEMENT BR-007).
//
// The formulas live here rather than in SQL or in a handler for the same reason the licence
// ladder does: there must be exactly one place that knows what "profit" means, so the API, a CLI
// and a test cannot drift apart. Every number is a whole rupiah integer. Nothing in this file
// rounds, and nothing in it clamps a negative to zero: a shop that lost money reports a loss.

// BusinessDateNow is "today" in the store's own timezone.
//
// Reports use this rather than time.Now() because a shop and a server disagree about the day
// for eight hours a day, and a dashboard that says "today" means the shop's today. It lives next
// to the arithmetic because both are the question "which day is this".
func BusinessDateNow(loc *time.Location, now time.Time) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

// ProfitInput is one period's raw aggregates, exactly as the database returned them.
type ProfitInput struct {
	Revenue          int64
	DiscountTotal    int64
	TaxTotal         int64
	TransactionCount int64
	ItemsSold        int64
	COGS             int64
	RefundedAmount   int64
	RefundedTax      int64
	RefundedCOGS     int64
	Opex             int64
}

// ProfitReport is the computed period.
//
// The refund columns are subtracted inside the derived numbers rather than added back as a
// separate line: a refund is money that came back, so netting it makes revenue mean "what the
// shop kept". The gross figures stay on the struct so an owner can see what happened before the
// returns.
type ProfitReport struct {
	From             string    `json:"from"`
	To               string    `json:"to"`
	GeneratedAt      time.Time `json:"generatedAt"`
	Subtotal         int64     `json:"subtotal"`
	Revenue          int64     `json:"revenue"`
	DiscountTotal    int64     `json:"discountTotal"`
	TaxTotal         int64     `json:"taxTotal"`
	COGS             int64     `json:"cogs"`
	RefundTotal      int64     `json:"refundTotal"`
	RefundCOGS       int64     `json:"refundCogs"`
	GrossProfit      int64     `json:"grossProfit"`
	Opex             int64     `json:"opex"`
	NetProfit        int64     `json:"netProfit"`
	TransactionCount int64     `json:"transactionCount"`
	ItemsSold        int64     `json:"itemsSold"`
	AvgTransaction   int64     `json:"avgTransaction"`
}

// ComputeProfit applies the documented formulas:
//
//	netRevenue = revenue - refundedAmount
//	netTax     = taxTotal - refundedTax
//	netCOGS    = cogs - refundedCOGS
//	grossProfit = (netRevenue - netTax) - netCOGS
//	netProfit   = grossProfit - opex
//
// The tax is subtracted rather than added because `total` already includes it: the shop collected
// the government's money and did not earn it. Discounts are already out of `total` too, which is
// why they are reported and not subtracted again.
func ComputeProfit(in ProfitInput, from, to string, now time.Time) ProfitReport {
	netRevenue := in.Revenue - in.RefundedAmount
	netTax := in.TaxTotal - in.RefundedTax
	netCOGS := in.COGS - in.RefundedCOGS

	report := ProfitReport{
		From: from, To: to, GeneratedAt: now,
		// Derived from the NET figures, so the columns on the report agree with each other:
		// revenue minus tax minus discount must be the subtotal an owner sees, whatever was
		// refunded.
		Subtotal:         netRevenue - netTax - in.DiscountTotal,
		Revenue:          netRevenue,
		DiscountTotal:    in.DiscountTotal,
		TaxTotal:         netTax,
		COGS:             netCOGS,
		RefundTotal:      in.RefundedAmount,
		RefundCOGS:       in.RefundedCOGS,
		TransactionCount: in.TransactionCount,
		ItemsSold:        in.ItemsSold,
	}
	report.GrossProfit = (netRevenue - netTax) - netCOGS
	report.Opex = in.Opex
	report.NetProfit = report.GrossProfit - in.Opex
	if in.TransactionCount > 0 {
		// Integer division, truncated. A rounded-up average would not add up to the revenue
		// an owner is looking at on the same screen.
		report.AvgTransaction = netRevenue / in.TransactionCount
	}
	return report
}

// TrendPoint is one day of the trend. A day with no sales is a zero, not a gap: a chart that
// receives a missing day draws a straight line through it and reads as a trend that did not
// happen (BR-007.4).
type TrendPoint struct {
	Date             string `json:"date"`
	Revenue          int64  `json:"revenue"`
	Expense          int64  `json:"expense"`
	TransactionCount int64  `json:"transactionCount"`
	ItemsSold        int64  `json:"itemsSold"`
}

// GapFill returns one point per day from to to, inclusive, filling days that have no rows with
// zeros. It is exported because the same rule must hold for the single-store and multi-store
// timelines: a timeline that sometimes has gaps is worse than no timeline.
func GapFill(from, to time.Time, data map[string]TrendPoint) []TrendPoint {
	out := make([]TrendPoint, 0, daysBetween(from, to)+1)
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		point, ok := data[key]
		if !ok {
			point = TrendPoint{Date: key}
		}
		point.Date = key
		out = append(out, point)
	}
	return out
}

// daysBetween counts the days from and inclusive, and refuses to loop forever on an inverted
// range rather than trusting the caller to have validated it.
func daysBetween(from, to time.Time) int {
	if to.Before(from) {
		return 0
	}
	return int(to.Sub(from).Hours()/24) + 1
}
