# SnapTick Application Spec (MVP)

---

## 1. Overview

### Problem Statement
PC作業者がポモドーロや短時間の集中作業を始めたいとき、現状はOS標準の時計アプリやブラウザ製タイマーを開き、数値を入力し、開始ボタンを押す必要がある。この数秒〜十数秒の操作と画面遷移が「思い立った瞬間の集中状態」を中断させ、計測そのものを習慣化しづらくしている。

### Goal
グローバルショートカット1回でUIを呼び出し、キーボード1キーでタイマーを開始できる「起動から開始まで3秒以内」の体験を提供する。アプリはメニューバー（macOS）/ システムトレイ（Windows）に常駐し、メモリ消費50MB以下の超軽量を維持する。

**成功の定義:**
- ショートカット押下からUI表示までの体感遅延がない（300ms以内）。
- マウスを一切使わずにタイマーを開始・終了できる。
- 常駐時のメモリ使用量が50MB以下。

### Non-Goals

**永続的に対象外（このプロダクトでは作らない）:**
- モバイル対応（iOS / Android）。SnapTickはデスクトップ常駐アプリに特化し、モバイルへは発展させない。
- Linux 対応（当面）。
- トレイアイコンのアニメーション（RunCat風）。デザイン方針として、この種の動的演出は用意しない。
  - ※ 残り時間をメニューバー／トレイに**テキスト表示**することは別物として許容し、MVPの対象とする（FR-10参照）。

**MVPでは対象外（将来バージョンで対応予定 — §4 Roadmap参照）:**
- 作業実績の記録・統計・グラフ表示 → **v2**。
- クラウド同期 / アカウント / 認証機能 → **v2**（実績・統計と同時期）。
- 複数タイマーの同時実行 → **v2**（まず最大2つを想定。Go側の設計で N 個へ拡張可能にしておく）。
- ポーズ／再開、ラップ、繰り返し（リピート） → **v2**（Goの並行処理の強みを活かす）。

### Background
- 既存のメニューバータイマーは多機能ゆえに起動が重い、または設定画面が深い。SnapTickは「単機能・即時性」に振り切ることで差別化する。
- 技術選定として、Electronのようなランタイム肥大を避けるため Go + Wails v3 を採用（詳細は §4 設計判断）。
- 既存リポジトリには `README.md` / `README.ja.md` のみが存在し、コードは未実装の初期状態。本specが実装着手の起点となる。

---

## 2. User Stories

| ID | Persona | Want to | So that |
|----|---------|---------|---------|
| US-01 | 集中したいPC作業者 | グローバルショートカットでタイマーUIを一瞬で呼び出したい | 作業を中断せずに計測を始められる |
| US-02 | キーボード中心の作業者 | 数字キー1つで定番の時間のタイマーを開始したい | マウスに持ち替えずに集中に戻れる |
| US-03 | 常駐アプリを嫌う軽量志向ユーザー | 常駐していてもPCを重くしてほしくない | バッテリーやメモリを気にせず常用できる |
| US-04 | タイマー実行中のユーザー | 時間が来たらOS通知で確実に気づきたい | 別作業に没頭していてもタイムアップを見逃さない |
| US-05 | 走行中のタイマーを止めたいユーザー | 実行中タイマーをキャンセル／リセットしたい | 予定変更時にすぐ計測を中断できる |

### Acceptance Criteria (EARS notation)

**US-01: ショートカットでUI起動**
- WHEN ユーザーが `Cmd+Shift+T`(macOS) / `Ctrl+Shift+T`(Windows) を押下した THE SYSTEM SHALL 最前面にタイマーUIウィンドウを表示しフォーカスする。
- WHEN UIが既に表示されている状態で同ショートカットが再度押下された THE SYSTEM SHALL ウィンドウを非表示（トレイへ収納）にする（トグル動作）。
- WHEN UIが表示された THE SYSTEM SHALL マウス操作なしで数字キー入力を受け付ける状態にする。

