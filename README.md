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

## 🚀 Getting Started (Development)
```bash
npm install
./scripts/package-macos.sh
open -n build/SnapTick.app
```
