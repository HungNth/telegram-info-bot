package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-telegram/bot/models"
)

func TestReplies(t *testing.T) {
	const dm = `"chat":{"id":4567890123,"type":"private"},"from":{"id":4567890123,"first_name":"Zoë","last_name":"Lee","username":"zoelee"}`
	const group = `"chat":{"id":-1001234567890,"type":"supergroup","title":"Book Club"}`
	for _, tc := range []struct {
		name, event, fields string
		chat                int64
		thread              int
		want, absent        []string
	}{
		{"private media", "message", dm + `,"photo":[]`, 4567890123, 0, []string{"Chat ID: 4567890123", "User ID: 4567890123", "Zoë Lee", "@zoelee"}, []string{"Forward origin"}},
		{"private help", "message", dm + `,"text":"/help"`, 4567890123, 0, []string{"/id", "User ID", "Chat ID", "/id@tginfoBot", "Group ID"}, []string{"4567890123"}},
		{"group help", "message", `"chat":{"id":-32,"type":"group"},"text":"/help"`, -32, 0, []string{"/id@tginfoBot", "Group ID"}, []string{"User ID"}},
		{"topic help", "message", group + `,"text":"/help@TgInfoBot","is_topic_message":true,"message_thread_id":21`, -1001234567890, 21, []string{"/id@tginfoBot", "Group ID", "Topic ID"}, nil},
		{"help for another bot", "message", group + `,"text":"/help@anotherbot"`, 0, 0, nil, nil},
		{"forwarded user", "message", dm + `,"forward_origin":{"type":"user","sender_user":{"id":88,"first_name":"Morgan"}}`, 4567890123, 0, []string{"Forward origin\nUser ID: 88\nName: Morgan", "Current sender"}, []string{"Group ID", "Topic ID", "Morgan\n@"}},
		{"hidden user", "message", dm + `,"forward_origin":{"type":"hidden_user","sender_user_name":"Jordan"}`, 4567890123, 0, []string{"Jordan", "Telegram did not provide a User ID."}, nil},
		{"forwarded chat", "message", dm + `,"forward_origin":{"type":"chat","sender_chat":{"type":"supergroup","id":-55}}`, 4567890123, 0, []string{"Forward origin\nGroup ID: -55"}, nil},
		{"forwarded channel", "message", dm + `,"forward_origin":{"type":"channel","chat":{"type":"channel","id":-42},"message_id":77}`, 4567890123, 0, []string{"Channel ID: -42", "Message ID: 77"}, nil},
		{"topic reply", "message", group + `,"text":"/id@TgInfoBot","is_topic_message":true,"message_thread_id":21,"from":{"id":33},"reply_to_message":{"from":{"id":44,"first_name":"Alex"},"message_thread_id":99,"forward_origin":{"type":"hidden_user","sender_user_name":"Morgan"}}`, -1001234567890, 21, []string{"Group ID: -1001234567890", "Book Club", "Topic ID: 21", "User ID: 44", "Morgan"}, []string{"User ID: 33", "Topic ID: 99"}},
		{"missing topic id", "message", group + `,"text":"/id","is_topic_message":true`, -1001234567890, 0, []string{"Telegram did not provide a Topic ID."}, nil},
		{"anonymous sender", "message", group + `,"text":"/id","message_thread_id":72,"from":{"id":12},"sender_chat":{"id":-36,"type":"group"}`, -1001234567890, 0, []string{"Current sender\nGroup ID: -36"}, []string{"User ID", "Topic ID"}},
		{"channel command", "channel_post", `"chat":{"type":"channel","id":-51,"title":"Announcements"},"text":"/id"`, -51, 0, []string{"Channel ID: -51", "Announcements"}, []string{"User ID"}},
		{"group chatter", "message", group + `,"text":"hello"`, 0, 0, nil, nil},
		{"other bot", "message", group + `,"text":"/id@anotherbot"`, 0, 0, nil, nil},
		{"channel chatter", "channel_post", `"chat":{"type":"channel","id":-51},"text":"/idea"`, 0, 0, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var update models.Update
			if err := json.Unmarshal([]byte(`{"`+tc.event+`":{`+tc.fields+`}}`), &update); err != nil {
				t.Fatal(err)
			}
			reply := replyFor(&update, "tginfoBot")
			if tc.chat == 0 {
				if reply != nil {
					t.Fatalf("unexpected reply: %+v", reply)
				}
				return
			}
			if reply == nil || reply.ChatID != tc.chat || reply.MessageThreadID != tc.thread {
				t.Fatalf("wrong destination: %+v", reply)
			}
			for _, s := range tc.want {
				if !strings.Contains(reply.Text, s) {
					t.Errorf("missing %q in %q", s, reply.Text)
				}
			}
			for _, s := range tc.absent {
				if strings.Contains(reply.Text, s) {
					t.Errorf("unexpected %q in %q", s, reply.Text)
				}
			}
		})
	}
}
