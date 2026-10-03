// Command seed loads a demo store so a fresh database is immediately usable for manual
// testing of the endpoints that exist today.
//
// Scope note: it deliberately creates NO transactions. Sales must go through
// POST /transactions/checkout, which owns all money computation; a seeder that inserted
// transaction rows directly would be a second, unaudited way to write money. Transaction
// history arrives with the checkout phase.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/db"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
	"gitlab.com/pos-system3031735/server/internal/repository"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

const demoPassword = "senja1234"

func main() {
	force := flag.Bool("force", false, "recreate the demo store even if one already exists")
	flag.Parse()

	if err := run(*force); err != nil {
		fmt.Fprintf(os.Stderr, "seed: %v\n", err)
		os.Exit(1)
	}
}

func run(force bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	logger.SetDefault(log)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := db.Open(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	dbx := postgres.New(pool)
	repos := dbx.Repository()

	count, err := repos.Store.Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 && !force {
		fmt.Printf("database already has %d store(s); nothing to do (use -force to add the demo store anyway)\n", count)
		return nil
	}

	tokens := usecase.NewTokenIssuer(cfg.Auth.JWTSecret, cfg.Auth.Issuer,
		cfg.Auth.AccessTTL, cfg.Auth.ResetTTL, cfg.Auth.BcryptCost)

	users := []seededUser{
		{"senja.owner", domain.RoleOwner, "Ade Nur Faizal"},
		{"senja.admin", domain.RoleAdmin, "Siti Rahayu"},
		{"senja.kasir", domain.RoleKasir, "Budi Santoso"},
		{"senja.kasir2", domain.RoleKasir, "Dewi Lestari"},
	}

	storeID := uuid.Must(uuid.NewV7())
	hash, err := tokens.HashPassword(demoPassword)
	if err != nil {
		return err
	}

	err = dbx.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		store := domain.Store{
			ID:              storeID,
			Name:            "Senja Store",
			Address:         "Jl. Merdeka No. 12, Bandung",
			Phone:           "022-4200000",
			Whatsapp:        "081234567890",
			NPWP:            "09.876.543.2-421.000",
			Timezone:        "Asia/Jakarta",
			Currency:        "IDR",
			TaxRateBP:       1100, // 0.1100
			PriceRounding:   100,
			InvoiceFormat:   "INV-{YYYYMMDD}-{seq:4}",
			InvoiceSeqWidth: 4,
			IsActive:        true,
		}
		if _, err := repos.Store.Create(ctx, store); err != nil {
			return err
		}

		for _, u := range users {
			user, err := repos.User.Create(ctx, domain.User{
				ID:           uuid.Must(uuid.NewV7()),
				Username:     u.handle,
				Email:        u.handle + "@senja.store",
				FullName:     u.full,
				PasswordHash: hash,
				Phone:        "0812000000",
				Status:       "active",
			})
			if err != nil {
				return fmt.Errorf("create user %s: %w", u.handle, err)
			}
			if _, err := repos.Member.Create(ctx, domain.StoreMember{
				ID: uuid.Must(uuid.NewV7()), StoreID: storeID, UserID: user.ID,
				Role: u.role, Status: "active",
			}); err != nil {
				return fmt.Errorf("membership for %s: %w", u.handle, err)
			}
		}

		// One terminal, so the sync and shift features have something to attach to.
		if _, err := repos.Device.Create(ctx, domain.Device{
			ID: uuid.Must(uuid.NewV7()), StoreID: storeID,
			Name: "Kasir Utama", Platform: "web", AppVersion: "1.0.0",
		}); err != nil {
			return fmt.Errorf("create device: %w", err)
		}
		if _, err := repos.Device.Create(ctx, domain.Device{
			ID: uuid.Must(uuid.NewV7()), StoreID: storeID,
			Name: "Kasir 2", Platform: "web", AppVersion: "1.0.0",
		}); err != nil {
			return fmt.Errorf("create device: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	fmt.Println("seeded demo store:")
	fmt.Printf("  store   Senja Store (%s)\n", storeID)
	fmt.Printf("  handles %s\n", handles(users))
	fmt.Printf("  passwd  %s (all users)\n", demoPassword)
	fmt.Println()
	fmt.Println("login with:")
	fmt.Printf("  curl -s localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \\\n")
	fmt.Printf("    -d '{\"username\":\"senja.owner\",\"password\":\"%s\"}'\n", demoPassword)
	fmt.Println()
	fmt.Println("note: no transactions are seeded. Sales must go through POST /transactions/checkout,")
	fmt.Println("      which owns all money computation; transaction history arrives with that phase.")
	return nil
}

// seededUser is one demo login: a handle, its role in the demo store, and a display name.
type seededUser struct {
	handle string
	role   domain.Role
	full   string
}

func handles(users []seededUser) string {
	var out strings.Builder
	for i, u := range users {
		if i > 0 {
			out.WriteString(", ")
		}
		fmt.Fprintf(&out, "%s (%s)", u.handle, u.role)
	}
	return out.String()
}
