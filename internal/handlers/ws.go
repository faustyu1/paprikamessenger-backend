package handlers

import (
	"log"
	"net/http"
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
	
	// Simply parse token without validation logic duplication (in real app use middleware)
	// assuming we trust the token if it parses with our secret (simplified)
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("super-secret-key-change-me"), nil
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

		// Handle incoming message (Echo back or Route)
		// For prototype, we'll just log it. Real implementation would parse EncryptedPacket
		log.Printf("Received msg from %d: %d bytes", userID, len(message))
		
		// Example: Echo back
		// err = ws.WriteMessage(mt, message)
	}

	return nil
}
