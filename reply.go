package main

import (
	"fmt"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func commandForBot(text, username string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return ""
	}
	command, target, addressed := strings.Cut(fields[0], "@")
	if addressed && (target == "" || !strings.EqualFold(target, username)) {
		return ""
	}
	return command
}

func replyFor(update *models.Update, username string) *bot.SendMessageParams {
	msg := update.Message
	if msg == nil {
		msg = update.ChannelPost
	}
	if msg == nil {
		return nil
	}
	command := commandForBot(msg.Text, username)
	reply := &bot.SendMessageParams{ChatID: msg.Chat.ID}
	if msg.IsTopicMessage {
		reply.MessageThreadID = msg.MessageThreadID
	}
	if command == "/help" {
		switch msg.Chat.Type {
		case models.ChatTypePrivate:
			reply.Text = "Send /id or any message to see your User ID and the Chat ID of this conversation.\nIn a group, send /id@" + username + " to see the Group ID. Send it inside a topic to see the Topic ID as well."
		case models.ChatTypeGroup, models.ChatTypeSupergroup:
			reply.Text = "Send /id@" + username + " to see the Group ID. Send it inside a topic to see the Topic ID as well."
		default:
			return nil
		}
		return reply
	}
	if msg.Chat.Type != models.ChatTypePrivate && command != "/id" {
		return nil
	}
	subject := msg
	if command == "/id" && msg.ReplyToMessage != nil {
		subject = msg.ReplyToMessage
	}

	var text strings.Builder
	fmt.Fprintf(&text, "Current chat (%s)\n%s", msg.Chat.Type, chatInfo(msg.Chat))
	if msg.IsTopicMessage {
		if msg.MessageThreadID == 0 {
			text.WriteString("\nTelegram did not provide a Topic ID.")
		} else {
			fmt.Fprintf(&text, "\nTopic ID: %d", msg.MessageThreadID)
		}
	}
	switch {
	case subject.SenderChat != nil:
		fmt.Fprintf(&text, "\n\nCurrent sender\n%s", chatInfo(*subject.SenderChat))
	case subject.From != nil:
		fmt.Fprintf(&text, "\n\nCurrent sender\n%s", userInfo(*subject.From))
	}
	if origin := subject.ForwardOrigin; origin != nil {
		switch {
		case origin.MessageOriginUser != nil:
			fmt.Fprintf(&text, "\n\nForward origin\n%s", userInfo(origin.MessageOriginUser.SenderUser))
		case origin.MessageOriginHiddenUser != nil:
			fmt.Fprintf(&text, "\n\nForward origin\nName: %s\nTelegram did not provide a User ID.", origin.MessageOriginHiddenUser.SenderUserName)
		case origin.MessageOriginChat != nil:
			fmt.Fprintf(&text, "\n\nForward origin\n%s", chatInfo(origin.MessageOriginChat.SenderChat))
		case origin.MessageOriginChannel != nil:
			post := origin.MessageOriginChannel
			fmt.Fprintf(&text, "\n\nForward origin\n%s\nMessage ID: %d", chatInfo(post.Chat), post.MessageID)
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
		info += "\nName: " + chat.Title
	}
	return info
}

func userInfo(user models.User) string {
	name := strings.TrimSpace(user.FirstName + " " + user.LastName)
	info := fmt.Sprintf("User ID: %d\nName: %s", user.ID, name)
	if user.Username != "" {
		info += "\n@" + user.Username
	}
	return info
}
