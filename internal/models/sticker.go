package models

type StickerPack struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	CreatorID  uint   `json:"creator_id"`
	IsOfficial bool   `json:"is_official"`
	CreatedAt  int64  `json:"created_at"`
	
	Stickers []Sticker `gorm:"foreignKey:PackID" json:"stickers,omitempty"`
}

type Sticker struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	PackID    uint   `json:"pack_id"`
	FileURL   string `json:"file_url"`
	Emoji     string `json:"emoji"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	FileSize  int    `json:"file_size"`
	CreatedAt int64  `json:"created_at"`
}
