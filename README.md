<p align="center">
  <img src="winres/icon256.png" width="96" alt="StorageSense X logo">
</p>

<h1 align="center">StorageSense X</h1>

<p align="center">
  <b>Free, open-source storage analyzer, app manager and cleaner for Windows 10 &amp; 11.</b><br>
  See exactly what fills your drive, find hidden apps and leftovers, and clean safely.
</p>

<p align="center">
  <a href="https://github.com/farzankhanx/StorageSenseX/releases/latest"><b>⬇ Download for Windows</b></a> ·
  <a href="https://farzankhan.com">Website</a> ·
  <a href="https://github.com/farzankhanx/StorageSenseX/issues">Report a problem</a>
</p>

![Dashboard](screenshots/dashboard.jpg)

## Features

| Tool | What it does |
|---|---|
| **Dashboard** | Drives, used / free space, RAM, and one-click *quick wins* (temp files, Recycle Bin, update cache, hibernation file, Windows.old). |
| **Storage Explorer** | Fast full-drive scan. Browse folder → file with sizes, see the largest files and space used by file type. Recycle, permanent or force delete. |
| **Installed Apps** | Every app in one list — including apps hidden from Settings and portable/unregistered programs. Digital-signature check (Official / Unofficial / Suspicious), real folder size, normal Uninstall or **Force Remove**. |
| **Leftover Folders** | Finds folders in Program Files, AppData and ProgramData that no longer belong to any installed app, with a confidence score. |
| **Cleaner** | Temp files, Windows Update cache, crash dumps, logs, thumbnail and shader caches, browser caches (Chrome, Edge, Brave, Opera, Firefox), app caches, Adobe media cache, developer caches, Windows.old. Passwords and history stay safe. |
| **Startup & Speed** | Turn startup apps on/off, free RAM, flush DNS, switch power plan, hibernation on/off, optimize drive (TRIM/defrag), SFC & DISM repair, restart Explorer. |
| **Drivers** | View-only list with WHQL / signed / unsigned status. Drivers are never deleted. |
| **Multi-language** | English, हिन्दी, اردو, العربية, Русский, Español, Français, Português — with right-to-left layout for Urdu and Arabic. |

## Screenshots

| Installed Apps | Storage Explorer |
|---|---|
| ![Installed apps](screenshots/installed-apps.jpg) | ![Storage explorer](screenshots/storage-explorer.jpg) |
| **Cleaner** | **Leftover Folders** |
| ![Cleaner](screenshots/cleaner.jpg) | ![Leftover folders](screenshots/leftover-folders.jpg) |
| **Startup & Speed** | **Drivers** |
| ![Startup and speed](screenshots/startup-speed.jpg) | ![Drivers](screenshots/drivers.jpg) |
| **Hindi** | **Arabic (RTL)** |
| ![Hindi](screenshots/hindi.jpg) | ![Arabic](screenshots/arabic-rtl.jpg) |

## Download & run

1. Download `StorageSenseX-v2.0.0-win64.zip` from [Releases](https://github.com/farzankhanx/StorageSenseX/releases/latest) and unzip it.
2. Double-click `StorageSenseX.exe` and allow the administrator prompt.
3. That's it — no installation. Settings are kept in `%LOCALAPPDATA%\StorageSenseX`.

**Requirements:** Windows 10 or 11, 64-bit. The window uses Microsoft Edge WebView2, which is already part of Windows 11 and most Windows 10 PCs; if it is missing, the app opens in your default browser instead.

> Windows SmartScreen may warn because the app is new and not code-signed. Click **More info → Run anyway**, or build it yourself from source (below).

## Safety

- The Windows folder, drive roots, core user folders and drivers are always protected.
- Runtimes (Visual C++, .NET), PC-vendor tools and Windows system apps are locked unless you turn on **Expert Mode**.
- Three delete modes: **Recycle Bin** (undoable), **Permanent**, and **Force** (closes programs, takes ownership, schedules locked files for deletion on restart).
- Everything runs locally. The app starts a private server on `127.0.0.1` with a random token; nothing is uploaded or tracked.

## Build from source

Requires Go 1.24+.

```bash
go install github.com/tc-hib/go-winres@latest
go-winres make --arch amd64          # icon, manifest (admin), version info
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o StorageSenseX.exe .
```

On Linux/macOS you can preview the UI with mock data: `SSX_NOWINDOW=1 go run .` and open the printed URL.

## Project layout

```
main.go        HTTP API + app entry
scan.go        parallel drive scanner
core.go        apps, leftovers, cleaner, delete engine
win_*.go       Windows: registry, Store apps, signatures, services, power, repair tools
other.go       mock data for non-Windows preview
ui/            HTML / CSS / JS interface + i18n.js translations
winres/        icon, manifest and version info
```

Want to add a language? Add a column to `ui/i18n.js` (same order as the English list) and open a pull request.

## Author

Made by **Farzan Khan** — [farzankhan.com](https://farzankhan.com) · [GitHub](https://github.com/farzankhanx)

Released under the [MIT License](LICENSE).
