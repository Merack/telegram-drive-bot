package util

import "testing"

func TestSourceLink(t *testing.T) {
	cases := []struct {
		name     string
		chatID   int64
		username string
		msgID    int
		want     string
	}{
		// 公开频道优先用 username 形式, 非成员也能打开
		{"public channel", -1001234567890, "some_channel", 42, "https://t.me/some_channel/42"},
		{"username with at sign", -1001234567890, "@some_channel", 42, "https://t.me/some_channel/42"},
		// 私有频道没有 username, 回退到 t.me/c/ (仅成员可打开)
		{"private channel", -1001234567890, "", 42, "https://t.me/c/1234567890/42"},
		// 没有可还原的消息 id
		{"no msg id", -1001234567890, "some_channel", 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SourceLink(tc.chatID, tc.username, tc.msgID); got != tc.want {
				t.Errorf("SourceLink(%d, %q, %d) = %q; want %q", tc.chatID, tc.username, tc.msgID, got, tc.want)
			}
		})
	}
}

func TestMessageLink(t *testing.T) {
	cases := []struct {
		name   string
		chatID int64
		msgID  int
		want   string
	}{
		{"supergroup", -1001234567890, 42, "https://t.me/c/1234567890/42"},
		{"channel small id", -1001000000001, 1, "https://t.me/c/1000000001/1"},
		// 私聊 / 普通群组没有可用的消息链接形式
		{"private chat", 123456789, 42, ""},
		{"basic group", -123456789, 42, ""},
		// 无效消息 id
		{"zero msg id", -1001234567890, 0, ""},
		{"negative msg id", -1001234567890, -5, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := MessageLink(tc.chatID, tc.msgID); got != tc.want {
				t.Errorf("MessageLink(%d, %d) = %q; want %q", tc.chatID, tc.msgID, got, tc.want)
			}
		})
	}
}
