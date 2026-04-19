package handlers

import (
	"os"

	"github.com/labstack/echo/v4"
)

func V1GetTurnCredentials(c echo.Context) error {
	host := os.Getenv("TURN_HOST")
	user := os.Getenv("TURN_USER")
	password := os.Getenv("TURN_PASSWORD")

	response := TurnCredentials{
		URLs: []string{
			"stun:stun.l.google.com:19302",
			"stun:stun1.l.google.com:19302",
		},
	}
	if host != "" && password != "" {
		if user == "" {
			user = "paprika"
		}
		response = TurnCredentials{
			URLs: []string{
				"turn:" + host + ":3478",
				"turn:" + host + ":3478?transport=tcp",
				"stun:" + host + ":3478",
			},
			Username:   user,
			Credential: password,
		}
	}

	return v1OK(c, response)
}
