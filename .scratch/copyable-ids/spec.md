# Tap-to-Copy Telegram IDs

Status: ready-for-agent

## Problem Statement

When Telegram users inspect a chat, sender, topic, or forwarded message with Telegram ID Bot, the bot currently returns all numeric identifiers as plain text. To copy an ID—especially long negative Group IDs or Channel IDs—users must press-and-hold, drag selection handles to isolate the digits and leading minus sign, and then copy. This is tedious on mobile and desktop and makes it easy to drop the leading minus sign or accidentally copy surrounding labels.

## Solution

Format every numeric ID returned by the bot as Telegram inline monospace code so users can tap or click any ID value to copy it immediately in a single action. Only the exact ID value—including the leading minus sign for negative Group IDs and Channel IDs—is formatted as copyable code. Field labels, display names, usernames, missing-ID notices, reply layout, and `/help` replies remain unchanged so usernames stay tappable profile links and `/help` commands stay tappable to execute.

## User Stories

1. As a private chat user, I want my private Chat ID in the Current chat section to be tap-to-copy, so that I can copy it in one click without selecting text manually.
2. As a private chat user, I want my User ID in the Current sender section to be tap-to-copy when I send text, media, or `/id`, so that I can copy my own User ID effortlessly.
3. As a group or supergroup member, I want the Group ID in the Current chat section to be tap-to-copy including its leading minus sign, so that pasting it into bot configurations or scripts always yields the valid negative Telegram Group ID.
4. As a forum topic participant, I want both the Group ID and the Topic ID in the Current chat section to be independently tap-to-copy, so that I can copy each identifier cleanly without grabbing the other or any label text.
5. As a forum topic participant, I want the notice stating Telegram did not provide a Topic ID to remain plain text when a Topic ID is missing, so that non-ID notices do not appear as misleading copyable values.
6. As a group member replying to another user's message with `/id`, I want the replied-to Current sender's User ID to be tap-to-copy, so that I can quickly copy that user's ID.
7. As a group member inspecting a message sent anonymously on behalf of a group or channel, I want the Current sender's Group ID or Channel ID (including its leading minus sign) to be tap-to-copy, so that I can copy the sender chat's exact ID.
8. As a channel administrator publishing `/id` inside a channel, I want the Channel ID (including its leading minus sign) in the Current chat section to be tap-to-copy, so that I can copy the channel identifier directly from the reply.
9. As a private chat user forwarding a message from a visible user, I want the Forward origin's User ID to be tap-to-copy alongside the Current chat and Current sender IDs, so that every ID in the reply can be copied in one click.
10. As a private chat user forwarding a message from a hidden user, I want the hidden user's display name and missing-User-ID notice in Forward origin to remain plain text while Current chat and Current sender IDs remain tap-to-copy, so that only actual IDs are copyable.
11. As a private chat user forwarding a message from a chat, I want the Forward origin's Chat ID, Group ID, or Channel ID (including its leading minus sign) to be tap-to-copy, so that I can copy the originating chat's identifier accurately.
12. As a private chat user forwarding a channel post, I want both the Forward origin's Channel ID (including its leading minus sign) and the original Message ID to be independently tap-to-copy, so that I can copy either identifier with a single tap.
13. As a Telegram user copying any ID, I want only the numeric ID value (and its leading minus sign if negative) to be copied—never the field label such as Group ID or User ID—so that I can paste the value directly without editing.
14. As a Telegram user reading a bot reply, I want `@username` values to stay plain text rather than inline code, so that tapping a username still opens the user's Telegram profile.
15. As a Telegram user inspecting a chat or user whose display name, group title, channel title, or hidden forward sender name contains HTML-significant characters (`<`, `>`, `&`, `"`, `'`), I want the bot's reply to deliver reliably with the exact original characters visible, so that special characters in names never cause Telegram to reject or misrender the message.
16. As a Telegram user running `/help` in a private chat, group, or forum topic, I want `/help` replies to remain plain text without inline code wrapping, so that suggested commands like `/id` and `/id@YourBot` stay tappable to execute.
17. As an existing user of Telegram ID Bot, I want the overall reply layout, section headings, labels, line order, and unstyled prose outside ID values to remain identical to before, so that replies stay familiar and scannable.

