package model

import "time"

// Message records the context of each file submission.
// The same file may be sent multiple times (e.g. forwarded); each occurrence is a separate Message.
type Message struct {
	ID           uint   `gorm:"primaryKey"`
	FileID       uint   `gorm:"not null;index"`
	MessageID    int    `gorm:"not null"`
	ChatID       int64  `gorm:"not null"`
	FromUserID   int64  `gorm:"not null"`
	FromUsername string `gorm:"size:255"`
	Caption      string `gorm:"type:text"`
	MediaGroupID string `gorm:"size:255"`
	ForwardFrom  string `gorm:"type:text"`
	// SourceLink 转发来源原消息的可点击链接; 仅"从频道转发"可还原, 直接上传/从群组或私聊转发时为空
	SourceLink string    `gorm:"size:512"`
	ReceivedAt time.Time `gorm:"not null"`
}
