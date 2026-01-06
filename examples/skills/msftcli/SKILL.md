---
name: msftcli
description: Microsoft 365 CLI for Outlook mail, calendar, and Teams chat. Use when sending Teams messages, creating email drafts, managing calendar events, or interacting with Microsoft 365.
---

# msftcli

CLI for Microsoft 365 via Microsoft Graph API.

## Examples

```bash
msft mail list --folder=inbox
msft mail search 'from:jane@company.com subject:report'
msft mail get <messageId>
msft mail draft new --to x@company.com --subject "Hi" --body "Text"
msft mail draft reply <messageId> --body "Thanks"

msft calendar events --from 2026-01-07T00:00:00 --to 2026-01-07T23:59:59
msft calendar create --subject "Meeting" --start <datetime> --end <datetime>
msft calendar free-busy --start <datetime> --end <datetime>

msft chat list
msft chat new john@company.com --message "Quick question"
msft chat send <chatId> "Your message"
```

Use `--json` for parseable output, `--help` on any command for options.

See [references/examples.md](references/examples.md) for KQL search syntax, draft workflows, calendar operations.
