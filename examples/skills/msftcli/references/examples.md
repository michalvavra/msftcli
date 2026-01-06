# msftcli Examples

## Mail Search (KQL Syntax)

Docs: https://learn.microsoft.com/en-us/graph/search-query-parameter

| Query | Meaning |
|-------|---------|
| `from:user@example.com` | From sender |
| `to:user@example.com` | To recipient |
| `cc:user@example.com` | CC recipient |
| `bcc:user@example.com` | BCC recipient |
| `participants:user@example.com` | Any of from/to/cc/bcc |
| `subject:invoice` | Subject contains |
| `body:proposal` | Body contains |
| `attachment:report.pdf` | Attachment filename contains |
| `hasattachment:true` | Has attachments |
| `hasattachment:false` | No attachments |
| `importance:high` | High importance (also: normal, low) |
| `kind:email` | Message type (also: meetings, contacts, docs) |
| `isflagged:true` | Flagged messages |
| `isread:false` | Unread messages |
| `received>=2026-01-01` | Received on or after |
| `received:2026-01-01..2026-01-07` | Received in date range |
| `sent>=2026-01-01` | Sent on or after |

Combine with spaces (AND is implicit): `from:boss@company.com subject:urgent hasattachment:true`

Use `OR` for alternatives: `from:alice@company.com OR from:bob@company.com`

```bash
# Search examples
msft mail search 'quarterly report'
msft mail search 'from:finance@company.com received>=2025-12-01'
msft mail search 'subject:invoice hasattachment:true' --max 5
msft mail search 'from:hr@company.com' --json
```

## Mail

```bash
# List messages
msft mail list                          # Inbox (default)
msft mail list --folder=drafts          # Drafts folder
msft mail list --folder=sent            # Sent items
msft mail list --unread                 # Unread only
msft mail list --max 20                 # More results
msft mail list --asc                    # Oldest first

# Read message
msft mail get <messageId>
msft mail get <messageId> --raw-html    # Keep HTML (no Markdown)

# Create drafts
msft mail draft new --to x@company.com --subject "Subject" --body "Body text"
msft mail draft new --to x@company.com --cc y@company.com --subject "Update" --body "Text"

# Reply drafts
msft mail draft reply <messageId> --body "Thanks for the info"
msft mail draft reply-all <messageId> --body "Noted, will follow up"
```

## Calendar

```bash
# List events
msft calendar events
msft calendar events --from 2026-01-07T00:00:00 --to 2026-01-07T23:59:59
msft calendar events --max 20

# Get event details
msft calendar event <eventId>

# Create events
msft calendar create --subject "Team Meeting" --start 2026-01-07T10:00:00 --end 2026-01-07T11:00:00
msft calendar create --subject "Review" --start 2026-01-07T14:00:00 --end 2026-01-07T15:00:00 \
  --attendees "alice@company.com,bob@company.com" --location "Room A"

# Update event
msft calendar update <eventId> --subject "Updated Title"
msft calendar update <eventId> --start 2026-01-07T11:00:00 --end 2026-01-07T12:00:00

# Respond to invite
msft calendar respond <eventId> --response accept
msft calendar respond <eventId> --response tentative
msft calendar respond <eventId> --response decline

# Check availability
msft calendar free-busy --start 2026-01-07T09:00:00 --end 2026-01-07T17:00:00

# Delete event
msft calendar delete <eventId>
```

## Teams Chat

```bash
# List chats
msft chat list
msft chat list --max 20

# Read messages
msft chat messages <chatId>
msft chat messages <chatId> --max 50

# Send message (two ways)
msft chat new john@company.com --message "Hey, quick question"   # Start/get 1:1 and send
msft chat send <chatId> "Your message here"                      # Send to existing chat

# Get chat ID for scripting
chatId=$(msft chat new john@company.com --json | jq -r '.id')
msft chat send "$chatId" "Automated message"
```

## Output Formats

```bash
msft mail list                  # Human-readable table (default)
msft mail list --plain          # TSV for scripts
msft mail list --json           # JSON for automation

# JSON with jq
msft mail search 'is:unread' --json | jq -r '.[].id'
msft calendar events --json | jq -r '.[] | "\(.start) - \(.subject)"'
```

## Daily Digest

```bash
#!/bin/bash
set -euo pipefail

TODAY=$(date +%Y-%m-%d)

echo "CALENDAR"
echo "--------"
msft calendar events --from "${TODAY}T00:00:00" --to "${TODAY}T23:59:59" 2>/dev/null || echo "No events"
echo

echo "UNREAD"
echo "------"
msft mail list --unread --max 10 2>/dev/null || echo "None"
echo

echo "DRAFTS"
echo "------"
msft mail list --folder=drafts --max 5 2>/dev/null || echo "None"
```

## Notes

- User lookup requires email addresses (no name search)
- HTML message bodies are converted to Markdown by default
- Use `--raw-html` to keep HTML in mail output
- Datetime format: ISO 8601 (e.g., `2026-01-07T10:00:00`)