**US-02: 1キーでタイマー開始**
- WHEN UI表示中にキー `1` / `2` / `3` / `4` が押下された THE SYSTEM SHALL それぞれプリセットスロット A / B / C / D（初期値 5 / 10 / 15 / 20 分）のタイマーを即座に開始しカウントダウン表示に切り替える。
- WHERE プリセットタイルおよびSettingsの各行 THE SYSTEM SHALL スロット識別子 A〜D を表示し、UIと設定が同じ記号で連動していることを示す。
- IF 既にタイマーが走行中である THEN THE SYSTEM SHALL 新しい数字キー入力で現在のタイマーを破棄し新しい時間で再スタートする。
- WHEN タイマーが開始された THE SYSTEM SHALL 残り時間を `MM:SS` 形式で1秒間隔で更新表示する。
- WHILE タイマーが走行中である THE SYSTEM SHALL メニューバー／トレイにも残り時間をテキスト表示する（アニメーションは行わない）。
- WHEN タイマーが停止またはタイムアップした THE SYSTEM SHALL メニューバー／トレイの表示をアイコンのみに戻す。

**US-03: 軽量常駐**
- WHILE アプリがアイドル常駐している THE SYSTEM SHALL メモリ使用量を50MB以下に保つ。
- WHEN アプリ起動が完了した THE SYSTEM SHALL メインウィンドウを表示せずトレイ/メニューバーのみに常駐する。

**US-04: タイムアップ通知**
- WHEN 残り時間が 00:00 に到達した THE SYSTEM SHALL OSネイティブのデスクトップ通知（タイトル＋本文）と通知音を発火する。
- WHEN タイムアップした THE SYSTEM SHALL UIをアイドル状態（数字キー待ち）に戻す。

**US-05: キャンセル / リセット**
- WHEN タイマー走行中に `Esc` が押下された THE SYSTEM SHALL タイマーを停止しUIをアイドル状態に戻す。
- IF 走行中タイマーがない状態で `Esc` が押下された THEN THE SYSTEM SHALL UIウィンドウを非表示にする。

---

## 3. Functional Requirements

| ID | Requirement | Priority | Notes |
|----|-------------|----------|-------|
| FR-01 | グローバルショートカットでウィンドウ表示/非表示をトグルする | P0 | macOS/Windowsで修飾キーを分岐 |
| FR-02 | 数字キー 1-4 でプリセットスロット A〜D（初期値 5/10/15/20 分）のタイマーを開始する | P0 | タイル/Settings行ラベルは A〜D、起動キーは 1〜4（A=1, B=2, C=3, D=4） |
| FR-03 | 残り時間を `MM:SS` で1秒間隔に更新表示する | P0 | バックエンドが真の計時を担い、フロントは表示 |
| FR-04 | タイムアップ時にOSネイティブ通知と通知音を発火する | P0 | Wailsの通知API or OS API |
| FR-05 | `Esc` で走行中タイマーの停止／非表示トグルを行う | P0 | 状態により挙動分岐（FR参照 US-05） |
| FR-06 | メニューバー/システムトレイに常駐する | P0 | 終了メニューを備える |
| FR-07 | トレイメニューに「Quit」を提供しアプリ終了できる | P1 | 明示的終了手段 |
| FR-08 | ウィンドウは枠なし(frameless)・最前面・中央表示にする | P1 | ミニマルUI要件 |
| FR-09 | ウィンドウフォーカス喪失時に自動で非表示にする | P2 | 「集中の邪魔をしない」挙動 |
| FR-10 | タイマー走行中、残り時間をメニューバー/トレイにテキスト表示する | P1 | アニメーションは行わず `MM:SS` 等の静的テキストのみ。アイドル時はアイコンのみ |
| FR-11 | Settings画面で4つのプリセット時間、グローバルショートカット、Light/Darkテーマを変更できる | P1 | 設定はローカルJSONに保存し、次回起動時に復元する。ヘッダの⚙ボタンまたはトレイメニューから開く |
| FR-12 | ヘッダで⚙設定ボタン（操作）と現在状態（表示）を見分け可能にする | P2 | ⚙は枠付きボタン、状態はドット＋テキスト（Ready/Running/Paused/Done） |

---

## 4. Architecture

### Overview Diagram

```mermaid
graph TD
  User[ユーザー] -->|Global Shortcut / Keys| OS[OS Input Layer]
  OS --> Main[main.go: Tray / Window / Shortcut 初期化]
  Main --> App[app.go: Timer & Notification ロジック]
  App -->|Wails Binding events| FE[frontend: index.html / main.ts]
  FE -->|StartTimer / StopTimer 呼び出し| App
  App -->|OS Native Notification| OS
  Main --> Tray[Menu Bar / System Tray]
```

