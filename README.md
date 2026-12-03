# Telegram ID Bot

Send `/id` to find your Telegram User ID. To get a Group ID and Topic ID, add the bot to the group and send `/id@YourBot` inside the topic. Replace `YourBot` with your bot's Telegram username.

## Install on Linux

On a Linux amd64 or arm64 machine, run these commands as the user who will run the bot.

```sh
curl -fsSL https://raw.githubusercontent.com/HungNth/telegram-info-bot/main/install.sh -o install.sh
sh install.sh
```

The installer downloads the latest stable release into `~/self-host/telegram-info-bot`. Set `TELEGRAM_BOT_TOKEN` in the new `.env`, then run the systemd commands printed by the installer. To update, rerun the installer and follow its restart instructions. Your existing `.env` is preserved. For an installation using the previous directory layout, see [Linux user service setup](docs/telegram-id-bot.md#run-as-a-linux-user-service).

## Download a binary

Choose your OS and CPU from [GitHub Releases](https://github.com/HungNth/telegram-info-bot/releases/latest). Use `darwin` for macOS, `amd64` for Intel or AMD x86-64, and `arm64` for Apple Silicon or other 64-bit ARM machines. Rename the file to `tginfo-bot.exe` on Windows or `tginfo-bot` on macOS and Linux. On macOS and Linux, run `chmod +x tginfo-bot`.

In the directory containing the executable, create a file named `.env` with `TELEGRAM_BOT_TOKEN=your_bot_token`. From that directory run `.\tginfo-bot.exe` in PowerShell or `./tginfo-bot` on macOS and Linux. Pass `--version` to print the embedded version and exit.

## Build and run from source

You need Go 1.22 or later and GNU Make to build the bot. The machine running it needs the executable, a bot token, and an outbound HTTPS connection to Telegram.

1. Open [@BotFather](https://t.me/BotFather) in Telegram. Use `/newbot` to create a bot and copy its token.
2. From the project root, copy `.env.example` to `.env`. Use `Copy-Item .env.example .env` in PowerShell or `cp .env.example .env` on macOS and Linux. Open `.env` and replace the placeholder with your token.
3. Run `make build`. The Makefile detects the operating system and CPU architecture of the build machine.
4. Start the bot from the project root so it can read `.env` from the current directory.

| Platform | Run |
| --- | --- |
| Windows (PowerShell) | `.\bin\tginfo-bot.exe` |
| macOS or Linux | `./bin/tginfo-bot` |

Open a private chat with your bot and send `/id`. The reply shows your User ID and the Chat ID of the conversation. Keep the process running to receive messages. Press Ctrl+C to stop it.

## Find an ID

| What you need | What to do in Telegram |
| --- | --- |
| Your User ID and private Chat ID | Send the bot a private message, photo, or `/id`. |
| A Group ID | Send `/id@YourBot` in the group. Addressing the bot explicitly works with Privacy Mode enabled. |
| A Topic ID | Open the topic and send `/id@YourBot` there. Use the Group ID and Topic ID together. |
| The sender of a particular message | Reply to that message with `/id@YourBot`. The **Current sender** section identifies the sender of the message you replied to. |
| The source of a forwarded message | Forward it to the bot in a private chat. **Forward origin** shows what Telegram provides. A channel post includes the Channel ID and original Message ID. A hidden user has only a display name. |
| A Channel ID from inside the channel | Give the bot permission to post in the channel, then publish `/id` there. |

Type `/` to see the command menu. Use `/help` in a private chat or `/help@YourBot` in a group or topic for instructions. If you forward an ordinary group message into a private chat, send the command in the original group or topic to get its IDs.

## Deploy on another machine

For a 64-bit ARM Linux host, run `make build GOOS=linux GOARCH=arm64` and copy `bin/tginfo-bot` to the host. Use `GOARCH=amd64` for x86-64. Builds with the same executable name overwrite the previous file in `bin/`.

To publish a release, commit the desired stable version in [VERSION](VERSION), then tag that commit and push the tag. For version `0.1.0`, run:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The [release workflow](.github/workflows/release.yml) runs only on a version tag push. It checks that the tag matches `v` followed by the value in `VERSION`, runs the tests, builds all six executables, and publishes them under the pushed tag.

To start the bot at boot and view its logs, follow the [Linux user service instructions](docs/telegram-id-bot.md#run-as-a-linux-user-service). The [bot specification](docs/telegram-id-bot.md) covers configuration, Telegram fields, and acceptance checks.

## Troubleshooting

- **Missing token** · Start the bot from the directory containing `.env` and check the spelling of `TELEGRAM_BOT_TOKEN`. An existing environment variable takes precedence over the file.
- **Polling conflict (409)** · Stop any other process using the same token. If the bot previously used a webhook, remove it with Telegram's [deleteWebhook](https://core.telegram.org/bots/api#deletewebhook) before starting long polling.
- **Empty command menu** · Type `/id` or `/help` directly. Check the startup log for a registration error. The bot registers the menu again on its next start.
