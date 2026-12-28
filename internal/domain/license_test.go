package domain

import (
	"testing"
	"time"
	"uuid"
)

var (
	licStore   = uuid.MustParse("00000000-0000-7000-8000-0000000000a1")
	licDevice  = uuid.MustParse("00000000-0000-7000-8000-0000000000b1")
	licDevice2 = uuid.MustParse("00000000-0000-7000-8000-0000000000b2")
)

func at(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, time.UTC)
}

// TestLicenseStateIsTheLadder is the whole commercial promise in one table: inside the term
// everything is open, past the term but inside the grace everything is still open, and past
// the grace only the register keeps working.
func TestLicenseStateIsTheLadder(t *testing.T) {
	expiry := at(2026, time.November, 1)
	lic := License{Plan: PlanStandard, DeviceSeats: 2,
		StartsAt: at(2026, time.October, 1), ExpiresAt: &expiry}

	cases := []struct {
		name string
		now  time.Time
		want LicenseState
	}{
		{"inside the term", at(2026, time.October, 20), LicenseActive},
		{"the last day still counts", at(2026, time.October, 31), LicenseActive},
		{"the expiry instant itself is expired", at(2026, time.November, 1), LicenseExpired},
		{"inside the grace", at(2026, time.November, 5), LicenseExpired},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := lic.State(tc.now); got != tc.want {
				t.Errorf("State(%s) = %q, want %q", tc.now.Format(time.DateOnly), got, tc.want)
			}
		})
	}

	// A licence that has not started owes nothing yet, and must not hand out seats.
	pending := lic
	pending.StartsAt = at(2026, time.December, 1)
	if got := pending.State(at(2026, time.October, 20)); got == LicenseActive {
		t.Error("a licence that has not started must not be active")
	}

	// Revocation beats every other state, including an unexpired one.
	revoked := lic
	revokedAt := at(2026, time.October, 15)
	revoked.RevokedAt = &revokedAt
	if got := revoked.State(at(2026, time.October, 20)); got != LicenseRevoked {
		t.Errorf("State() = %q, want %q", got, LicenseRevoked)
	}
}

func TestGraceDeadlineIsAfterTheTerm(t *testing.T) {
	expiry := at(2026, time.November, 1)
	lic := License{ExpiresAt: &expiry}
	want := expiry.Add(GraceDays * 24 * time.Hour)
	got := lic.GraceDeadline()
	if got == nil || !got.Equal(want) {
		t.Errorf("GraceDeadline() = %v, want %s", got, want)
	}
}

// TestPerpetualLicenceNeverExpires is the offline tier: a one-time purchase with no end date.
// It stays active however far the clock moves, and it has no grace deadline to reach.
func TestPerpetualLicenceNeverExpires(t *testing.T) {
	lic := License{Plan: PlanStandard, Mode: ModeOffline, DeviceSeats: 2,
		StartsAt: at(2026, time.October, 1)}

	for _, now := range []time.Time{
		at(2026, time.October, 20),
		at(2030, time.January, 1),
		at(2999, time.January, 1),
	} {
		if got := lic.State(now); got != LicenseActive {
			t.Errorf("State(%s) = %q, want %q", now.Format(time.DateOnly), got, LicenseActive)
		}
	}
	if lic.GraceDeadline() != nil {
		t.Error("a perpetual licence has no grace deadline")
	}
	if lic.Expired(at(2999, time.January, 1)) {
		t.Error("a perpetual licence must never expire")
	}
}

// TestSeatExhaustionNeverEvictsTheHolder is the case that would quietly cost a shop money:
// a terminal that already holds a seat must keep it even when the allowance is full, because
// evicting the terminal that is asking is a bug and not a policy.
func TestSeatExhaustionNeverEvictsTheHolder(t *testing.T) {
	lic := License{DeviceSeats: 2}
	if lic.DeviceSeatsExhausted(2, licDevice, true) {
		t.Error("a terminal already holding a seat must not be refused at the cap")
	}
	if !lic.DeviceSeatsExhausted(2, licDevice2, false) {
		t.Error("a new terminal must be refused once the allowance is full")
	}
	if lic.DeviceSeatsExhausted(1, licDevice2, false) {
		t.Error("a new terminal must be admitted while a seat is free")
	}
}

// TestManagementIsTheOnlyGate is the assertion the whole feature rests on: expiry closes
// management features and nothing else.
func TestManagementIsTheOnlyGate(t *testing.T) {
	for state, want := range map[LicenseState]bool{
		LicenseActive:  true,
		LicenseGrace:   false,
		LicenseExpired: false,
		LicenseRevoked: false,
	} {
		s := LicenseStatus{State: state}
		if got := s.CanUseManagement(); got != want {
			t.Errorf("state %q: CanUseManagement() = %v, want %v", state, got, want)
		}
	}
}

func TestTrialIsThirtyDaysAndOneSeat(t *testing.T) {
	now := at(2026, time.October, 6)
	lic := NewTrialLicense(licStore, now)

	if lic.Plan != PlanTrial {
		t.Errorf("Plan = %q, want %q", lic.Plan, PlanTrial)
	}
	if lic.DeviceSeats != TrialSeats {
		t.Errorf("DeviceSeats = %d, want %d", lic.DeviceSeats, TrialSeats)
	}
	if lic.ExpiresAt == nil || !lic.ExpiresAt.Equal(now.AddDate(0, 0, TrialDays)) {
		t.Errorf("ExpiresAt = %v, want %s", lic.ExpiresAt, now.AddDate(0, 0, TrialDays))
	}
	if lic.StoreID != licStore {
		t.Errorf("StoreID = %s, want the store it was created for", lic.StoreID)
	}
	// A trial must be usable the moment it is created, or a first run opens closed.
	if got := lic.State(now); got != LicenseActive {
		t.Errorf("a fresh trial reads %q, want %q", got, LicenseActive)
	}
}

func TestFreeLicenseIsPerpetualOfflineAndOneSeat(t *testing.T) {
	now := at(2026, time.October, 6)
	lic := NewFreeLicense(licStore, now)

	if lic.Plan != PlanStandard {
		t.Errorf("Plan = %q, want %q", lic.Plan, PlanStandard)
	}
	if lic.Mode != ModeOffline {
		t.Errorf("Mode = %q, want %q", lic.Mode, ModeOffline)
	}
	if lic.DeviceSeats != FreeSeats {
		t.Errorf("DeviceSeats = %d, want %d", lic.DeviceSeats, FreeSeats)
	}
	if lic.ExpiresAt != nil {
		t.Errorf("ExpiresAt = %v, want nil (perpetual)", lic.ExpiresAt)
	}
	if lic.GraceDeadline() != nil {
		t.Errorf("GraceDeadline() = %v, want nil (perpetual)", lic.GraceDeadline())
	}
	if lic.AdminNote != FreeOfflineNote {
		t.Errorf("AdminNote = %q, want %q", lic.AdminNote, FreeOfflineNote)
	}
	if lic.StoreID != licStore {
		t.Errorf("StoreID = %s, want the store it was created for", lic.StoreID)
	}
	// Never expires even far in the future.
	if got := lic.State(now.AddDate(10, 0, 0)); got != LicenseActive {
		t.Errorf("free licence 10 years later reads %q, want %q", got, LicenseActive)
	}
}
