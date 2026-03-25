package transport

import (
	"encoding/json"
	"testing"
)

// ---- MessageType constants ----

func TestMessageTypeValues(t *testing.T) {
	if MsgTypeHandshake != 0 {
		t.Errorf("MsgTypeHandshake should be 0, got %d", MsgTypeHandshake)
	}
	if MsgTypeText != 1 {
		t.Errorf("MsgTypeText should be 1, got %d", MsgTypeText)
	}
	if MsgTypeMedia != 2 {
		t.Errorf("MsgTypeMedia should be 2, got %d", MsgTypeMedia)
	}
}

func TestMessageTypeDistinct(t *testing.T) {
	types := []MessageType{MsgTypeHandshake, MsgTypeText, MsgTypeMedia}
	seen := make(map[MessageType]bool)
	for _, mt := range types {
		if seen[mt] {
			t.Errorf("duplicate MessageType value: %d", mt)
		}
		seen[mt] = true
	}
}

// ---- EncryptedPacket JSON round-trip ----

func TestEncryptedPacketMarshal(t *testing.T) {
	pkt := EncryptedPacket{
		AuthKeyID: 12345,
		MessageID: 67890,
		Data:      []byte("encrypted-data"),
	}

	data, err := json.Marshal(pkt)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded EncryptedPacket
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.AuthKeyID != pkt.AuthKeyID {
		t.Errorf("AuthKeyID: got %d, want %d", decoded.AuthKeyID, pkt.AuthKeyID)
	}
	if decoded.MessageID != pkt.MessageID {
		t.Errorf("MessageID: got %d, want %d", decoded.MessageID, pkt.MessageID)
	}
	if string(decoded.Data) != string(pkt.Data) {
		t.Errorf("Data: got %q, want %q", decoded.Data, pkt.Data)
	}
}

func TestEncryptedPacketEmptyData(t *testing.T) {
	pkt := EncryptedPacket{AuthKeyID: 1, MessageID: 2, Data: []byte{}}
	data, err := json.Marshal(pkt)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded EncryptedPacket
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.AuthKeyID != 1 || decoded.MessageID != 2 {
		t.Error("fields mismatch on empty Data round-trip")
	}
}

// ---- Payload JSON round-trip ----

func TestPayloadMarshal(t *testing.T) {
	p := Payload{
		Type:      MsgTypeText,
		SenderID:  42,
		Content:   "Hello!",
		MediaURL:  "https://example.com/img.jpg",
		Timestamp: 1700000000,
	}

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded Payload
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.Type != MsgTypeText {
		t.Errorf("Type: got %d, want %d", decoded.Type, MsgTypeText)
	}
	if decoded.SenderID != 42 {
		t.Errorf("SenderID: got %d, want 42", decoded.SenderID)
	}
	if decoded.Content != "Hello!" {
		t.Errorf("Content: got %q, want Hello!", decoded.Content)
	}
	if decoded.MediaURL != "https://example.com/img.jpg" {
		t.Errorf("MediaURL: got %q", decoded.MediaURL)
	}
	if decoded.Timestamp != 1700000000 {
		t.Errorf("Timestamp: got %d", decoded.Timestamp)
	}
}

func TestPayloadMediaURLOmittedWhenEmpty(t *testing.T) {
	p := Payload{Type: MsgTypeText, SenderID: 1, Content: "hi"}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}

	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	if _, exists := raw["media_url"]; exists {
		t.Error("media_url should be omitted when empty (omitempty tag)")
	}
}

func TestPayloadHandshakeType(t *testing.T) {
	p := Payload{Type: MsgTypeHandshake, SenderID: 0}
	data, _ := json.Marshal(p)
	var decoded Payload
	json.Unmarshal(data, &decoded)
	if decoded.Type != MsgTypeHandshake {
		t.Errorf("expected MsgTypeHandshake, got %d", decoded.Type)
	}
}
