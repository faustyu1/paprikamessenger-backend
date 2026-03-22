package monitoring

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

var telegramClient = &http.Client{Timeout: 5 * time.Second}

func SendTelegramError(message string) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")
	if token == "" || chatID == "" {
		return
	}

	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "production"
	}

	text := fmt.Sprintf("🚨 *Paprika Backend Error* [%s]\n\n```\n%s\n```", env, message)

	body, _ := json.Marshal(map[string]interface{}{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	})

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	resp, err := telegramClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil || resp == nil {
		return
	}
	defer resp.Body.Close()
}
