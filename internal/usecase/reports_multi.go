package usecase

import (
	"context"
	"fmt"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// MultiStoreDashboard aggregates across the shops the caller is an ACTIVE OWNER of. Owner, not
// member: a chain's owner sees the chain, a cashier employed at all of them does not get a view
// of every till's takings (BR-007 addendum).
func (s *reportService) MultiStoreDashboard(
	ctx context.Context, actor domain.Actor, in DateRange,
) (MultiStoreDashboardView, error) {
	owned, err := s.ownedStores(ctx, actor)
	if err != nil {
		return MultiStoreDashboardView{}, err
	}
	if len(owned) == 0 {
		return MultiStoreDashboardView{
			Period: DateRangeView(in), Stores: []StoreRollup{},
		}, nil
	}
	from, to, err := s.resolveRangeFor(ctx, owned, in)
	if err != nil {
		return MultiStoreDashboardView{}, err
	}
	slices, err := s.repos.Report.MultiStoreTotals(ctx, owned, from, to)
	if err != nil {
		return MultiStoreDashboardView{}, err
	}
	view := MultiStoreDashboardView{
		Period: DateRangeView{From: dateArg(from), To: dateArg(to)},
		// StoreCount is the number the caller may see, not the number that had sales: an owner
		// with two quiet shops still has two shops.
		StoreCount: len(owned),
		Stores:     make([]StoreRollup, 0, len(slices)),
	}
	for _, slice := range slices {
		view.Total += slice.Revenue
		view.Stores = append(view.Stores, StoreRollup{
			StoreID: slice.StoreID, StoreName: slice.StoreName, Revenue: slice.Revenue,
			TaxTotal: slice.TaxTotal, TransactionCount: slice.TransactionCount,
			ItemsSold: slice.ItemsSold, COGS: slice.COGS,
			GrossProfit: (slice.Revenue - slice.TaxTotal) - slice.COGS,
		})
	}
	return view, nil
}

func (s *reportService) MultiStoreTrend(
	ctx context.Context, actor domain.Actor, in DateRange,
) (MultiStoreTrendView, error) {
	owned, err := s.ownedStores(ctx, actor)
	if err != nil {
		return MultiStoreTrendView{}, err
	}
	if len(owned) == 0 {
		return MultiStoreTrendView{Period: DateRangeView(in)}, nil
	}
	from, to, err := s.resolveRangeFor(ctx, owned, in)
	if err != nil {
		return MultiStoreTrendView{}, err
	}
	if span := int(to.Sub(from).Hours()/24) + 1; span > MaxTrendSpanDays {
		return MultiStoreTrendView{}, domain.NewValidation("range too long",
			domain.FieldError{
				Field:   "from",
				Message: fmt.Sprintf("a timeline covers at most %d days", MaxTrendSpanDays),
			})
	}
	rows, err := s.repos.Report.MultiStoreTrend(ctx, owned, from, to)
	if err != nil {
		return MultiStoreTrendView{}, err
	}

	totals := make(map[string]domain.TrendPoint)
	view := MultiStoreTrendView{
		Period:  DateRangeView{From: dateArg(from), To: dateArg(to)},
		ByStore: make([]StoreTrendDay, 0, len(rows)),
	}
	for _, row := range rows {
		day := dateArg(row.BusinessDate)
		point := totals[day]
		point.Date = day
		point.Revenue += row.Revenue
		point.TransactionCount += row.TransactionCount
		totals[day] = point
		view.ByStore = append(view.ByStore, StoreTrendDay{
			StoreID: row.StoreID, StoreName: row.StoreName, Date: day,
			Revenue: row.Revenue, TransactionCount: row.TransactionCount,
		})
	}
	view.Timeline = domain.GapFill(from, to, totals)
	return view, nil
}

// DevicePerformance is admin-and-above for the same reason cashier performance is: it says which
// till took how much.
func (s *reportService) DevicePerformance(
	ctx context.Context, actor domain.Actor, in DateRange,
) ([]DeviceRow, error) {
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return nil, domain.ErrForbidden
	}
	if _, err := s.store(ctx, actor); err != nil {
		return nil, err
	}
	from, to, err := s.resolveRange(ctx, actor, in)
	if err != nil {
		return nil, err
	}
	slices, err := s.repos.Report.DevicePerformance(ctx, actor.StoreID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]DeviceRow, 0, len(slices))
	for _, slice := range slices {
		out = append(out, DeviceRow{
			DeviceID: slice.DeviceID, DeviceName: slice.DeviceName, Platform: slice.Platform,
			TransactionCount: slice.TransactionCount, Revenue: slice.Revenue,
			LastBusinessDate: dateArg(slice.LastBusinessDate),
		})
	}
	return out, nil
}

// ownedStores resolves the caller's active owner memberships. This is the authorization for the
// multi-store routes: a store id in the query is a filter on this list, never a way into it.
func (s *reportService) ownedStores(ctx context.Context, actor domain.Actor) ([]uuid.UUID, error) {
	memberships, err := s.repos.Member.ListByUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, 0, len(memberships))
	for _, m := range memberships {
		if m.Status == "active" && m.Role == domain.RoleOwner {
			out = append(out, m.StoreID)
		}
	}
	// An owner of nothing gets an empty report rather than a 403: they were allowed to ask, and
	// the honest answer is "no stores", not "you may not look".
	return out, nil
}
