#!/bin/sh
set -eu

[ "$(uname -s)" = Linux ] || { echo "This installer requires Linux." >&2; exit 1; }
case $(uname -m) in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) echo "Unsupported CPU: $(uname -m)" >&2; exit 1 ;;
esac

repo=https://github.com/HungNth/telegram-info-bot
release=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$repo/releases/latest")
tag=${release##*/}
dir="$HOME/self-host/telegram-info-bot"
umask 077
mkdir -p "$dir"
stage=$(mktemp -d "$dir/.install.XXXXXX")
trap 'rm -rf -- "$stage"' EXIT

curl -fsSL "$repo/releases/download/$tag/tginfo-bot-linux-$arch" -o "$stage/tginfo-bot"
source_url="https://raw.githubusercontent.com/HungNth/telegram-info-bot/$tag"
curl -fsSL "$source_url/tginfo-bot.service" -o "$stage/tginfo-bot.service"
if [ ! -e "$dir/.env" ]; then
    curl -fsSL "$source_url/.env.example" -o "$stage/.env"
    ln "$stage/.env" "$dir/.env"
fi
chmod 755 "$stage/tginfo-bot"
mv -f "$stage/tginfo-bot" "$dir/tginfo-bot"
mv -f "$stage/tginfo-bot.service" "$dir/tginfo-bot.service"

echo "Installed tginfo-bot $tag for linux/$arch."
cat <<'COMMANDS'
cd ~/self-host/telegram-info-bot
nano .env  # Set TELEGRAM_BOT_TOKEN before starting the bot.
systemctl --user enable "$PWD/tginfo-bot.service"
systemctl --user start tginfo-bot.service
systemctl --user status tginfo-bot.service

If the bot is already running, load the update with:
systemctl --user daemon-reload
systemctl --user restart tginfo-bot.service
COMMANDS
