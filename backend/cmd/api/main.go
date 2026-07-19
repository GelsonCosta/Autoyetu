package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/router"
	"github.com/gelsoncosta/autoyetu/internal/server"
	"github.com/gelsoncosta/autoyetu/pkg/database"
	"github.com/gelsoncosta/autoyetu/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Load Configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("could not load configuration: %w", err)
	}

	// Setup Logger
	logger.Setup(cfg.Env)
	slog.Info("Autoyetu API initializing...", "env", cfg.Env, "port", cfg.Port)

	// Connect to Database
	ctx := context.Background()
	db, err := database.New(ctx, cfg.Database.URL)
	if err != nil {
		return fmt.Errorf("could not connect to database: %w", err)
	}
	defer db.Close()
	slog.Info("connected to database successfully")

	// Run Database Migrations
	if err := db.Migrate("migrations"); err != nil {
		return fmt.Errorf("could not run database migrations: %w", err)
	}
	slog.Info("database migrations applied successfully")

	// Setup Router
	r := router.Setup(db, cfg)

	// Setup and Start Server
	srv := server.New(cfg, r)
	return srv.Start()
}
