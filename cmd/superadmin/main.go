// Command superadmin grants or revokes users.is_super_admin (takes effect on next login).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/db"
	"gitlab.com/pos-system3031735/server/internal/platform/logger"
)

func main() {
	username := flag.String("username", "", "username or email to change (required)")
	grant := flag.Bool("grant", false, "grant the super-admin flag")
	revoke := flag.Bool("revoke", false, "revoke the super-admin flag")
	flag.Parse()

	if *username == "" || (*grant == *revoke) {
		fmt.Fprintln(os.Stderr, "usage: superadmin -username <handle> (-grant | -revoke)")
		os.Exit(2)
	}
	if err := run(*username, *grant); err != nil {
		fmt.Fprintf(os.Stderr, "superadmin: %v\n", err)
		os.Exit(1)
	}
}

func run(handle string, grant bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger.SetDefault(logger.New(cfg.Log.Level, cfg.Log.Format))

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	pool, err := db.Open(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	repos := postgres.New(pool).Repository()
	user, err := repos.User.GetByLogin(ctx, strings.ToLower(strings.TrimSpace(handle)))
	if err != nil {
		return fmt.Errorf("user %q: %w", handle, err)
	}
	if err := repos.User.SetSuperAdmin(ctx, user.ID, grant); err != nil {
		return err
	}

	verb := "revoked"
	if grant {
		verb = "granted"
	}
	fmt.Printf("super admin %s for %s (%s); it applies on the next login\n", verb, user.Username, user.ID)
	return nil
}
