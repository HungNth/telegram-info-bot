# Telegram ID Bot specification

The bot reads Telegram updates by long polling and reports the identifiers available in each message. A deployment needs an executable for the host, a bot token, and outbound HTTPS access. [Telegram Bot API: Getting updates](https://core.telegram.org/bots/api#getting-updates)

## Commands and replies

At startup the bot registers `/id` and `/help` with English descriptions in Telegram's default command menu. In the examples below, replace `YourBot` with the username returned by `getMe`. [Telegram Bot API: setMyCommands](https://core.telegram.org/bots/api#setmycommands)

| Context | Input | Reply |
| --- | --- | --- |
| Private chat | Text, media, or `/id` | User ID, display name, username if available, and the private Chat ID. |
| Private chat | `/help` | Instructions for finding personal, group, and topic IDs. |
| Group or forum topic | `/help` or `/help@YourBot` | Instructions in the same group or topic, including `/id@` followed by the bot's actual username. |
| Group or supergroup | `/id@YourBot` | Group ID, group title if present, and available sender details. Reply to a message with the command to inspect its sender. |
| Forum topic | `/id@YourBot` inside the topic | Group ID and Topic ID, with the reply sent to the same topic when Telegram provides its ID. |
| Channel | Publish `/id` as a channel post | Channel ID and title if present. The bot needs permission to post its reply. |
| Private chat | A forwarded message | Current chat, current sender, and any forward origin supplied by Telegram. |

In groups, `/id@YourBot` explicitly addresses the bot when Privacy Mode is enabled. The bot ignores ordinary group messages and channel posts even when Telegram delivers them. [Privacy Mode](https://core.telegram.org/bots/features#privacy-mode) · [Channel administrator rights](https://core.telegram.org/bots/api#chatadministratorrights)

## Message fields

- **Current chat** comes from `chat.id` and `chat.type` on the incoming message or command. Preserve negative Group IDs and Channel IDs. Store Chat IDs and User IDs as Go `int64` values.
- **Current sender** comes from `sender_chat` when a message was sent on behalf of a chat, otherwise from `from` when present. A channel post can omit the author's User ID.
- **Topic ID** comes from `message_thread_id` when `is_topic_message` is true. Pass it to `SendMessageParams.MessageThreadID` for the reply. If it is missing, report the other fields and tell the user that Telegram did not provide a Topic ID.
- When `/id` is a reply, inspect the sender and forward origin of the message being replied to. Take the destination chat and topic from the command itself.

| `forward_origin.type` | Source fields | Forward origin shown |
| --- | --- | --- |
| `user` | `sender_user` | User ID, display name, and username if present. |
| `hidden_user` | `sender_user_name` | Display name and a message that Telegram did not provide a User ID. |
| `chat` | `sender_chat` | ID of the chat that sent the original message and its title if present. |
| `channel` | `chat`, `message_id` | Channel ID, title if present, and original Message ID. |

Forwarding an ordinary group or topic message to a private chat can identify the original author. To obtain the original Group ID or Topic ID, send `/id@YourBot` there. If Telegram omits `forward_origin`, show the available details for the current message. [Message](https://core.telegram.org/bots/api#message) · [MessageOrigin](https://core.telegram.org/bots/api#messageorigin) · [sendMessage](https://core.telegram.org/bots/api#sendmessage)

## Configuration and polling

For local use, copy `.env.example` to `.env` in the bot's working directory and set the token issued by BotFather.

```dotenv
TELEGRAM_BOT_TOKEN=replace_with_botfather_token
```

The bot loads `.env` with `godotenv.Load()` and reads `TELEGRAM_BOT_TOKEN` from the environment. An existing environment variable takes precedence. The token is needed only at runtime. Git ignores `.env`. For deployment, store it outside the source tree and restrict it to the service account (mode `0600` on Linux). The bot reads IDs directly from updates and requires no database or preconfigured IDs. [godotenv usage](https://github.com/joho/godotenv#usage)

A missing token, unreadable or malformed configuration file, or failed initialization causes a nonzero exit. The bot validates its token with `getMe`, registers the command menu, and polls for `message` and `channel_post` updates. If registration fails, the bot logs a warning, continues accepting typed commands, and retries registration at the next startup. Logs omit tokens, message content, and raw updates. [Startup code](../main.go) · [Reply handling](../reply.go)

Run one polling process per token. If a token previously used a webhook, call `deleteWebhook` before switching to polling. Leave `drop_pending_updates` set to `false` to preserve queued updates. For a polling conflict (409), check for an active webhook or another process using the token. [getUpdates](https://core.telegram.org/bots/api#getupdates) · [deleteWebhook](https://core.telegram.org/bots/api#deletewebhook)

## Build for the target host

From the project root, run `make build` with Go and GNU Make installed. The default target uses the build machine's operating system and CPU architecture.

| Target | Executable | Run from the project root |
| --- | --- | --- |
| Windows | `bin/tginfo-bot.exe` | `.\bin\tginfo-bot.exe` (PowerShell) |
| macOS or Linux | `bin/tginfo-bot` | `./bin/tginfo-bot` |

To build for a 64-bit ARM Linux homelab from another host, run `make build GOOS=linux GOARCH=arm64`. For x86-64 Linux, use `GOARCH=amd64`. A build overwrites any executable with the same name in `bin/`. [Go target platforms](https://go.dev/doc/install/source#environment)

## Run as a Linux user service

Copy the Linux executable and [tginfo-bot.service](../tginfo-bot.service) to the same staging directory on the Linux host. Run these commands there as the user who will run the bot. The unit starts `~/.local/bin/tginfo-bot`, reads `.env` from `~/.config/telegram-id-bot`, and restarts the process after 10 seconds if it fails.

If upgrading an existing installation, first stop and disable the previous unit with `systemctl --user disable --now telegram-id-bot.service`. The new unit uses the same configuration directory.

```sh
install -d -m 700 "$HOME/.config/telegram-id-bot"
mkdir -p "$HOME/.local/bin" "$HOME/.config/systemd/user"
install -m 0755 tginfo-bot "$HOME/.local/bin/tginfo-bot"
install -m 0644 tginfo-bot.service "$HOME/.config/systemd/user/tginfo-bot.service"
```

On first install, create the token file and set `TELEGRAM_BOT_TOKEN` before starting the service.

```sh
touch "$HOME/.config/telegram-id-bot/.env"
chmod 600 "$HOME/.config/telegram-id-bot/.env"
nano "$HOME/.config/telegram-id-bot/.env"
```

```sh
loginctl enable-linger "$USER"
systemctl --user daemon-reload
systemctl --user enable --now tginfo-bot.service
```

Lingering starts the user manager at boot and keeps it running after logout. If enabling it requires administrator privileges, run `sudo loginctl enable-linger "$USER"`. Run the `systemctl --user` commands as the bot's user. [loginctl](https://www.freedesktop.org/software/systemd/man/latest/loginctl.html) · [systemd.service](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html)

### Status and logs

```sh
systemctl --user is-enabled tginfo-bot.service
systemctl --user status tginfo-bot.service
loginctl show-user "$USER" -p Linger
journalctl --user -u tginfo-bot.service -b -n 50 --no-pager
journalctl --user -u tginfo-bot.service -f
```

After replacing the binary or editing `.env`, run `systemctl --user restart tginfo-bot.service`. After changing the unit, run `systemctl --user daemon-reload` before restarting. [systemctl](https://www.freedesktop.org/software/systemd/man/latest/systemctl.html) · [journalctl](https://www.freedesktop.org/software/systemd/man/latest/journalctl.html)

## Acceptance checks

- Start the bot and type `/` in a private chat and in a group. Check that both commands have English descriptions. Send `/help` privately and `/help@YourBot` inside a topic. Tap the suggested ID command and verify the Group ID, Topic ID, and reply location.
- Send text and media privately. Check the User ID, name, and Chat ID, including for an account without a username.
- Forward messages from a visible user and a hidden user. Check that only the visible user's forward origin includes a User ID.
- Forward a channel post and check the Channel ID and original Message ID. Post `/id` in a channel where the bot can publish and check its response there.
- Send `/id@YourBot` in a group and a forum topic. Forward the same message privately and verify which chat, sender, and origin each ID belongs to.
- Build without a token on Windows, macOS, and Linux. Check the executable name and run it on the target OS. Cross-compile for the homelab and run the binary on its target CPU.
- Check startup with a valid token and with no token configured. Confirm that the configuration error keeps credentials out of logs.
- On a test deployment, run `systemctl --user kill --signal=SIGKILL tginfo-bot.service` and verify it restarts after about 10 seconds. Reboot and message the bot before logging in over SSH, then check that the service is active.
