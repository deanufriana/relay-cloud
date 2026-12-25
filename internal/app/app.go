// Package app is the composition root: the one place that knows how the adapters and the
// usecases are wired into the router.
//
// It exists because two callers need that wiring, cmd/api/main.go for the real server and
// internal/testsupport/integration for the HTTP suite, and when both spelled it out, adding a
// field to http.Deps meant editing the same constructor sequence twice. The integration
// harness had already drifted: it built its LocalDisk from a second t.TempDir() and a
// different signing key than the one its own config declared.
//
// Nothing else may depend on this package. It is the only place allowed to import both an
// adapter and a usecase, which is exactly what internal/architecture/layering_test.go
// enforces for the layers underneath.
package app

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	httpapi "gitlab.com/pos-system3031735/server/internal/adapter/http"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/handler"
	"gitlab.com/pos-system3031735/server/internal/adapter/postgres"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/platform/license"
	"gitlab.com/pos-system3031735/server/internal/platform/storage"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// specFile is served verbatim at /openapi.yaml, relative to the process working directory.
// A missing file is not fatal: the route simply does not register.
const specFile = "api/openapi.yaml"

// Build constructs every dependency the router needs.
//
// It returns the postgres store as well as the router deps because the caller needs it for
// things the router does not own: cmd/api runs the maintenance jobs off it, and the test
// harness reaches for repositories directly.
//
// Everything is read from cfg, so a caller only has to describe its environment in one place.
// pool and started are passed in because they are process state, not configuration.
func Build(cfg config.Config, pool *pgxpool.Pool, started time.Time) (httpapi.Deps, *postgres.DB, error) {
	dbx := postgres.New(pool)
	repos := dbx.Repository()

	disk, err := storage.NewLocalDisk(storage.LocalOptions{
		Root:        cfg.Storage.LocalDir,
		SigningKey:  cfg.Storage.MediaSigningKey,
		URLTTL:      cfg.Storage.MediaURLTTL,
		MediaPrefix: "/media",
	})
	if err != nil {
		return httpapi.Deps{}, nil, fmt.Errorf("storage: %w", err)
	}

	tokens := usecase.NewTokenIssuer(
		cfg.Auth.JWTSecret, cfg.Auth.Issuer,
		cfg.Auth.AccessTTL, cfg.Auth.ResetTTL, cfg.Auth.BcryptCost,
	)

	productSvc := usecase.NewProductService(repos, dbx)

	// The licence signer is the one piece of wiring that can fail at boot, and it should:
	// a production server that cannot sign would hand every terminal an unverifiable claim,
	// and the terminal's honest answer to that is to close its management features. Failing
	// here is louder and earlier than every owner discovering it on a Monday.
	signer, err := license.NewSigner([]byte(cfg.Licence.SigningKey))
	if err != nil {
		if cfg.LicenceRequired() {
			return httpapi.Deps{}, dbx, fmt.Errorf("licence signing key: %w", err)
		}
		// Development without a key gets an ephemeral one, which signs claims no app can
		// verify. That is intentional: a dev licence should not be able to unlock a real
		// deployment, and the local run still exercises every code path.
		signer, _, err = license.GenerateSigner()
		if err != nil {
			return httpapi.Deps{}, dbx, fmt.Errorf("licence signing key: %w", err)
		}
	}

	metrics := httpx.NewMetrics()
	stats := pool.Stat()
	metrics.RegisterGaugeFunc("db_pool_total_conns", func() float64 { return float64(stats.TotalConns()) })
	metrics.RegisterGaugeFunc("db_pool_acquired_conns", func() float64 { return float64(stats.AcquiredConns()) })
	metrics.RegisterGaugeFunc("db_pool_idle_conns", func() float64 { return float64(stats.IdleConns()) })

	return httpapi.Deps{
		Config: cfg,
		Auth: usecase.NewAuthService(repos, dbx, tokens, usecase.AuthConfig{
			AllowRegistration: cfg.Auth.AllowRegistration,
			// Unset by default: /auth/register stays open only while the database has no
			// stores, so a fresh deployment bootstraps and a live one accepts no strangers.
			// An explicit ALLOW_REGISTRATION=false closes it outright.
			AllowWhenNoStores: cfg.Auth.AllowRegistrationWhenNoStores,
			RefreshTTL:        cfg.Auth.RefreshTTL,
			CredentialTTL:     cfg.Sync.CredentialTTL,
		}),
		Store:       usecase.NewStoreService(repos, dbx),
		User:        usecase.NewUserService(repos, tokens),
		Catalogue:   usecase.NewCatalogueService(repos),
		Product:     productSvc,
		Stock:       usecase.NewStockService(repos, dbx),
		Txn:         usecase.NewTxnService(repos),
		Settings:    usecase.NewSettingsService(repos, dbx),
		License:     usecase.NewLicenseService(repos, dbx, signer, nil),
		Admin:       usecase.NewAdminService(repos, dbx, tokens),
		Report:      usecase.NewReportService(repos),
		Idem:        usecase.NewIdempotencyGuard(repos, cfg.Jobs.IdempotencyTTL),
		Member:      dbx.MemberRoleLookup(),
		Health:      handler.NewHealthHandler(cfg.Version, cfg.Env, started, pool),
		Metrics:     handler.NewMetricsHandler(metrics.Render),
		Media:       handler.NewMediaHandler(disk),
		Images:      handler.NewImageHandler(disk, productSvc, cfg.Limits.MaxImageBytes, "products"),
		MetricsR:    metrics,
		OpenAPISpec: httpapi.LocalSpecFile(specFile),
	}, dbx, nil
}
