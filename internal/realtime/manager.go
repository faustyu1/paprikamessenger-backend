package realtime

import (
	"encoding/json"
	"sync"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/logger"
	"paprika-backend/internal/models"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type Manager struct {
	clients map[uint]*websocket.Conn
	lock    sync.RWMutex
}

var GlobalManager = &Manager{
	clients: make(map[uint]*websocket.Conn),
}

func (m *Manager) Register(userID uint, conn *websocket.Conn) {
	m.lock.Lock()
	m.clients[userID] = conn
	m.lock.Unlock()
	
	logger.Log.Info("User connected via WebSocket",
		zap.Uint("user_id", userID))
	
	// Update DB: Online
	go func() {
		database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
			"is_online": true,
			"last_seen": time.Now().Unix(),
		})
	}()
}

func (m *Manager) Unregister(userID uint) {
	m.lock.Lock()
	if conn, ok := m.clients[userID]; ok {
		conn.Close()
		delete(m.clients, userID)
	}
	m.lock.Unlock() // Unlock before DB op to avoid blocking
	
	logger.Log.Info("User disconnected from WebSocket",
		zap.Uint("user_id", userID))

	// Update DB: Offline
	go func() {
		database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
			"is_online": false,
			"last_seen": time.Now().Unix(),
		})
	}()
}

// SendMessage sends a raw byte message to a specific user
func (m *Manager) SendMessage(userID uint, message []byte) error {
	m.lock.RLock()
	conn, ok := m.clients[userID]
	m.lock.RUnlock()

	if !ok {
		return nil // User not connected
	}

	return conn.WriteMessage(websocket.BinaryMessage, message)
}

// SendToUser sends a JSON message to a specific user
func (m *Manager) SendToUser(userID uint, data interface{}) error {
	m.lock.RLock()
	conn, ok := m.clients[userID]
	m.lock.RUnlock()

	if !ok {
		return nil // User not connected
	}

	messageJSON, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return conn.WriteMessage(websocket.TextMessage, messageJSON)
}

// BroadcastToChat sends a message to all members of a chat
func (m *Manager) BroadcastToChat(chatID uint, message models.Message) {
	// Get all chat members
	var members []models.ChatMember
	database.DB.Where("chat_id = ?", chatID).Find(&members)
	
	// Serialize message to JSON
	messageJSON, err := json.Marshal(map[string]interface{}{
		"type":    "new_message",
		"message": message,
	})
	if err != nil {
		logger.Log.Error("Failed to serialize message for broadcast",
			zap.Error(err),
			zap.Uint("chat_id", chatID))
		return
	}
	
	// Send to all online members
	m.lock.RLock()
	defer m.lock.RUnlock()
	
	sentCount := 0
	for _, member := range members {
		if conn, ok := m.clients[member.UserID]; ok {
			if err := conn.WriteMessage(websocket.TextMessage, messageJSON); err != nil {
				logger.Log.Warn("Failed to send message to user",
					zap.Error(err),
					zap.Uint("user_id", member.UserID))
			} else {
				sentCount++
			}
		}
	}
	
	logger.Log.Info("Message broadcasted to chat",
		zap.Uint("chat_id", chatID),
		zap.Int("recipients", sentCount),
		zap.Int("total_members", len(members)))
}

// BroadcastEventToChat sends an arbitrary event payload to all members of a chat
func (m *Manager) BroadcastEventToChat(chatID uint, event map[string]interface{}) {
	var members []models.ChatMember
	database.DB.Where("chat_id = ?", chatID).Find(&members)

	payload, err := json.Marshal(event)
	if err != nil {
		return
	}

	m.lock.RLock()
	defer m.lock.RUnlock()
	for _, member := range members {
		if conn, ok := m.clients[member.UserID]; ok {
			conn.WriteMessage(websocket.TextMessage, payload)
		}
	}
}
