package usecase

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

func jakarta(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	return loc
}

func makassar(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Makassar")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	return loc
}

// §6.5: an ONLINE sale with no client clock gets the store's today, in the store timezone.
func TestResolveBusinessDateOnline(t *testing.T) {
	loc := jakarta(t)

	got, err := ResolveBusinessDate(loc, nil)
	require.NoError(t, err)
	want := StoreToday(loc)
	require.Equal(t, want.Format(time.DateOnly), got.Format(time.DateOnly))
}

// §6.5: an OFFLINE sale keeps the day it happened, which is the whole point of the column.
// A sale taken five days ago and synced today must still report under its own day.
//
// Dates are built relative to today rather than hardcoded, because the clamp is relative to
// the store's current day and a fixed date would age into "in the future" as the suite runs
// over time.
func TestResolveBusinessDateUsesDeviceClock(t *testing.T) {
	loc := jakarta(t)
	fiveDaysAgo := StoreToday(loc).AddDate(0, 0, -5)
	clientAt := fiveDaysAgo.Add(21*time.Hour + 30*time.Minute)

	got, err := ResolveBusinessDate(loc, &clientAt)
	require.NoError(t, err)
	require.Equal(t, fiveDaysAgo.Format(time.DateOnly), got.Format(time.DateOnly))
}

// The conversion uses the STORE timezone, not the device's. A tablet set to UTC+9 must not
// shift the store's daily totals.
func TestResolveBusinessDateUsesStoreTimezoneNotDevice(t *testing.T) {
	jkt := jakarta(t)
	tokyo := time.FixedZone("JST", 9*60*60)
	today := StoreToday(jkt)

	// 22:00 in Tokyo is 14:00 in Jakarta: the same store-local day.
	at := time.Date(today.Year(), today.Month(), today.Day(), 22, 0, 0, 0, tokyo)
	got, err := ResolveBusinessDate(jkt, &at)
	require.NoError(t, err)
	require.Equal(t, today.Format(time.DateOnly), got.Format(time.DateOnly))

	// 01:00 the NEXT day in Tokyo is 23:00 today in Jakarta: still the same store day.
	// (Jakarta is two hours behind Tokyo, so only the first two JST hours roll back.)
	at = time.Date(today.Year(), today.Month(), today.Day(), 1, 0, 0, 0, tokyo).AddDate(0, 0, 1)
	got, err = ResolveBusinessDate(jkt, &at)
	require.NoError(t, err)
	require.Equal(t, today.Format(time.DateOnly), got.Format(time.DateOnly))
}

// The edge that matters for Indonesian stores: a sale at 23:30 WIB belongs to that day even
// though it is already the next day in UTC.
func TestResolveBusinessDateCrossesUTCBoundary(t *testing.T) {
	loc := jakarta(t)
	today := StoreToday(loc)

	// 23:30 store time: still today, and its UTC date is the same day.
	at := time.Date(today.Year(), today.Month(), today.Day(), 23, 30, 0, 0, loc)
	got, err := ResolveBusinessDate(loc, &at)
	require.NoError(t, err)
	require.Equal(t, today.Format(time.DateOnly), got.Format(time.DateOnly))

	// 00:30 store time the NEXT day is still the previous day in UTC. Bucketing on UTC
	// would file that sale under the wrong day, which is exactly the mis-dating §6.5 warns
	// about. Use two days ago so the date is not "in the future".
	next := today.AddDate(0, 0, -2).AddDate(0, 0, 1)
	at = time.Date(next.Year(), next.Month(), next.Day(), 0, 30, 0, 0, loc)
	got, err = ResolveBusinessDate(loc, &at)
	require.NoError(t, err)
	require.Equal(t, next.Format(time.DateOnly), got.Format(time.DateOnly))
	require.NotEqual(t, at.UTC().Format(time.DateOnly), got.Format(time.DateOnly),
		"this case exists precisely because the UTC day differs from the store day")
}

