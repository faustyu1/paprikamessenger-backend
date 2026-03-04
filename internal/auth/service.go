package auth

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"paprika-backend/internal/constants"
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
)

var secretKey []byte

// Register creates a new user and returns their token
func Register(username, password, publicKey, firstName, lastName string) (string, error) {
	if firstName == "" {
		return "", errors.New("first name is required")
	}
	if len(password) < 6 {
		return "", errors.New("password must be at least 6 characters")
	}
	if len(username) < 3 {
		return "", errors.New("username must be at least 3 characters")
	}
	if len(username) > 0 && username[0] >= '0' && username[0] <= '9' {
		return "", errors.New("username cannot start with a number")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), constants.BcryptCost)
	if err != nil {
		return "", err
	}

	user := models.User{
		Username:  strings.ToLower(username), // Force lowercase for consistency
		Password:  string(hashedPassword),
		PublicKey: publicKey,
		FirstName: firstName,
		LastName:  lastName,
	}

	result := database.DB.Create(&user)
	if result.Error != nil {
		return "", result.Error
	}

	return generateToken(user.ID, user.Username)
}

// Login validates user credentials and returns a token
func Login(username, password string) (string, error) {
	var user models.User
	result := database.DB.Where("LOWER(username) = LOWER(?)", username).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return "", errors.New("invalid credentials")
		}
		return "", result.Error
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	return generateToken(user.ID, user.Username)
}

func generateToken(userID uint, username string) (string, error) {
	claims := jwt.MapClaims{
		"id":       userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 72).Unix(),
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
