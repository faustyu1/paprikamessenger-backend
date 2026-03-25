package handlers

import (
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

	token, err := auth.Register(req.Username, req.PublicKey, req.FirstName, req.LastName)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