// A store in a different timezone keeps its own calendar.
func TestResolveBusinessDatePerStoreTimezone(t *testing.T) {
	jkt := jakarta(t)
	mks := makassar(t)
	today := StoreToday(jkt)

	// 21:00 WIB is 22:00 WITA: same calendar day for both stores.
	at := time.Date(today.Year(), today.Month(), today.Day(), 21, 0, 0, 0, jkt)
	gotJkt, err := ResolveBusinessDate(jkt, &at)
	require.NoError(t, err)
	gotMks, err := ResolveBusinessDate(mks, &at)
	require.NoError(t, err)
	require.Equal(t, today.Format(time.DateOnly), gotJkt.Format(time.DateOnly))
	require.Equal(t, today.Format(time.DateOnly), gotMks.Format(time.DateOnly))

	// 23:00 WIB is already 00:00 the next day in Makassar. Different days for the two stores
	// is correct behaviour, not a bug. Two days back so the later date is not in the future.
	yesterday := today.AddDate(0, 0, -2)
	at = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 0, 0, 0, jkt)
	gotJkt, err = ResolveBusinessDate(jkt, &at)
	require.NoError(t, err)
	gotMks, err = ResolveBusinessDate(mks, &at)
	require.NoError(t, err)
	require.Equal(t, yesterday.Format(time.DateOnly), gotJkt.Format(time.DateOnly))
	require.Equal(t, yesterday.AddDate(0, 0, 1).Format(time.DateOnly), gotMks.Format(time.DateOnly))
}

// A badly drifted clock is clamped or refused, never trusted.
func TestResolveBusinessDateRejectsDrift(t *testing.T) {
	loc := jakarta(t)
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, loc)

	t.Run("far future is refused", func(t *testing.T) {
		future := today.AddDate(0, 0, 2)
		_, err := ResolveBusinessDate(loc, &future)
		require.Error(t, err)
		var be *domain.BusinessDateError
		require.ErrorAs(t, err, &be)
		require.Equal(t, "in_the_future", be.Reason)
	})

	t.Run("beyond the window is refused", func(t *testing.T) {
		old := today.AddDate(0, 0, -(MaxBusinessDateAgeDays + 5))
		_, err := ResolveBusinessDate(loc, &old)
		require.Error(t, err)
		var be *domain.BusinessDateError
		require.ErrorAs(t, err, &be)
		require.Equal(t, "older_than_window", be.Reason)
	})

	t.Run("just inside the window is accepted", func(t *testing.T) {
		// A device that has been off for most of a year can still sync: §7.3 block supply is
		// the real limit, not the calendar.
		old := today.AddDate(0, 0, -(MaxBusinessDateAgeDays - 1))
		got, err := ResolveBusinessDate(loc, &old)
		require.NoError(t, err)
		require.Equal(t, old.Format(time.DateOnly), got.Format(time.DateOnly))
	})

	t.Run("today is accepted", func(t *testing.T) {
		got, err := ResolveBusinessDate(loc, &today)
		require.NoError(t, err)
		require.Equal(t, today.Format(time.DateOnly), got.Format(time.DateOnly))
	})
}

// §6.5 as amended: 365 days, not the PRD's 90, because a 90-day hard reject silently caps
// offline operation. Recorded as a deviation.
func TestMaxBusinessDateAgeIs365Days(t *testing.T) {
	require.Equal(t, 365, MaxBusinessDateAgeDays,
		"a 90-day window would contradict the §7.12 'no protocol cap' decision")
}

func TestSameBusinessDay(t *testing.T) {
	loc := jakarta(t)
	day := StoreToday(loc).AddDate(0, 0, -3)
	morning := time.Date(day.Year(), day.Month(), day.Day(), 8, 0, 0, 0, loc)
	evening := time.Date(day.Year(), day.Month(), day.Day(), 23, 0, 0, 0, loc)
	nextDay := morning.AddDate(0, 0, 1)

	require.True(t, SameBusinessDay(morning, evening, loc))
	require.False(t, SameBusinessDay(evening, nextDay, loc))

	// Same instant expressed in two zones must still be the same moment.
	utc := morning.UTC()
	require.True(t, SameBusinessDay(morning, utc, loc))
}

func TestParseDate(t *testing.T) {
	got, err := ParseDate("2026-10-03")
	require.NoError(t, err)
	require.Equal(t, "2026-10-03", got.Format(time.DateOnly))
	_ = got

	empty, err := ParseDate("")
	require.NoError(t, err, "an absent filter is not an error")
	require.True(t, empty.IsZero())

	_, err = ParseDate("03/10/2026")
	require.Error(t, err, "a wrong format must be reported, not guessed")
}

func TestStoreToday(t *testing.T) {
	loc := jakarta(t)
	today := StoreToday(loc)
	require.Equal(t, 0, today.Hour(), "today must be midnight store time")
	require.Equal(t, 0, today.Minute())
	require.Equal(t, loc, today.Location())
}
