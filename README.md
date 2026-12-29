# kgmail 📬

A lightweight, high-performance Multi-Account Email Manager and native **Model Context Protocol (MCP)** server written in Go.

`kgmail` provides a unified command-line tool and an ultra-fast MCP stdio server for AI coding assistants (Claude Desktop, Google Antigravity / Gemini CLI, Claude Code, VS Code, Cursor).

---

## ✨ Features

- **⚡ Blazing Fast**: Single native Go binary, instant startup (<10ms), zero Python / runtime dependencies.
- **🤖 Native MCP Server**: Exposes 6 comprehensive tools over standard input/output (`stdio`) using the official Go MCP SDK (`github.com/mark3labs/mcp-go`).
- **🛡️ Safe Read-Only (PEEK)**: Always inspects emails using `BODY.PEEK` and opens mailboxes in `ReadOnly` mode. Messages are **never** accidentally marked as read.
- **🌐 Multi-Account Support**: Manage multiple accounts simultaneously across **Gmail**, **Zoho**, **Outlook / Office 365**, and custom IMAP/SMTP providers.
- **📄 Smart MIME & HTML Stripping**: Cleanly converts complex HTML emails and multipart attachments into readable plain text while filtering out MIME boundary noise and script tags.
- **📤 SMTP Email Dispatch**: Built-in support for sending emails via SMTP (supports STARTTLS on port 587 and SSL on port 465).
- **🔄 Auto-Compatibility**: Reads configuration from `~/.kgmail/config.json`, legacy `~/.config/mail-mcp/accounts.json`, or environment variables `KGMAIL_CONFIG` / `EMAIL_MCP_CONFIG`.

---

## 🛠️ MCP Tools Exposed

| Tool | Description | Parameters |
| :--- | :--- | :--- |
| `list_accounts` | Lists all configured accounts and tests IMAP connection health | None |
| `get_unread_emails` | Fetches recent unread emails across one or all accounts in safe PEEK mode | `account` (default: `"all"`), `limit` (default: 10), `folder` (default: `"INBOX"`) |
| `search_emails` | Searches emails by keyword and/or filters (`from`, `unread_only`, `has_attachments`, `since`, `before`) in safe read-only mode | `query`, `from`, `unread_only`, `has_attachments`, `since`, `before`, `account`, `limit`, `folder` |
| `read_email` | Retrieves full headers, recipients, and sanitized body for an email by ID | `account` *(required)*, `message_id` *(required)*, `folder`, `max_length` |
| `download_attachment` | Downloads a named attachment to an allowed local folder (default: `~/Downloads`) without marking the email read or overwriting existing files | `account` *(required)*, `message_id` *(required)*, `filename` *(required)*, `folder`, `save_dir` |
| `list_folders` | Lists all available mailboxes/folders for an account (e.g. INBOX, Sent, Archive, Spam) | `account` *(required)* |
| `move_emails` | Moves emails into another folder to organize the mailbox; unread status is preserved and moves are reversible | `account` *(required)*, `message_ids` *(required)*, `destination` *(required)*, `folder`, `create_if_missing` |
| `create_folder` | Creates a mail folder; use `/` for nested folders (e.g. `Receipts/2026`) | `account` *(required)*, `name` *(required)* |
| `mark_as_read` | Marks one or more emails as read; reversible with `mark_as_unread` | `account` *(required)*, `message_ids` *(required)*, `folder` |
| `mark_as_unread` | Marks one or more emails as unread; reversible with `mark_as_read` | `account` *(required)*, `message_ids` *(required)*, `folder` |
| `create_draft` | Saves an email (or threaded reply with `in_reply_to`) as a draft without sending it | `account` *(required)*, `to` *(required)*, `subject` *(required)*, `body` *(required)*, `cc`, `bcc`, `is_html`, `in_reply_to`, `attachments` |
| `send_email` | Sends an email via SMTP or Microsoft Graph (supports threaded replies via `in_reply_to` on both). Annotated as destructive so MCP clients can ask before sending | `account` *(required)*, `to` *(required)*, `subject` *(required)*, `body` *(required)*, `cc`, `bcc`, `is_html`, `in_reply_to`, `attachments` |

