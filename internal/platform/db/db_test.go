package db

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"generic error", errors.New("boom"), false},
		{"unique violation", &pgconn.PgError{Code: "23505"}, false},
		{"serialization failure", &pgconn.PgError{Code: "40001"}, true},
		{"wrapped deadlock", fmt.Errorf("tx: %w", &pgconn.PgError{Code: "40P01"}), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := retryable(tc.err); got != tc.want {
				t.Fatalf("retryable(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestJitterBounds(t *testing.T) {
	base := 100 * time.Millisecond
	minWant := base - base/5
	maxWant := base + base/5
	for range 50 {
		got := jitter(base)
		if got < minWant || got > maxWant {
			t.Fatalf("jitter(%v) = %v, want in [%v, %v]", base, got, minWant, maxWant)
		}
	}
	if got := jitter(time.Nanosecond); got != time.Nanosecond {
		t.Fatalf("jitter(1ns) = %v, want 1ns", got)
	}
}

func TestRegisterNumericAsText(t *testing.T) {
	m := pgtype.NewMap()
	registerNumericAsText(m)

	typ, ok := m.TypeForOID(pgtype.NumericOID)
	if !ok {
		t.Fatal("numeric type not registered")
	}
	pf, ok := typ.Codec.(interface{ PreferredFormat() int16 })
	if !ok {
		t.Fatalf("codec %T does not implement PreferredFormat", typ.Codec)
	}
	if got := pf.PreferredFormat(); got != pgx.TextFormatCode {
		t.Fatalf("PreferredFormat() = %d, want %d", got, pgx.TextFormatCode)
	}
}
