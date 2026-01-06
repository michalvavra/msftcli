# OAuth2 App Setup (Azure AD)

This guide walks through creating a Microsoft Entra (Azure AD) app registration for msftcli.

## 1) Create an app registration

1. Open https://portal.azure.com/
2. Search for App registrations and click New registration
3. Name: msftcli (or any name you prefer)
4. Supported account types:
   - Accounts in any organizational directory and personal Microsoft accounts
5. Redirect URI:
   - Platform: Public client/native
   - URI: http://localhost:53134/callback
6. Click Register

## 2) Enable public client flow

1. In the app overview, copy the Application (client) ID
2. In the app overview, copy the Directory (tenant) ID if you want to lock to a single tenant

If you see this error during login:

```
The request is not valid for the application's 'userAudience' configuration...
```

Make sure your app is set to Accounts in any organizational directory and personal Microsoft accounts. This is required when using the tenant: "common" endpoint.

3. Go to Manage, Authentication
4. Under Settings, enable Allow public client flows
5. Click Save

## 3) Add Microsoft Graph permissions

Go to Manage, API permissions, Add a permission, Microsoft Graph, Delegated permissions.

Recommended minimum:
- Mail.Read
- Mail.Send
- Calendars.ReadWrite
- User.Read
- offline_access

If you want read-only calendar access, use Calendars.Read instead of Calendars.ReadWrite.

Click Grant admin consent if your tenant requires it.

## 4) Create local config

Create:

```
$(os.UserConfigDir())/msftcli/config.json
```

Example:

```json
{
  "client_id": "YOUR-APP-CLIENT-ID",
  "tenant": "common",
  "redirect_uri": "http://localhost:53134/callback",
  "default_account": "you@company.com"
}
```

`tenant` can be:
- common (default, personal plus work)
- organizations (work or school only)
- your tenant ID (lock to a single tenant)

### OS-specific config locations

- macOS: ~/Library/Application Support/msftcli/config.json
- Linux: $XDG_CONFIG_HOME/msftcli/config.json or ~/.config/msftcli/config.json
- Windows: %AppData%\msftcli\config.json
