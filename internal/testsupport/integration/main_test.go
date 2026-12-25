//go:build integration

// Package integration holds the tests that need a real PostgreSQL (§11.5). They spin up
// a throwaway container, apply the embedded migrations, and exercise the repositories and
// the HTTP surface end to end.
//
// Run with: make test-integration
package integration

import (
	"context"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/db"
)

// testDBURL is shared by every test in the package: one container, one pool.
var testDBURL string

// TestMain boots Postgres once for the package.
func TestMain(m *testing.M) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	url, container, err := startPostgres(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration tests need Docker: %v\n", err)
		os.Exit(1)
	}
	testDBURL = url

	if err := applyMigrations(ctx, url); err != nil {
		fmt.Fprintf(os.Stderr, "migrations: %v\n", err)
		if container != nil {
			_ = testcontainers.TerminateContainer(container)
		}
		os.Exit(1)
	}

	code := m.Run()

	// The container outlives every test. Terminating it here rather than right after startup
	// is the whole point: a container stopped before the tests run produces a connection
	// error that looks like a schema problem.
	if container != nil {
		if err := testcontainers.TerminateContainer(container); err != nil {
			fmt.Fprintf(os.Stderr, "terminate postgres container: %v\n", err)
		}
	}
	os.Exit(code)
}

// startPostgres prefers TEST_DATABASE_URL so a developer with a local server can skip
// Docker entirely, and falls back to a container.
// startPostgres returns the DSN and the container to terminate afterwards. The container is
// nil when TEST_DATABASE_URL supplied a database the developer owns.
func startPostgres(ctx context.Context) (string, testcontainers.Container, error) {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		return url, nil, nil
	}

	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "pos",
			"POSTGRES_PASSWORD": "pos",
			"POSTGRES_DB":       "senjapos_test",
		},
		// Postgres opens 5432 while it is still recovering, so ForListeningPort returns
		// "ready" before the server can answer a query and the suite fails at random with
		// SQLSTATE 57P03 ("the database system is starting up"). Wait for the readiness log
		// line instead.
		//
		// Occurrence 2: the image's entrypoint runs a throwaway server on a unix socket to
		// run initdb, and that server logs the same line. Waiting for one occurrence would
		// pass during init and fail the same way.
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(2 * time.Minute),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return "", nil, fmt.Errorf("start postgres container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		_ = testcontainers.TerminateContainer(container)
		return "", nil, err
	}
	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		_ = testcontainers.TerminateContainer(container)
		return "", nil, err
	}
	dsn := fmt.Sprintf("postgres://pos:pos@%s/senjapos_test?sslmode=disable", net.JoinHostPort(host, port.Port()))
	return dsn, container, nil
}

func applyMigrations(ctx context.Context, url string) error {
	mg, err := db.NewMigrator(url)
	if err != nil {
		return err
	}
	defer func() { _ = mg.Close() }()
	return mg.Up()
}

// traceLog prints every statement, because "cannot scan []uint8" from pgx names neither the
// query nor the column, and guessing is slower than looking.
type traceLog struct{ n int }

func (t *traceLog) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) {
	t.n++
	fmt.Fprintf(os.Stderr, "\nSQL[%d]> %s\n       args=%v\n", t.n, data.SQL, data.Args)
}
func (t *traceLog) TraceQueryEnd(_ context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	if data.Err != nil {
		fmt.Fprintf(os.Stderr, "SQL ERR> %v\n", data.Err)
	}
}

// openPool returns a pool for the shared test database. Each test that mutates data uses
// a distinct store, so they do not need to run serially.
func openPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := db.Open(t.Context(), config.Database{
		URL:          testDBURL,
		MaxConns:     10,
		MinConns:     1,
		ConnectRetry: time.Second,
	})
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}
