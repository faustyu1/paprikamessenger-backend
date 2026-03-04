package handlers

import (
	"net/http"
	"strconv"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/fcm"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

type InitiateCallRequest struct {
	CalleeID uint   `json:"callee_id"`
	CallType string `json:"call_type"` // "audio" or "video"
}

type CallSignal struct {
	Type      string `json:"type"` // "offer", "answer", "ice_candidate"
	SDP       string `json:"sdp,omitempty"`
	Candidate string `json:"candidate,omitempty"`
}

func InitiateCall(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	req := new(InitiateCallRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Validate callee exists
	var callee models.User
	if err := database.DB.First(&callee, req.CalleeID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	// Create call record
	call := models.Call{
		CallerID: userID,
		CalleeID: req.CalleeID,
		Status:   models.CallStatusInitiated,
		CallType: models.CallType(req.CallType),
	}

	if err := database.DB.Create(&call).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to create call", err, "Failed to initiate call")
	}

	// Load caller info for notification
	var caller models.User
	database.DB.First(&caller, userID)

	// Send FCM push notification to callee
	if callee.FCMToken != "" {
		notificationData := map[string]string{
			"type":      "incoming_call",
			"call_id":   strconv.FormatUint(uint64(call.ID), 10),
			"caller_id": strconv.FormatUint(uint64(userID), 10),
			"call_type": req.CallType,
			"title":     "Incoming Call",
			"body":      caller.Username + " is calling you",
		}
		go fcm.SendNotification(c.Request().Context(), callee.FCMToken, notificationData)
	}

	// Send WebSocket event to callee if online
	go realtime.GlobalManager.SendToUser(req.CalleeID, map[string]interface{}{
		"event":     "call:incoming",
		"call_id":   call.ID,
		"caller_id": userID,
		"caller":    userToPublicProfile(caller),
		"call_type": req.CallType,
	})

	return c.JSON(http.StatusOK, call)
}

func GetCallHistory(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	var calls []models.Call
	if err := database.DB.
		Preload("Caller").
		Preload("Callee").
		Where("caller_id = ? OR callee_id = ?", userID, userID).
		Order("created_at DESC").
		Limit(50).
		Find(&calls).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to get call history", err, "Failed to get call history")
	}

	return c.JSON(http.StatusOK, calls)
}

func EndCall(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	callID := c.Param("id")

	var call models.Call
	if err := database.DB.First(&call, callID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Call not found"})
	}

	// Verify user is part of the call
	if call.CallerID != userID && call.CalleeID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
	}

	// Calculate duration if call was active
	now := time.Now()
	call.EndedAt = &now
	if call.Status == models.CallStatusActive {
		call.Duration = int(now.Sub(call.CreatedAt).Seconds())
		call.Status = models.CallStatusEnded
	} else if call.Status == models.CallStatusInitiated || call.Status == models.CallStatusRinging {
		call.Status = models.CallStatusMissed
	}

	if err := database.DB.Save(&call).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to end call", err, "Failed to end call")
	}

	// Notify other party
	otherUserID := call.CalleeID
	if userID == call.CalleeID {
		otherUserID = call.CallerID
	}

	go realtime.GlobalManager.SendToUser(otherUserID, map[string]interface{}{
		"event":   "call:ended",
		"call_id": call.ID,
	})

	return c.JSON(http.StatusOK, call)
}

func AcceptCall(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	callID := c.Param("id")

	var call models.Call
	if err := database.DB.First(&call, callID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Call not found"})
	}

	// Only callee can accept
	if call.CalleeID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only callee can accept"})
	}

	call.Status = models.CallStatusActive
	if err := database.DB.Save(&call).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to accept call", err, "Failed to accept call")
	}

	// Notify caller
	go realtime.GlobalManager.SendToUser(call.CallerID, map[string]interface{}{
		"event":   "call:accepted",
		"call_id": call.ID,
	})

	return c.JSON(http.StatusOK, call)
}

func RejectCall(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	callID := c.Param("id")

	var call models.Call
	if err := database.DB.First(&call, callID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Call not found"})
	}

	// Only callee can reject
	if call.CalleeID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Only callee can reject"})
	}

	now := time.Now()
	call.EndedAt = &now
	call.Status = models.CallStatusRejected
	if err := database.DB.Save(&call).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to reject call", err, "Failed to reject call")
	}

	// Notify caller
	go realtime.GlobalManager.SendToUser(call.CallerID, map[string]interface{}{
		"event":   "call:rejected",
		"call_id": call.ID,
	})

	return c.JSON(http.StatusOK, call)
}
