package handlers

import (
	"errors"
	"net/http"

	"paprika-backend/internal/auth"
	"paprika-backend/internal/validation"

	"github.com/labstack/echo/v4"
)

func V1Register(c echo.Context) error {
	req := new(RegisterRequest)
	if err := c.Bind(req); err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_REGISTER_REQUEST", "Invalid request body")
	}
	if err := validation.Validator.Struct(req); err != nil {
		return v1Error(c, http.StatusBadRequest, "REGISTER_VALIDATION_FAILED", "Validation failed: "+err.Error())
	}

	token, err := auth.Register(req.Username, req.PublicKey, req.FirstName, req.LastName, c.RealIP())
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUsernameTaken):
			return v1Error(c, http.StatusConflict, "USERNAME_TAKEN", err.Error())
		case errors.Is(err, auth.ErrPublicKeyTaken):
			return v1Error(c, http.StatusConflict, "PUBLIC_KEY_TAKEN", err.Error())
		case errors.Is(err, auth.ErrIPLimitExceeded):
			return v1Error(c, http.StatusTooManyRequests, "REGISTER_LIMIT_EXCEEDED", err.Error())
		default:
			return v1Error(c, http.StatusBadRequest, "REGISTER_FAILED", err.Error())
		}
	}

	return v1OK(c, map[string]interface{}{"token": token})
}
