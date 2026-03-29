package auth_test

import (
	"fmt"
	"os"
	"testing"

	"paprika-backend/internal/auth"
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const authTestJWTSecret = "auth-integration-test-secret"

func setupAuthTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	host := authEnvOr("TEST_DB_HOST", "localhost")
	user := authEnvOr("TEST_DB_USER", "paprika_user")
	pass := authEnvOr("TEST_DB_PASSWORD", "paprika_password")
	name := authEnvOr("TEST_DB_NAME", "paprika_test")
	port := authEnvOr("TEST_DB_PORT", "5432")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, pass, name, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Skipf("skipping integration test: cannot connect to test DB: %v", err)
		return nil
	}

	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	database.DB = db
	return db
}

func authEnvOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func truncateUsers(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.Exec("TRUNCATE TABLE users RESTART IDENTITY CASCADE").Error; err != nil {
		t.Logf("truncate users: %v", err)
	}
}

// ── Register ──────────────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	db := setupAuthTestDB(t)
	truncateUsers(t, db)
	auth.Init(authTestJWTSecret)

	token, err := auth.Register("reguser1", "testpubkey", "First", "Last", "")
	if err != nil {
		t.Fatalf("Register: unexpected error: %v", err)
	}
	if token == "" {
		t.Error("expected non-empty token")
	}
}

func TestRegister_DuplicateUsername(t *testing.T) {
	db := setupAuthTestDB(t)
	truncateUsers(t, db)
	auth.Init(authTestJWTSecret)

	_, err := auth.Register("dupuser", "pk", "First", "Last", "")
	if err != nil {
		t.Fatalf("first Register: %v", err)
	}
	_, err = auth.Register("dupuser", "pk2", "First2", "", "")
	if err == nil {
		t.Error("expected error on duplicate username, got nil")
	}
}

func TestRegister_EmptyFirstName(t *testing.T) {
	db := setupAuthTestDB(t)
	truncateUsers(t, db)
	auth.Init(authTestJWTSecret)

	_, err := auth.Register("nonameusr", "pk", "", "Last", "")
	if err == nil {
		t.Error("expected error for empty first_name, got nil")
	}
}

func TestRegister_MissingPublicKey(t *testing.T) {
	db := setupAuthTestDB(t)
	truncateUsers(t, db)
	auth.Init(authTestJWTSecret)

	_, err := auth.Register("nopkuser", "", "First", "", "")
	if err == nil {
		t.Error("expected error for empty public_key, got nil")
	}
}

func TestRegister_ShortUsername(t *testing.T) {
	db := setupAuthTestDB(t)
	truncateUsers(t, db)
	auth.Init(authTestJWTSecret)

	_, err := auth.Register("ab", "pk", "First", "", "")
	if err == nil {
		t.Error("expected error for short username, got nil")
	}
}

func TestRegister_UsernameStartsWithDigit(t *testing.T) {
	db := setupAuthTestDB(t)
	truncateUsers(t, db)
	auth.Init(authTestJWTSecret)

	_, err := auth.Register("1badname", "pk", "First", "", "")
	if err == nil {
		t.Error("expected error for username starting with digit, got nil")
	}
}
