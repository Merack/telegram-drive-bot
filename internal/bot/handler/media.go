package handler

import (
	"fmt"
	"log/slog"

	"tg-drive-bot/internal/bot/msg"
	"tg-drive-bot/internal/service"
	"tg-drive-bot/internal/storage"
	"tg-drive-bot/internal/util"

	tele "gopkg.in/telebot.v4"
)

// MediaHandler handles all media file reception.
type MediaHandler struct {
	fileService *service.FileService
	storage     storage.Storage
}

// NewMediaHandler creates a new MediaHandler.
func NewMediaHandler(fileService *service.FileService, store storage.Storage) *MediaHandler {
	return &MediaHandler{
		fileService: fileService,
		storage:     store,
	}
}

// OnMediaReceived is the unified handler for all media types.
func (h *MediaHandler) OnMediaReceived(c tele.Context) error {
	cat := Cat(c)
	lang := Lang(c)
	msgIn := c.Message()
	user, ok := RequireUser(c)
	if !ok {
		return nil
	}

	// Extract file info from message
	fileInfo := extractFileInfo(msgIn)
	if fileInfo == nil {
		return nil // Not a supported media type
	}

	// Set caption from message
	fileInfo.Caption = msgIn.Caption

	msgInfo := &service.MessageInfo{
		MessageID:    msgIn.ID,
		ChatID:       msgIn.Chat.ID,
		FromUserID:   msgIn.Sender.ID,
		FromUsername: msgIn.Sender.Username,
		Caption:      msgIn.Caption,
		MediaGroupID: msgIn.AlbumID,
		ForwardFrom:  extractForwardInfo(msgIn),
		SourceLink:   extractSourceLink(msgIn),
	}

	result, err := h.fileService.SaveFile(user.ID, fileInfo, msgInfo, c.Bot(), msgIn, h.storage)
	if err != nil {
		slog.Error("save file failed", "error", err, "user_id", user.ID, "file_unique_id", fileInfo.FileUniqueID)
		return c.Send(cat.FileSaveFailed)
	}

	if result.Status == "duplicate" {
		return c.Send(cat.FileAlreadyExists)
	}

	// Send confirmation
	return c.Send(formatSaveConfirmation(cat, lang, fileInfo))
}

// extractForwardInfo extracts forwarding source information from a message.
func extractForwardInfo(m *tele.Message) string {
	if m.OriginalSender != nil {
		return fmt.Sprintf("user:%d:%s", m.OriginalSender.ID, m.OriginalSender.Username)
	}
	if m.OriginalChat != nil {
		return fmt.Sprintf("chat:%d:%s", m.OriginalChat.ID, m.OriginalChat.Title)
	}
	return ""
}

// extractSourceLink 尝试还原转发来源原消息的可点击链接
// 只有"从频道转发"才同时带有来源 chat 与 message_id:
//   - 从群组/私聊转发: Telegram 不给来源消息 id, 无法还原
//   - 原作者隐藏了主页 / 匿名管理员: 同样拿不到
//
// 公开频道得到 t.me/<username>/<msg> 形式(任何人可打开); 私有频道得到
// t.me/c/<id>/<msg> 形式, 只有该频道成员能打开
func extractSourceLink(m *tele.Message) string {
	if o := m.Origin; o != nil && o.Chat != nil {
		return util.SourceLink(o.Chat.ID, o.Chat.Username, o.MessageID)
	}
	// 兼容 Bot API 7.0 之前的旧字段: 频道转发才带 forward_from_message_id
	if m.OriginalChat != nil {
		return util.SourceLink(m.OriginalChat.ID, m.OriginalChat.Username, m.OriginalMessageID)
	}
	return ""
}

// formatSaveConfirmation formats the confirmation message after saving a file.
func formatSaveConfirmation(cat *msg.Catalog, lang string, info *service.FileInfo) string {
	icon := util.FileTypeIcon(info.FileType)
	typeName := util.FileTypeName(lang, info.FileType)
	size := util.FormatFileSize(info.FileSize)

	if info.FileName != "" {
		return fmt.Sprintf(cat.SavedWithName, info.FileName, icon, typeName, size)
	}
	return fmt.Sprintf(cat.SavedTypeOnly, icon, typeName, size)
}