## Implementation Decisions

- **Reply formatting mode**: Update reply construction so all ID replies specify Telegram HTML parse mode, while `/help` replies continue to leave parse mode unset (plain text).
- **Scope of tap-to-copy formatting**: Wrap only the numeric identifier value—preserving any leading minus sign on negative IDs—in Telegram inline code markup for all six identifier types reported by the bot: Chat ID, Group ID, Channel ID, Topic ID, User ID, and Message ID. Apply this consistently across Current chat, Current sender, and Forward origin.
- **Unchanged non-ID elements**: Keep field labels, section headings, display names, chat titles, usernames, missing-ID notices, line structure, and `/help` replies unstyled so usernames remain auto-linked profile mentions and `/help` commands remain tappable.
- **HTML escaping for dynamic text**: Escape all dynamic text included in HTML-parsed replies (user display names, usernames, chat/group/channel titles, hidden-user forward names, and chat type values) using Go's standard library HTML escaping. Telegram's HTML parser supports `&lt;`, `&gt;`, `&amp;`, and numeric character references such as `&#34;` and `&#39;`, ensuring arbitrary profile and chat names never produce invalid HTML.
- **Why HTML parse mode over MarkdownV2 or manual entities**: HTML parse mode renders identically to MarkdownV2 backtick code spans and explicit code entities in Telegram clients (tap-to-copy monospace without literal backticks), avoids escaping 18 MarkdownV2 reserved characters across static and dynamic text, and avoids manual UTF-16 code unit offset calculations that are error-prone with emojis and non-BMP Unicode characters.
- **Documentation alignment**: Update the bot's user-facing specification and acceptance checklist to document tap-to-copy IDs (including negative Group IDs and Channel IDs) and special-character safety.

## Testing Decisions

- **What makes a good test**: Assert on external reply behavior at the Telegram update-to-outgoing-message boundary (destination chat, topic thread, parse mode, and outgoing message text) rather than testing internal formatting helpers.
- **Testing seam (single existing seam)**: Reuse the existing pure reply-builder seam that converts an incoming Telegram update and bot username into outgoing send-message parameters. Do not introduce new seams, interfaces, or network mocks.
- **Modules tested**: The reply-building logic in the main package via its existing table-driven test suite.
- **Prior art**: Extend the existing table-driven test suite that unmarshals Telegram update JSON payloads into update structs and checks routing, required substrings, and absent substrings. Add assertions covering parse mode (HTML for ID replies, unset for `/help`), exact inline-code wrapping of all six ID types including negative Group IDs and Channel IDs (excluding labels), plain-text preservation of usernames and missing-ID notices, and HTML escaping of dynamic names and titles containing `<`, `>`, `&`, `"`, and `'`.
- **Manual verification**: Perform one end-to-end check in a live Telegram client across a private chat, a group and forum topic (confirming negative Group ID copies with its leading minus sign), a forwarded channel post, a name or title containing HTML special characters, and `/help` (confirming `/id@YourBot` stays tappable).

## Out of Scope

- Wrapping usernames, display names, chat titles, or `/help` commands in tap-to-copy formatting.
- Adding extra styling such as bold headings, italics, or emojis, or changing reply layout, labels, wording, or language.
- Adding new ID types, new bot commands, inline keyboards, or copy buttons.
- Changes to long polling, configuration loading, startup command registration, deployment scripts, or release packaging.

## Further Notes

- Domain documentation check: Existing glossary terms (Current chat, Current sender, Forward origin, Topic ID) remain accurate and unchanged; no new glossary terms or ADRs are needed for this presentation change.
- Telegram clients render HTML inline code identically to MarkdownV2 backtick code spans: inline monospace text with single-tap copy and no visible backticks.
