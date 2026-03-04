package handlers

import (
	"net/http"
	"paprika-backend/internal/database"
	"paprika-backend/internal/logger"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// RegisterFCMTokenRequest represents the request body for FCM token registration
type RegisterFCMTokenRequest struct {
	FCMToken string `json:"fcm_token" validate:"required"`
	DeviceID string `json:"device_id" validate:"required"`
}

// RegisterFCMToken registers or updates a user's FCM token for push notifications
func RegisterFCMToken(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req RegisterFCMTokenRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Validation failed",
		})
	}

	// Update user's FCM token in database
	result := database.DB.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"fcm_token": req.FCMToken,
			"device_id": req.DeviceID,
		})

	if result.Error != nil {
		logger.Log.Error("Failed to update FCM token",
			zap.Error(result.Error),
			zap.Uint("user_id", userID))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to register FCM token",
		})
	}

	logger.Log.Info("FCM token registered successfully",
		zap.Uint("user_id", userID),
		zap.String("device_id", req.DeviceID))

	return c.JSON(http.StatusOK, map[string]string{
		"message": "FCM token registered successfully",
	})
}

// UnregisterFCMToken removes a user's FCM token (e.g., on logout)
func UnregisterFCMToken(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	result := database.DB.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"fcm_token": "",
			"device_id": "",
		})

	if result.Error != nil {
		logger.Log.Error("Failed to unregister FCM token",
			zap.Error(result.Error),
			zap.Uint("user_id", userID))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to unregister FCM token",
		})
	}

	logger.Log.Info("FCM token unregistered successfully",
		zap.Uint("user_id", userID))

	return c.JSON(http.StatusOK, map[string]string{
		"message": "FCM token unregistered successfully",
	})
}
