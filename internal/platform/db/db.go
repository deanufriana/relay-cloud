// Package db owns the pgx pool, the transaction helper, migrations and health checks
// (PRD §3, §11.4).
package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
)

// Pool is the shared connection pool.
type Pool = pgxpool.Pool

// Querier is satisfied by both *pgxpool.Pool and pgx.Tx, so repository methods can
// run either standalone or inside Checkout's single transaction (PRD §4.1.2).
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error)
}

// Open dials Postgres and waits for it to accept connections. The process stays
// un-ready until then rather than crash-looping (§11.4).
// registerNumericAsText teaches pgx to send NUMERIC in text format.
//
// pgx delivers NUMERIC in BINARY format and decodes it into pgtype.Numeric. But
// pgtype.Numeric also implements database/sql's Scanner, and pgx routes sql.Scanner
// destinations through a plan that hands the Scanner the RAW WIRE BYTES in binary format.
// pgtype.Numeric.Scan only accepts a string or nil, so every read of a numeric column fails
// with the otherwise unattributable "cannot scan []uint8".
//
// tax_rate is numeric(5,4) - at most six characters - so asking for text costs nothing
// measurable and makes the column readable on every path.
func registerNumericAsText(m *pgtype.Map) {
	m.RegisterType(&pgtype.Type{
		Name:  "numeric",
		OID:   pgtype.NumericOID,
		Codec: textPreferredCodec{NumericCodec: pgtype.NumericCodec{}},
	})
}

// textPreferredCodec is pgx's own numeric codec with the wire format switched to text.
// Decoding is unchanged; only the transport differs.
type textPreferredCodec struct {
	pgtype.NumericCodec
}

func (textPreferredCodec) PreferredFormat() int16 { return pgx.TextFormatCode }

func Open(ctx context.Context, cfg config.Database) (*Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnLifetime = cfg.MaxConnLife
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdle
	poolCfg.ConnConfig.RuntimeParams["application_name"] = "senjapos-api"
	// §6.5: report bucketing is store-timezone aware; every session gets a sane default
	// and store-scoped handlers override it via UseStoreTimezone.
	poolCfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	poolCfg.AfterConnect = func(_ context.Context, conn *pgx.Conn) error {
		registerNumericAsText(conn.TypeMap())
		return nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	deadline := time.Now().Add(2 * time.Minute)
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = pool.Ping(pingCtx)
		cancel()
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			pool.Close()
			return nil, ctx.Err()
		}
		if time.Now().After(deadline) {
			pool.Close()
			return nil, fmt.Errorf("postgres unreachable after 2m: %w", err)
		}
		logger.From(ctx).Warn("waiting for postgres", slog.Any("error", err))
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, ctx.Err()
		case <-time.After(cfg.ConnectRetry):
		}
	}

	return pool, nil
}

// InTx runs fn inside a single transaction, committing on success and rolling back on
// error or panic. Checkout is one such transaction (§6.1).
//
// Isolation is pinned to READ COMMITTED: §5.5.2 rejects stronger levels because
// SERIALIZABLE adds retry storms under concurrent checkout.
func InTx(ctx context.Context, pool *Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			logger.From(ctx).Error("rollback failed", slog.Any("error", rbErr))
		}
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// RetryTx retries fn on serialisation failure (40001) and deadlock (40P01) up to
// three times with jittered backoff, as mandated by §5.5.2. The retry wraps the
// usecase, not the repository method.
func RetryTx(ctx context.Context, pool *Pool, fn func(tx pgx.Tx) error) error {
	backoff := []time.Duration{10 * time.Millisecond, 30 * time.Millisecond, 90 * time.Millisecond}
	var err error
	for attempt := 0; attempt <= len(backoff); attempt++ {
		err = InTx(ctx, pool, fn)
		if err == nil || !retryable(err) {
			return err
		}
		if attempt == len(backoff) {
			break
		}
		wait := jitter(backoff[attempt])
		logger.From(ctx).Warn("retrying transaction",
			slog.Int("attempt", attempt+1), slog.String("error", err.Error()))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	return err
}

func retryable(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "40001" || pgErr.Code == "40P01"
	}
	return false
}

// jitter adds +/-20% so competing retries do not resynchronise.
func jitter(d time.Duration) time.Duration {
	spread := d / 5
	if spread <= 0 {
		return d
	}
	off := time.Duration(time.Now().UnixNano() % int64(spread*2))
	return d - spread + off
}

// Ping reports database reachability for GET /readyz (§9.12).
func Ping(ctx context.Context, pool *Pool) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return pool.Ping(ctx)
}

// Stats exposes pool statistics for /metrics (§11.3).
func Stats(pool *Pool) *pgxpool.Stat { return pool.Stat() }
