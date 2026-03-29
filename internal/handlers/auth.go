package handlers

import (
	"errors"
	"net/http"
	"paprika-backend/internal/auth"
	"paprika-backend/internal/validation"

	"github.com/labstack/echo/v4"
)

type RegisterRequest struct {
	Username  string `json:"username" validate:"required,min=3,max=32,username"`
	PublicKey string `json:"public_key" validate:"required"`
	FirstName string `json:"first_name" validate:"required,max=64"`
	LastName  string `json:"last_name" validate:"max=64"`
}

func Register(c echo.Context) error {
	req := new(RegisterRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}
	if err := validation.Validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Validation failed: " + err.Error()})
	}

	token, err := auth.Register(req.Username, req.PublicKey, req.FirstName, req.LastName, c.RealIP())
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUsernameTaken):
			return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
		case errors.Is(err, auth.ErrPublicKeyTaken):
			return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
		case errors.Is(err, auth.ErrIPLimitExceeded):
			return c.JSON(http.StatusTooManyRequests, map[string]string{"error": err.Error()})
		default:
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
	}
	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
