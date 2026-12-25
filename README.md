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

SnapTick is an ultra-lightweight, distraction-free desktop timer application designed for professionals who value their deep-work state. Unlike default clock apps, SnapTick stays in your menu bar (macOS) or system tray (Windows) and opens with a single click on its icon.

## ✨ Key Features (MVP)
- **Instant Trigger**: Click the icon in the menu bar (macOS) or system tray (Windows) and the minimalist UI pops up.
- **1-Action Start**: Press `1`, `2`, `3`, or `4` on your keyboard to instantly start preset slots A–D (default 5, 10, 15, 20 minutes) without touching your mouse.
- **Configurable Defaults**: Change the four preset durations, the keyboard shortcut, and the Light/Dark theme from the Settings view (open with the ⚙ button or the tray menu).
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

SnapTick lives in the menu bar — there is no dock icon.

### Build from source
For Windows or development, build it locally (it only takes a moment).

**Prerequisites:** [Go](https://go.dev/dl/) 1.26+ and [Node.js](https://nodejs.org/) 20+ (includes npm).

#### macOS
```bash
git clone https://github.com/torifo/snaptick-desktop-app.git
cd snaptick-desktop-app
npm install
./scripts/package-macos.sh
```
The script builds the frontend and the binary, bundles `SnapTick.app`, and launches it. SnapTick starts in the menu bar (no dock icon). Re-running the script replaces the running instance.

#### Windows
```bash
git clone https://github.com/torifo/snaptick-desktop-app.git
cd snaptick-desktop-app
npm install
npm run build
go build -o snaptick.exe .
./snaptick.exe
```
SnapTick starts in the system tray.

### How to use
1. Click the SnapTick icon in the menu bar (macOS) or system tray (Windows) to pop up the timer.
2. Press `1`–`4` to start preset slots **A–D** (default 5 / 10 / 15 / 20 min).
3. `Space` pauses/resumes, `Esc` cancels the timer or hides the window. While the window is in front, `Cmd+Shift+T` (macOS) / `Ctrl+Shift+T` (Windows) hides it too.
4. Click the ⚙ button to change the presets, the keyboard shortcut, and the theme.

## 🧑‍💻 Development
The app embeds the built frontend, so rebuild it after changing the UI. On macOS, this script rebuilds the app and replaces the running instance:
```bash
./scripts/package-macos.sh
```
On Windows, quit SnapTick, then run the last three commands of the [Windows steps](#windows) again.

For a quick UI-only preview in a browser (backend calls are unavailable):
```bash
npm run dev
```

## 🗑️ Uninstall
SnapTick stores its settings as a single JSON file and is otherwise self-contained.

**macOS — installed via Homebrew**

Quit SnapTick, then remove the app, its saved settings, and the tap. Drop `--zap` to keep the settings.
```bash
osascript -e 'quit app "SnapTick"'
brew uninstall --zap --cask torifonium/snaptick/snaptick
brew untap torifonium/snaptick
```

**macOS — installed manually**

Quit SnapTick, then remove the app and its saved settings. If you put the app somewhere else, change the path.
```bash
osascript -e 'quit app "SnapTick"' 2>/dev/null || pkill -x SnapTick
rm -rf /Applications/SnapTick.app
rm -rf ~/Library/Application\ Support/SnapTick
```
If you built from source, delete the cloned `snaptick-desktop-app` folder too.

**Windows**

In Command Prompt, go to the folder that has `snaptick.exe`, then quit SnapTick and remove the binary and its saved settings.
```bat
taskkill /IM snaptick.exe /F
del snaptick.exe
rmdir /S /Q "%AppData%\SnapTick"
```
Delete the cloned `snaptick-desktop-app` folder too.

## License

[MIT](LICENSE) © 2026 torifo
