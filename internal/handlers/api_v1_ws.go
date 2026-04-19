package handlers

import (
	"net/http"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/middleware"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

func V1UpdatesWebSocket(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	ws, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	realtime.GlobalManager.Register(userID, ws)
	defer realtime.GlobalManager.Unregister(userID)

	_ = realtime.GlobalManager.SendToUser(userID, map[string]interface{}{
		"event": "v1:ready",
		"data": map[string]interface{}{
			"user_id":      userID,
			"connected_at": time.Now().Unix(),
		},
	})

	for {
		var message map[string]interface{}
		if err := ws.ReadJSON(&message); err != nil {
			break
		}

		msgType, _ := message["type"].(string)
		switch msgType {
		case "ping":
			_ = realtime.GlobalManager.SendToUser(userID, map[string]interface{}{
				"event": "v1:pong",
				"data": map[string]interface{}{
					"ts": time.Now().Unix(),
				},
			})
		case "typing.start":
			chatIDFloat, ok := message["dialog_id"].(float64)
			if !ok {
				continue
			}
			chatID := uint(chatIDFloat)
			var user models.User
			if err := database.DB.Select("id, username, first_name, last_name, avatar, is_online, last_seen").First(&user, userID).Error; err != nil {
				continue
			}
			broadcastV1Update(chatID, "typing.started", map[string]interface{}{
				"dialog_id": chatID,
				"user":      userToSummary(user),
			}, time.Now().Unix())
		}
	}

	return nil
}
