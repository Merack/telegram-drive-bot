package util

import (
	"fmt"
	"strings"
)

// supergroupIDPrefix 是 Telegram 超级群组/频道的 chat_id 前缀
// Bot API 返回的 chat_id 形如 -100<internal_id>, 而 t.me/c/ 链接要用去掉前缀的 internal_id
const supergroupIDPrefix int64 = -1000000000000

// MessageLink 构造一条频道/超级群组消息的 t.me 链接
// 私聊(含与 Bot 的私聊)、普通群组以及无效参数都无法构造消息链接, 返回 ""
// 注意: t.me/c/ 形式的链接只有该频道/群组的成员才能打开, 非成员点开是"消息不存在"
func MessageLink(chatID int64, msgID int) string {
	if msgID <= 0 || chatID > supergroupIDPrefix {
		return ""
	}
	return fmt.Sprintf("https://t.me/c/%d/%d", supergroupIDPrefix-chatID, msgID)
}

// SourceLink 构造"转发来源"消息的链接: 公开频道/群组优先用 @username 形式(任何人可打开),
// 拿不到 username 时回退到 t.me/c/ 形式(仅该频道/群组成员可打开)
// 无法构造(私聊、普通群、无消息 id)时返回 ""
func SourceLink(chatID int64, username string, msgID int) string {
	if msgID <= 0 {
		return ""
	}
	if username = strings.TrimPrefix(strings.TrimSpace(username), "@"); username != "" {
		return fmt.Sprintf("https://t.me/%s/%d", username, msgID)
	}
	return MessageLink(chatID, msgID)
}
