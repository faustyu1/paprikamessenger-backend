package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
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
	// 1. Authenticate via Query Param "token"
	tokenString := c.QueryParam("token")
	if tokenString == "" {
		return c.String(http.StatusUnauthorized, "Missing token")
	}
	
	// Get JWT secret from environment
	jwtSecret := os.Getenv("JWT_SECRET")
	
	// Simply parse token without validation logic duplication (in real app use middleware)
	// assuming we trust the token if it parses with our secret (simplified)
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

	// Safely cast the ID (which might be float64 in JSON)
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

	// 3. Register Client
	realtime.GlobalManager.Register(userID, ws)
	defer realtime.GlobalManager.Unregister(userID)

	// 4. Listen for Messages
	for {
		// Read message
		_, message, err := ws.ReadMessage()
		if err != nil {
			log.Printf("Read error: %v", err)
			break
		}


		// Handle incoming message
		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("JSON parse error: %v", err)
			continue
		}

		// Route based on event type
		eventType, ok := msg["event"].(string)
		if !ok {
			log.Printf("Missing or invalid event type")
			continue
		}

		switch eventType {
		case "call:offer", "call:answer", "call:ice_candidate":
			// Forward signaling to target user
			targetUserID, ok := msg["target_user_id"].(float64)
			if !ok {
				log.Printf("Missing target_user_id in call signal")
				continue
			}

			// Add sender information
			msg["from_user_id"] = userIDFloat

			realtime.GlobalManager.SendToUser(uint(targetUserID), msg)

		default:
			log.Printf("Unknown event type: %s", eventType)
		}
	}

	return nil
}
