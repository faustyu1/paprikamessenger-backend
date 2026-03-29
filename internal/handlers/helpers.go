package handlers

import (
	"errors"
	"log"
	"strings"

	"paprika-backend/internal/auth"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

// getUserID extracts user ID from JWT token in Authorization header
// DEPRECATED: Use middleware.GetUserID instead for routes with RequireAuth middleware
func getUserID(c echo.Context) (uint, error) {
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return 0, errors.New("missing authorization header")
	}
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return 0, errors.New("invalid authorization header")
	}

	claims, err := auth.ValidateToken(parts[1])
	if err != nil {
		return 0, err
	}

	idFloat, ok := claims["id"].(float64)
	if !ok {
		return 0, errors.New("invalid user ID")
	}
	return uint(idFloat), nil
}

// userToPublicProfile converts User model to public profile map
func userToPublicProfile(user models.User) map[string]interface{} {
	return map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"bio":        user.Bio,
		"avatar":     user.Avatar,
		"public_key": user.PublicKey,
		"is_online":  user.IsOnline,
		"last_seen":  user.LastSeen,
		"birthday":   user.Birthday,
	}
}

// logAndReturnError logs the error and returns a generic message to client
func logAndReturnError(c echo.Context, statusCode int, logMsg string, err error, clientMsg string) error {
	log.Printf("%s: %v", logMsg, err)
	return c.JSON(statusCode, map[string]string{"error": clientMsg})
}
