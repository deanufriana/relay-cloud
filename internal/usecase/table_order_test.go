package usecase

import (
	"testing"
	"unicode/utf8"

	"tunaique-cloud/internal/domain"
)

func TestCanTransitionTableOrder(t *testing.T) {
	cases := []struct {
		from string
		to   string
		want bool
	}{
		{domain.TableOrderPending, domain.TableOrderConfirmed, true},
		{domain.TableOrderPending, domain.TableOrderPaid, true},
		{domain.TableOrderPending, domain.TableOrderCancelled, true},
		{domain.TableOrderPending, domain.TableOrderReady, false},
		{domain.TableOrderConfirmed, domain.TableOrderReady, true},
		{domain.TableOrderConfirmed, domain.TableOrderPaid, true},
		{domain.TableOrderReady, domain.TableOrderPaid, true},
		{domain.TableOrderPaid, domain.TableOrderCancelled, false},
		{domain.TableOrderCancelled, domain.TableOrderPending, false},
	}
	for _, tc := range cases {
		if got := domain.CanTransitionTableOrder(tc.from, tc.to); got != tc.want {
			t.Errorf("CanTransitionTableOrder(%q, %q) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestValidateStoreSlug(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"Kopi-Senja", "kopi-senja"},
		{"abc", "abc"},
		{"toko123", "toko123"},
	}
	for _, tc := range valid {
		got, err := validateStoreSlug(tc.in)
		if err != nil {
			t.Errorf("validateStoreSlug(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("validateStoreSlug(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	invalid := []string{"ab", "-abc", "abc-", "kopi_senja", "www", "api", "app", "m", "kopi senja"}
	for _, in := range invalid {
		if _, err := validateStoreSlug(in); err == nil {
			t.Errorf("validateStoreSlug(%q) expected error, got nil", in)
		}
	}
}

func TestTruncateRunesPreservesUTF8(t *testing.T) {
	in := "Es Kopi ☕☕☕ Less Sugar"
	got := truncateRunes(in, 10)
	if !utf8.ValidString(got) {
		t.Fatalf("truncateRunes produced invalid UTF-8: %q", got)
	}
	if len([]rune(got)) != 10 {
		t.Fatalf("len(runes) = %d, want 10", len([]rune(got)))
	}
}
