package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/pkg/database"
)

func main() {
	down := flag.Bool("down", false, "Run migrations down instead of up")
	flag.Parse()

	if err := run(*down); err != nil {
		fmt.Fprintf(os.Stderr, "migration error: %v\n", err)
		os.Exit(1)
	}
}

func run(down bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx := context.Background()
	db, err := database.New(ctx, cfg.Database.URL)
	if err != nil {
		return err
	}
	defer db.Close()

	if down {
		slog.Info("Running database migrations down...")
		if err := db.MigrateDown("migrations"); err != nil {
			return err
		}
		slog.Info("Migrations rolled back successfully")
	} else {
		slog.Info("Running database migrations up...")
		if err := db.Migrate("migrations"); err != nil {
			return err
		}
		slog.Info("Migrations applied successfully")
	}

	return nil
}