---

## 🚀 Installation

### 1. Download a Release Binary

Prebuilt binaries for macOS, Linux and Windows are attached to each [GitHub release](https://github.com/karangoel59-dev/kgmail/releases/latest), along with a `SHA256SUMS` file.

```bash
# macOS on Apple Silicon (use kgmail-darwin-amd64 on Intel Macs, kgmail-linux-amd64 on Linux)
curl -LO https://github.com/karangoel59-dev/kgmail/releases/latest/download/kgmail-darwin-arm64
chmod +x kgmail-darwin-arm64
xattr -d com.apple.quarantine kgmail-darwin-arm64 2>/dev/null  # macOS only: allow the unsigned binary
sudo mv kgmail-darwin-arm64 /usr/local/bin/kgmail
```

### 2. Build and Install from Source

```bash
git clone https://github.com/karangoel59-dev/kgmail.git
cd kgmail
go build -o kgmail .
sudo mv kgmail /usr/local/bin/kgmail
```

Or install using Go:

```bash
go install github.com/karangoel59-dev/kgmail@latest
```

---

## ⚙️ Configuration

`kgmail` looks for configuration in the following order:
1. Environment variable `$KGMAIL_CONFIG`
2. Environment variable `$EMAIL_MCP_CONFIG`
3. Primary path: `~/.kgmail/config.json`
4. Fallback/Legacy path: `~/.config/mail-mcp/accounts.json`

### Example Configuration (`~/.kgmail/config.json`)

```json
{
  "accounts": {
    "google": {
      "provider": "gmail",
      "host": "imap.gmail.com",
      "port": 993,
      "ssl": true,
      "username": "myemail@gmail.com",
      "password": "your-16-char-app-password",
      "enabled": true
    },
    "zoho": {
      "provider": "zoho",
      "host": "imap.zoho.in",
      "port": 993,
      "ssl": true,
      "username": "user@zohomail.in",
      "password": "your-zoho-app-password",
      "enabled": true
    },
    "work": {
      "provider": "office365",
      "username": "user@company.com",
      "tenant_id": "your-azure-tenant-id-or-common",
      "client_id": "your-azure-app-client-id",
      "enabled": true
    }
  }
}
```

> **Note for Gmail Users**: Gmail requires an **App Password** (generated under Google Account > Security > 2-Step Verification > App Passwords). Spaces in 16-character app passwords are automatically stripped.

### 📎 Attachments

`send_email` and `kgmail send --attach` attach local files (up to 18 MB in total; 3 MB for Microsoft Graph accounts).

Because an AI agent decides which files to attach, the MCP tool only accepts files inside these folders, never hidden files or folders (such as `~/.ssh` or `~/.kgmail`), and checks the real path after following symlinks:

`~/Downloads`, `~/Documents`, `~/Desktop`, `~/.workspace-mcp/attachments` (where the Google Drive MCP server saves downloads)

To use different folders, set `attachment_dirs` at the top level of the config (this replaces the defaults):

```json
{
  "attachment_dirs": ["~/Documents", "~/Work/outbox"],
  "accounts": { ... }
}
```

The CLI (`kgmail send --attach`) is run by you directly, so it can attach any readable file.

### 🏢 Microsoft 365 / Exchange Online OAuth 2.0 (Azure AD)

Since Microsoft disabled Basic Auth / App Passwords for Exchange Online, organizational Microsoft 365 accounts use **OAuth 2.0 (XOAUTH2)** via Azure AD:

1. **Register an Azure AD App** at [portal.azure.com](https://portal.azure.com) → **Microsoft Entra ID** → **App registrations** → **New registration**:
   - Supported account types: *Accounts in this organizational directory only* (single tenant) or *Any Azure AD directory* (multi-tenant).
   - Under **Authentication** → **Advanced settings** → **Allow public client flows**: Select **Yes**.
2. **Add Delegated API Permissions**:
   - Under **API permissions** → **Add a permission** → **APIs my organization uses** (search `Office 365 Exchange Online` or add via Microsoft Graph):
     - `IMAP.AccessAsUser.All` (Read/write access to mailboxes via IMAP)
     - `SMTP.Send` (Send mail on behalf of signed-in user)
     - `offline_access` (Maintain access to data you have given it access to / refresh tokens)
   - Grant admin consent if required by your tenant policy.
3. **Add Account to kgmail**:
   ```bash
   kgmail add-account work --provider office365 \
     --user karan.goel@chat360.io \
     --client-id <YOUR_CLIENT_ID> \
     --tenant-id <YOUR_TENANT_ID>
   ```
4. **Authenticate via Browser**:
   `kgmail` initiates the device-code flow:
   ```bash
   kgmail auth-microsoft work
   ```
   Open `https://microsoft.com/devicelogin`, enter the user code shown in terminal, and log in with your work email. `kgmail` automatically stores the access/refresh tokens and silently refreshes them before expiration.

---

## 💻 CLI Usage

```bash
# Check connectivity and list configured accounts
kgmail list

# Fetch recent unread emails across all accounts (or a specific account)
kgmail unread
kgmail unread google --limit 5

# Search emails by keyword and/or filters
kgmail search "invoice"
kgmail search --from boss@example.com --unread --has-attachments --since 2026-12-01

# Read an email or download an attachment
kgmail read google 197
kgmail download google 197 report.pdf --dir ~/Downloads

# List folders / mailboxes
kgmail folders google

# Organize: move emails into a folder (IDs from unread/search; --create makes the folder if missing)
kgmail move google 1234,1235 Receipts --create
kgmail move google 88 INBOX --folder Receipts
kgmail mark-read google 1234,1235
kgmail mark-unread google 1234 --folder Receipts
kgmail mkdir work "Projects/2026"

# Save a draft without sending (supports --in-reply-to and --attach)
kgmail draft --account work --to colleague@example.com --subject "Re: Update" --body "Draft reply." --in-reply-to "<original-message-id@example.com>"

# Send an email via SMTP or Microsoft Graph
kgmail send --account google --to colleague@example.com --subject "Meeting update" --body "See you at 3 PM."

# Attach files (repeat --attach for several)
kgmail send --account google --to a@example.com --subject "Report" --body "Attached." --attach ~/Documents/report.pdf --attach ~/Downloads/chart.png

# Send with Cc/Bcc, or as a threaded reply (SMTP accounts)
kgmail send --account google --to a@example.com --cc b@example.com --bcc c@example.com --subject "Hi" --body "Hello"
kgmail send --account google --to a@example.com --subject "Re: Hi" --body "Thanks!" --in-reply-to "<original-message-id@example.com>"

# Add or update an account via CLI
kgmail add-account work --provider gmail --user user@company.com --password <token>

# Remove an account
kgmail remove-account work

# Run as native MCP Server
kgmail mcp
```

---

## 🔌 MCP Client Configuration

### Claude Desktop
Add to `~/Library/Application Support/Claude/claude_desktop_config.json`:
```json
{
  "mcpServers": {
    "kgmail": {
      "command": "/usr/local/bin/kgmail",
      "args": ["mcp"]
    }
  }
}
```

### Google Antigravity / Gemini CLI
Add to `~/.gemini/config/mcp_config.json`:
```json
{
  "mcpServers": {
    "kgmail": {
      "command": "/usr/local/bin/kgmail",
      "args": ["mcp"]
    }
  }
}
```

### Claude Code
Add to `~/.claude.json`:
```json
{
  "mcpServers": {
    "kgmail": {
      "command": "/usr/local/bin/kgmail",
      "args": ["mcp"]
    }
  }
}
```

---

## 🧪 Testing

Run automated tests:
```bash
go test -v ./...
```

---

## 📄 License

MIT License. See [LICENSE](LICENSE) for details.

---

## 📦 Releasing

Releases are built by GitHub Actions ([`.github/workflows/release.yml`](.github/workflows/release.yml)):

1. Bump `const version` in `main.go` and merge it to `main`.
2. Tag the commit and push the tag: `git tag -a v2.4.0 -m v2.4.0 && git push origin v2.4.0`.
3. The workflow runs the tests, checks the tag matches `main.go`, builds binaries for macOS, Linux and Windows, and publishes the release with generated notes and checksums.
