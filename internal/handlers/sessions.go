package handlers

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"paprika-backend/internal/database"
	"paprika-backend/internal/middleware"
	"paprika-backend/internal/models"
	"time"

	"github.com/labstack/echo/v4"
)

func RecordSession(c echo.Context, userID uint, token string) {
	go func() {
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
		deviceName := c.Request().UserAgent()
		if len(deviceName) > 255 {
			deviceName = deviceName[:255]
		}
		ip := c.RealIP()
		now := time.Now().Unix()
		session := models.UserSession{
			UserID:     userID,
			TokenHash:  hash,
			DeviceName: deviceName,
			IP:         ip,
			LastActive: now,
			CreatedAt:  now,
		}
		database.DB.Where(models.UserSession{TokenHash: hash}).
			Assign(models.UserSession{LastActive: now, DeviceName: deviceName, IP: ip}).
			FirstOrCreate(&session)
	}()
}

func GetSessions(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	authHeader := c.Request().Header.Get("Authorization")
	currentHash := ""
	if len(authHeader) > 7 {
		currentHash = fmt.Sprintf("%x", sha256.Sum256([]byte(authHeader[7:])))
	}

	var sessions []models.UserSession
	database.DB.Where("user_id = ? AND is_revoked = FALSE", userID).
		Order("last_active DESC").Find(&sessions)

	type SessionResponse struct {
		models.UserSession
		IsCurrent bool `json:"is_current"`
	}

	result := make([]SessionResponse, len(sessions))
	for i, s := range sessions {
		result[i] = SessionResponse{
			UserSession: s,
			IsCurrent:   s.TokenHash == currentHash,
		}
	}
	return c.JSON(http.StatusOK, result)
}

func DeleteSession(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	sessionID := c.Param("id")
	var session models.UserSession
	if err := database.DB.Where("id = ? AND user_id = ?", sessionID, userID).First(&session).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Session not found"})
	}

	database.DB.Model(&session).Update("is_revoked", true)
	middleware.RevokeTokenHash(session.TokenHash)

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
