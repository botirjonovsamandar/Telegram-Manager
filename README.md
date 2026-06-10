# Telegram Account Control Panel

A **local** desktop manager for your own Telegram accounts/profiles, built with **Go + Wails + React/TypeScript + SQLite**. It organizes 100+ profiles, launches the **official Telegram Desktop** with isolated profile folders, manages proxy metadata, and makes safe whole-folder backups.

> Target OS for the MVP: **Windows 10/11 and Windows Server**. The architecture (provider abstraction + platform layer) is prepared for Linux/macOS later.

---

## What this app does

- **Inventory** of your Telegram profiles: codes (`TG_001`…), titles, names, usernames, masked phone numbers, tags, statuses, notes, favorites.
- **Add account by phone**: creates an isolated profile folder and opens official Telegram Desktop with `-workdir` — *you* log in manually inside Telegram (number, code, 2FA).
- **Import existing Telegram Desktop profiles** (workdir/tdata): link external folder, copy into managed storage, or move with a safety backup first.
- **Import session files you own** as inventory artifacts (secure vault). They are marked **“Not launchable via Telegram Desktop”** — see limitations below.
- **Open one or many profiles**: selected, by tag, favorites — with confirmation, batch-size limit, launch delay, live progress, and per-profile error reporting. The same profile is never started twice.
- **Proxy manager**: SOCKS5 / MTProto (HTTP as metadata only), TCP reachability test, official `tg://socks` / `tg://proxy` deep links (copy or open), bulk assignment to profiles.
- **Backup / restore**: zip + checksum manifest (SHA-256) + metadata JSON; optional AES-256-GCM encryption with a password; restore to a *new* profile, or over an existing one only with double confirmation and an automatic pre-restore safety backup.
- **Launch history** and an **audit log** of every meaningful action.

## What this app does NOT do (by design)

- ❌ No mass messaging, spam, or account "warm-up".
- ❌ No ban/limit evasion, no anti-detect features.
- ❌ No automation inside Telegram — no auto-typed SMS codes, no 2FA handling, no actions on your behalf.
- ❌ No tdata decryption, no session-key extraction, no tdata↔session conversion.
- ❌ No importing sessions you don't own; no session stealing.
- ❌ tdata is treated as an **opaque container** — checked by file *names* only, never parsed.

Use this tool only with accounts you own, in line with Telegram's Terms of Service.

---

## Technical limitations you should know

| Profile source | Can Telegram Desktop open it? | How |
|---|---|---|
| Profile created by this app (`desktop_workdir`) | ✅ | `Telegram.exe -workdir "<folder>"` |
| Imported/linked tdata (`imported_tdata` / `external_tdata`) | ✅ | same `-workdir` mechanism |
| Telethon/Pyrogram `.session`, TDLib binlog (`session_file`) | ❌ | stored as artifact only; a future official-TDLib provider may use some of them |

- **Proxies:** Telegram Desktop has no safe CLI/config way to set a proxy per profile, and this app never edits tdata. The flow is: launch profile → open/copy the official proxy deep link → **you confirm the proxy inside Telegram**. With several instances running, paste the link inside the target window. A TCP test only proves the host:port is reachable — not that Telegram can use it.
- **Launch delay** between batch starts exists to keep your CPU/RAM/disk sane when opening many instances — nothing else.

---

## Requirements

