package handlers

import (
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
)

type TurnCredentials struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username"`
	Credential string   `json:"credential"`
}

func GetTurnCredentials(c echo.Context) error {
	host := os.Getenv("TURN_HOST")
	user := os.Getenv("TURN_USER")
	password := os.Getenv("TURN_PASSWORD")

	if host == "" || password == "" {
		// TURN not configured — return only STUN (Google's public servers)
		return c.JSON(http.StatusOK, TurnCredentials{
			URLs: []string{
				"stun:stun.l.google.com:19302",
				"stun:stun1.l.google.com:19302",
			},
		})
	}

	if user == "" {
		user = "paprika"
	}

	return c.JSON(http.StatusOK, TurnCredentials{
		URLs: []string{
			"turn:" + host + ":3478",
			"turn:" + host + ":3478?transport=tcp",
			"stun:" + host + ":3478",
		},
		Username:   user,
		Credential: password,
	})
}
