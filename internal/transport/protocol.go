package transport

// MessageType defines the type of message being sent
type MessageType int

const (
	MsgTypeHandshake MessageType = iota
	MsgTypeText
	MsgTypeMedia
)

// EncryptedPacket represents the wire format of a message
type EncryptedPacket struct {
	AuthKeyID uint64 `json:"auth_key_id"` // ID of the shared key session
	MessageID uint64 `json:"msg_id"`      // Unique Message ID
	Data      []byte `json:"data"`        // Encrypted payload
}

// Payload represents the decrypted content
type Payload struct {
	Type      MessageType `json:"type"`
	SenderID  uint        `json:"sender_id"`
	Content   string      `json:"content"`          // Text content or metadata
	MediaURL  string      `json:"media_url,omitempty"`
	Timestamp int64       `json:"timestamp"`
}
