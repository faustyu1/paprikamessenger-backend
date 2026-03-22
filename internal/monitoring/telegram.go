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

type tgUpdate struct {
	UpdateID int `json:"update_id"`
	Message  *struct {
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

type tgUpdatesResponse struct {
	OK     bool       `json:"ok"`
	Result []tgUpdate `json:"result"`
}

func sendTelegramRaw(token, chatID, text string) {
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
	sendTelegramRaw(token, chatID, text)
}

func SendTelegramMessage(text string) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")
	if token == "" || chatID == "" {
		return
	}
	sendTelegramRaw(token, chatID, text)
}

// NotifyStartup sends a startup message to the configured chat.
func NotifyStartup() {
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "production"
	}
	SendTelegramMessage(fmt.Sprintf("✅ *Paprika Backend запущен* [%s]\nЭтот чат инициализирован.", env))
}

// StartBotPolling runs a goroutine that polls Telegram for /start commands.
func StartBotPolling() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return
	}
	go func() {
		offset := 0
		for {
			url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?timeout=30&offset=%d", token, offset)
			resp, err := (&http.Client{Timeout: 35 * time.Second}).Get(url)
			if err != nil || resp == nil {
				time.Sleep(5 * time.Second)
				continue
			}
			var result tgUpdatesResponse
			json.NewDecoder(resp.Body).Decode(&result)
			resp.Body.Close()

			for _, u := range result.Result {
				offset = u.UpdateID + 1
				if u.Message != nil && u.Message.Text == "/start" {
					chatID := fmt.Sprintf("%d", u.Message.Chat.ID)
					sendTelegramRaw(token, chatID, "✅ Бот запущен и работает.")
				}
			}
		}
	}()
}
