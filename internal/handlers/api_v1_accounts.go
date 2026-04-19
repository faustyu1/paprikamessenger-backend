package handlers

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strconv"

	"paprika-backend/internal/constants"
	"paprika-backend/internal/database"
	"paprika-backend/internal/middleware"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

type V1Contact struct {
	ID        uint   `json:"id"`
	UserID    uint   `json:"user_id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	IsOnline  bool   `json:"is_online"`
	LastSeen  int64  `json:"last_seen"`
	Bio       string `json:"bio,omitempty"`
}

type V1Session struct {
	ID         uint   `json:"id"`
	DeviceName string `json:"device_name"`
	IP         string `json:"ip"`
	LastActive int64  `json:"last_active"`
	CreatedAt  int64  `json:"created_at"`
	IsCurrent  bool   `json:"is_current"`
}

func V1SearchUsers(c echo.Context) error {
	query := c.QueryParam("q")
	if query == "" {
		return v1OK(c, map[string]interface{}{"users": []map[string]interface{}{}})
	}

	var users []models.User
	if err := database.DB.Where("LOWER(username) LIKE LOWER(?)", "%"+query+"%").Limit(constants.DefaultUsersLimit).Find(&users).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "USER_SEARCH_FAILED", "Failed to search users")
	}

	publicProfiles := make([]map[string]interface{}, 0, len(users))
	for _, user := range users {
		publicProfiles = append(publicProfiles, userToPublicProfile(user))
	}

	return v1OK(c, map[string]interface{}{"users": publicProfiles})
}

func V1GetContacts(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	contacts, err := loadContactsForUser(userID)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "CONTACTS_LOAD_FAILED", "Failed to load contacts")
	}

	return v1OK(c, map[string]interface{}{"contacts": contacts})
}

func V1AddContact(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	var req addContactRequest
	if err := c.Bind(&req); err != nil || req.Username == "" {
		return v1Error(c, http.StatusBadRequest, "INVALID_CONTACT_REQUEST", "username required")
	}

	var target models.User
	if err := database.DB.Where("LOWER(username) = LOWER(?)", req.Username).First(&target).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
	}
	if target.ID == userID {
		return v1Error(c, http.StatusBadRequest, "SELF_CONTACT_NOT_ALLOWED", "Cannot add yourself")
	}

	contact := models.Contact{UserID: userID, ContactUserID: target.ID}
	if err := database.DB.Where(contact).FirstOrCreate(&contact).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "CONTACT_CREATE_FAILED", "Failed to add contact")
	}

	return v1OK(c, contactModelToV1(contact, target))
}

func V1DeleteContact(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	targetID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_CONTACT_ID", "invalid id")
	}

	if err := database.DB.Where("user_id = ? AND contact_user_id = ?", userID, uint(targetID)).Delete(&models.Contact{}).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "CONTACT_DELETE_FAILED", "Failed to delete contact")
	}

	return v1OK(c, map[string]interface{}{"deleted": true, "user_id": uint(targetID)})
}

func V1GetSessions(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	authHeader := c.Request().Header.Get("Authorization")
	currentHash := ""
	if len(authHeader) > 7 {
		currentHash = fmt.Sprintf("%x", sha256.Sum256([]byte(authHeader[7:])))
	}

	var sessions []models.UserSession
	if err := database.DB.Where("user_id = ? AND is_revoked = FALSE", userID).Order("last_active DESC").Find(&sessions).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "SESSIONS_LOAD_FAILED", "Failed to load sessions")
	}

	result := make([]V1Session, 0, len(sessions))
	for _, session := range sessions {
		result = append(result, V1Session{
			ID:         session.ID,
			DeviceName: session.DeviceName,
			IP:         session.IP,
			LastActive: session.LastActive,
			CreatedAt:  session.CreatedAt,
			IsCurrent:  session.TokenHash == currentHash,
		})
	}

	return v1OK(c, map[string]interface{}{"sessions": result})
}

func V1DeleteSession(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	sessionID := c.Param("id")
	var session models.UserSession
	if err := database.DB.Where("id = ? AND user_id = ?", sessionID, userID).First(&session).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
	}

	database.DB.Model(&session).Update("is_revoked", true)
	middleware.RevokeTokenHash(session.TokenHash)

	return v1OK(c, map[string]interface{}{"revoked": true, "session_id": session.ID})
}

func loadContactsForUser(userID uint) ([]V1Contact, error) {
	var contacts []models.Contact
	if err := database.DB.Preload("ContactUser").Where("user_id = ?", userID).Find(&contacts).Error; err != nil {
		return nil, err
	}

	result := make([]V1Contact, 0, len(contacts))
	for _, contact := range contacts {
		result = append(result, contactModelToV1(contact, contact.ContactUser))
	}
	return result, nil
}

func contactModelToV1(contact models.Contact, user models.User) V1Contact {
	return V1Contact{
		ID:        contact.ID,
		UserID:    user.ID,
		Username:  user.Username,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Avatar:    user.Avatar,
		IsOnline:  user.IsOnline,
		LastSeen:  user.LastSeen,
		Bio:       user.Bio,
	}
}
