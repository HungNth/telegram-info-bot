# Đặc tả Telegram ID Bot bằng Go cho homelab

Bot nhận tin qua Telegram Bot API và trả về User ID, Chat ID của cuộc trò chuyện riêng, Group ID, Channel ID và Topic ID khi Telegram cung cấp. Build một file thực thi theo kiến trúc Linux của homelab. Bot đọc token từ `.env`, dùng long polling và chạy dưới `systemd --user`. Homelab cần kết nối HTTPS ra Telegram. Máy chạy bot chỉ cần file thực thi, cấu hình và unit systemd. [Telegram Bot API — Getting updates](https://core.telegram.org/bots/api#getting-updates) · [Go — Compile and install](https://go.dev/doc/tutorial/compile-install)

## Hành vi của bot

| Tình huống | Cách dùng | Kết quả |
| --- | --- | --- |
| Nhắn riêng cho bot | Gửi tin nhắn, media hoặc `/id` | User ID, tên hiển thị, `@username` nếu có và Chat ID của DM |
| Chuyển tiếp tin vào DM | Dùng chức năng Forward của Telegram | Thông tin nguồn theo `forward_origin`, kèm người chuyển tiếp và Chat ID của DM |
| Group hoặc supergroup | Gửi `/id@TenBot` trực tiếp hoặc dùng lệnh đó để reply một tin cần kiểm tra | Group ID, tên nhóm và thông tin người gửi của tin được kiểm tra khi có |
| Topic trong forum supergroup | Gửi `/id@TenBot` ngay trong topic | Group ID và Topic ID. Bot trả lời trong cùng topic |
| Bài đăng trực tiếp trong channel | Thêm bot vào channel và đăng `/id`. Xử lý update `channel_post` riêng | Channel ID và tên channel. Bot cần quyền đăng bài để trả kết quả trong channel |

Bot tự trả lời tin nhắn riêng. Trong group, topic và channel, `/id` là cách chủ động yêu cầu kết quả để bot tránh đăng phản hồi cho mọi tin. Khi group bật Privacy Mode, dùng `/id@TenBot` để Telegram chuyển lệnh đến bot. Nếu cần tự động trả lời tin thường trong group, bot phải là admin hoặc phải tắt Privacy Mode rồi thêm lại bot vào nhóm. [Telegram — Privacy Mode](https://core.telegram.org/bots/features#privacy-mode) · [Telegram Bot API — Update](https://core.telegram.org/bots/api#update) · [Quyền đăng bài trong channel](https://core.telegram.org/bots/api#chatadministratorrights)

### Trường dữ liệu cần đọc

- Đọc người gửi hiện tại từ `from`. Nếu tin được gửi dưới danh nghĩa một chat, dùng `sender_chat` để hiển thị chat đứng tên người gửi. Bài đăng channel có thể thiếu User ID của tác giả.
- Đọc ID và loại cuộc trò chuyện hiện tại từ `chat.id` và `chat.type`. Giữ nguyên số âm của Group ID và Channel ID. Trong Go, giữ kiểu `int64` cho User ID và Chat ID.
- Với forum supergroup, đọc Topic ID từ `message_thread_id` khi Telegram xác định đây là tin trong topic bằng `is_topic_message`. Khi trả lời vào topic, truyền lại ID qua `SendMessageParams.MessageThreadID`. Nếu update thiếu ID, trả các trường còn có và ghi rõ Telegram chưa gửi Topic ID.
- Nếu `/id` là reply, dùng tin được reply để đọc người gửi và nguồn forward. Dùng chat của lệnh để gửi kết quả và giữ đúng topic của lệnh.

| `forward_origin.type` | Trường lấy từ tin gốc | Kết quả |
| --- | --- | --- |
| `user` | `sender_user.id` | User ID và thông tin hồ sơ Telegram gửi kèm |
| `hidden_user` | `sender_user_name` | Tên hiển thị và thông báo Telegram không cung cấp User ID |
| `chat` | `sender_chat.id` | ID của chat đứng tên người gửi gốc |
| `channel` | `chat.id`, `message_id` | Channel ID và ID bài đăng gốc |

Khi forward một tin thường từ group hoặc topic vào DM, `forward_origin` có thể chứa tác giả gốc, nhưng Telegram không gửi kèm Group ID hoặc Topic ID gốc của tin đó. Dùng `/id@TenBot` trong group hoặc topic để lấy các ID này. Nếu tin thiếu `forward_origin`, trả thông tin của tin đang nhận. Ghi nhãn rõ `Người gửi hiện tại`, `Chat hiện tại` và `Nguồn chuyển tiếp` khi có nhiều ID trong một kết quả. [Telegram Bot API — Message](https://core.telegram.org/bots/api#message) · [MessageOrigin](https://core.telegram.org/bots/api#messageorigin) · [SendMessage](https://core.telegram.org/bots/api#sendmessage)

## Cấu hình ứng dụng

Ứng dụng cần một biến trong `.env`.

```dotenv
TELEGRAM_BOT_TOKEN=replace_with_botfather_token
```

- Dùng `godotenv.Load()` và `os.Getenv("TELEGRAM_BOT_TOKEN")`. Cho phép biến đã có trong môi trường ghi đè giá trị trong file để thuận tiện khi chạy thủ công.
- Thoát với mã khác `0` nếu thiếu token, `.env` sai cú pháp hoặc Telegram từ chối khởi tạo. Ghi lỗi đủ để chẩn đoán và giữ token, nội dung tin, dữ liệu update thô ngoài journal.
- Đặt `.env` ngoài thư mục mã nguồn khi triển khai, cấp quyền `0600` trên Linux và bỏ qua `.env` trong Git. Khi tạo dự án, dùng `.env.example` với giá trị mẫu.
- ID được đọc từ update khi bot chạy. Bản này không cần database hay danh sách ID cấu hình sẵn. [godotenv — Usage](https://github.com/joho/godotenv#usage)

## Tham khảo long polling của `go-telegram/bot`

Khung Go dưới đây khởi tạo bot, đăng ký `message` và `channel_post`, rồi giữ tiến trình chạy đến khi nhận tín hiệu dừng. Handler chỉ ghi loại update để kiểm tra đường nhận tin. Khi triển khai, thay phần đó bằng các quy tắc đọc ID và gọi `SendMessage` ở trên. [Ví dụ upstream](https://github.com/go-telegram/bot#readme) · [Tài liệu package Go](https://pkg.go.dev/github.com/go-telegram/bot) · [Các kiểu dữ liệu của bot](https://pkg.go.dev/github.com/go-telegram/bot/models)

```go
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("cannot load .env")
	}
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	b, err := bot.New(token,
		bot.WithAllowedUpdates(bot.AllowedUpdates{"message", "channel_post"}),
		bot.WithDefaultHandler(handleUpdate),
		bot.WithErrorsHandler(func(error) {
			log.Print("Telegram polling error")
		}),
	)
	if err != nil {
		log.Fatal("cannot initialize Telegram bot")
	}

	log.Print("Telegram long polling started")
	b.Start(ctx)
}

func handleUpdate(_ context.Context, _ *bot.Bot, update *models.Update) {
	switch {
	case update.Message != nil:
		log.Print("received message update")
	case update.ChannelPost != nil:
		log.Print("received channel_post update")
	}
}
```

Với bot token đã dùng webhook, gỡ webhook bằng `deleteWebhook` trước khi chuyển sang polling. Giữ các update đang chờ bằng cách để `drop_pending_updates` ở `false`. Mỗi token chỉ chạy một tiến trình polling. Nếu gặp lỗi `409`, kiểm tra webhook cũ hoặc tiến trình dùng cùng token. [Telegram Bot API — getUpdates và deleteWebhook](https://core.telegram.org/bots/api#getupdates)

## Build file thực thi Linux

Khi đã có `main.go`, chạy `go mod init telegram-id-bot` nếu dự án chưa có `go.mod`, sau đó chạy `go get github.com/go-telegram/bot github.com/joho/godotenv` và `go mod tidy`. Lưu `go.mod` và `go.sum` cùng mã nguồn để lần build sau dùng đúng phiên bản thư viện.

Trên homelab, dùng `uname -m` để chọn `amd64` cho `x86_64` hoặc `arm64` cho `aarch64`. Cả hai lệnh dưới đây đều build sang Linux. Chỉ cần build bản phù hợp với máy đích. [Go — Kiến trúc được hỗ trợ](https://go.dev/doc/install/source#environment)

```bash
# Máy build chạy Linux
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o telegram-id-bot .
```

```powershell
# Máy build chạy Windows, dùng PowerShell
$env:CGO_ENABLED = '0'
$env:GOOS = 'linux'
$env:GOARCH = 'amd64'
go build -trimpath -o telegram-id-bot .
Remove-Item Env:CGO_ENABLED, Env:GOOS, Env:GOARCH
```

## Cài `systemd --user` trên homelab

Chép `telegram-id-bot` sang homelab. Lưu nội dung dưới đây thành `telegram-id-bot.service` cạnh file thực thi. `%h` là thư mục home của tài khoản chạy bot. Unit đặt thư mục làm việc ở `~/.config/telegram-id-bot` để ứng dụng tìm thấy `.env`. `Restart=on-failure` chạy lại tiến trình sau 10 giây nếu nó lỗi. [systemd.service](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html) · [systemd.exec](https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html)

```ini
[Unit]
Description=Telegram ID Bot

[Service]
Type=exec
WorkingDirectory=%h/.config/telegram-id-bot
ExecStart=%h/.local/bin/telegram-id-bot
Restart=on-failure
RestartSec=10s

[Install]
WantedBy=default.target
```

Chạy các lệnh sau trên homelab bằng tài khoản sẽ chạy bot. Tạo và điền token thật trong `.env` trước khi bật service.

```bash
install -d -m 700 "$HOME/.config/telegram-id-bot"
mkdir -p "$HOME/.local/bin" "$HOME/.config/systemd/user"
install -m 0755 telegram-id-bot "$HOME/.local/bin/telegram-id-bot"
install -m 0644 telegram-id-bot.service "$HOME/.config/systemd/user/telegram-id-bot.service"

touch "$HOME/.config/telegram-id-bot/.env"
chmod 600 "$HOME/.config/telegram-id-bot/.env"
nano "$HOME/.config/telegram-id-bot/.env"
```

```bash
loginctl enable-linger "$USER"
systemctl --user daemon-reload
systemctl --user enable --now telegram-id-bot.service
```

`enable --now` khởi động service ngay và bật nó cho các lần user manager khởi động sau. `enable-linger` giúp user manager chạy khi máy boot và tiếp tục sau khi thoát SSH. Nếu homelab từ chối quyền chạy `enable-linger`, dùng `sudo loginctl enable-linger "$USER"` từ tài khoản có quyền. Các lệnh `systemctl --user` vẫn chạy dưới tài khoản của bot. [loginctl — enable-linger](https://www.freedesktop.org/software/systemd/man/latest/loginctl.html) · [systemd.special — default.target của user](https://www.freedesktop.org/software/systemd/man/latest/systemd.special.html)

### Kiểm tra và xem log

```bash
systemctl --user is-enabled telegram-id-bot.service
systemctl --user status telegram-id-bot.service
loginctl show-user "$USER" -p Linger
journalctl --user -u telegram-id-bot.service -b -n 50 --no-pager
journalctl --user -u telegram-id-bot.service -f
```

Sau khi thay binary hoặc sửa `.env`, dùng `systemctl --user restart telegram-id-bot.service`. Nếu sửa unit, chạy thêm `systemctl --user daemon-reload` trước khi restart. [systemctl](https://www.freedesktop.org/software/systemd/man/latest/systemctl.html) · [journalctl](https://www.freedesktop.org/software/systemd/man/latest/journalctl.html)

## Tiêu chí nghiệm thu

- Nhắn riêng bằng văn bản hoặc media và nhận User ID, tên và Chat ID. Kiểm tra cả tài khoản không có `@username`.
- Forward tin của người cho phép liên kết tài khoản và người ẩn nguồn. Bot trả User ID gốc khi có và chỉ hiển thị tên khi Telegram ẩn ID.
- Forward bài từ channel và kiểm tra Channel ID cùng ID bài gốc. Đăng `/id` trong channel đã cấp quyền đăng bài cho bot và kiểm tra bot trả Channel ID tại đó.
- Gửi `/id@TenBot` trong group và trong một forum topic. Kiểm tra Group ID, Topic ID và vị trí tin trả lời. Forward cùng tin vào DM để kiểm tra bot giữ đúng ngữ cảnh của từng ID.
- Kiểm tra bản build Linux chạy đúng kiến trúc. Kiểm tra cả trường hợp token hợp lệ và trường hợp thiếu token. Journal ghi được lỗi cấu hình mà không lộ token.
- Gửi `systemctl --user kill --signal=SIGKILL telegram-id-bot.service` và xác nhận systemd khởi động lại tiến trình sau khoảng 10 giây. Sau khi reboot homelab, nhắn cho bot trước khi đăng nhập SSH để kiểm tra khả năng tự chạy lúc boot. Sau đó đăng nhập và xác nhận service đang `active`.
