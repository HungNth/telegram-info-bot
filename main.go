package main

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"
)

//go:embed VERSION
var version string

func loadToken() (string, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("could not load .env: check its syntax and read permissions")
	}
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		return "", errors.New("TELEGRAM_BOT_TOKEN is missing")
	}
	return token, nil
}

func main() {
	showVersion := flag.Bool("version", false, "print the bot version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(strings.TrimSpace(version))
		return
	}

	token, err := loadToken()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var username string
	b, err := bot.New(token, bot.WithSkipGetMe(),
		bot.WithAllowedUpdates(bot.AllowedUpdates{"message", "channel_post"}),
		bot.WithErrorsHandler(func(err error) {
			if errors.Is(err, bot.ErrorConflict) {
				log.Print("polling conflict (409): check for an active webhook or another process using the same token")
				return
			}
			log.Print("could not receive an update from Telegram")
		}),
		bot.WithDefaultHandler(func(ctx context.Context, b *bot.Bot, update *models.Update) {
			reply := replyFor(update, username)
			if reply != nil {
				if _, err := b.SendMessage(ctx, reply); err != nil && ctx.Err() == nil {
					log.Print("could not send reply: check the connection and the bot's permissions in this chat")
				}
			}
		}),
	)
	if err != nil {
		log.Fatal("could not initialize the Telegram bot")
	}
	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	me, err := b.GetMe(initCtx)
	cancel()
	if err != nil {
		log.Fatal("getMe failed: check TELEGRAM_BOT_TOKEN and the connection to Telegram")
	}
	username = me.Username
	menuCtx, cancelMenu := context.WithTimeout(ctx, 10*time.Second)
	registered, err := b.SetMyCommands(menuCtx, &bot.SetMyCommandsParams{
		Commands: []models.BotCommand{
			{Command: "id", Description: "Show IDs for this chat and topic"},
			{Command: "help", Description: "Show how to use the bot in this chat"},
		},
	})
	cancelMenu()
	if err != nil || !registered {
		log.Print("could not register the command menu with Telegram. You can still type /id and /help")
	}
	log.Print("listening for Telegram updates via long polling")
	b.Start(ctx)
}
