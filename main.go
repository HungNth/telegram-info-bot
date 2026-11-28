package main

import (
	"context"
	"errors"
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

func loadToken() (string, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("không đọc được .env, kiểm tra cú pháp và quyền đọc")
	}
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		return "", errors.New("thiếu TELEGRAM_BOT_TOKEN")
	}
	return token, nil
}

func main() {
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
				log.Print("xung đột polling (409), kiểm tra webhook hoặc tiến trình khác dùng cùng token")
				return
			}
			log.Print("lỗi nhận update từ Telegram")
		}),
		bot.WithDefaultHandler(func(ctx context.Context, b *bot.Bot, update *models.Update) {
			reply := replyFor(update, username)
			if reply != nil {
				if _, err := b.SendMessage(ctx, reply); err != nil && ctx.Err() == nil {
					log.Print("không gửi được kết quả, kiểm tra kết nối và quyền gửi tin của bot")
				}
			}
		}),
	)
	if err != nil {
		log.Fatal("không khởi tạo được Telegram bot")
	}
	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	me, err := b.GetMe(initCtx)
	cancel()
	if err != nil {
		log.Fatal("getMe thất bại, kiểm tra TELEGRAM_BOT_TOKEN và kết nối tới Telegram")
	}
	username = me.Username
	log.Print("đã bắt đầu nhận tin qua long polling")
	b.Start(ctx)
}
