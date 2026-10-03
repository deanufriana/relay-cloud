// Command migrate applies or rolls back the embedded SQL migrations, so CI and operators
// have an explicit path instead of relying on boot-time migration.
package main

import (
	"flag"
	"fmt"
	"os"

	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/db"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

// run does the work and is separate from main so the migrator's Close, deferred here,
// actually runs on the failure path. Calling os.Exit from inside a function that holds
// the defer would skip it and leak the connection.
func run() error {
	action := flag.String("action", "up", "up | down | version")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	// The migrator's driver manages its own connection, so no pool is opened here and
	// nothing here is cancellable.
	mg, err := db.NewMigrator(cfg.Database.URL)
	if err != nil {
		return fmt.Errorf("migrator: %w", err)
	}
	defer func() { _ = mg.Close() }()

	switch *action {
	case "up":
		err = mg.Up()
	case "down":
		err = mg.Down()
	case "version":
		var v uint
		var dirty bool
		v, dirty, err = mg.Version()
		if err == nil {
			fmt.Printf("version=%d dirty=%v\n", v, dirty)
		}
	default:
		err = fmt.Errorf("unknown action %q", *action)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", *action, err)
	}
	return nil
}