### Component Responsibilities

| Component | Responsibility |
|-----------|---------------|
| `main.go` | アプリ起動、トレイ/メニューバー登録、グローバルショートカット登録、ウィンドウ生成・表示制御 |
| `app.go` | タイマー状態機械（計時・残時間算出）、タイムアップ検知、OS通知発火、フロントへのイベント送出 |
| `frontend/index.html` | ミニマルなUI構造（数字キーのヒント表示、カウントダウン表示領域） |
| `frontend/src/main.ts` | キーボードイベントハンドリング、バックエンドbinding呼び出し、残り時間の描画更新 |

### Key Design Decisions

| Decision | Chosen | Rationale | Rejected alternatives |
|----------|--------|-----------|----------------------|
| ランタイム/フレームワーク | Go + Wails v3 | OSネイティブWebViewを使うためバイナリ・メモリが軽量（50MB目標に整合）。Goでトレイ・ショートカット・通知を扱える | Electron（Chromium同梱でメモリ肥大）、Tauri（Rust学習コスト）、ネイティブSwift/C#（クロスプラットフォーム工数増） |
| フロントエンド | Vanilla TS + HTML/CSS | UIが単機能で状態が少なく、フレームワーク導入はバンドル増と起動遅延の原因。即時性要件に反する | React/Vue/Svelte（オーバースペック、バンドル肥大） |
| 計時の責務 | バックエンド(Go)で真の計時 | OS通知やトレイ更新と連動しやすく、ウィンドウ非表示中もJSタイマー停止の影響を受けない | フロントの `setInterval` のみ（非表示/スリープで精度劣化） |
| ウィンドウ常駐モデル | 起動時は非表示・トレイ常駐 | 「常駐して呼び出す」UXの中核。ドックアイコン非表示で邪魔をしない | 通常ウィンドウ起動（毎回起動コストがかかりUX目標未達） |
| プリセット時間 | 初期値は5/10/15/20分、Settingsで変更可能 | ユーザーごとの集中単位に合わせるため。MVPではクラウド同期せずローカル保存のみ | コード固定のみ（柔軟性不足） |

### Roadmap & Extensibility (MVP以降 — 本MVPでは実装しない)
本MVPのコード構造は、以下を疎結合に追加できる設計とする。特に**複数タイマー**は Go の goroutine / channel でタイマーを並行管理する前提とし、状態を単一インスタンス前提にしないこと。

#### 推奨拡張順序（おすすめロードマップ）
規模は実装ボリュームの目安（S=数日 / M=1〜2週 / L=数週〜）。基本は「**ローカル完結で価値が出るもの → 永続化が要るもの → クラウドが要るもの**」の順に、依存の浅いものから積む。

