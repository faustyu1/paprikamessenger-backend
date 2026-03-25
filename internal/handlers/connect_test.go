package handlers

import (
	"fmt"
	"os"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func connectTestDB() (*gorm.DB, error) {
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
		return nil, err
	}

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
	)
	if err != nil {
		return nil, err
	}

	database.DB = db
	return db, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
