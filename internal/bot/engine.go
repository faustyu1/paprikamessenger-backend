package bot

import (
	"log"
	"strings"
	"sync"
)

// Update represents an incoming event for the bot
type Update struct {
	UpdateID int    `json:"update_id"`
	Message  *Message `json:"message,omitempty"`
}

type Message struct {
	ChatID int    `json:"chat_id"`
	Text   string `json:"text"`
	FromID int    `json:"from_id"`
}

// BotEngine handles the logic for dispatching updates to bots
type BotEngine struct {
	// In-memory registry of active webhooks or long-poll sessions
	activeBots map[string]bool 
	mu         sync.RWMutex
}

var Engine = &BotEngine{
	activeBots: make(map[string]bool),
}

func (e *BotEngine) ProcessMessage(botToken string, msg Message) {
	// 1. Check if it's a command
	if strings.HasPrefix(msg.Text, "/") {
		e.handleCommand(botToken, msg)
	} else {
		// 2. Default handler logic
		log.Printf("Bot %s received message: %s", botToken, msg.Text)
	}
}

func (e *BotEngine) handleCommand(botToken string, msg Message) {
	parts := strings.Fields(msg.Text)
	if len(parts) == 0 {
		return
	}
	command := parts[0]
	
	switch command {
	case "/start":
		log.Printf("Bot %s started by user %d", botToken, msg.FromID)
		// TODO: Send welcome message back via SendMessage API
	case "/help":
		log.Printf("Bot %s help requested", botToken)
	default:
		log.Printf("Unknown command for bot %s: %s", botToken, command)
	}
}
