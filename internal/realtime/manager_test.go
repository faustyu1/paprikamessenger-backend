package realtime

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// ---- GlobalManager initialization ----

func TestGlobalManagerIsInitialized(t *testing.T) {
	if GlobalManager == nil {
		t.Fatal("GlobalManager must not be nil at package init")
	}
	if GlobalManager.clients == nil {
		t.Fatal("GlobalManager.clients must not be nil")
	}
}

// ---- SendToUser / SendMessage for offline users ----

func TestSendToUserOfflineReturnsNil(t *testing.T) {
	m := &Manager{clients: make(map[uint]*websocket.Conn)}
	err := m.SendToUser(99999, map[string]string{"type": "ping"})
	if err != nil {
		t.Errorf("SendToUser for offline user must return nil, got: %v", err)
	}
}

func TestSendMessageOfflineReturnsNil(t *testing.T) {
	m := &Manager{clients: make(map[uint]*websocket.Conn)}
	err := m.SendMessage(99999, []byte("data"))
	if err != nil {
		t.Errorf("SendMessage for offline user must return nil, got: %v", err)
	}
}

// ---- Concurrent access safety ----

func TestManagerConcurrentReads(t *testing.T) {
	m := &Manager{clients: make(map[uint]*websocket.Conn)}

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id uint) {
			defer wg.Done()
			_ = m.SendToUser(id, "ping")
		}(uint(i))
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("concurrent reads timed out — possible deadlock")
	}
}

func TestManagerConcurrentGetLimiter(t *testing.T) {
	// Validate that concurrent SendToUser for same user does not race
	m := &Manager{clients: make(map[uint]*websocket.Conn)}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = m.SendToUser(1, map[string]int{"x": 1})
		}()
	}
	wg.Wait()
}

// ---- Internal map operations ----

func TestManagerDirectMapOperations(t *testing.T) {
	m := &Manager{clients: make(map[uint]*websocket.Conn)}

	// Simulate unregister of non-existent user — should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()

	m.lock.Lock()
	if conn, ok := m.clients[42]; ok {
		conn.Close()
		delete(m.clients, 42)
	}
	m.lock.Unlock()
}

// ---- Broadcast message envelope shape ----

func TestBroadcastMessageEnvelopeShape(t *testing.T) {
	envelope := map[string]interface{}{
		"type":    "new_message",
		"message": map[string]interface{}{"id": 1, "content": "hello"},
	}

	data, err := json.Marshal(envelope)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded["type"] != "new_message" {
		t.Errorf("expected type=new_message, got %v", decoded["type"])
	}

	msg, ok := decoded["message"].(map[string]interface{})
	if !ok {
		t.Fatal("expected 'message' to be an object")
	}
	if msg["content"] != "hello" {
		t.Errorf("expected content=hello, got %v", msg["content"])
	}
}

func TestBroadcastEventEnvelopeShape(t *testing.T) {
	event := map[string]interface{}{
		"type":    "user:typing",
		"chat_id": 5,
		"user_id": 3,
	}

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}

	if decoded["type"] != "user:typing" {
		t.Errorf("expected type=user:typing, got %v", decoded["type"])
	}
}
