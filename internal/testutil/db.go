// Package testutil provides helpers for integration tests.
package testutil

import (
	"fmt"
	"os"
	"testing"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SetupTestDB connects to a PostgreSQL test database and runs AutoMigrate.
// It reads connection info from TEST_DB_* env vars with sensible defaults.
// If the connection fails the test is skipped, not failed.
func SetupTestDB(t testing.TB) *gorm.DB {
	t.Helper()

	host := envOr("TEST_DB_HOST", "localhost")
	user := envOr("TEST_DB_USER", "paprika_user")
	pass := envOr("TEST_DB_PASSWORD", "paprika_password")
	name := envOr("TEST_DB_NAME", "paprika_test")
	port := envOr("TEST_DB_PORT", "5432")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, pass, name, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Skipf("skipping integration test: cannot connect to test DB (%s): %v", dsn, err)
		return nil
	}

	// AutoMigrate all models
	err = db.AutoMigrate(
		&models.User{},
		&models.Chat{},
		&models.ChatMember{},
		&models.Message{},
		&models.MessageReaction{},
		&models.Call{},
		&models.Story{},
		&models.Poll{},
		&models.PollOption{},
		&models.PollVote{},
		&models.Bot{},
		&models.BotCommand{},
		&models.StickerPack{},
		&models.Sticker{},
		&models.UserSession{},
		&models.AuthChallenge{},
		&models.QRSession{},
		&models.RegistrationLog{},
	)
	if err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	database.DB = db
	return db
}

// TruncateAll removes all rows from all test tables (order matters for FK constraints).
func TruncateAll(t testing.TB, db *gorm.DB) {
	t.Helper()
	tables := []string{
		"poll_votes", "poll_options", "polls",
		"message_reactions", "messages",
		"chat_members", "chats",
		"user_sessions", "stories", "calls",
		"stickers", "sticker_packs",
		"bot_commands", "bots",
		"auth_challenges", "qr_sessions",
		"users",
	}
	for _, tbl := range tables {
		if err := db.Exec("TRUNCATE TABLE " + tbl + " RESTART IDENTITY CASCADE").Error; err != nil {
			// Ignore "table does not exist" — some tables may not be created yet
			t.Logf("truncate %s: %v", tbl, err)
		}
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