| # | フェーズ | 機能 | 規模 | 理由 / 依存 |
|---|---------|------|------|------------|
| 1 | v1.1（MVP直後の磨き込み） | ポーズ／再開 | S | 状態機械に `paused` を足すだけ。MVPの布石が効く。ローカル完結で即価値 |
| 2 | v1.1 | 繰り返し（リピート）・ラップ | S〜M | タイマー終了フックの再利用。永続化不要 |
| 3 | v1.2 | 複数タイマー（まず最大2つ） | M | 状態を配列/マップ化。UI・トレイ表示の同時制御が増えるため単独でリリース |
| 4 | v2.0 | 作業実績の記録・統計・グラフ表示 | L | ローカルDB（実績データ）。設定保存の仕組みを拡張 |
| 5 | v2.0 | クラウド同期 / アカウント / 認証 | L | 実績データ(#4)が前提。最後に載せる。同期基盤・サーバ側を伴うため最大規模 |

> プリセットUIとショートカット変更はMVPでローカル保存として提供し、クラウド同期はv2以降に分離する。

#### バージョン対応表（再掲）

| Version | 機能 |
|---------|------|
| v1.1 | ポーズ／再開・リピート・ラップ |
| v1.2 | 複数タイマー（最大2つ、N個へ拡張可能設計） |
| v2.0 | 実績の記録・統計・グラフ、クラウド同期／アカウント／認証 |

**設計上の含意（MVP実装時に効かせておく布石）:**
- タイマー状態を、将来は配列／マップで複数保持できる構造に寄せる（単一グローバル変数に直書きしない）。
- 実績記録のためのイベントフック（start / finish / cancel）を残し、後から永続化レイヤを差し込めるようにする。
- プリセット値とショートカットはローカル設定ストアにまとめ、後でクラウド同期へ差し替えやすくする。
- ポーズ／再開を見据え、状態機械に `paused` を後から追加できるよう遷移を分離して実装する。

---

## 5. Data Models

タイマー状態はメモリ上に保持し、永続化しない（MVP）。

```typescript
// タイマー状態（バックエンドが真の値を保持し、フロントはイベントで受信）
type TimerStatus = "idle" | "running" | "finished";

interface TimerState {
  status: TimerStatus;
  durationSec: number;   // 開始時に設定された総秒数 (300 | 600 | 900 | 1200)
  remainingSec: number;  // 残り秒数（1秒ごとに減算）
  startedAt: number | null; // 開始時刻 (epoch ms)。idle 時は null
}

// プリセット定義（初期値。Settingsで変更可能）
interface Preset {
  slot: "A" | "B" | "C" | "D";  // UI/Settings上の識別子（タイルと設定行で連動）
  key: "1" | "2" | "3" | "4";   // 起動するキーボードキー（A=1, B=2, C=3, D=4）
  minutes: number;               // 初期値 5 / 10 / 15 / 20。Settingsで変更可能
}
```

### Persistence
MVPでは実績の永続化を行わない。Settingsのプリセット時間とショートカットのみ、OSのユーザー設定ディレクトリ配下にJSONで保存する。

---

## 6. Backend ↔ Frontend Interface (Wails Binding)

REST APIではなく、Wails v3 のメソッドbinding／イベントで Go と TypeScript を接続する。

### Methods (Frontend → Backend, Go公開メソッド)

| Method | Signature | Description |
|--------|-----------|-------------|
| `StartTimer` | `StartTimer(minutes int) error` | 指定分のタイマーを開始（走行中なら再スタート） |
| `StopTimer` | `StopTimer() error` | 走行中タイマーを停止しidleへ |
| `GetState` | `GetState() TimerState` | 現在のタイマー状態を取得（UI復帰時の同期用） |
| `GetSettings` | `GetSettings() AppSettings` | 現在のプリセット時間、グローバルショートカット、テーマを取得 |
| `SaveSettings` | `SaveSettings(settings AppSettings) (AppSettings, error)` | プリセット時間、グローバルショートカット、テーマを検証・保存し、ショートカットを再登録 |

### Events (Backend → Frontend, emit)

| Event | Payload | Description |
|-------|---------|-------------|
| `timer:tick` | `{ remainingSec: number }` | 1秒ごとに残り秒数を通知 |
| `timer:finished` | `{ durationSec: number }` | タイムアップ通知（フロントは表示リセット） |
| `timer:stopped` | `{}` | 停止/キャンセルされたことを通知 |
| `settings:changed` | `{ presets: number[], shortcut: string, theme: "light" \| "dark" }` | 設定変更を通知 |
| `settings:open` | `{}` | トレイメニューからSettingsを開く |
| `window:shown` | `{}` | ショートカットでウィンドウ表示されたことを通知（キー入力準備） |

### Example

```typescript
// frontend/src/main.ts
import { StartTimer, StopTimer } from "../bindings/app";
import { Events } from "@wailsio/runtime";

document.addEventListener("keydown", (e) => {
  const map: Record<string, number> = { "1": 5, "2": 10, "3": 15, "4": 20 };
  if (map[e.key]) StartTimer(map[e.key]);
  if (e.key === "Escape") StopTimer();
});

Events.On("timer:tick", (ev) => render(ev.data.remainingSec));
```

---

## 7. Error Handling

デスクトップアプリのため、HTTPステータスではなくアプリ内の失敗ケースを扱う。

| Error Case | 区分 | User-facing Behavior | Internal Action |
|------------|------|----------------------|-----------------|
| グローバルショートカット登録失敗（他アプリと競合） | 起動時 | トレイ経由でのみ起動可能な旨をトレイメニューに表示 | 起動ログに警告出力、登録リトライしない |
| OS通知の権限がない/拒否 | タイムアップ時 | UI内で視覚的にタイムアップ表示（フォールバック） | 通知権限の確認を促すログ出力 |
| 通知音の再生失敗 | タイムアップ時 | 無音で通知のみ発火（致命的でない） | エラーをログ出力し継続 |
| 不正な分数で `StartTimer` 呼び出し | binding | 何もしない（無視） | バリデーションエラーをログ出力 |
| WebViewの初期化失敗 | 起動時 | エラーダイアログを表示し終了 | fatalログ出力、exit code != 0 |

---

## 8. Security

デスクトップ単体アプリでありネットワーク通信・永続データを持たないため、攻撃面は限定的。

- **Authentication / Authorization**: なし（ローカル単体アプリ、ユーザー概念なし）。
- **Network**: 外部通信を行わない（テレメトリ・自動更新含めMVPでは無し）。
- **Input Validation**: `StartTimer` の引数はプリセット許可値のみ受理。キーボード入力はホワイトリスト（1-4, Esc）で処理。
- **Sensitive Data**: 収集・保存しない。
- **Code Signing / Notarization**: 配布時にmacOS notarization / Windows署名を行う（配布フェーズで対応、MVP実装スコープ外だがOpen Questionとして追跡）。

---

## 9. Testing Strategy

| Layer | Scenarios |
|-------|-----------|
| Unit (Go) | タイマー状態機械（start/stop/tick/finish遷移）、残り秒数の減算ロジック、プリセット値バリデーション |
| Unit (TS) | キーマッピング（1-4→分、Esc→stop）、`MM:SS` フォーマット関数 |
| Integration | binding経由の `StartTimer`→`timer:tick`→`timer:finished` の一連イベント疎通 |
| E2E / Manual | ショートカットでのトグル表示、3秒以内の起動→開始、タイムアップ時のOS通知発火、フォーカス喪失で非表示、メモリ50MB以下の常駐確認（macOS/Windows両方） |

---

## 10. Implementation Notes

### Directory Layout
Wails v3 標準構成に準拠する:

```text
snaptick-desktop-app/
├── README.md           # 英語版トップ
├── README.ja.md        # 日本語版トップ
├── docs/
│   └── spec.md         # 本仕様書
├── main.go             # エントリーポイント（トレイ・ウィンドウ・ショートカット初期化）
├── app.go              # バックエンドロジック（タイマー・通知制御）
└── frontend/           # UIレイヤー
    ├── index.html      # メインHTML
    └── src/
        └── main.ts     # UIロジック・キーボードイベントハンドリング
```

### Pitfalls / Constraints
- **計時精度**: `setInterval` のドリフトを避けるため、Go側で `startedAt` からの経過時間を基準に残時間を算出する（tick累積に頼らない）。
- **OS差分**: 修飾キー（Cmd vs Ctrl）、トレイ実装、通知APIはOSごとに分岐が必要。`runtime.GOOS` で切り分ける。
- **ドックアイコン**: macOSでドックに出さない設定（`LSUIElement` 相当）を検討し、常駐感を出す。
- **ウィンドウ表示**: frameless + always-on-top + 中央寄せ。表示と同時にフロント側がキー入力を確実に受けられるようフォーカスを当てる。
- **Wails v3はプレリリース段階**であるためAPIが変動しうる。binding/イベント名はバージョン固定で実装する。

---

## 11. Open Questions

| # | Question | Owner | Due | Status |
|---|----------|-------|-----|--------|
| 1 | Wails v3 のグローバルショートカットAPIは標準提供か、別ライブラリ(robotgo等)が必要か | Akito | 2026-06-07 | Open |
| 2 | macOSのドックアイコン非表示はWails設定で完結するか | Akito | 2026-06-07 | Open |
| 3 | 通知音はOSデフォルトを使うか、独自音源を同梱するか | Akito | 2026-06-14 | Open |
| 4 | 配布時のコード署名・notarizationの体制（証明書取得） | Akito | 2026-06-21 | Open |
| 5 | フォーカス喪失時の自動非表示(FR-09)はMVPに含めるか、P2のまま見送るか | Akito | 2026-06-07 | Open |

---

## References

- [README.md](../README.md) / [README.ja.md](../README.ja.md)
- [Wails v3 Documentation](https://v3alpha.wails.io/)
- 関連Issue / PR: （未作成）
