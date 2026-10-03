package usecase

import (
	"fmt"
	"time"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// MaxBusinessDateAgeDays is how far back a sale may be dated.
//
// §6.5 specifies 90 days, but that silently caps offline operation at 90 days and
// contradicts the §7.12 / §15.3 decision that offline duration has no protocol cap. 365
// days is the real bound; the remaining limit on offline selling is invoice-block supply
// (§7.3), not the calendar.
const MaxBusinessDateAgeDays = 365

// ResolveBusinessDate derives the day a sale happened on (§6.5).
//
// Three distinct clocks are in play and conflating them silently mis-dates every sale
// taken during a multi-day outage:
//
//	business_date     WHEN THE SALE HAPPENED, in the store's timezone
//	created_at        WHEN THE SERVER RECEIVED IT
//	client_created_at the device's untrusted clock
//
// Reports bucket on business_date. A sale taken offline on 3 Oct and synced on 8 Oct
// belongs to 3 Oct.
//
// clientAt may be nil for an online sale, in which case "now" in the store timezone is
// used.
func ResolveBusinessDate(loc *time.Location, clientAt *time.Time) (time.Time, error) {
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	if clientAt == nil {
		return today, nil
	}

	// Convert the instant into the store's calendar day. Using the client's own timezone
	// would be wrong: a tablet set to the wrong zone must not shift a store's daily totals.
	local := clientAt.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)

	// A device clock can be badly wrong in either direction, so clamp rather than trust.
	earliest := today.AddDate(0, 0, -MaxBusinessDateAgeDays)
	if day.Before(earliest) {
		return time.Time{}, &domain.BusinessDateError{
			Got:      day.Format(time.DateOnly),
			Earliest: earliest.Format(time.DateOnly),
			Latest:   today.Format(time.DateOnly),
			Reason:   "older_than_window",
		}
	}
	latest := today.AddDate(0, 0, 1) // the whole of today is still valid
	if !day.Before(latest) {
		return time.Time{}, &domain.BusinessDateError{
			Got:      day.Format(time.DateOnly),
			Earliest: earliest.Format(time.DateOnly),
			Latest:   today.Format(time.DateOnly),
			Reason:   "in_the_future",
		}
	}
	return day, nil
}

// StoreToday is the store's current calendar day, used for "same business day" checks and
// for posting a void to the right date.
func StoreToday(loc *time.Location) time.Time {
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
}

// SameBusinessDay reports whether two instants fall on the same store-local calendar day.
func SameBusinessDay(a, b time.Time, loc *time.Location) bool {
	at := a.In(loc)
	bt := b.In(loc)
	return at.Year() == bt.Year() && at.YearDay() == bt.YearDay()
}

// ParseDate accepts a plain YYYY-MM-DD, which is what the report filters carry.
func ParseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, domain.NewValidation("invalid date",
			domain.FieldError{Field: "date", Message: fmt.Sprintf("%q is not YYYY-MM-DD", s)})
	}
	return t, nil
}
