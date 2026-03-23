package auth

import (
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"paprika-backend/internal/constants"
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

func Register(username, password, publicKey, firstName, lastName string) (string, error) {
	if firstName == "" {
		return "", errors.New("first name is required")
	}
	if err := validatePassword(password); err != nil {
		return "", err
	}
	if len(username) < 3 || len(username) > 32 {
		return "", errors.New("username must be 3–32 characters")
	}
	if len(username) > 0 && username[0] >= '0' && username[0] <= '9' {
		return "", errors.New("username cannot start with a number")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), constants.BcryptCost)
	if err != nil {
		return "", err
	}

	user := models.User{
		Username:  strings.ToLower(username),
		Password:  string(hashedPassword),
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

func Login(username, password string) (string, error) {
	var user models.User
	result := database.DB.Where("LOWER(username) = LOWER(?)", username).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return "", errors.New("invalid credentials")
		}
		return "", errors.New("invalid credentials")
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

func validatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	if len(password) > 128 {
		return errors.New("password too long")
	}
	var hasUpper, hasLower, hasDigit bool
	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit {
		return errors.New("password must contain uppercase, lowercase and a digit")
	}
	return nil
}
