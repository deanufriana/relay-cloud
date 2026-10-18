// Package postgres is the sqlc-backed implementation of the repository interfaces
// (PRD §4.1). Repositories here contain no business rules beyond "reject on integrity
// violation" (PRD §4.1).
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/platform/db"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// Aliases keep the mappers in convert.go readable.
type (
	dbgenStore    = dbgen.Store
	dbgenUser     = dbgen.User
	dbgenMember   = dbgen.StoreMember
	dbgenDevice   = dbgen.Device
	dbgenCategory = dbgen.Category
	dbgenUnit     = dbgen.Unit
)

// DB binds a repository set to the pool and exposes the transaction runner.
type DB struct {
	pool  *db.Pool
	repos repository.Repository
}

// New builds the pool-backed repository set.
func New(pool *db.Pool) *DB {
	repos := NewRepos(pool)
	// Checkout owns its own transaction, so the top-level set gets the pool-backed Txn.
	repos.Txn = newTxnRepo(pool, dbgen.New(pool))
	return &DB{pool: pool, repos: repos}
}

// Repository returns the pool-backed repositories.
func (d *DB) Repository() repository.Repository { return d.repos }

// InTx runs fn inside one transaction with a repository set bound to it, retrying
// serialisation failures and deadlocks (PRD §5.5.2). Register relies on this to create a
// store, its owner, the membership and the seeded catalogue atomically (§9.2).
func (d *DB) InTx(ctx context.Context, fn func(ctx context.Context, repos repository.Repository) error) error {
	return db.RetryTx(ctx, d.pool, func(tx pgx.Tx) error {
		return fn(ctx, NewRepos(tx))
	})
}

// NewRepos wires every repository against an arbitrary Querier, which is either the pool
// or an in-flight transaction.
func NewRepos(q db.Querier) repository.Repository {
	queries := dbgen.New(q)
	return repository.Repository{
		Store:   &storeRepo{q: queries},
		User:    &userRepo{q: queries},
		Member:  &memberRepo{q: queries},
		Device:  &deviceRepo{q: queries},
		Token:   &tokenRepo{q: queries},
		Audit:   &auditRepo{q: queries},
		Setting: &settingRepo{q: queries},
		Catalog: &catalogRepo{q: queries},

		Category:        &categoryRepo{q: queries},
		Unit:            &unitRepo{q: queries},
		ExpenseCategory: &expenseCategoryRepo{q: queries},
		Product:         &productRepo{q: queries},
		Stock:           &stockRepo{q: queries},
		Idempotency:     &idempotencyRepo{q: queries},
		License:         &licenseRepo{q: queries},
		Admin:           &adminRepo{q: queries},
		Report:          &reportRepo{q: queries},
		// Bound to this querier with no pool: Checkout must never be called from inside
		// another transaction, because it needs to own one. DB.Repository() supplies the
		// pool-backed instance.
		Txn: newTxnRepo(nil, queries),
	}
}

var _ repository.TxManager = (*DB)(nil)

// MemberRoleLookup returns the narrow membership reader the RequireStore middleware needs.
// It exposes the concrete adapter so the middleware's interface is satisfied without a
// second type.
func (d *DB) MemberRoleLookup() *memberRepo { return d.repos.Member.(*memberRepo) }
