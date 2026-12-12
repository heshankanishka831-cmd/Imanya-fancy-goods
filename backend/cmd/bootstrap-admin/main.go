package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"distribution-management/internal/config"
	"distribution-management/internal/platform/database"
	"distribution-management/internal/platform/logger"
	userModel "distribution-management/internal/users/model"

	"golang.org/x/crypto/bcrypt"
)

const (
	seededAdminID            = "00000000-0000-0000-0000-000000000001"
	seededAdminRoleID        = 1
	legacyAdminHash          = "$2a$10$m8P9pwu8VlUR3o.SJB/ur.UmmZ/XsGkXtC5Q6jp.kcZfB5EDdOlWW"
	adminPasswordEnvKey      = "BOOTSTRAP_ADMIN_PASSWORD"
	adminUsernameEnvKey      = "BOOTSTRAP_ADMIN_USERNAME"
	adminEmailEnvKey         = "BOOTSTRAP_ADMIN_EMAIL"
	adminAllowShortEnvKey    = "BOOTSTRAP_ADMIN_ALLOW_APPROVED_SHORT_PASSWORD"
	defaultMinPasswordLength = 12
	approvedMinPasswordLen   = 10
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load database configuration: %w", err)
	}

	password := os.Getenv(adminPasswordEnvKey)
	if err := validateBootstrapPassword(password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash bootstrap administrator password: %w", err)
	}

	_, err = logger.InitLogger(cfg.ServerEnv)
	if err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() {
		_ = db.SqlDB.Close()
	}()

	if err := db.RunMigrations("./migrations"); err != nil {
		return fmt.Errorf("apply required migrations before bootstrapping administrator: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	updates := map[string]interface{}{
		"password_hash": string(hash),
		"is_active":     true,
	}
	if username := os.Getenv(adminUsernameEnvKey); username != "" {
		updates["username"] = username
	}
	if email := os.Getenv(adminEmailEnvKey); email != "" {
		updates["email"] = email
	}
	result := db.DB.WithContext(ctx).Model(&userModel.User{}).
		Where("id = ? AND role_id = ?", seededAdminID, seededAdminRoleID).
		Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("activate bootstrap administrator: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return errors.New("the inactive seeded administrator was not found; refusing to create or alter another account")
	}

	fmt.Println("Bootstrap administrator activated. Remove BOOTSTRAP_ADMIN_PASSWORD from the environment.")
	return nil
}

func validateBootstrapPassword(password string) error {
	minLen := defaultMinPasswordLength
	if os.Getenv(adminAllowShortEnvKey) == "true" {
		minLen = approvedMinPasswordLen
	}
	if len(password) < minLen || len(password) > 72 {
		return fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD must contain %d to 72 bytes", minLen)
	}
	if bcrypt.CompareHashAndPassword([]byte(legacyAdminHash), []byte(password)) == nil {
		return errors.New("BOOTSTRAP_ADMIN_PASSWORD must not use the legacy public password")
	}
	return nil
}
