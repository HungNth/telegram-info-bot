package main

import (
	"fmt"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func isIDCommand(text, username string) bool {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return false
	}
	command, target, addressed := strings.Cut(fields[0], "@")
	return command == "/id" && (!addressed || target != "" && strings.EqualFold(target, username))
}

func replyFor(update *models.Update, username string) *bot.SendMessageParams {
	msg := update.Message
	if msg == nil {
		msg = update.ChannelPost
	}
	if msg == nil {
		return nil
	}
	command := isIDCommand(msg.Text, username)
	if msg.Chat.Type != models.ChatTypePrivate && !command {
		return nil
	}
	subject := msg
	if command && msg.ReplyToMessage != nil {
		subject = msg.ReplyToMessage
	}

	var text strings.Builder
	fmt.Fprintf(&text, "Chat hiện tại (%s)\n%s", msg.Chat.Type, chatInfo(msg.Chat))
	reply := &bot.SendMessageParams{ChatID: msg.Chat.ID}
	if msg.IsTopicMessage {
		reply.MessageThreadID = msg.MessageThreadID
		if msg.MessageThreadID == 0 {
			text.WriteString("\nTelegram chưa gửi Topic ID.")
		} else {
			fmt.Fprintf(&text, "\nTopic ID: %d", msg.MessageThreadID)
		}
	}
	switch {
	case subject.SenderChat != nil:
		fmt.Fprintf(&text, "\n\nNgười gửi hiện tại\n%s", chatInfo(*subject.SenderChat))
	case subject.From != nil:
		fmt.Fprintf(&text, "\n\nNgười gửi hiện tại\n%s", userInfo(*subject.From))
	}
	if origin := subject.ForwardOrigin; origin != nil {
		switch {
		case origin.MessageOriginUser != nil:
			fmt.Fprintf(&text, "\n\nNguồn chuyển tiếp\n%s", userInfo(origin.MessageOriginUser.SenderUser))
		case origin.MessageOriginHiddenUser != nil:
			fmt.Fprintf(&text, "\n\nNguồn chuyển tiếp\nTên: %s\nTelegram không cung cấp User ID.", origin.MessageOriginHiddenUser.SenderUserName)
		case origin.MessageOriginChat != nil:
			fmt.Fprintf(&text, "\n\nNguồn chuyển tiếp\n%s", chatInfo(origin.MessageOriginChat.SenderChat))
		case origin.MessageOriginChannel != nil:
			post := origin.MessageOriginChannel
			fmt.Fprintf(&text, "\n\nNguồn chuyển tiếp\n%s\nMessage ID: %d", chatInfo(post.Chat), post.MessageID)
		}
	}
	reply.Text = text.String()
	return reply
}

func chatInfo(chat models.Chat) string {
	label := "Chat ID"
	switch chat.Type {
	case models.ChatTypeGroup, models.ChatTypeSupergroup:
		label = "Group ID"
	case models.ChatTypeChannel:
		label = "Channel ID"
	}
	info := fmt.Sprintf("%s: %d", label, chat.ID)
	if chat.Title != "" {
		info += "\nTên: " + chat.Title
	}
	return info
}

func userInfo(user models.User) string {
	name := strings.TrimSpace(user.FirstName + " " + user.LastName)
	info := fmt.Sprintf("User ID: %d\nTên: %s", user.ID, name)
	if user.Username != "" {
		info += "\n@" + user.Username
	}
	return info
}
