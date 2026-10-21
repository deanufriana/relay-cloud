package invoice

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var ref = time.Date(2026, time.October, 3, 9, 42, 11, 0, time.UTC)

// The three worked examples printed in §6.6.
func TestRenderPRDExamples(t *testing.T) {
	tests := []struct {
		format string
		seq    int64
		want   string
	}{
		{"INV-{YYYYMMDD}-{seq:4}", 42, "INV-20261003-0042"},
		{"INV/{YYYY}/{MM}/{seq:4}", 42, "INV/2026/10/0042"},
		{"TRX-{YY}{MM}-{seq:3}", 42, "TRX-2610-042"},
		{DefaultFormat, 42, "INV-20261003-0042"},
	}

	for _, tc := range tests {
		t.Run(tc.format, func(t *testing.T) {
			got, err := Render(tc.format, ref, tc.seq, DefaultSeqWidth)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestRenderPrefixAndDefaults(t *testing.T) {
	got, err := Render("{prefix}/{seq}", ref, 7, 5)
	require.NoError(t, err)
	require.Equal(t, "INV/00007", got)

	// {seq} with no width uses the store's invoice_seq_width.
	got, err = Render("X-{seq}", ref, 42, 6)
	require.NoError(t, err)
	require.Equal(t, "X-000042", got)

	// {seq:N} overrides the store default.
	got, err = Render("X-{seq:2}", ref, 42, 6)
	require.NoError(t, err)
	require.Equal(t, "X-42", got)
}

func TestRenderNeverTruncatesSequence(t *testing.T) {
	// A block that overruns its declared width must widen, not wrap.
	got, err := Render("INV-{seq:4}", ref, 12345, 4)
	require.NoError(t, err)
	require.Equal(t, "INV-12345", got)
}

func TestRenderLiteralSeparatorsSurvive(t *testing.T) {
	got, err := Render("  #{seq:3} / {YYYY} ", ref, 5, 4)
	require.NoError(t, err)
	require.Equal(t, "  #005 / 2026 ", got)
}

func TestPeriodKey(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{"INV-{YYYYMMDD}-{seq:4}", "2026-10-03"},
		{"INV-{DD}-{seq:4}", "2026-10-03"},
		{"INV-{YYYYMM}-{seq:4}", "2026-10"},
		{"INV-{MM}-{seq:4}", "2026-10"},
		{"INV-{YYYY}-{seq:4}", "2026"},
		{"INV-{YY}-{seq:4}", "26"},
		{"INV-{seq:4}", PeriodAll},
		{"{prefix}{seq:4}", PeriodAll},
	}

	for _, tc := range tests {
		t.Run(tc.format, func(t *testing.T) {
			require.Equal(t, tc.want, PeriodKey(tc.format, ref))
		})
	}
}

// The derived period is what makes an already-issued number stay unique. Two formats
// that render identically for a given instant must bucket identically.
func TestPeriodKeyMatchesRenderedShape(t *testing.T) {
	for _, format := range []string{DefaultFormat, "INV-{YYYYMM}-{seq:4}", "INV-{seq:4}"} {
		key := PeriodKey(format, ref)
		no, err := Render(format, ref, 1, DefaultSeqWidth)
		require.NoError(t, err)
		switch key {
		case "2026-10-03":
			require.Contains(t, no, "20261003")
		case "2026-10":
			require.Contains(t, no, "202610")
		case PeriodAll:
			require.NotContains(t, no, "2026")
		default:
			t.Fatalf("unexpected period key %q", key)
		}
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		format  string
		wantErr error
	}{
		{"default", DefaultFormat, nil},
		{"bare seq", "INV-{seq}", nil},
		{"seq with width", "INV-{seq:4}", nil},
		{"prefix only has no sequence", "{prefix}", ErrNoSequence},
		{"empty", "", ErrBadPlaceholder},
		{"whitespace", "   ", ErrBadPlaceholder},
		{"no sequence", "INV-{YYYY}", ErrNoSequence},
		{"unknown placeholder", "INV-{year}-{seq:4}", ErrUnknownPlaceholder},
		{"unclosed brace", "INV-{YYYYMMDD-{seq:4}", ErrBadPlaceholder},
		{"empty placeholder", "INV-{}-{seq:4}", ErrBadPlaceholder},
		{"argument on non seq", "INV-{MM:2}-{seq:4}", ErrUnknownPlaceholder},
		{"seq width zero", "INV-{seq:0}", ErrBadSeqWidth},
		{"seq width huge", "INV-{seq:99}", ErrBadSeqWidth},
		{"seq width non numeric", "INV-{seq:xx}", ErrBadSeqWidth},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(tc.format)
			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestRenderRejectsInvalidTemplate(t *testing.T) {
	_, err := Render("INV-{year}-{seq:4}", ref, 1, 4)
	require.ErrorIs(t, err, ErrUnknownPlaceholder)
}

// A monthly-reset template is the recommendation for stores needing multi-day offline
// operation (§6.6/§7.3): a daily template expires an offline block at midnight.
func TestMonthlyTemplateSurvivesDayRollover(t *testing.T) {
	const format = "INV-{YYYYMM}-{seq:4}"
	nextDay := ref.AddDate(0, 0, 1)

	require.Equal(t, PeriodKey(format, ref), PeriodKey(format, nextDay),
		"a monthly bucket must not roll over at midnight")

	first, err := Render(format, ref, 1, 4)
	require.NoError(t, err)
	second, err := Render(format, nextDay, 2, 4)
	require.NoError(t, err)
	require.NotEqual(t, first, second)
	require.Equal(t, "INV-202610-0001", first)
	require.Equal(t, "INV-202610-0002", second)
}

// Render covers every placeholder, because the invoice format is a contract with the shop's
// existing books: an operator who picks "{YYYYMMDD}/{seq}" expects exactly that.
func TestRenderEveryPlaceholder(t *testing.T) {
	at := time.Date(2026, 3, 7, 15, 4, 5, 0, time.UTC)
	cases := []struct {
		format string
		want   string
	}{
		{"{prefix}-{YYYYMMDD}-{seq:4}", "INV-20260307-0007"},
		{"{prefix}/{YYYYMM}/{seq}", "INV/202603/0007"},
		{"{prefix}-{YY}{MM}{DD}-{seq:3}", "INV-260307-007"},
		{"{prefix}-{YYYY}-{seq:2}", "INV-2026-07"},
		// A per-placeholder width overrides the store default.
		{"{prefix}-{seq:6}", "INV-000007"},
	}
	for _, tc := range cases {
		got, err := Render(tc.format, at, 7, 4)
		if err != nil {
			t.Errorf("Render(%q) = %v", tc.format, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Render(%q) = %q, want %q", tc.format, got, tc.want)
		}
	}
}

// A sequence below one is clamped rather than rendered as 0 or negative: invoice 0000 would be
// reused the moment the counter wrapped.
func TestRenderClampsTheSequenceAndWidth(t *testing.T) {
	at := time.Date(2026, 3, 7, 0, 0, 0, 0, time.UTC)
	got, err := Render("{prefix}-{seq:4}", at, 0, 0)
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	// Width 0 is out of range, so the default (4) applies and the sequence is at least 1.
	if got != "INV-0001" {
		t.Errorf("Render = %q, want INV-0001", got)
	}

	got, err = Render("{prefix}-{seq}", at, 3, 99)
	if err != nil {
		t.Fatalf("Render = %v", err)
	}
	if got != "INV-0003" {
		t.Errorf("Render with an out-of-range width = %q, want the default width", got)
	}
}

// A bad format is an error, never a best-effort string: an invoice number is a legal record.
func TestRenderRejectsBadFormats(t *testing.T) {
	at := time.Now()
	for _, format := range []string{"", "{nope}", "{seq:x}", "{seq", "text}"} {
		if _, err := Render(format, at, 1, 4); err == nil {
			t.Errorf("Render(%q) was accepted", format)
		}
	}
}

// The period key decides when the counter restarts. Testing {YYYYMM} before {YYYY} is the
// ordering bug this guards: a monthly format bucketed yearly would repeat numbers.
func TestPeriodKeyOrdering(t *testing.T) {
	at := time.Date(2026, 3, 7, 12, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"{prefix}-{YYYYMMDD}-{seq}": "2026-03-07",
		"{prefix}-{DD}-{seq}":       "2026-03-07",
		"{prefix}-{YYYYMM}-{seq}":   "2026-03",
		"{prefix}-{MM}-{seq}":       "2026-03",
		"{prefix}-{YYYY}-{seq}":     "2026",
		"{prefix}-{seq}":            "all",
	}
	for format, want := range cases {
		if got := PeriodKey(format, at); got != want {
			t.Errorf("PeriodKey(%q) = %q, want %q", format, got, want)
		}
	}
}

// Skeleton is the shape guard: two formats that produce the same digit pattern are the same
// shape, and an operator switching between them would collide with existing invoice numbers.
func TestSkeletonCollapsesDigitsAndRejectsBadFormats(t *testing.T) {
	same := []string{
		"{prefix}-{YYYYMMDD}-{seq:4}",
		"{prefix}-{YYYY}-{seq:4}",
	}
	first := Skeleton(same[0])
	if first == "" {
		t.Fatal("Skeleton returned nothing for a valid format")
	}
	if Skeleton(same[1]) != first {
		t.Errorf("two date placeholders produced different shapes: %q vs %q",
			first, Skeleton(same[1]))
	}
	if Skeleton("{nope}") != "" {
		t.Error("Skeleton accepted an invalid format")
	}
}

func TestCollapseShape(t *testing.T) {
	// The marker is the package's own, not a literal: it is chosen so no real invoice text can
	// contain it by accident.
	m := ShapeMarker
	cases := map[string]string{
		"INV-20261003-0042": "INV-" + m + "-" + m,
		"":                  "",
		"no digits":         "no digits",
		"a1b22c333":         "a" + m + "b" + m + "c" + m,
		"1234":              m,
	}
	for in, want := range cases {
		if got := CollapseShape(in); got != want {
			t.Errorf("CollapseShape(%q) = %q, want %q", in, got, want)
		}
	}
}
