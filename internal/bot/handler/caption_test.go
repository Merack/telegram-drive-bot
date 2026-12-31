package handler

import (
	"strings"
	"testing"
	"time"

	"tg-drive-bot/internal/bot/msg"
	"tg-drive-bot/internal/model"
)

// 有副本时 caption 应带上存储频道原消息链接; direct 模式(无副本)不应出现来源行
func TestBuildFileCaptionSourceLink(t *testing.T) {
	cat := msg.For(msg.LangZh)
	file := &model.File{FileType: "document", FileName: "a.pdf", FileSize: 2048, CreatedAt: time.Unix(0, 0)}
	const link = "https://t.me/c/1234567890/42"

	got := buildFileCaption(cat, msg.LangZh, file, link)
	if !strings.Contains(got, "🔗 "+link) {
		t.Errorf("caption missing source link: %q", got)
	}

	if plain := buildFileCaption(cat, msg.LangZh, file, ""); strings.Contains(plain, "🔗") {
		t.Errorf("caption should not contain a source line without copies: %q", plain)
	}
}
