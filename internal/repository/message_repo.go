package repository

import (
	"errors"

	"tg-drive-bot/internal/model"

	"gorm.io/gorm"
)

// MessageRepo is the GORM-backed implementation of MessageRepository.
type MessageRepo struct {
	db *gorm.DB
}

// NewMessageRepo creates a MessageRepo bound to the given DB or transaction handle.
func NewMessageRepo(db *gorm.DB) *MessageRepo {
	return &MessageRepo{db: db}
}

// Create inserts a new message record.
func (r *MessageRepo) Create(msg *model.Message) error {
	return r.db.Create(msg).Error
}

// DeleteByFileID removes every message row referencing the given file.
func (r *MessageRepo) DeleteByFileID(fileID uint) error {
	return r.db.Where("file_id = ?", fileID).Delete(&model.Message{}).Error
}

// GetSourceLinkByFileID 返回该文件任一非空的转发来源链接(同一文件可能被多次转发, 取最早一条)
// 没有任何可还原来源时返回 ""
func (r *MessageRepo) GetSourceLinkByFileID(fileID uint) (string, error) {
	var msg model.Message
	err := r.db.Select("source_link").
		Where("file_id = ? AND source_link <> ''", fileID).
		Order("id").
		Take(&msg).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return msg.SourceLink, err
}
