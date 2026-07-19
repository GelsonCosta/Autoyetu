package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/repository"
	"github.com/gelsoncosta/autoyetu/pkg/database"
	"github.com/gelsoncosta/autoyetu/pkg/logger"
	"github.com/gelsoncosta/autoyetu/pkg/password"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "seed error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger.Setup(cfg.Env)
	ctx := context.Background()

	db, err := database.New(ctx, cfg.Database.URL)
	if err != nil {
		return err
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db.DB)

	adminEmail := "admin@autoyetu.com"
	_, err = userRepo.FindByEmail(ctx, adminEmail)
	if err == nil {
		slog.Info("admin user already exists")
		return nil
	}
	if err != repository.ErrUserNotFound {
		return err
	}

	hash, err := password.Hash("admin123")
	if err != nil {
		return err
	}

	admin := &model.User{
		Name:         "Administrator",
		Email:        adminEmail,
		PasswordHash: hash,
		Role:         "admin",
	}

	if err := userRepo.Create(ctx, admin); err != nil {
		return err
	}

	slog.Info("admin user seeded successfully", "email", admin.Email, "password", "admin123")
	return nil
}
