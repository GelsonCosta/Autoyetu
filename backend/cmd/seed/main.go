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
	adminExists := true
	_, err = userRepo.FindByEmail(ctx, adminEmail)
	if err != nil {
		if err == repository.ErrUserNotFound {
			adminExists = false
		} else {
			return err
		}
	}

	if !adminExists {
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
	} else {
		slog.Info("admin user already exists")
	}

	// Seed 20 fake users
	fakeUsersCount := 0
	for i := 1; i <= 20; i++ {
		email := fmt.Sprintf("user%d@autoyetu.com", i)
		_, err := userRepo.FindByEmail(ctx, email)
		if err == nil {
			continue // already exists
		}
		if err != repository.ErrUserNotFound {
			return err
		}

		userHash, err := password.Hash("password123")
		if err != nil {
			return err
		}

		u := &model.User{
			Name:         fmt.Sprintf("Utilizador Teste %d", i),
			Email:        email,
			PasswordHash: userHash,
			Role:         "user",
		}

		if err := userRepo.Create(ctx, u); err != nil {
			return err
		}
		fakeUsersCount++
	}

	if fakeUsersCount > 0 {
		slog.Info("seeded fake users", "count", fakeUsersCount)
	} else {
		slog.Info("fake users already exist")
	}

	return nil
}
