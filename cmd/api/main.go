// Command api is the POS backend: wiring, embedded migrations, graceful shutdown.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"gitlab.com/pos-system3031735/server/internal/adapter/http"
	"gitlab.com/pos-system3031735/server/internal/adapter/postgres"
	"gitlab.com/pos-system3031735/server/internal/app"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/db"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	logger.SetDefault(log)
	started := time.Now()
	log.Info("starting senjapos-api",
		slog.String("env", cfg.Env), slog.String("version", cfg.Version))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ------------------------------------------------------------- database --
	pool, err := db.Open(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	if cfg.Database.MigrateOnBoot {
		mg, err := db.NewMigrator(cfg.Database.URL)
		if err != nil {
			return fmt.Errorf("migrator: %w", err)
		}
		if err := mg.Up(); err != nil {
			_ = mg.Close()
			return fmt.Errorf("migrate: %w", err)
		}
		version, dirty, err := mg.Version()
		_ = mg.Close()
		if err != nil {
			return fmt.Errorf("schema version: %w", err)
		}
		if dirty {
			return fmt.Errorf("schema %d is dirty; a previous migration failed", version)
		}
		log.Info("migrations applied", slog.Int("version", int(version)))
	}

	// ---------------------------------------------------------- dependencies --
	// app.Build is the single composition root; the integration harness calls it too, so a
	// new service is wired once and both the server and the HTTP suite get it.
	deps, dbx, err := app.Build(cfg, pool, started)
	if err != nil {
		return fmt.Errorf("build dependencies: %w", err)
	}

	// ---------------------------------------------------------- background --
	if cfg.Jobs.Enabled {
		go runMaintenanceJobs(ctx, log, dbx.Maintenance(), cfg.Jobs)
	}

	// --------------------------------------------------------------- router --
	engine := http.New(deps)

	addr := net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port))
	log.Info("listening", slog.String("addr", addr), slog.String("base", cfg.Server.BasePath))

	if err := http.Server(ctx, addr, engine, cfg.Server.ShutdownTimeout); err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	log.Info("shutdown complete")
	return nil
}

// runMaintenanceJobs sweeps expired rows on a timer.
//
// The operational tables grow without bound otherwise: idempotency rows after 7 days
// (§8.5.1) and audit logs after 24 months (§5.4). The financial record itself,
// transactions + transaction_items, is never swept.
func runMaintenanceJobs(ctx context.Context, log *slog.Logger, m *postgres.Maintenance, cfg config.Jobs) {
	ticker := time.NewTicker(cfg.BackgroundInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep(ctx, log, m, cfg)
		}
	}
}

func sweep(ctx context.Context, log *slog.Logger, m *postgres.Maintenance, cfg config.Jobs) {
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	res, err := m.Sweep(runCtx, time.Now().UTC().Add(-cfg.IdempotencyTTL), time.Now().UTC().Add(-cfg.AuditRetention))
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			log.Warn("maintenance sweep failed", slog.Any("error", err))
		}
		return
	}
	if res.IdempotencyKeys+res.RefreshTokens+res.AuditLogs > 0 {
		log.Info("maintenance sweep",
			slog.Int64("idempotencyKeys", res.IdempotencyKeys),
			slog.Int64("refreshTokens", res.RefreshTokens),
			slog.Int64("auditLogs", res.AuditLogs))
	}
}
