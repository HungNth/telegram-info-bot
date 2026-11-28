# Đặc tả Telegram ID Bot bằng Go cho homelab

Bot nhận tin qua Telegram Bot API và trả về User ID, Chat ID của cuộc trò chuyện riêng, Group ID, Channel ID và Topic ID khi Telegram cung cấp. Makefile mặc định build cho hệ điều hành và kiến trúc CPU của máy hiện tại. Máy chạy bot cần file thực thi, cấu hình token và kết nối HTTPS ra Telegram để nhận tin qua long polling. Trên homelab Linux có thể dùng `systemd --user` để tự khởi động bot. [Telegram Bot API — Getting updates](https://core.telegram.org/bots/api#getting-updates) · [Go — Compile and install](https://go.dev/doc/tutorial/compile-install)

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

Chép `.env.example` thành `.env` trong thư mục làm việc của tiến trình bot và điền token do BotFather cấp. Chỉ cần token khi chạy bot.

```dotenv
TELEGRAM_BOT_TOKEN=replace_with_botfather_token
```

- Dùng `godotenv.Load()` và `os.Getenv("TELEGRAM_BOT_TOKEN")`. Cho phép biến đã có trong môi trường ghi đè giá trị trong file để thuận tiện khi chạy thủ công.
- Thoát với mã khác `0` nếu thiếu token, `.env` sai cú pháp hoặc Telegram từ chối khởi tạo. Ghi lỗi đủ để chẩn đoán và giữ token, nội dung tin, dữ liệu update thô ngoài journal.
- Đặt `.env` ngoài thư mục mã nguồn khi triển khai, cấp quyền `0600` trên Linux và bỏ qua `.env` trong Git. Khi tạo dự án, dùng `.env.example` với giá trị mẫu.
- ID được đọc từ update khi bot chạy. Bản này không cần database hay danh sách ID cấu hình sẵn. [godotenv — Usage](https://github.com/joho/godotenv#usage)

## Nhận tin qua long polling

Bot kiểm tra token bằng `getMe` khi khởi động, sau đó nhận `message` và `channel_post` cho đến khi tiến trình nhận tín hiệu dừng. Xem [main.go](main.go) và [reply.go](reply.go).

Với bot token đã dùng webhook, gỡ webhook bằng `deleteWebhook` trước khi chuyển sang polling. Giữ các update đang chờ bằng cách để `drop_pending_updates` ở `false`. Mỗi token chỉ chạy một tiến trình polling. Nếu gặp lỗi `409`, kiểm tra webhook cũ hoặc tiến trình dùng cùng token. [Telegram Bot API — getUpdates và deleteWebhook](https://core.telegram.org/bots/api#getupdates)

## Build và chạy trên Windows, macOS và Linux

Dùng Go và GNU Make trên máy build. Từ thư mục gốc của dự án, chạy lệnh sau để build cho máy hiện tại.

```bash
make build
```

| Hệ điều hành đích | File thực thi | Lệnh chạy từ thư mục gốc khi thử tại chỗ |
| --- | --- | --- |
| Windows | `bin/tginfo-bot.exe` | `.\bin\tginfo-bot.exe` (PowerShell) |
| macOS, Linux | `bin/tginfo-bot` | `./bin/tginfo-bot` |

Để build từ Windows hoặc macOS cho homelab Linux dùng CPU ARM64, chạy lệnh dưới đây. Với máy đích x86-64, thay `arm64` bằng `amd64`. Mỗi lần build sẽ ghi đè file cùng tên trong `bin/`. [Go — Hệ điều hành và kiến trúc được hỗ trợ](https://go.dev/doc/install/source#environment)

```sh
make build GOOS=linux GOARCH=arm64
```

## Cài `systemd --user` trên homelab

Chép bản Linux `bin/tginfo-bot` sang homelab. Chép [telegram-id-bot.service](telegram-id-bot.service) vào cùng thư mục. `%h` là thư mục home của tài khoản chạy bot. Unit đặt thư mục làm việc ở `~/.config/telegram-id-bot` để ứng dụng tìm thấy `.env`. `Restart=on-failure` chạy lại tiến trình sau 10 giây nếu nó lỗi. [systemd.service](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html) · [systemd.exec](https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html)

```ini
[Unit]
Description=Telegram ID Bot

[Service]
Type=exec
WorkingDirectory=%h/.config/telegram-id-bot
ExecStart=%h/.local/bin/tginfo-bot
Restart=on-failure
RestartSec=10s

[Install]
WantedBy=default.target
```

Chạy các lệnh sau trên homelab bằng tài khoản sẽ chạy bot. Tạo và điền token thật trong `.env` trước khi bật service.

```bash
install -d -m 700 "$HOME/.config/telegram-id-bot"
mkdir -p "$HOME/.local/bin" "$HOME/.config/systemd/user"
install -m 0755 tginfo-bot "$HOME/.local/bin/tginfo-bot"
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
- Chạy `make build` trên Windows, macOS và Linux khi chưa cấu hình token. Kiểm tra tên file theo bảng trên và chạy file trên máy tương ứng. Build chéo cho homelab và kiểm tra file chạy được trên máy đích.
- Kiểm tra cả trường hợp token hợp lệ và trường hợp thiếu token. Log ghi được lỗi cấu hình mà không lộ token.
- Gửi `systemctl --user kill --signal=SIGKILL telegram-id-bot.service` và xác nhận systemd khởi động lại tiến trình sau khoảng 10 giây. Sau khi reboot homelab, nhắn cho bot trước khi đăng nhập SSH để kiểm tra khả năng tự chạy lúc boot. Sau đó đăng nhập và xác nhận service đang `active`.
