# msftcli

Microsoft 365 in your terminal. CLI for Outlook Mail, Calendar, and Teams Chat via Microsoft Graph.

Human-readable output by default, `--json` for automation and AI coding agents.

## Installation

From source

```bash
git clone <repo>
cd msftcli
go install ./cmd/msft
```

Make sure `$GOPATH/bin` (typically `$HOME/go/bin`) is in your `PATH`.

## Setup

1. Register a public client app in Azure AD with redirect URI `http://localhost:53134/callback`.
2. Enable Allow public client flows.
3. Add delegated permissions: `Mail.Read`, `Mail.Send`, `Calendars.ReadWrite`, `Chat.ReadWrite`, `User.Read`, `offline_access`.
4. Configure your domain:

```bash
msft config domain add @company.com --client-id=YOUR-APP-CLIENT-ID --tenant=YOUR-TENANT-ID
```

For confidential clients (with a client secret):

```bash
msft config domain set-secret @company.com
# Prompts for secret with hidden input
```

### Multi-Domain Setup

Different Microsoft tenants require different OAuth app registrations. Configure each domain separately:

```bash
# Personal Microsoft accounts
msft config domain add @outlook.com --client-id=PERSONAL-APP-ID --tenant=common

# Work account
msft config domain add @company.com --client-id=COMPANY-APP-ID --tenant=company-tenant-guid

# View all domains
msft config domain list
```

When you run `msft auth login user@company.com`, the CLI automatically uses the OAuth config for `@company.com`.

### Legacy Setup

Single-domain config via config.json is still supported:

```json
{
  "client_id": "YOUR-APP-CLIENT-ID",
  "tenant": "common",
  "redirect_uri": "http://localhost:53134/callback"
}
```

## Usage

```bash
msft auth login you@company.com

# Mail
msft mail search "from:someone subject:report"
msft mail get <message-id>
msft mail draft new --to a@b.com --subject "Draft" --body "Hi"
msft mail draft reply <message-id> --body "Thanks"

# Calendar
msft calendar events
msft calendar create --subject "Meeting" --start 2026-01-07T10:00:00 --end 2026-01-07T11:00:00
msft calendar free-busy --start 2026-01-07T09:00:00 --end 2026-01-07T17:00:00

# Teams Chat
msft chat list
msft chat new colleague@company.com --message "Quick question"
msft chat messages <chat-id>
msft chat send <chat-id> "Your message"
```

Use `--account you@company.com` to specify account (or set default with `msft config set-account`).

## Output

- Default: human-readable tables and key-value output
- `--plain`: TSV or plain text for scripts
- `--json`: JSON output wrapped in an envelope

HTML message bodies are converted to Markdown by default for both human and JSON output. Use `--raw-html` to keep HTML.

## Configuration

Configuration is stored in:
- macOS: `~/Library/Application Support/msftcli/config.json`
- Linux: `~/.config/msftcli/config.json`
- Windows: `%AppData%\msftcli\config.json`

Secrets (tokens, client secrets) are stored in the system keyring.

### Domain Configuration

```bash
msft config domain add @company.com --client-id=xxx [--tenant=yyy]
msft config domain set-secret @company.com   # prompts for secret
msft config domain list
msft config domain show @company.com
msft config domain remove @company.com
```

### Default Account

```bash
msft config set-account
msft config get-account
msft config show
```

Resolution order for the account:
1. `--account`
2. `MSFT_ACCOUNT`
3. `MSFT_DEFAULT_ACCOUNT`
4. Default account set with `msft config set-account`
5. Last account used in `msft auth login`

Environment variables:
- `MSFT_ACCOUNT`: force account selection
- `MSFT_DEFAULT_ACCOUNT`: default account for the config command

## Development

```bash
go build -o bin/msft ./cmd/msft
./bin/msft --help
go test ./...
```

## References

Microsoft Graph docs: https://learn.microsoft.com/graph
