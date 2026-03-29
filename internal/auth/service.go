package auth

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
)

var secretKey []byte

// Init must be called at startup with the JWT secret from environment.
func Init(secret string) {
	if secret == "" {
		panic("JWT_SECRET is required and cannot be empty")
	}
	secretKey = []byte(secret)
}

const (
	// MaxRegistrationsPerDayPerIP limits account creation per IP address.
	MaxRegistrationsPerDayPerIP = 3
	// ErrUsernameTaken is a sentinel so the HTTP handler can return 409.
	ErrUsernameTaken = registrationError("этот логин уже занят — выберите другой")
	// ErrPublicKeyTaken is returned when the same device key is already registered.
	ErrPublicKeyTaken = registrationError("это устройство уже зарегистрировано")
	// ErrIPLimitExceeded is returned when too many accounts are registered from one IP.
	ErrIPLimitExceeded = registrationError("слишком много аккаунтов создано с этого IP — попробуйте завтра")
)

type registrationError string

func (e registrationError) Error() string { return string(e) }

// Register creates a new user account with an ECDSA public key.
// ip is the client IP for daily abuse tracking (pass "" to skip the check, e.g. in tests).
func Register(username, publicKey, firstName, lastName, ip string) (string, error) {
	if firstName == "" {
		return "", errors.New("first name is required")
	}
	if publicKey == "" {
		return "", errors.New("public_key is required")
	}
	if len(username) < 3 || len(username) > 32 {
		return "", errors.New("username must be 3–32 characters")
	}
	if len(username) > 0 && username[0] >= '0' && username[0] <= '9' {
		return "", errors.New("username cannot start with a number")
	}

	// Daily IP limit
	if ip != "" {
		var count int64
		since := time.Now().Add(-24 * time.Hour).Unix()
		database.DB.Model(&models.RegistrationLog{}).
			Where("ip = ? AND created_at >= ?", ip, since).
			Count(&count)
		if count >= MaxRegistrationsPerDayPerIP {
			return "", ErrIPLimitExceeded
		}
	}

	user := models.User{
		Username:  strings.ToLower(username),
		PublicKey: publicKey,
		FirstName: firstName,
		LastName:  lastName,
	}

	if result := database.DB.Create(&user); result.Error != nil {
		errStr := result.Error.Error()
		if strings.Contains(errStr, "users_username_key") || strings.Contains(errStr, "users_username") {
			return "", ErrUsernameTaken
		}
		if strings.Contains(errStr, "users_public_key_key") || strings.Contains(errStr, "users_public_key") {
			return "", ErrPublicKeyTaken
		}
		return "", result.Error
	}

	// Log successful registration for IP tracking
	if ip != "" {
		database.DB.Create(&models.RegistrationLog{IP: ip, CreatedAt: time.Now().Unix()})
	}

	return generateToken(user.ID, user.Username)
}

// GenerateTokenFor is a public wrapper used in tests and internal tools.
func GenerateTokenFor(userID uint, username string) (string, error) {
	return generateToken(userID, username)
}

func generateToken(userID uint, username string) (string, error) {
	claims := jwt.MapClaims{
		"id":       userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24 * 30).Unix(), // 30 days
		"iat":      time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

func ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secretKey, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

