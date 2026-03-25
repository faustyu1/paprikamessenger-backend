package testutil

import (
	"fmt"
	"testing"
	"time"

	"paprika-backend/internal/auth"
	"paprika-backend/internal/models"

	"gorm.io/gorm"
)

const TestJWTSecret = "integration-test-secret"

// InitAuth initialises the auth package with the test secret.
func InitAuth() {
	auth.Init(TestJWTSecret)
}

// CreateUser inserts a user and returns the model + a valid Bearer token.
// No password needed — uses direct token generation.
func CreateUser(t testing.TB, db *gorm.DB, username, _ string) (models.User, string) {
	t.Helper()

	user := models.User{
		Username:  username,
		FirstName: "Test",
		LastName:  "User",
		PublicKey: "testpubkey",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("CreateUser %q: %v", username, err)
	}

	token, err := auth.GenerateTokenFor(user.ID, user.Username)
	if err != nil {
		t.Fatalf("GenerateTokenFor(%q): %v", username, err)
	}

	return user, "Bearer " + token
}

// CreateGroup creates a group chat owned by ownerID with optional extra members.
func CreateGroup(t testing.TB, db *gorm.DB, ownerID uint, memberIDs ...uint) models.Chat {
	t.Helper()

	chat := models.Chat{
		Type:          models.ChatTypeGroup,
		Title:         fmt.Sprintf("group-%d", time.Now().UnixNano()),
		OwnerID:       ownerID,
		CreatedAt:     time.Now().Unix(),
		LastMessageAt: time.Now().Unix(),
	}
	if err := db.Create(&chat).Error; err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}

	db.Create(&models.ChatMember{ChatID: chat.ID, UserID: ownerID, Role: "admin"})
	for _, mid := range memberIDs {
		db.Create(&models.ChatMember{ChatID: chat.ID, UserID: mid, Role: "member"})
	}
	return chat
}

// CreatePrivateChat creates a private chat between userA and userB.
func CreatePrivateChat(t testing.TB, db *gorm.DB, userA, userB uint) models.Chat {
	t.Helper()

	chat := models.Chat{
		Type:          models.ChatTypePrivate,
		OwnerID:       userA,
		CreatedAt:     time.Now().Unix(),
		LastMessageAt: time.Now().Unix(),
	}
	if err := db.Create(&chat).Error; err != nil {
		t.Fatalf("CreatePrivateChat: %v", err)
	}
	db.Create(&models.ChatMember{ChatID: chat.ID, UserID: userA, Role: "member"})
	db.Create(&models.ChatMember{ChatID: chat.ID, UserID: userB, Role: "member"})
	return chat
}

// CreateMessage inserts a message and returns it.
func CreateMessage(t testing.TB, db *gorm.DB, chatID, senderID uint, content string) models.Message {
	t.Helper()

	msg := models.Message{
		ChatID:    chatID,
		SenderID:  senderID,
		Content:   content,
		Type:      "text",
		Status:    "sent",
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}
	if err := db.Create(&msg).Error; err != nil {
		t.Fatalf("CreateMessage: %v", err)
	}
	return msg
}
