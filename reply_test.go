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
		parseMode           models.ParseMode
		want, absent        []string
	}{
		{"private media", "message", dm + `,"photo":[]`, 4567890123, 0, models.ParseModeHTML, []string{"Chat ID: <code>4567890123</code>", "User ID: <code>4567890123</code>", "Zoë Lee", "@zoelee"}, []string{"Forward origin", "<code>@zoelee</code>", "<code>Chat ID:"}},
		{"private help", "message", dm + `,"text":"/help"`, 4567890123, 0, "", []string{"/id", "User ID", "Chat ID", "/id@tginfoBot", "Group ID"}, []string{"4567890123", "<code>"}},
		{"group help", "message", `"chat":{"id":-32,"type":"group"},"text":"/help"`, -32, 0, "", []string{"/id@tginfoBot", "Group ID"}, []string{"User ID", "<code>"}},
		{"topic help", "message", group + `,"text":"/help@TgInfoBot","is_topic_message":true,"message_thread_id":21`, -1001234567890, 21, "", []string{"/id@tginfoBot", "Group ID", "Topic ID"}, []string{"<code>"}},
		{"help for another bot", "message", group + `,"text":"/help@anotherbot"`, 0, 0, "", nil, nil},
		{"forwarded user", "message", dm + `,"forward_origin":{"type":"user","sender_user":{"id":88,"first_name":"Morgan"}}`, 4567890123, 0, models.ParseModeHTML, []string{"Forward origin\nUser ID: <code>88</code>\nName: Morgan", "Current sender"}, []string{"Group ID", "Topic ID", "Morgan\n@"}},
		{"hidden user", "message", dm + `,"forward_origin":{"type":"hidden_user","sender_user_name":"Jordan"}`, 4567890123, 0, models.ParseModeHTML, []string{"Jordan", "Telegram did not provide a User ID."}, []string{"<code>Telegram did not provide"}},
		{"forwarded chat", "message", dm + `,"forward_origin":{"type":"chat","sender_chat":{"type":"supergroup","id":-55}}`, 4567890123, 0, models.ParseModeHTML, []string{"Forward origin\nGroup ID: <code>-55</code>"}, nil},
		{"forwarded channel", "message", dm + `,"forward_origin":{"type":"channel","chat":{"type":"channel","id":-42},"message_id":77}`, 4567890123, 0, models.ParseModeHTML, []string{"Channel ID: <code>-42</code>", "Message ID: <code>77</code>"}, nil},
		{"topic reply", "message", group + `,"text":"/id@TgInfoBot","is_topic_message":true,"message_thread_id":21,"from":{"id":33},"reply_to_message":{"from":{"id":44,"first_name":"Alex"},"message_thread_id":99,"forward_origin":{"type":"hidden_user","sender_user_name":"Morgan"}}`, -1001234567890, 21, models.ParseModeHTML, []string{"Group ID: <code>-1001234567890</code>", "Book Club", "Topic ID: <code>21</code>", "User ID: <code>44</code>", "Morgan"}, []string{"User ID: <code>33</code>", "Topic ID: <code>99</code>", "<code>Group ID:"}},
		{"missing topic id", "message", group + `,"text":"/id","is_topic_message":true`, -1001234567890, 0, models.ParseModeHTML, []string{"Group ID: <code>-1001234567890</code>", "Telegram did not provide a Topic ID."}, []string{"<code>Telegram did not provide"}},
		{"anonymous sender", "message", group + `,"text":"/id","message_thread_id":72,"from":{"id":12},"sender_chat":{"id":-36,"type":"group"}`, -1001234567890, 0, models.ParseModeHTML, []string{"Current sender\nGroup ID: <code>-36</code>"}, []string{"User ID", "Topic ID"}},
		{"channel command", "channel_post", `"chat":{"type":"channel","id":-51,"title":"Announcements"},"text":"/id"`, -51, 0, models.ParseModeHTML, []string{"Channel ID: <code>-51</code>", "Announcements"}, []string{"User ID"}},
		{"html escaping in group reply", "message", `"chat":{"id":-1001234567890,"type":"supergroup","title":"Dev <C++> & \"Go\" 'Bot'"},"text":"/id@TgInfoBot","from":{"id":33},"reply_to_message":{"from":{"id":44,"first_name":"A <B>","last_name":"& \"C's\"","username":"user_1"},"forward_origin":{"type":"hidden_user","sender_user_name":"Hidden <X> & \"Y's\""}}`, -1001234567890, 0, models.ParseModeHTML, []string{"Group ID: <code>-1001234567890</code>", "Name: Dev &lt;C++&gt; &amp; &#34;Go&#34; &#39;Bot&#39;", "User ID: <code>44</code>", "Name: A &lt;B&gt; &amp; &#34;C&#39;s&#34;", "@user_1", "Name: Hidden &lt;X&gt; &amp; &#34;Y&#39;s&#34;"}, []string{"<C++>", "<B>", "<X>", "<code>@user_1</code>"}},
		{"html escaping in forwarded channel", "message", dm + `,"forward_origin":{"type":"channel","chat":{"type":"channel","id":-42,"title":"News <24/7> & \"Updates\""},"message_id":77}`, 4567890123, 0, models.ParseModeHTML, []string{"Channel ID: <code>-42</code>", "Name: News &lt;24/7&gt; &amp; &#34;Updates&#34;", "Message ID: <code>77</code>"}, []string{"<24/7>"}},
		{"group chatter", "message", group + `,"text":"hello"`, 0, 0, "", nil, nil},
		{"other bot", "message", group + `,"text":"/id@anotherbot"`, 0, 0, "", nil, nil},
		{"channel chatter", "channel_post", `"chat":{"type":"channel","id":-51},"text":"/idea"`, 0, 0, "", nil, nil},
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
			if reply.ParseMode != tc.parseMode {
				t.Errorf("parse mode = %q, want %q", reply.ParseMode, tc.parseMode)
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
