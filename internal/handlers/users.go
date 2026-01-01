package handlers

import (
	"errors"
	"net/http"
	"strings"

	"paprika-backend/internal/auth"
	"paprika-backend/internal/database"
	"paprika-backend/internal/media"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

// Helper to get user ID from context (JWT)
func getUserID(c echo.Context) (uint, error) {
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return 0, errors.New("missing header")
	}
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return 0, errors.New("invalid header")
	}
	
	claims, err := auth.ValidateToken(parts[1])
	if err != nil {
		return 0, err
	}
	
	idFloat, ok := claims["id"].(float64)
	if !ok {
		return 0, errors.New("idx")
	}
	return uint(idFloat), nil
}

// SearchUsers allows finding users by username (public profile)
func SearchUsers(c echo.Context) error {
	query := c.QueryParam("q")
	if query == "" {
		return c.JSON(http.StatusOK, []models.User{})
	}

	var users []models.User
	// Simple partial match search
	if result := database.DB.Where("LOWER(username) LIKE LOWER(?)", "%"+query+"%").Limit(20).Find(&users); result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	// Filter sensitive info just in case (though json tags handle password)
	var publicProfiles []map[string]interface{}
	for _, u := range users {
		publicProfiles = append(publicProfiles, map[string]interface{}{
			"id":         u.ID,
			"username":   u.Username,
			"first_name": u.FirstName,
			"last_name":  u.LastName,
			"bio":        u.Bio,
			"avatar":     u.Avatar,
			"public_key": u.PublicKey,
			"is_online":  u.IsOnline,
			"last_seen":  u.LastSeen,
		})
	}

	return c.JSON(http.StatusOK, publicProfiles)
}

func GetMyProfile(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"bio":        user.Bio,
		"avatar":     user.Avatar,
		"public_key": user.PublicKey,
		"is_online":  user.IsOnline,
		"last_seen":  user.LastSeen,
	})
}

// GetUserProfile - Get another user's public profile
func GetUserProfile(c echo.Context) error {
	idParam := c.Param("id")
	var user models.User
	if err := database.DB.First(&user, idParam).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	// Return public info only
	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"bio":        user.Bio,
		"avatar":     user.Avatar,
		"public_key": user.PublicKey,
		"is_online":  user.IsOnline,
		"last_seen":  user.LastSeen,
	})
}

type UpdateProfileRequest struct {
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Bio       string `json:"bio"`
}

func UpdateProfile(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	req := new(UpdateProfileRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "User not found"})
	}

	if req.Username != "" {
		user.Username = req.Username
	}
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	user.Bio = req.Bio // Allow clearing bio

	if err := database.DB.Save(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"bio":        user.Bio,
		"avatar":     user.Avatar,
		"public_key": user.PublicKey,
		"is_online":  user.IsOnline,
		"last_seen":  user.LastSeen,
	})
}

func UploadAvatar(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	file, err := c.FormFile("avatar") // Matching client part name
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "No avatar uploaded"})
	}

	filename, err := media.SaveFile(file)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to save file: " + err.Error()})
	}

	// Returns full S3 URL
	avatarURL := "/media/" + filename

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "User not found"})
	}

	user.Avatar = avatarURL
	if err := database.DB.Save(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"bio":        user.Bio,
		"avatar":     user.Avatar,
		"public_key": user.PublicKey,
	})
}
