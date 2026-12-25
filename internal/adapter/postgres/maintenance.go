package postgres

import (
	"context"
	"time"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
)

type Maintenance struct {
	q *dbgen.Queries
}

func (d *DB) Maintenance() *Maintenance { return &Maintenance{q: dbgen.New(d.pool)} }

type SweepResult struct {
	IdempotencyKeys int64
	RefreshTokens   int64
	AuditLogs       int64
}

// Sweep deletes expired credentials, idempotency rows, and audit entries (§5.4).
// Transactions are never deleted.
func (m *Maintenance) Sweep(ctx context.Context, idempotencyCutoff, auditCutoff time.Time) (SweepResult, error) {
	var out SweepResult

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
