#!/bin/sh
# Run from the project root. Serve a fixed release through a local curl stub.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
mkdir "$tmp/bin" "$tmp/user"
export PROJECT_DIR="$PWD"
cat > "$tmp/bin/curl" <<'STUB'
#!/bin/sh
set -eu
repo=https://github.com/HungNth/telegram-info-bot
src=https://raw.githubusercontent.com/HungNth/telegram-info-bot/v0.1.0
if [ "$1" = -fsSLI ] && [ "$6" = "$repo/releases/latest" ]; then
    echo "$repo/releases/tag/v0.1.0"
    exit 0
fi
case "$2" in
    "$repo/releases/download/v0.1.0/tginfo-bot-linux-${EXPECT_ARCH}") echo "$EXPECT_ARCH binary" > "$4" ;;
    "$src/tginfo-bot.service") cat "$PROJECT_DIR/tginfo-bot.service" > "$4" ;;
    "$src/.env.example") cat "$PROJECT_DIR/.env.example" > "$4" ;;
    *) exit 22 ;;
esac
STUB
cat > "$tmp/bin/uname" <<'STUB'
#!/bin/sh
case "$1" in
    -s) echo Linux ;;
    -m) echo "$CPU" ;;
esac
STUB
chmod +x "$tmp/bin/"*
run_install() {
    env HOME="$tmp/user" PATH="$tmp/bin:$PATH" CPU="$1" EXPECT_ARCH="$2" sh install.sh
}

dir="$tmp/user/self-host/telegram-info-bot"
run_install x86_64 amd64
test -x "$dir/tginfo-bot"
test "$(cat "$dir/tginfo-bot")" = "amd64 binary"
cmp tginfo-bot.service "$dir/tginfo-bot.service"
cmp .env.example "$dir/.env"
test "$(stat -c %a "$dir/.env")" = 600
echo "existing token" > "$dir/.env"
run_install aarch64 arm64
test "$(cat "$dir/tginfo-bot")" = "arm64 binary"
test "$(cat "$dir/.env")" = "existing token"
if run_install x86_64 missing || run_install i686 unsupported; then exit 1; fi
test "$(cat "$dir/tginfo-bot")" = "arm64 binary"
