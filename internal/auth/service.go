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

// Register creates a new user account with an ed25519/ECDSA public key.
// No password required — authentication is done via challenge-response.
func Register(username, publicKey, firstName, lastName string) (string, error) {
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

	user := models.User{
		Username:  strings.ToLower(username),
		PublicKey: publicKey,
		FirstName: firstName,
		LastName:  lastName,
	}

	if result := database.DB.Create(&user); result.Error != nil {
		if strings.Contains(result.Error.Error(), "users_username_key") || strings.Contains(result.Error.Error(), "duplicate key") {
			return "", errors.New("пользователь с таким логином уже существует")
		}
		return "", result.Error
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
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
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

