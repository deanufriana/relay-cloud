package postgres

import (
	"context"
	"time"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
)

// Maintenance runs the retention sweeps. It is separate from the repositories because it
// is housekeeping, not a domain operation, and because the SQL must stay inside this
// adapter rather than leaking into main.
type Maintenance struct {
	q *dbgen.Queries
}

// Maintenance returns the pool-bound sweeper.
func (d *DB) Maintenance() *Maintenance { return &Maintenance{q: dbgen.New(d.pool)} }

// SweepResult reports what a sweep deleted.
type SweepResult struct {
	IdempotencyKeys int64
	RefreshTokens   int64
	AuditLogs       int64
}

// Sweep deletes expired credentials, idempotency rows and audit entries.
//
// Audit retention is 24 months because audit history is change history, not the financial
// record; transactions and transaction_items are never deleted (§5.4).
func (m *Maintenance) Sweep(ctx context.Context, idempotencyCutoff, auditCutoff time.Time) (SweepResult, error) {
	var out SweepResult

	// :execrows returns the affected count, so one pass both deletes and reports.
	if n, err := m.q.DeleteIdempotencyKeysBefore(ctx, toTimestamptz(idempotencyCutoff)); err != nil {
		return out, toDBErr(err)
	} else {
		out.IdempotencyKeys = n
	}
	if n, err := m.q.DeleteExpiredRefreshTokens(ctx); err != nil {
		return out, toDBErr(err)
	} else {
		out.RefreshTokens = n
	}
	if n, err := m.q.DeleteAuditLogsBefore(ctx, toTimestamptz(auditCutoff)); err != nil {
		return out, toDBErr(err)
	} else {
		out.AuditLogs = n
	}
	return out, nil
}
