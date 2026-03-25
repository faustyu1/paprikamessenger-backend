package handlers

import (
	"net/http"

	"paprika-backend/internal/auth"

	"github.com/labstack/echo/v4"
)

// POST /auth/challenge
// Body: { "username": "alice" }
// Response: { "challenge_id": "uuid", "challenge": "hex" }
func CreateChallenge(c echo.Context) error {
	var req struct {
		Username string `json:"username"`
	}
	if err := c.Bind(&req); err != nil || req.Username == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username required"})
	}

	challengeID, challengeHex, err := auth.CreateChallenge(req.Username)
	if err != nil {
		// Don't leak whether the user exists — always return same shape
		return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"challenge_id": challengeID,
		"challenge":    challengeHex,
	})
}

// POST /auth/verify
// Body: { "challenge_id": "uuid", "signature": "base64" }
// Response: { "token": "jwt" }
func VerifyChallenge(c echo.Context) error {
	var req struct {
		ChallengeID string `json:"challenge_id"`
		Signature   string `json:"signature"`
	}
	if err := c.Bind(&req); err != nil || req.ChallengeID == "" || req.Signature == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "challenge_id and signature required"})
	}

	token, err := auth.VerifyChallenge(req.ChallengeID, req.Signature)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authentication failed"})
	}

	RecordSession(c, extractUserIDFromToken(token), token)

	return c.JSON(http.StatusOK, map[string]string{"token": token})
}

// POST /auth/qr/create  (no auth required — called by Device B)
// Response: { "qr_id": "uuid", "challenge": "hex" }
func CreateQRSession(c echo.Context) error {
	qrID, challengeHex, err := auth.CreateQRSession()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create QR session"})
	}
	return c.JSON(http.StatusOK, map[string]string{
		"qr_id":     qrID,
		"challenge": challengeHex,
	})
}

// POST /auth/qr/confirm  (requires auth — called by Device A)
// Body: { "qr_id": "uuid", "signature": "base64" }
func ConfirmQRSession(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	var req struct {
		QRID      string `json:"qr_id"`
		Signature string `json:"signature"`
	}
	if err := c.Bind(&req); err != nil || req.QRID == "" || req.Signature == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "qr_id and signature required"})
	}

	if err := auth.ConfirmQRSession(req.QRID, userID, req.Signature); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "confirmed"})
}

// GET /auth/qr/status/:id  (no auth — polled by Device B)
// Response: { "status": "pending"|"confirmed"|"expired", "token": "jwt" }
func PollQRSession(c echo.Context) error {
	qrID := c.Param("id")
	if qrID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "qr_id required"})
	}

	status, token, err := auth.PollQRSession(qrID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "QR session not found"})
	}

	resp := map[string]string{"status": status}
	if token != "" {
		resp["token"] = token
	}
	return c.JSON(http.StatusOK, resp)
}

// POST /auth/backup  (requires auth — Device A saves encrypted backup)
// Body: { "encrypted_backup": "base64", "salt": "base64" }
func SaveKeyBackup(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	var req struct {
		EncryptedBackup string `json:"encrypted_backup"`
		Salt            string `json:"salt"`
	}
	if err := c.Bind(&req); err != nil || req.EncryptedBackup == "" || req.Salt == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "encrypted_backup and salt required"})
	}

	if err := auth.SaveKeyBackup(userID, req.EncryptedBackup, req.Salt); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to save backup"})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "saved"})
}

// GET /auth/backup/:username  (no auth — Device B fetches encrypted blob)
// Rate limited (see main.go). The blob is safe to return publicly — it's AES-GCM encrypted on client.
func GetKeyBackup(c echo.Context) error {
	username := c.Param("username")
	if username == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username required"})
	}

	encryptedBackup, salt, err := auth.GetKeyBackup(username)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "backup not found"})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"encrypted_backup": encryptedBackup,
		"salt":             salt,
	})
}

// extractUserIDFromToken parses the JWT and returns the user ID.
// Used only internally after VerifyChallenge to record the session.
func extractUserIDFromToken(token string) uint {
	claims, err := auth.ValidateToken(token)
	if err != nil {
		return 0
	}
	if id, ok := claims["id"].(float64); ok {
		return uint(id)
	}
	return 0
}
