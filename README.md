# ⏱️ SnapTick

[![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)](https://golang.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Wails v3](https://img.shields.io/badge/Wails_v3-red?style=flat)](https://wails.io/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](./LICENSE)

> **3-Second Quick Start** | **Lightweight (<50MB Memory)** | **Menu Bar & System Tray Resident** | **Cross-Platform (macOS / Windows)**

---

<div align="center">

**Idioma / Language / 语言 / Dil / Язык / Ngôn ngữ**

**English** | [日本語](./README.ja.md)

</div>

---

SnapTick is an ultra-lightweight, distraction-free desktop timer application designed for professionals who value their deep-work state. Unlike default clock apps, SnapTick stays in your menu bar (macOS) or system tray (Windows) and triggers instantly with a single global shortcut.

## ✨ Key Features (MVP)
- **Instant Trigger**: Open/Close the minimalist UI with `Cmd+Shift+T` (macOS) or `Ctrl+Shift+T` (Windows).
- **1-Action Start**: Press `1`, `2`, `3`, or `4` on your keyboard to instantly start preset slots A–D (default 5, 10, 15, 20 minutes) without touching your mouse.
- **Configurable Defaults**: Change the four preset durations, global shortcut, and Light/Dark theme from the Settings view (open with the ⚙ button or the tray menu).
- **Ultra Lightweight**: Powered by Go (Wails v3) and Vanilla TypeScript. Zero bloated frontend frameworks.
- **Native Notification**: Clean OS-level audio and visual alerts when the time is up.

## 🛠️ Tech Stack
- **Backend**: Go (Wails v3)
- **Frontend**: HTML5 / CSS3 / Vanilla TypeScript

## 🚀 Quick Start

### Install via Homebrew (macOS 12 or later, recommended)
```bash
brew install --cask torifonium/snaptick/snaptick
```
The cask installs `SnapTick.app` into `/Applications`. Because the app is not notarized yet, clear the download quarantine and open it once:
```bash
xattr -dr com.apple.quarantine /Applications/SnapTick.app
open /Applications/SnapTick.app
```

Tap source, including how to update: [torifonium/homebrew-snaptick](https://github.com/torifonium/homebrew-snaptick).

### Download & run — macOS (no build)
Works on macOS 12 or later, on both Apple Silicon and Intel Macs (universal binary).

1. Download `SnapTick-macOS-universal.zip` from the [latest release](https://github.com/torifo/snaptick-desktop-app/releases/latest).
2. Unzip it and move `SnapTick.app` to `/Applications` (or anywhere you like).
3. The app is not notarized yet, so clear the download quarantine and open it once:
   ```bash
   xattr -dr com.apple.quarantine /Applications/SnapTick.app
   open /Applications/SnapTick.app
   ```
   (Or right-click `SnapTick.app` → **Open** and confirm.)

SnapTick lives in the menu bar — there is no dock icon.

### Build from source
For Windows or development, build it locally (it only takes a moment).

**Prerequisites:** [Go](https://go.dev/dl/) 1.26+ and [Node.js](https://nodejs.org/) 20+ (includes npm).

#### macOS
```bash
git clone https://github.com/torifo/snaptick-desktop-app.git
cd snaptick-desktop-app
npm install
./scripts/package-macos.sh      # builds the frontend + binary, bundles SnapTick.app, and launches it
```
SnapTick starts in the menu bar (no dock icon). Re-running the script replaces the running instance. If macOS blocks the unsigned app, right-click `build/SnapTick.app` → **Open**.

#### Windows
```bash
git clone https://github.com/torifo/snaptick-desktop-app.git
cd snaptick-desktop-app
npm install
npm run build                   # build the frontend (embedded into the binary)
go build -o snaptick.exe .
./snaptick.exe
```
SnapTick starts in the system tray.

### How to use
1. Press `Cmd+Shift+T` (macOS) / `Ctrl+Shift+T` (Windows) to pop up the timer.
2. Press `1`–`4` to start preset slots **A–D** (default 5 / 10 / 15 / 20 min).
3. `Space` pauses/resumes, `Esc` cancels the timer or hides the window.
4. Click the ⚙ button to change the presets, the global shortcut, and the theme.

## 🧑‍💻 Development
The app embeds the built frontend, so rebuild after changing the UI:
```bash
npm run build && go build -o snaptick . && ./snaptick   # full app (macOS/Windows)
npm run dev                                              # quick UI-only preview in a browser (backend calls are unavailable)
```

## 🗑️ Uninstall
SnapTick stores its settings as a single JSON file and is otherwise self-contained.

**macOS — installed via Homebrew**
```bash
osascript -e 'quit app "SnapTick"'                         # quit the app
brew uninstall --zap --cask torifonium/snaptick/snaptick   # remove the app and saved settings (drop --zap to keep the settings)
brew untap torifonium/snaptick                             # remove the tap
```

**macOS — installed manually**
```bash
osascript -e 'quit app "SnapTick"' 2>/dev/null || pkill -x SnapTick   # quit the app
rm -rf /Applications/SnapTick.app                                     # remove the app (or wherever you put it)
rm -rf ~/Library/Application\ Support/SnapTick                        # remove saved settings
rm -rf path/to/snaptick-desktop-app                                  # remove the cloned repo (if you built from source)
```

**Windows**
```powershell
taskkill /IM snaptick.exe /F                  # quit the app
del snaptick.exe                              # remove the binary
rmdir /S /Q "%AppData%\SnapTick"              # remove saved settings
rmdir /S /Q snaptick-desktop-app              # remove the cloned repo (if you built from source)
```

## License

[MIT](LICENSE) © 2026 torifo
