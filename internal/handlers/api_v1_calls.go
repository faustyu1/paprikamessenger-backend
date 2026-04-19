package handlers

import (
	"net/http"
	"strconv"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/fcm"
	"paprika-backend/internal/middleware"
	"paprika-backend/internal/models"
	"paprika-backend/internal/realtime"

	"github.com/labstack/echo/v4"
)

func V1InitiateCall(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	req := new(InitiateCallRequest)
	if err := c.Bind(req); err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_CALL_REQUEST", "Invalid request")
	}

	var callee models.User
	if err := database.DB.First(&callee, req.CalleeID).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "CALLEE_NOT_FOUND", "User not found")
	}

	call := models.Call{
		CallerID: userID,
		CalleeID: req.CalleeID,
		Status:   models.CallStatusInitiated,
		CallType: models.CallType(req.CallType),
	}
	if err := database.DB.Create(&call).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "CALL_CREATE_FAILED", "Failed to initiate call")
	}

	var caller models.User
	database.DB.First(&caller, userID)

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

	go realtime.GlobalManager.SendToUser(req.CalleeID, map[string]interface{}{
		"event":     "call:incoming",
		"call_id":   call.ID,
		"caller_id": userID,
		"caller":    userToPublicProfile(caller),
		"call_type": req.CallType,
	})

	return v1OK(c, call)
}

func V1GetCallHistory(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	var calls []models.Call
	if err := database.DB.Preload("Caller").Preload("Callee").
		Where("caller_id = ? OR callee_id = ?", userID, userID).
		Order("created_at DESC").Limit(50).Find(&calls).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "CALL_HISTORY_FAILED", "Failed to get call history")
	}
	return v1OK(c, map[string]interface{}{"calls": calls})
}

func V1EndCall(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	var call models.Call
	if err := database.DB.First(&call, c.Param("id")).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "CALL_NOT_FOUND", "Call not found")
	}
	if call.CallerID != userID && call.CalleeID != userID {
		return v1Error(c, http.StatusForbidden, "CALL_ACCESS_DENIED", "Access denied")
	}

	now := time.Now()
	call.EndedAt = &now
	if call.Status == models.CallStatusActive {
		call.Duration = int(now.Sub(call.CreatedAt).Seconds())
		call.Status = models.CallStatusEnded
	} else if call.Status == models.CallStatusInitiated || call.Status == models.CallStatusRinging {
		call.Status = models.CallStatusMissed
	}
	if err := database.DB.Save(&call).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "CALL_END_FAILED", "Failed to end call")
	}

	otherUserID := call.CalleeID
	if userID == call.CalleeID {
		otherUserID = call.CallerID
	}
	go realtime.GlobalManager.SendToUser(otherUserID, map[string]interface{}{
		"event":   "call:ended",
		"call_id": call.ID,
	})

	return v1OK(c, call)
}

func V1AcceptCall(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	var call models.Call
	if err := database.DB.First(&call, c.Param("id")).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "CALL_NOT_FOUND", "Call not found")
	}
	if call.CalleeID != userID {
		return v1Error(c, http.StatusForbidden, "CALL_ACCEPT_DENIED", "Only callee can accept")
	}

	call.Status = models.CallStatusActive
	if err := database.DB.Save(&call).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "CALL_ACCEPT_FAILED", "Failed to accept call")
	}
	go realtime.GlobalManager.SendToUser(call.CallerID, map[string]interface{}{
		"event":   "call:accepted",
		"call_id": call.ID,
	})
	return v1OK(c, call)
}

func V1RejectCall(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	var call models.Call
	if err := database.DB.First(&call, c.Param("id")).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "CALL_NOT_FOUND", "Call not found")
	}
	if call.CalleeID != userID {
		return v1Error(c, http.StatusForbidden, "CALL_REJECT_DENIED", "Only callee can reject")
	}

	now := time.Now()
	call.EndedAt = &now
	call.Status = models.CallStatusRejected
	if err := database.DB.Save(&call).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "CALL_REJECT_FAILED", "Failed to reject call")
	}
	go realtime.GlobalManager.SendToUser(call.CallerID, map[string]interface{}{
		"event":   "call:rejected",
		"call_id": call.ID,
	})
	return v1OK(c, call)
}
