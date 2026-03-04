package middleware

import (
	"errors"
	"net/http"
	"strings"

	"paprika-backend/internal/auth"

	"github.com/labstack/echo/v4"
)

// RequireAuth is a middleware that validates JWT token and sets user_id in context
func RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Missing authorization header"})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid authorization header"})
		}

		claims, err := auth.ValidateToken(parts[1])
		if err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid token"})
		}

		idFloat, ok := claims["id"].(float64)
		if !ok {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid user ID in token"})
		}

		// Store user ID in context
		c.Set("user_id", uint(idFloat))
		return next(c)
	}
}

// GetUserID retrieves user ID from context (set by RequireAuth middleware)
func GetUserID(c echo.Context) (uint, error) {
	userID := c.Get("user_id")
	if userID == nil {
		return 0, errors.New("user not authenticated")
	}
	return userID.(uint), nil
}
