package models

type Poll struct {
	ID         uint         `gorm:"primaryKey" json:"id"`
	MessageID  uint         `json:"message_id" gorm:"uniqueIndex"`
	Question   string       `json:"question"`
	IsMultiple bool         `json:"is_multiple"`
	IsClosed   bool         `json:"is_closed"`
	Options    []PollOption `gorm:"foreignKey:PollID" json:"options"`
}

type PollOption struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	PollID      uint   `json:"poll_id"`
	Text        string `json:"text"`
	VotesCount  int64  `json:"votes_count"`
	IsVotedByMe bool   `json:"is_voted_by_me" gorm:"-"`
}

type PollVote struct {
	PollID   uint `gorm:"primaryKey" json:"poll_id"`
	OptionID uint `gorm:"primaryKey" json:"option_id"`
	UserID   uint `gorm:"primaryKey" json:"user_id"`
}
