# 01: Format all reported Telegram IDs as tap-to-copy HTML code

**Parent spec:** [Tap-to-Copy Telegram IDs](../spec.md)

**What to build:** Deliver tap-to-copy formatting for every numeric Telegram identifier returned by the bot across Current chat, Current sender, and Forward origin, while keeping all non-ID text, usernames, missing-ID notices, layout, and `/help` replies unchanged. ID replies use Telegram HTML parse mode with only the exact ID value—including the leading minus sign on negative Group IDs and Channel IDs—wrapped in inline code, and all dynamic metadata HTML-escaped so special characters never break message delivery or rendering. Update automated verification through the existing reply-builder testing seam and align the bot's specification and manual acceptance checklist.

**Blocked by:** None (can start immediately)

**Status:** resolved

## Acceptance criteria

- [x] Every ID reply sets Telegram HTML parse mode, while `/help` replies leave parse mode unset (plain text) so `/id` and `/id@YourBot` remain tappable commands.
- [x] All six numeric identifier types—Chat ID, Group ID, Channel ID, Topic ID, User ID, and Message ID—wrap only their numeric value in Telegram inline code across Current chat, Current sender, and Forward origin, leaving field labels outside the code span.
- [x] Negative Group IDs and Channel IDs include their leading minus sign inside the inline code span so one tap copies the exact valid negative identifier.
- [x] Display names, chat titles, `@username` mentions, missing-ID notices (for Topic ID and hidden-user User ID), section headings, line order, and unstyled prose remain unchanged and outside inline code.
- [x] Dynamic text fields (user display names, usernames, chat/group/channel titles, hidden forward sender names, and chat types) escape HTML-significant characters (`<`, `>`, `&`, `"`, `'`) so replies containing special characters remain valid Telegram HTML and display the original characters intact.
- [x] Existing routing behavior (destination chat, topic thread ID, reply-to-message inspection, and ignoring non-matching group/channel messages) remains unchanged.
- [x] Automated tests pass through the existing reply-builder testing seam covering all six ID types, negative IDs, parse mode assertions on both ID and `/help` replies, `@username` and missing-ID plain-text preservation, and HTML-escaping edge cases.
- [x] User-facing bot specification and manual acceptance checklist document tap-to-copy IDs (including negative Group IDs and Channel IDs) and special-character safety.

## Testing seam

Reuse the existing pure reply-builder seam that takes a decoded Telegram update payload and bot username and returns outgoing send-message parameters. Assert on external message parameters (destination chat, topic thread, parse mode, and formatted text) without adding new seams, mocks, or internal-helper unit tests.

## Demo path

1. Run the automated test suite and confirm all reply cases pass.
2. Start the bot against Telegram and test:
   - Private chat message or `/id` → tap Chat ID and User ID to verify each copies only the digits; tap `@username` to verify it still opens the profile.
   - Group and forum topic `/id@YourBot` → tap Group ID (verify copied value includes the leading `-`) and Topic ID independently.
   - Forwarded channel post in private chat → tap Channel ID (with leading `-`) and Message ID independently.
   - Message involving a user name or chat title containing `<`, `>`, `&`, `"`, or `'` → verify the reply sends cleanly and displays the exact characters.
   - `/help` in private chat and group/topic → verify `/id` and `/id@YourBot` remain tappable commands.

## Comments

- Shipped via PR #1 (`https://github.com/HungNth/telegram-info-bot/pull/1`), squash merge commit `929a3e4774d800456ffc4be9b61ae15dde04810a`. Automated checks (`go test -v ./...`, `go vet ./...`, `go build -trimpath -o bin/tginfo-bot.exe .`) passed; live Telegram client smoke check in Demo path remains for manual run against a real bot token.
