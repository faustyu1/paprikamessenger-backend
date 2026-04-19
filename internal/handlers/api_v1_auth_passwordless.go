package handlers

import (
	"net/http"

	"paprika-backend/internal/auth"
	"paprika-backend/internal/middleware"

	"github.com/labstack/echo/v4"
)

func V1CreateChallenge(c echo.Context) error {
	var req struct {
		Username string `json:"username"`
	}
	if err := c.Bind(&req); err != nil || req.Username == "" {
		return v1Error(c, http.StatusBadRequest, "USERNAME_REQUIRED", "username required")
	}

	challengeID, challengeHex, err := auth.CreateChallenge(req.Username)
	if err != nil {
		return v1Error(c, http.StatusNotFound, "USER_NOT_FOUND", "user not found")
	}

	return v1OK(c, map[string]interface{}{
		"challenge_id": challengeID,
		"challenge":    challengeHex,
	})
}

func V1VerifyChallenge(c echo.Context) error {
	var req struct {
		ChallengeID string `json:"challenge_id"`
		Signature   string `json:"signature"`
	}
	if err := c.Bind(&req); err != nil || req.ChallengeID == "" || req.Signature == "" {
		return v1Error(c, http.StatusBadRequest, "CHALLENGE_VERIFY_REQUIRED", "challenge_id and signature required")
	}

	token, err := auth.VerifyChallenge(req.ChallengeID, req.Signature)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "AUTHENTICATION_FAILED", "authentication failed")
	}

	RecordSession(c, extractUserIDFromToken(token), token)
	return v1OK(c, map[string]interface{}{"token": token})
}

func V1CreateQRSession(c echo.Context) error {
	qrID, challengeHex, err := auth.CreateQRSession()
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "QR_CREATE_FAILED", "failed to create QR session")
	}
	return v1OK(c, map[string]interface{}{
		"qr_id":     qrID,
		"challenge": challengeHex,
	})
}

func V1ConfirmQRSession(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
	}

	var req struct {
		QRID      string `json:"qr_id"`
		Signature string `json:"signature"`
	}
	if err := c.Bind(&req); err != nil || req.QRID == "" || req.Signature == "" {
		return v1Error(c, http.StatusBadRequest, "QR_CONFIRM_REQUIRED", "qr_id and signature required")
	}

	if err := auth.ConfirmQRSession(req.QRID, userID, req.Signature); err != nil {
		return v1Error(c, http.StatusBadRequest, "QR_CONFIRM_FAILED", err.Error())
	}

	return v1OK(c, map[string]interface{}{"status": "confirmed"})
}

func V1PollQRSession(c echo.Context) error {
	qrID := c.Param("id")
	if qrID == "" {
		return v1Error(c, http.StatusBadRequest, "QR_ID_REQUIRED", "qr_id required")
	}

	status, token, err := auth.PollQRSession(qrID)
	if err != nil {
		return v1Error(c, http.StatusNotFound, "QR_SESSION_NOT_FOUND", "QR session not found")
	}

	data := map[string]interface{}{"status": status}
	if token != "" {
		data["token"] = token
	}
	return v1OK(c, data)
}

func V1SaveKeyBackup(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
	}

	var req struct {
		EncryptedBackup string `json:"encrypted_backup"`
		Salt            string `json:"salt"`
	}
	if err := c.Bind(&req); err != nil || req.EncryptedBackup == "" || req.Salt == "" {
		return v1Error(c, http.StatusBadRequest, "BACKUP_FIELDS_REQUIRED", "encrypted_backup and salt required")
	}

	if err := auth.SaveKeyBackup(userID, req.EncryptedBackup, req.Salt); err != nil {
		return v1Error(c, http.StatusInternalServerError, "BACKUP_SAVE_FAILED", "failed to save backup")
	}

	return v1OK(c, map[string]interface{}{"status": "saved"})
}

func V1GetKeyBackup(c echo.Context) error {
	username := c.Param("username")
	if username == "" {
		return v1Error(c, http.StatusBadRequest, "USERNAME_REQUIRED", "username required")
	}

	encryptedBackup, salt, err := auth.GetKeyBackup(username)
	if err != nil {
		return v1Error(c, http.StatusNotFound, "BACKUP_NOT_FOUND", "backup not found")
	}

	return v1OK(c, map[string]interface{}{
		"encrypted_backup": encryptedBackup,
		"salt":             salt,
	})
}
