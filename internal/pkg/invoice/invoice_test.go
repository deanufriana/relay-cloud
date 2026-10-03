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
