// Package db owns the pgx pool, tx helpers, migrations, and health checks (§3, §11.4).
package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
)

type Pool = pgxpool.Pool

// Querier is satisfied by both *pgxpool.Pool and pgx.Tx (§4.1.2).
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error)
}

// registerNumericAsText forces text wire format so pgtype.Numeric.Scan never receives raw binary bytes.
func registerNumericAsText(m *pgtype.Map) {
	m.RegisterType(&pgtype.Type{
		Name:  "numeric",
		OID:   pgtype.NumericOID,
		Codec: textPreferredCodec{NumericCodec: pgtype.NumericCodec{}},
	})
}

type textPreferredCodec struct {
	pgtype.NumericCodec
}

func (textPreferredCodec) PreferredFormat() int16 { return pgx.TextFormatCode }

func Open(ctx context.Context, cfg config.Database) (*Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse database DSN: %w", err)
	}
	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnLifetime = cfg.MaxConnLife
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdle
	poolCfg.ConnConfig.RuntimeParams["application_name"] = "senjapos-api"
	// §6.5: report bucketing is store-timezone aware; every session gets a sane default
	// and store-scoped handlers override it via UseStoreTimezone.
	poolCfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	if cfg.StatementTimeout > 0 {
		poolCfg.ConnConfig.RuntimeParams["statement_timeout"] = strconv.FormatInt(cfg.StatementTimeout.Milliseconds(), 10)
	}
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

// InTx runs fn in a READ COMMITTED transaction (§5.5.2, §6.1).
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

// RetryTx retries 40001/40P01 up to 3 times with jittered backoff (§5.5.2).
func RetryTx(ctx context.Context, pool *Pool, fn func(tx pgx.Tx) error) error {
	backoff := []time.Duration{10 * time.Millisecond, 30 * time.Millisecond, 90 * time.Millisecond}
	var err error
	for attempt := range len(backoff) + 1 {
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
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code == "40001" || pgErr.Code == "40P01"
	}
	return false
}

func jitter(d time.Duration) time.Duration {
	spread := d / 5
	if spread <= 0 {
		return d
	}
	off := time.Duration(time.Now().UnixNano() % int64(spread*2))
	return d - spread + off
}

// Ping checks database reachability for GET /readyz (§9.12).
func Ping(ctx context.Context, pool *Pool) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return pool.Ping(ctx)
}
