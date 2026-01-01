package realtime

import (
	"log"
	"sync"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/gorilla/websocket"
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
	log.Printf("User %d connected", userID)
	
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
	log.Printf("User %d disconnected", userID)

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
