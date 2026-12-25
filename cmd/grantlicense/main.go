// Command grantlicense sets a store's licence from the vendor back office.
//
// This is the manual-transfer path: the buyer pays out of band, the vendor records it here, and
// the store's terminals pick up the new tier on their next GET /license/status (login). No
// activation key is minted and nothing is typed in the app.
//
//	$ go run ./cmd/grantlicense -store <store-uuid> -mode online -months 12 -seats 2
//	$ go run ./cmd/grantlicense -store <store-uuid> -mode offline -perpetual
//
// It exists because the super-admin HTTP path is not wired (IsSuperAdmin is never set on a
// request), so POST /license/keys is unreachable. When that is fixed, this CLI can call the same
// usecase behind the endpoint.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/db"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

func main() {
	store := flag.String("store", "", "store id to grant, a uuid (required)")
	plan := flag.String("plan", "standard", "trial or standard")
	mode := flag.String("mode", "online", "offline or online")
	months := flag.Int("months", 1, "term in months, 1 to 120 (ignored with -perpetual)")
	seats := flag.Int("seats", 0, "device seats, 0 takes the standard allowance")
	perpetual := flag.Bool("perpetual", false, "no end date; offline only, the one-time tier")
	flag.Parse()

	if err := run(*store, *plan, *mode, *months, *seats, *perpetual); err != nil {
		fmt.Fprintf(os.Stderr, "grantlicense: %v\n", err)
		os.Exit(1)
	}
}

func run(store, plan, mode string, months, seats int, perpetual bool) error {
	storeID, err := uuid.Parse(store)
	if err != nil {
		return fmt.Errorf("-store must be a uuid: %w", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	logger.SetDefault(log)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	pool, err := db.Open(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	repos := postgres.New(pool).Repository()
	// Grant never signs a claim, so the service is built without a signer. The vendor actor has no
	// user id; the audit row records the target store and a NULL actor.
	license := usecase.NewLicenseService(repos, nil, nil, nil)

	lic, err := license.Grant(ctx, domain.Actor{IsSuperAdmin: true, StoreID: storeID},
		usecase.GrantInput{
			StoreID:     storeID,
			Plan:        domain.Plan(plan),
			Mode:        domain.LicenseMode(mode),
			Months:      months,
			DeviceSeats: seats,
			Perpetual:   perpetual,
		})
	if err != nil {
		return err
	}

	expiry := "no end date (perpetual)"
	if lic.ExpiresAt != nil {
		expiry = lic.ExpiresAt.UTC().Format(time.RFC3339)
	}

	fmt.Printf("granted a %s licence to store %s\n", lic.Mode, lic.StoreID)
	fmt.Printf("  plan      %s\n", lic.Plan)
	fmt.Printf("  mode      %s\n", lic.Mode)
	fmt.Printf("  seats     %d\n", lic.DeviceSeats)
	fmt.Printf("  expiresAt %s\n", expiry)
	fmt.Println()
	fmt.Println("The store's terminals pick this up on their next licence check (login).")
	return nil
}
