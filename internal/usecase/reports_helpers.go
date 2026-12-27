package usecase

import (
	"context"
	"strings"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
)

// store loads the store the report is about, so a report can never be built for a store the
// caller is not in. It is also how the timezone comes with it.
func (s *reportService) store(ctx context.Context, actor domain.Actor) (domain.Store, error) {
	if actor.StoreID == uuid.Nil() {
		return domain.Store{}, domain.NewValidation("no store selected",
			domain.FieldError{Field: "storeId", Message: "choose a store first"})
	}
	return s.repos.Store.Get(ctx, actor.StoreID)
}

// periodAggregates is the three queries behind every period figure. Refunds and expenses are
// fetched separately because they post to their own dates and belong to different tables; the
// arithmetic that combines them is domain.ComputeProfit's, not this function's.
func (s *reportService) periodAggregates(
	ctx context.Context, storeID uuid.UUID, from, to time.Time,
) (domain.ProfitInput, error) {
	sales, err := s.repos.Report.SalesTotals(ctx, storeID, from, to)
	if err != nil {
		return domain.ProfitInput{}, err
	}
	refunds, err := s.repos.Report.RefundTotals(ctx, storeID, from, to)
	if err != nil {
		return domain.ProfitInput{}, err
	}
	expenses, err := s.repos.Report.ExpenseTotals(ctx, storeID, from, to)
	if err != nil {
		return domain.ProfitInput{}, err
	}
	sales.RefundedAmount = refunds.Amount
	sales.RefundedTax = refunds.Tax
	sales.RefundedCOGS = refunds.COGS
	sales.RefundedQty = refunds.Qty
	sales.Opex = expenses.Amount
	return sales, nil
}

// resolveRange applies the date rules: both ends inclusive, from > to refused rather than
// silently swapped, and an absent range means the trailing 30 days.
func (s *reportService) resolveRange(
	ctx context.Context, actor domain.Actor, in DateRange,
) (time.Time, time.Time, error) {
	store, err := s.store(ctx, actor)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return s.rangeFor(store, in)
}

func (s *reportService) resolveRangeFor(
	ctx context.Context, storeIDs []uuid.UUID, in DateRange,
) (time.Time, time.Time, error) {
	if len(storeIDs) == 0 {
		// Nothing to aggregate. The caller still gets a well-formed empty report rather than an
		// error, because "you own no shops" is a fact, not a failure.
		return time.Time{}, time.Time{}, nil
	}
	// The timezone is the first owned store's: a chain across two zones reports on the owner's
	// own clock, and the alternative is a report with no single business day at all.
	store, err := s.repos.Store.Get(ctx, storeIDs[0])
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return s.rangeFor(store, in)
}

func (s *reportService) rangeFor(store domain.Store, in DateRange) (time.Time, time.Time, error) {
	loc := store.Location()
	today := domain.BusinessDateNow(loc, s.now())

	var from, to time.Time
	switch {
	case in.From == "" && in.To == "":
		to = today
		from = today.AddDate(0, 0, -DefaultTrendDays+1)
	default:
		var err error
		from, err = parseBusinessDate(in.From, loc)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		to = today
		if in.To != "" {
			to, err = parseBusinessDate(in.To, loc)
			if err != nil {
				return time.Time{}, time.Time{}, err
			}
		}
	}
	// A range the caller got backwards is refused. Swapping the ends silently would answer a
	// question nobody asked.
	if to.Before(from) {
		return time.Time{}, time.Time{}, domain.NewValidation("invalid date range",
			domain.FieldError{Field: "from", Message: "from must not be after to"})
	}
	return from, to, nil
}

func parseBusinessDate(raw string, loc *time.Location) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(raw), loc)
	if err != nil {
		return time.Time{}, domain.NewValidation("invalid date",
			domain.FieldError{Field: "date", Message: "must be YYYY-MM-DD"})
	}
	return t, nil
}

func dateArg(t time.Time) string { return t.Format("2006-01-02") }

func avg(amount, count int64) int64 {
	if count <= 0 {
		return 0
	}
	return amount / count
}

// trendPercent is this day against yesterday. Yesterday at zero is 0% rather than infinity: a
// shop that took nothing yesterday has no trend, and the card should read flat, not exploding.
func trendPercent(today, yesterday int64) float64 {
	if yesterday == 0 {
		return 0
	}
	return float64(today-yesterday) / float64(yesterday) * 100
}

func percentage(part, whole int64) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole) * 100
}
