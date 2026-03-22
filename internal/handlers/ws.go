package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all for prototype
	},
}

func WebSocketHandler(c echo.Context) error {
	// 1. Authenticate: prefer Authorization header, fall back to query param (legacy)
	var tokenString string
	authHeader := c.Request().Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		tokenString = strings.TrimPrefix(authHeader, "Bearer ")
	} else {
		tokenString = c.QueryParam("token")
	}

	if tokenString == "" {
		return c.String(http.StatusUnauthorized, "Missing token")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return c.String(http.StatusUnauthorized, "Invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.String(http.StatusUnauthorized, "Invalid claims")
	}

	userIDFloat, ok := claims["id"].(float64)
	if !ok {
		return c.String(http.StatusUnauthorized, "Invalid user ID")
	}
	userID := uint(userIDFloat)

	// 2. Upgrade to WebSocket
	ws, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	// 3. Register client
	realtime.GlobalManager.Register(userID, ws)
	defer realtime.GlobalManager.Unregister(userID)

	// 4. Listen for messages
	for {
		_, message, err := ws.ReadMessage()
		if err != nil {
			log.Printf("Read error: %v", err)
			break
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("JSON parse error: %v", err)
			continue
		}

		eventType, ok := msg["event"].(string)
		if !ok {
			continue
		}

		switch eventType {
		case "call:offer", "call:answer", "call:ice_candidate":
			targetUserID, ok := msg["target_user_id"].(float64)
			if !ok {
				continue
			}
			msg["from_user_id"] = userIDFloat
			realtime.GlobalManager.SendToUser(uint(targetUserID), msg)

		case "user:typing":
			chatIDFloat, ok := msg["chat_id"].(float64)
			if !ok {
				continue
			}
			chatID := uint(chatIDFloat)
			go func() {
				var senderUser models.User
				database.DB.Select("username, first_name").First(&senderUser, userID)
				displayName := senderUser.Username
				if senderUser.FirstName != "" {
					displayName = senderUser.FirstName
				}
				var members []models.ChatMember
				database.DB.Where("chat_id = ?", chatID).Find(&members)
				payload := map[string]interface{}{
					"event":    "user:typing",
					"chat_id":  chatIDFloat,
					"user_id":  userIDFloat,
					"username": displayName,
				}
				for _, m := range members {
					if m.UserID != userID {
						realtime.GlobalManager.SendToUser(m.UserID, payload)
					}
				}
			}()

		default:
			log.Printf("Unknown event type: %s", eventType)
		}
	}

	return nil
}
