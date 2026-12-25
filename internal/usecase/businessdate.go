package usecase

import (
	"fmt"
	"time"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// MaxBusinessDateAgeDays caps offline backdating at 365 days (deviates from §6.5's 90 days;
// see §7.12 / §15.3 — invoice blocks bound offline duration, not the calendar).
const MaxBusinessDateAgeDays = 365

// ResolveBusinessDate converts clientAt (or now, if nil) into the store's calendar day (§6.5).
// Reports bucket on business_date, not created_at or the device's local timezone.
func ResolveBusinessDate(loc *time.Location, clientAt *time.Time) (time.Time, error) {
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	if clientAt == nil {
		return today, nil
	}

	local := clientAt.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)

	earliest := today.AddDate(0, 0, -MaxBusinessDateAgeDays)
	if day.Before(earliest) {
		return time.Time{}, &domain.BusinessDateError{
			Got:      day.Format(time.DateOnly),
			Earliest: earliest.Format(time.DateOnly),
			Latest:   today.Format(time.DateOnly),
			Reason:   "older_than_window",
		}
	}
	latest := today.AddDate(0, 0, 1) // whole of today is valid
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

func StoreToday(loc *time.Location) time.Time {
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
}

func SameBusinessDay(a, b time.Time, loc *time.Location) bool {
	at := a.In(loc)
	bt := b.In(loc)
	return at.Year() == bt.Year() && at.YearDay() == bt.YearDay()
}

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
