package models

type BotCommand struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	BotID       uint   `json:"bot_id"`
	Command     string `json:"command"`
	Description string `json:"description"`
	HandlerURL  string `json:"handler_url"`
	CreatedAt   int64  `json:"created_at"`
}
