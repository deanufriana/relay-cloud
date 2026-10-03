package invoice

import "testing"

// §6.6 guard 2: the shape comparison must accept a safe width change and reject a
// separator change. Getting this wrong either blocks a legitimate setting change or, far
// worse, allows one that produces a duplicate invoice number in production.
func TestSkeleton(t *testing.T) {
	tests := []struct {
		format string
		want   string
		note   string
	}{
		// The skeleton keeps every literal and collapses each run of digits, but the
		// sequence placeholder is dropped entirely: the caller strips the trailing
		// sequence from an issued number before comparing, so keeping it would guarantee a
		// mismatch.
		{"INV-{YYYYMMDD}-{seq:4}", "INV-" + ShapeMarker + "-", "date run collapses"},
		// Each digit RUN collapses separately, so two date placeholders separated by a
		// literal keep that literal between two markers - which is exactly what the issued
		// number collapses to, so the comparison still matches.
		{"INV/{YYYY}/{MM}/{seq:4}", "INV/" + ShapeMarker + "/" + ShapeMarker + "/", "slashes preserved"},
		{"TRX-{YY}{MM}-{seq:3}", "TRX-" + ShapeMarker + "-", "adjacent placeholders merge"},
		{"INV-{seq:4}", "INV-", "no date placeholder"},
		{"INV-{YYYYMMDD}-{seq:9}", "INV-" + ShapeMarker + "-", "width does not affect shape"},
	}
	for _, tc := range tests {
		t.Run(tc.note, func(t *testing.T) {
			if got := Skeleton(tc.format); got != tc.want {
				t.Errorf("Skeleton(%q) = %q, want %q", tc.format, got, tc.want)
			}
		})
	}
}

func TestSkeletonRejectsInvalidTemplates(t *testing.T) {
	if got := Skeleton("INV-{year}-{seq:4}"); got != "" {
		t.Errorf("an invalid template must yield an empty skeleton, got %q", got)
	}
	if got := Skeleton("INV-{YYYY}"); got != "" {
		t.Errorf("a template with no sequence must yield an empty skeleton, got %q", got)
	}
}

// The comparison the store usecase performs: sample an issued number, split off its
// sequence, collapse digits, and compare with the candidate template's skeleton.
func TestShapeComparisonAcceptsSafeChanges(t *testing.T) {
	const issued = "INV-20261003-0042"

	t.Run("widening the sequence width is safe", func(t *testing.T) {
		prefix, digits := SplitTrailingDigits(issued)
		if digits != "0042" {
			t.Fatalf("digits = %q", digits)
		}
		if CollapseShape(prefix) != Skeleton("INV-{YYYYMMDD}-{seq:9}") {
			t.Error("a width-only change must not be rejected")
		}
	})

	t.Run("changing the separator is unsafe", func(t *testing.T) {
		prefix, _ := SplitTrailingDigits(issued)
		if CollapseShape(prefix) == Skeleton("INV/{YYYY}/{MM}/{seq:4}") {
			t.Error("a separator change must be rejected")
		}
	})

	t.Run("daily to monthly keeps the shape", func(t *testing.T) {
		// Switching {YYYYMMDD} to {YYYYMM} still renders INV-<digits>-<seq>, so already
		// issued numbers keep their form and no collision is introduced.
		prefix, _ := SplitTrailingDigits(issued)
		if CollapseShape(prefix) != Skeleton("INV-{YYYYMM}-{seq:4}") {
			t.Error("daily to monthly should keep the numbering shape")
		}
	})

	t.Run("dropping the prefix is unsafe", func(t *testing.T) {
		prefix, _ := SplitTrailingDigits(issued)
		if CollapseShape(prefix) == Skeleton("{YYYYMMDD}-{seq:4}") {
			t.Error("removing the literal prefix must be rejected")
		}
	})
}

func TestSplitTrailingDigits(t *testing.T) {
	tests := []struct {
		in     string
		prefix string
		digits string
	}{
		{"INV-20261003-0042", "INV-20261003-", "0042"},
		{"INV/2026/10/42", "INV/2026/10/", "42"},
		{"123", "", "123"},
		{"", "", ""},
		{"INV-", "INV-", ""},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			p, d := SplitTrailingDigits(tc.in)
			if p != tc.prefix || d != tc.digits {
				t.Errorf("SplitTrailingDigits(%q) = (%q, %q), want (%q, %q)", tc.in, p, d, tc.prefix, tc.digits)
			}
		})
	}
}

// Two different numbers from the same template must collapse to the same shape; otherwise
// the guard would flag every transaction after the first.
func TestCollapseShapeIsStableAcrossNumbers(t *testing.T) {
	shapes := map[string]bool{}
	for _, no := range []string{"INV-20261001-0001", "INV-20261002-0999", "INV-20261003-123456"} {
		prefix, _ := SplitTrailingDigits(no)
		shapes[CollapseShape(prefix)] = true
	}
	if len(shapes) != 1 {
		t.Errorf("numbers from one template produced %d distinct shapes: %v", len(shapes), shapes)
	}
}
