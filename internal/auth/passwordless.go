package auth

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/google/uuid"
)

const (
	challengeTTL = 5 * time.Minute
	qrSessionTTL = 5 * time.Minute
)

// ErrInvalidCredentials is returned for all auth failures to prevent username enumeration.
var ErrInvalidCredentials = errors.New("неверный логин или подпись")

// CreateChallenge generates a one-time challenge for the given user.
// If the user does not exist we still return a dummy challenge — this prevents
// username enumeration (attacker cannot distinguish "no such user" from "wrong sig").
// Returns (challengeID, challengeHex, error).
func CreateChallenge(username string) (string, string, error) {
	var user models.User
	if err := database.DB.Where("LOWER(username) = LOWER(?)", username).First(&user).Error; err != nil {
		// Return a fake challenge — verify will always fail, but attacker can't enumerate
		raw := make([]byte, 32)
		rand.Read(raw) //nolint:errcheck
		return uuid.NewString(), hex.EncodeToString(raw), nil
	}
	if user.IsBanned {
		raw := make([]byte, 32)
		rand.Read(raw) //nolint:errcheck
		return uuid.NewString(), hex.EncodeToString(raw), nil
	}

	// Clean up expired challenges for this user
	database.DB.Where("user_id = ? AND expires_at < ?", user.ID, time.Now().Unix()).
		Delete(&models.AuthChallenge{})

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	challengeHex := hex.EncodeToString(raw)

	ch := models.AuthChallenge{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		Challenge: challengeHex,
		ExpiresAt: time.Now().Add(challengeTTL).Unix(),
	}
	if err := database.DB.Create(&ch).Error; err != nil {
		return "", "", err
	}
	return ch.ID, challengeHex, nil
}

// VerifyChallenge checks an ed25519 signature over the challenge.
// signatureB64 is the base64-encoded 64-byte ed25519 signature.
// Returns a JWT on success.
func VerifyChallenge(challengeID, signatureB64 string) (string, error) {
	var ch models.AuthChallenge
	if err := database.DB.First(&ch, "id = ?", challengeID).Error; err != nil {
		return "", errors.New("challenge not found")
	}
	if ch.Used {
		return "", errors.New("challenge already used")
	}
	if time.Now().Unix() > ch.ExpiresAt {
		return "", errors.New("challenge expired")
	}

	var user models.User
	if err := database.DB.First(&user, ch.UserID).Error; err != nil {
		return "", ErrInvalidCredentials
	}
	if user.IsBanned {
		return "", errors.New("аккаунт заблокирован")
	}

	pubKey, err := decodePublicKey(user.PublicKey)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	sig, err := base64.StdEncoding.DecodeString(signatureB64)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	challengeBytes, _ := hex.DecodeString(ch.Challenge)
	if !verifyECDSA(pubKey, challengeBytes, sig) {
		return "", ErrInvalidCredentials
	}

	// Mark challenge as used
	database.DB.Model(&ch).Update("used", true)

	return generateToken(user.ID, user.Username)
}

// CreateQRSession creates a pending QR login session.
// Returns (qrID, challengeHex, error).
func CreateQRSession() (string, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	challengeHex := hex.EncodeToString(raw)

	qr := models.QRSession{
		ID:        uuid.NewString(),
		Challenge: challengeHex,
		ExpiresAt: time.Now().Add(qrSessionTTL).Unix(),
	}
	if err := database.DB.Create(&qr).Error; err != nil {
		return "", "", err
	}
	return qr.ID, challengeHex, nil
}

// ConfirmQRSession is called by Device A (authorized).
// It verifies Device A's signature over the QR challenge using their stored public key,
// then mints a new JWT and stores it in the QR session for Device B to pick up.
func ConfirmQRSession(qrID string, authorizedUserID uint, signatureB64 string) error {
	var qr models.QRSession
	if err := database.DB.First(&qr, "id = ?", qrID).Error; err != nil {
		return errors.New("QR session not found")
	}
	if qr.Confirmed {
		return errors.New("QR session already confirmed")
	}
	if time.Now().Unix() > qr.ExpiresAt {
		return errors.New("QR session expired")
	}

	var user models.User
	if err := database.DB.First(&user, authorizedUserID).Error; err != nil {
		return errors.New("user not found")
	}

	pubKey, err := decodePublicKey(user.PublicKey)
	if err != nil {
		return errors.New("invalid public key stored for user")
	}

	sig, err := base64.StdEncoding.DecodeString(signatureB64)
	if err != nil {
		return errors.New("invalid signature encoding")
	}

	challengeBytes, _ := hex.DecodeString(qr.Challenge)
	if !verifyECDSA(pubKey, challengeBytes, sig) {
		return errors.New("invalid signature")
	}

	token, err := generateToken(user.ID, user.Username)
	if err != nil {
		return err
	}

	return database.DB.Model(&qr).Updates(map[string]interface{}{
		"user_id":   user.ID,
		"token":     token,
		"confirmed": true,
	}).Error
}

// PollQRSession returns ("pending", "") while waiting, or ("confirmed", jwt) when done.
func PollQRSession(qrID string) (string, string, error) {
	var qr models.QRSession
	if err := database.DB.First(&qr, "id = ?", qrID).Error; err != nil {
		return "", "", errors.New("QR session not found")
	}
	if time.Now().Unix() > qr.ExpiresAt {
		return "expired", "", nil
	}
	if qr.Confirmed {
		return "confirmed", qr.Token, nil
	}
	return "pending", "", nil
}

// SaveKeyBackup stores the encrypted key backup for a user.
// encryptedBackup and salt are base64-encoded; encryption happens on the client.
func SaveKeyBackup(userID uint, encryptedBackup, salt string) error {
	if encryptedBackup == "" || salt == "" {
		return errors.New("encrypted_backup and salt are required")
	}
	return database.DB.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"encrypted_key_backup": encryptedBackup,
			"key_backup_salt":      salt,
		}).Error
}

// GetKeyBackup returns the encrypted backup and salt for a user by username.
// The blob is safe to return publicly — it's encrypted on the client with a PIN-derived key.
func GetKeyBackup(username string) (encryptedBackup, salt string, err error) {
	var user models.User
	if err = database.DB.Select("encrypted_key_backup, key_backup_salt").
		Where("LOWER(username) = LOWER(?)", username).
		First(&user).Error; err != nil {
		return "", "", errors.New("user not found")
	}
	if user.EncryptedKeyBackup == "" {
		return "", "", errors.New("no backup found for this user")
	}
	return user.EncryptedKeyBackup, user.KeyBackupSalt, nil
}

// decodePublicKey decodes a base64-encoded PKIX ECDSA P-256 public key.
// Android Keystore exports public keys in X.509/PKIX DER format.
func decodePublicKey(raw string) (*ecdsa.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, errors.New("invalid base64 public key")
	}
	key, err := x509.ParsePKIXPublicKey(b)
	if err != nil {
		return nil, errors.New("invalid PKIX public key: " + err.Error())
	}
	ecKey, ok := key.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("public key is not ECDSA")
	}
	return ecKey, nil
}

// verifyECDSA verifies a SHA256withECDSA (DER-encoded ASN.1) signature.
// Matches Android's Signature.getInstance("SHA256withECDSA").
func verifyECDSA(pubKey *ecdsa.PublicKey, message, sig []byte) bool {
	hash := sha256.Sum256(message)
	return ecdsa.VerifyASN1(pubKey, hash[:], sig)
}
