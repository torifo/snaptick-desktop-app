# ⏱️ SnapTick (日本語)

[![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)](https://golang.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Wails v3](https://img.shields.io/badge/Wails_v3-red?style=flat)](https://wails.io/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](./LICENSE)

> **3秒クイックスタート** | **超軽量（メモリ50MB以下）** | **メニューバー/システムトレイ常駐** | **クロスプラットフォーム（macOS / Windows）**

---

<div align="center">

**Idioma / Language / 语言 / Dil / Языク / Ngôn ngữ**

[English](./README.md) | **日本語**

</div>

---

SnapTickは、ディープワーク（集中状態）を大切にするPC作業者のための、超軽量・ミニマルなデスクトップタイマーアプリです。デフォルトの時計アプリとは異なり、メニューバー（macOS）またはシステムトレイ（Windows）に常駐し、グローバルショートカットから一瞬で起動します。

## ✨ 主な機能 (MVP)
- **インスタント起動**: `Cmd+Shift+T` (macOS) / `Ctrl+Shift+T` (Windows) で、枠のないミニマルなUIが一瞬でポップアップ。
- **1アクション開始**: マウスを使わず、キーボードの `1`, `2`, `3`, `4` を押すだけで、プリセットスロット A〜D（初期値 5分・10分・15分・20分）のタイマーを即座に開始。
- **設定変更**: Settings画面（ヘッダの⚙ボタンまたはトレイメニューから起動）で、4つのプリセット時間、グローバルショートカット、Light/Darkテーマを変更可能。
- **圧倒的な軽さ**: Go (Wails v3) と生のTypeScriptを採用。肥大化したUIフレームワークを一切排除。
- **OS標準通知**: タイムアップ時は、OSネイティブのデスクトップ通知と音でお知らせ。

## 🛠️ 技術スタック
- **バックエンド**: Go (Wails v3)
- **フロントエンド**: HTML5 / CSS3 / Vanilla TypeScript

## 🚀 開発の始め方
```bash
npm install
./scripts/package-macos.sh
open -n build/SnapTick.app
```
