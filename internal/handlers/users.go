package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"paprika-backend/internal/cache"
	"paprika-backend/internal/constants"
	"paprika-backend/internal/database"
	"paprika-backend/internal/media"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)


// SearchUsers allows finding users by username (public profile)
func SearchUsers(c echo.Context) error {
	query := c.QueryParam("q")
	if query == "" {
		return c.JSON(http.StatusOK, []models.User{})
	}

	var users []models.User
	// Simple partial match search
	if result := database.DB.Where("LOWER(username) LIKE LOWER(?)", "%"+query+"%").Limit(constants.DefaultUsersLimit).Find(&users); result.Error != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Error searching users", result.Error, "Failed to search users")
	}

	// Filter sensitive info
	var publicProfiles []map[string]interface{}
	for _, u := range users {
		publicProfiles = append(publicProfiles, userToPublicProfile(u))
	}

	return c.JSON(http.StatusOK, publicProfiles)
}

func GetMyProfile(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	// Try cache first
	cacheKey := fmt.Sprintf("user:profile:%d", userID)
	var cachedProfile map[string]interface{}
	if err := cache.Get(cacheKey, &cachedProfile); err == nil {
		return c.JSON(http.StatusOK, cachedProfile)
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return logAndReturnError(c, http.StatusNotFound, "User not found", err, "User not found")
	}

	profile := userToPublicProfile(user)
	
	// Cache for 5 minutes
	cache.Set(cacheKey, profile, 5*time.Minute)

	return c.JSON(http.StatusOK, profile)
}

// GetUserProfile - Get another user's public profile
func GetUserProfile(c echo.Context) error {
	idParam := c.Param("id")
	
	// Try cache first
	cacheKey := fmt.Sprintf("user:profile:%s", idParam)
	var cachedProfile map[string]interface{}
	if err := cache.Get(cacheKey, &cachedProfile); err == nil {
		return c.JSON(http.StatusOK, cachedProfile)
	}
	
	var user models.User
	if err := database.DB.First(&user, idParam).Error; err != nil {
		return logAndReturnError(c, http.StatusNotFound, "User not found", err, "User not found")
	}

	profile := userToPublicProfile(user)
	
	// Cache for 5 minutes
	cache.Set(cacheKey, profile, 5*time.Minute)

	// Return public info only
	return c.JSON(http.StatusOK, profile)
}

type UpdateProfileRequest struct {
	Username  string `json:"username" validate:"omitempty,min=3,max=32,alphanum"`
	FirstName string `json:"first_name" validate:"omitempty,max=64"`
	LastName  string `json:"last_name" validate:"omitempty,max=64"`
	Bio       string `json:"bio" validate:"max=500"`
	Birthday  string `json:"birthday" validate:"omitempty,max=10"` // format: "YYYY-MM-DD" or ""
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
		return logAndReturnError(c, http.StatusInternalServerError, "User not found", err, "User not found")
	}

	// Check username uniqueness if updating
	if req.Username != "" && req.Username != user.Username {
		var existing models.User
		if err := database.DB.Where("username = ?", strings.ToLower(req.Username)).First(&existing).Error; err == nil {
			return c.JSON(http.StatusConflict, map[string]string{"error": "Username already taken"})
		}
		user.Username = strings.ToLower(req.Username)
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	user.Bio = req.Bio         // Allow clearing bio
	user.Birthday = req.Birthday // Allow clearing birthday

	if err := database.DB.Save(&user).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to update user", err, "Failed to update profile")
	}

	// Invalidate cache
	cache.Delete(fmt.Sprintf("user:profile:%d", userID))

	return c.JSON(http.StatusOK, userToPublicProfile(user))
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
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to update avatar", err, "Failed to update avatar")
	}

	// Invalidate cache
	cache.Delete(fmt.Sprintf("user:profile:%d", userID))

	return c.JSON(http.StatusOK, userToPublicProfile(user))
}