- Windows 10/11 or Windows Server (with [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) — preinstalled on Win 11)
- [Go 1.22+](https://go.dev/dl/)
- [Node.js 18+](https://nodejs.org/) (with npm)
- Official [Telegram Desktop](https://desktop.telegram.org/) installed (or a portable `Telegram.exe`)

## Install Wails CLI

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
# verify (make sure %USERPROFILE%\go\bin is in PATH):
wails doctor
```

## Run in dev mode

```powershell
cd "Tg Manager"
wails dev
```

`wails dev` starts the Vite dev server and opens the app window with hot reload.

## Build a production EXE

```powershell
wails build
# result: .\build\bin\TgAccountControlPanel.exe
```

Run tests:

```powershell
go test ./...
```

## Where to put Telegram.exe

Nothing special — install Telegram Desktop normally. On first run the app auto-detects `Telegram.exe` in the usual locations (`%APPDATA%\Telegram Desktop\`, `Program Files`, …). If you use a portable build, set the full path in **Settings → Telegram.exe path**. A per-profile override is available in profile Details.

---

## How to use

### Add an account by phone
1. **Accounts → + Add account → By phone.**
2. Enter title (required), phone (stored masked), tags/proxy/notes if you like.
3. Click **Create profile** — the app creates `profiles\TG_00X\` and opens Telegram Desktop with that folder.
4. Log in **manually inside Telegram** (number → code → 2FA). When done, set the profile status to *Active* in Details.

### Import tdata
1. **Accounts → + Add account → Import TData.**
2. Browse to a Telegram Desktop profile folder (the one containing `tdata`) or the `tdata` folder itself. The app validates the structure **by file names only**.
3. Choose a mode:
   - **Link external** — files stay where they are;
   - **Copy to managed storage** — source untouched;
   - **Move to managed storage** — a safety backup zip is made *before* anything moves.

### Import a session file
1. **Accounts → + Add account → Import session file.**
2. Pick a `.session`/binlog file **you own**. The app detects the format from the header/extension only.
3. It is copied into managed storage and shown with launchability **Not supported** — Telegram Desktop cannot open such files, and this app will not convert them.

### Assign a proxy
1. **Proxies → + Add proxy** (SOCKS5 needs host/port, MTProto also needs a secret). Secrets are encrypted at rest with Windows DPAPI.
2. Assign: per profile (Details → Proxy) or in bulk (select rows → **Assign proxy**).
3. Apply: **Open with proxy** on a profile — the app launches it and opens the deep link; confirm inside Telegram. Or **Copy deep link** and click it in the right window yourself.

### Open accounts
- **One:** ▶ in the row, or Details → Launch.
- **Several:** select rows → **Open** (a confirmation modal shows the count; launches go sequentially with your configured delay and live progress).
- **By tag:** filter by tag → **Open all “tag”**. **Favorites:** ★ button.
- Limits in **Settings**: max concurrent launches, delay between launches, batch size.

### Backups
- One profile: Details → Backups → **Backup now**. Bulk: select rows → **Backup**.
- A backup = `TG_001_2026-06-10_18-30-00.zip` + `.manifest.json` (per-file SHA-256) + `.meta.json` (code, title, source path, app version, sensitivity warning).
- Backups are refused while the profile is running.
- **Restore to new profile** is the safe default. **Restore over existing** requires typing `RESTORE` and automatically snapshots the current state first.
- Optional encryption: enable in Settings and provide a password per backup (AES-256-GCM, scrypt-derived key). Without the password the backup is **unrecoverable** — there is no reset.

---

## Storing your profiles folder safely

- `tdata` and session files are **live credentials**: anyone who copies them can use your account without a password. Treat the profiles and backups folders like a password vault.
- Keep `profiles\` and `backups\` on an encrypted volume — **BitLocker** (built into Windows Pro) or a **VeraCrypt** container. The app stores them unencrypted on disk (Telegram itself must read tdata), so disk-level encryption is your real protection against theft of the machine/drive.
- **Never share tdata, session files, or backups.** Sending them to anyone = giving away the account, including access to chats and the ability to bypass 2FA-protected login.
- The app's own data (DB, settings, default profiles/backups roots) lives in `%APPDATA%\TgManager\`; proxy passwords/secrets are DPAPI-protected and never shown back in the UI.
- Deleting a profile in the app removes **metadata only** — files on disk are left for you to handle deliberately.

## Project layout

```
main.go / app.go            Wails wiring + SystemService (dialogs, folders, deep links)
internal/
  config/                   app dirs, defaults, Telegram.exe autodetect
  db/                       SQLite open + versioned migrations
  models/                   shared structs (profiles, proxies, backups, …)
  services/                 Profile, Launch, Proxy, TData, SessionFile, Backup,
                            Settings, AuditLog, Dashboard
  platform/                 Windows process launch, DPAPI, Explorer (+ stubs for other OS)
  utils/                    paths/overlap checks, zip, SHA-256 manifests, AES-GCM
frontend/                   React + TypeScript + Vite dashboard UI
```
