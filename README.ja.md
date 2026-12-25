# ⏱️ SnapTick (日本語)

[![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)](https://golang.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Wails v3](https://img.shields.io/badge/Wails_v3-red?style=flat)](https://wails.io/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](./LICENSE)

> **3秒クイックスタート** | **超軽量（メモリ50MB以下）** | **メニューバー/システムトレイ常駐** | **クロスプラットフォーム（macOS / Windows）**

---

<div align="center">

**Idioma / Language / 语言 / Dil / Язык / Ngôn ngữ**

[English](./README.md) | **日本語**

</div>

---

SnapTickは、ディープワーク（集中状態）を大切にするPC作業者のための、超軽量・ミニマルなデスクトップタイマーアプリです。デフォルトの時計アプリとは異なり、メニューバー（macOS）またはシステムトレイ（Windows）に常駐し、アイコンをクリックするだけで開きます。

## ✨ 主な機能 (MVP)
- **インスタント起動**: メニューバー（macOS）またはシステムトレイ（Windows）のアイコンをクリックすると、枠のないミニマルなUIが一瞬でポップアップ。
- **1アクション開始**: マウスを使わず、キーボードの `1`, `2`, `3`, `4` を押すだけで、プリセットスロット A〜D（初期値 5分・10分・15分・20分）のタイマーを即座に開始。
- **設定変更**: Settings画面（ヘッダの⚙ボタンまたはトレイメニューから起動）で、4つのプリセット時間、キーボードショートカット、Light/Darkテーマを変更可能。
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

SnapTick はメニューバーに常駐します（Dockアイコンなし）。

### ソースからビルド
Windows・開発時はローカルでビルドします（すぐ終わります）。

**前提ツール:** [Go](https://go.dev/dl/) 1.26 以降、[Node.js](https://nodejs.org/) 20 以降（npm 同梱）。

#### macOS
```bash
git clone https://github.com/torifo/snaptick-desktop-app.git
cd snaptick-desktop-app
npm install
./scripts/package-macos.sh
```
このスクリプトが、フロントとバイナリをビルドし、`SnapTick.app` を作って起動します。SnapTick はメニューバーに常駐します（Dockアイコンなし）。スクリプトは実行のたびに**既存インスタンスを閉じてから再起動**するので、アイコンは重複しません。

#### Windows
```bash
git clone https://github.com/torifo/snaptick-desktop-app.git
cd snaptick-desktop-app
npm install
npm run build
go build -o snaptick.exe .
./snaptick.exe
```
SnapTick はシステムトレイに常駐します。

### 使い方
1. メニューバー（macOS）またはシステムトレイ（Windows）の SnapTick のアイコンをクリックして、タイマーを開く。
2. `1`〜`4` でプリセットスロット **A〜D**（初期値 5 / 10 / 15 / 20 分）を開始。
3. `Space` で一時停止/再開、`Esc` でキャンセルまたはウィンドウを隠す。ウィンドウが前にあるときは、`Cmd+Shift+T`（macOS）/ `Ctrl+Shift+T`（Windows）でも隠せます。
4. ⚙ボタンからプリセット時間・キーボードショートカット・テーマを変更。

## 🧑‍💻 開発
ビルド済みフロントを埋め込む構成のため、UIを変更したら再ビルドが必要です。macOS では、次のスクリプトが再ビルドし、既存インスタンスを置き換えて起動します:
```bash
./scripts/package-macos.sh
```
Windows では、SnapTick を終了してから、[Windows の手順](#windows)の最後の 3 行をもう一度実行します。

ブラウザでUIだけを素早くプレビューするとき（バックエンド呼び出しは不可）:
```bash
npm run dev
```

## 🗑️ アンインストール
SnapTick は設定を単一のJSONファイルに保存するだけで、それ以外は自己完結しています。

**macOS — Homebrewで入れた場合**

SnapTick を終了し、アプリ・保存済み設定・tap を消します。設定を残すときは `--zap` を外してください。
```bash
osascript -e 'quit app "SnapTick"'
brew uninstall --zap --cask torifonium/snaptick/snaptick
brew untap torifonium/snaptick
```

**macOS — 手動で入れた場合**

SnapTick を終了し、アプリと保存済み設定を消します。ほかの場所に置いたときは、パスを合わせてください。
```bash
osascript -e 'quit app "SnapTick"' 2>/dev/null || pkill -x SnapTick
rm -rf /Applications/SnapTick.app
rm -rf ~/Library/Application\ Support/SnapTick
```
ソースからビルドした場合は、クローンした `snaptick-desktop-app` フォルダも消してください。

**Windows**

コマンドプロンプトで `snaptick.exe` のあるフォルダに移り、SnapTick を終了して、バイナリと保存済み設定を消します。
```bat
taskkill /IM snaptick.exe /F
del snaptick.exe
rmdir /S /Q "%AppData%\SnapTick"
```
クローンした `snaptick-desktop-app` フォルダも消してください。

## ライセンス

[MIT](LICENSE) © 2026 torifo
