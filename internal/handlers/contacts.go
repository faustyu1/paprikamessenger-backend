package handlers

import (
	"net/http"
	"strconv"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

type addContactRequest struct {
	Username string `json:"username"`
}

// GET /contacts — list my contacts sorted by last_seen desc
func GetContacts(c echo.Context) error {
	myID := c.Get("user_id").(uint)

	var contacts []models.Contact
	if err := database.DB.
		Preload("ContactUser").
		Where("user_id = ?", myID).
		Find(&contacts).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "GetContacts query", err, "Failed to fetch contacts")
	}

	type contactResp struct {
		ID        uint   `json:"id"`
		UserID    uint   `json:"user_id"`
		Username  string `json:"username"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Avatar    string `json:"avatar"`
		IsOnline  bool   `json:"is_online"`
		LastSeen  int64  `json:"last_seen"`
		Bio       string `json:"bio"`
	}

	result := make([]contactResp, 0, len(contacts))
	for _, ct := range contacts {
		u := ct.ContactUser
		result = append(result, contactResp{
			ID:        ct.ID,
			UserID:    u.ID,
			Username:  u.Username,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Avatar:    u.Avatar,
			IsOnline:  u.IsOnline,
			LastSeen:  u.LastSeen,
			Bio:       u.Bio,
		})
	}

	return c.JSON(http.StatusOK, result)
}

// POST /contacts — add a contact by username
func AddContact(c echo.Context) error {
	myID := c.Get("user_id").(uint)

	var req addContactRequest
	if err := c.Bind(&req); err != nil || req.Username == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username required"})
	}

	var target models.User
	if err := database.DB.Where("LOWER(username) = LOWER(?)", req.Username).First(&target).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	if target.ID == myID {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Cannot add yourself"})
	}

	contact := models.Contact{
		UserID:        myID,
		ContactUserID: target.ID,
	}
	if err := database.DB.Where(contact).FirstOrCreate(&contact).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "AddContact", err, "Failed to add contact")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":         contact.ID,
		"user_id":    target.ID,
		"username":   target.Username,
		"first_name": target.FirstName,
		"last_name":  target.LastName,
		"avatar":     target.Avatar,
		"is_online":  target.IsOnline,
		"last_seen":  target.LastSeen,
	})
}

// DELETE /contacts/:id — remove contact by contact_user_id
func DeleteContact(c echo.Context) error {
	myID := c.Get("user_id").(uint)
	targetID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	if err := database.DB.
		Where("user_id = ? AND contact_user_id = ?", myID, uint(targetID)).
		Delete(&models.Contact{}).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "DeleteContact", err, "Failed to delete contact")
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "deleted"})
}
