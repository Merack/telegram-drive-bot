package handler

import (
	"testing"

	tele "gopkg.in/telebot.v4"
)

// 只有"从频道转发"能还原来源链接; 群组/私聊转发、未转发都应返回 ""
func TestExtractSourceLink(t *testing.T) {
	cases := []struct {
		name string
		msg  *tele.Message
		want string
	}{
		{
			name: "public channel origin",
			msg: &tele.Message{Origin: &tele.MessageOrigin{
				Type: "channel", Chat: &tele.Chat{ID: -1001234567890, Username: "some_channel"}, MessageID: 42,
			}},
			want: "https://t.me/some_channel/42",
		},
		{
			name: "private channel origin falls back to t.me/c",
			msg: &tele.Message{Origin: &tele.MessageOrigin{
				Type: "channel", Chat: &tele.Chat{ID: -1001234567890}, MessageID: 42,
			}},
			want: "https://t.me/c/1234567890/42",
		},
		{
			// Bot API 7.0 之前的老字段
			name: "legacy channel fields",
			msg: &tele.Message{
				OriginalChat: &tele.Chat{ID: -1001234567890, Username: "old_channel"}, OriginalMessageID: 7,
			},
			want: "https://t.me/old_channel/7",
		},
		{
			// 匿名群管理员发言: 有 sender_chat 但没有 message_id
			name: "group origin without message id",
			msg: &tele.Message{Origin: &tele.MessageOrigin{
				Type: "chat", SenderChat: &tele.Chat{ID: -1001234567890},
			}},
			want: "",
		},
		{
			name: "forwarded from private user",
			msg:  &tele.Message{Origin: &tele.MessageOrigin{Type: "user", Sender: &tele.User{ID: 1}}},
			want: "",
		},
		{name: "not forwarded", msg: &tele.Message{}, want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractSourceLink(tc.msg); got != tc.want {
				t.Errorf("extractSourceLink() = %q; want %q", got, tc.want)
			}
		})
	}
}
