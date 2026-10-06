package postgres

import (
	"testing"
	"time"
)

// toDate must keep the wall-clock date the caller resolved. A store-local midnight in a
// positive-offset zone is still the previous day in UTC, so truncating after t.UTC() moved
// every business_date back one day (README: business_date is the store's calendar).
func TestToDateKeepsStoreLocalDay(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	cases := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2026, 10, 6, 0, 0, 0, 0, jakarta), "2026-10-06"},
		{time.Date(2026, 10, 6, 23, 30, 0, 0, jakarta), "2026-10-06"},
		{time.Date(2026, 10, 6, 0, 0, 0, 0, time.UTC), "2026-10-06"},
	}
	for _, c := range cases {
		if got := toDate(c.in).Time.Format(time.DateOnly); got != c.want {
			t.Errorf("toDate(%v) = %s, want %s", c.in, got, c.want)
		}
	}
}
