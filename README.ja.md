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

## 🚀 クイックスタート

### Homebrewでインストール（macOS 12 以降、推奨）
```bash
brew install --cask torifonium/snaptick/snaptick
```
`SnapTick.app` が `/Applications` に入ります。まだ公証(notarize)していないため、初回はダウンロード隔離属性を外して開きます:
```bash
xattr -dr com.apple.quarantine /Applications/SnapTick.app
open /Applications/SnapTick.app
```

配布元（tap）と、新しい版への上げ方: [torifonium/homebrew-snaptick](https://github.com/torifonium/homebrew-snaptick)

### ダウンロードして実行 — macOS（ビルド不要）
macOS 12 以降の、Apple Silicon・Intel Mac の両方で動作します（universalバイナリ）。

1. [最新リリース](https://github.com/torifo/snaptick-desktop-app/releases/latest) から `SnapTick-macOS-universal.zip` をダウンロード。
2. 解凍し、`SnapTick.app` を `/Applications`（など好きな場所）へ移動。
3. まだ公証(notarize)していないため、初回はダウンロード隔離属性を外して開きます:
   ```bash
   xattr -dr com.apple.quarantine /Applications/SnapTick.app
   open /Applications/SnapTick.app
   ```
   （または `SnapTick.app` を右クリック →**開く** で確認）

SnapTick はメニューバーに常駐します（Dockアイコンなし）。

### ソースからビルド
Windows・開発時はローカルでビルドします（すぐ終わります）。

**前提ツール:** [Go](https://go.dev/dl/) 1.26 以降、[Node.js](https://nodejs.org/) 20 以降（npm 同梱）。

#### macOS
```bash
git clone https://github.com/torifo/snaptick-desktop-app.git
cd snaptick-desktop-app
npm install
./scripts/package-macos.sh      # フロント＋バイナリをビルドし、SnapTick.app を生成・起動
```
SnapTick はメニューバーに常駐します（Dockアイコンなし）。スクリプトは実行のたびに**既存インスタンスを閉じてから再起動**するので、アイコンは重複しません。署名なしアプリをmacOSがブロックする場合は `build/SnapTick.app` を右クリック →**開く**。

#### Windows
```bash
git clone https://github.com/torifo/snaptick-desktop-app.git
cd snaptick-desktop-app
npm install
npm run build                   # フロントをビルド（バイナリに埋め込まれる）
go build -o snaptick.exe .
./snaptick.exe
```
SnapTick はシステムトレイに常駐します。

### 使い方
1. `Cmd+Shift+T`（macOS）/ `Ctrl+Shift+T`（Windows）でタイマーをポップアップ。
2. `1`〜`4` でプリセットスロット **A〜D**（初期値 5 / 10 / 15 / 20 分）を開始。
3. `Space` で一時停止/再開、`Esc` でキャンセルまたはウィンドウを隠す。
4. ⚙ボタンからプリセット時間・グローバルショートカット・テーマを変更。

## 🧑‍💻 開発
ビルド済みフロントを埋め込む構成のため、UIを変更したら再ビルドが必要です:
```bash
./scripts/package-macos.sh   # 再ビルドして既存インスタンスを置き換え起動（macOS）
npm run dev                  # ブラウザでUIだけを素早くプレビュー（バックエンド呼び出しは不可）
```

## 🗑️ アンインストール
SnapTick は設定を単一のJSONファイルに保存するだけで、それ以外は自己完結しています。

**macOS — Homebrewで入れた場合**
```bash
osascript -e 'quit app "SnapTick"'                         # アプリを終了
brew uninstall --zap --cask torifonium/snaptick/snaptick   # アプリと保存済み設定を削除（設定を残すなら --zap を外す）
brew untap torifonium/snaptick                             # tapも外す
```

**macOS — 手動で入れた場合**
```bash
osascript -e 'quit app "SnapTick"' 2>/dev/null || pkill -x SnapTick   # アプリを終了
rm -rf /Applications/SnapTick.app                                     # アプリを削除（置いた場所に合わせる）
rm -rf ~/Library/Application\ Support/SnapTick                        # 保存済み設定を削除
rm -rf path/to/snaptick-desktop-app                                  # クローンしたリポジトリを削除（ソースからビルドした場合）
```

**Windows**
```powershell
taskkill /IM snaptick.exe /F                  # アプリを終了
del snaptick.exe                              # バイナリを削除
rmdir /S /Q "%AppData%\SnapTick"              # 保存済み設定を削除
rmdir /S /Q snaptick-desktop-app              # クローンしたリポジトリを削除（ソースからビルドした場合）
```

## ライセンス

[MIT](LICENSE) © 2026 torifo
