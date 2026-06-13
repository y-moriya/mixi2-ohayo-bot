# mixi2-ohayo-bot

mixi2 上で動作する「おはよう」Bot です。  
ユーザーが「おはよう」を含むメンション・返信を送ると、スタンプとリプライで反応します。

---

## 動作仕様

### トリガー条件

`POST_CREATED` イベントを受信し、以下を **両方** 満たす場合に反応します。

1. `EventReason` に `POST_MENTIONED`（メンション）または `POST_REPLY`（返信）を含む
2. テキストが以下のいずれかのパターンにマッチする

| グループ | マッチ例 |
| :--- | :--- |
| おはよ系 | おはよ・おはよう・おはようございます・おはよー・おはよ〜 |
| おっは系 | おっはー・おっはよ・おっはようございます |
| おは＋スラング | おはこよ・おはざっす・おはゆー など |
| おは＋カタカナ | おはスタ・おはユー など |
| ローマ字 | ohayo・ohayou・ohayoo（大文字小文字不問） |
| 英語 | good morning（スペース有無・大文字小文字不問） |

### アクション

| アクション | 内容 |
| :--- | :--- |
| スタンプ付与 | `AddStampToPost` で `o_ohayou` スタンプを付与 |
| リプライ投稿 | `CreatePost` で「おはようございます！☀️」を返信 |

---

## セットアップ

### 1. 前提条件

- Go 1.24 以上（`go version` で確認）
- Git
- mixi2 デベロッパーコンソールで作成したアプリケーションの認証情報

> **Go のインストール（mise を使う場合）**
> ```bash
> mise install go@latest && mise use -g go@latest
> ```

### 2. リポジトリをクローン

```bash
git clone <このリポジトリの URL>
cd mixi2-ohayo-bot
```

### 3. 依存関係の解決

```bash
go mod tidy
```

> mise 経由の場合:
> ```bash
> mise exec go -- go mod tidy
> ```

### 4. 環境変数の設定

`.env.example` をコピーして値を記入します。

```bash
cp .env.example .env
```

`.env` をテキストエディタで開き、各値を設定してください。

```bash
# mixi2 デベロッパーコンソール → アプリ詳細 で確認
export CLIENT_ID=your_client_id
export CLIENT_SECRET=your_client_secret
export TOKEN_URL=https://...         # トークンエンドポイント URL
export API_ADDRESS=...               # API サーバーアドレス（例: api.mixi2.jp:443）
export STREAM_ADDRESS=...            # Stream サーバーアドレス（Stream 方式のみ必須）
export SIGNATURE_PUBLIC_KEY=...      # Webhook 署名検証用公開鍵 Base64（Webhook 方式のみ必須）
export PORT=8080                     # Webhook サーバーポート（省略時 8080）
export STAMP_ID=o_ohayou             # 使用するスタンプ ID
```

| 変数名 | 必須 | 説明 |
| :--- | :---: | :--- |
| `CLIENT_ID` | ○ | OAuth2 クライアント ID |
| `CLIENT_SECRET` | ○ | OAuth2 クライアントシークレット |
| `TOKEN_URL` | ○ | トークンエンドポイント URL |
| `API_ADDRESS` | ○ | API サーバーアドレス |
| `STREAM_ADDRESS` | Stream のみ | Stream サーバーアドレス |
| `SIGNATURE_PUBLIC_KEY` | Webhook のみ | Ed25519 公開鍵（Base64） |
| `STAMP_ID` | ○ | 付与するスタンプの ID |
| `PORT` | — | Webhook ポート（デフォルト: `8080`） |

#### スタンプ ID の確認方法

利用可能なスタンプ一覧を取得するツールを同梱しています。

```bash
source .env
go run ./tools/get-stamps/
```

出力例:
```
=== 公式スタンプセット一覧 (JP) ===

[セット] 日本語 (stamp_set_id: ja)
  stamp_id: o_ohayou   index: 19  ...
  stamp_id: o_oyasumi  index: 21  ...
```

表示された `stamp_id` の値を `STAMP_ID` に設定します。おはようBotには `o_ohayou` を推奨します。

---

## 起動方法

環境変数を読み込んでから起動します。

### Stream API 方式（推奨）

gRPC ストリーミングでイベントをリアルタイム受信します。  
常時起動が必要ですが、NAT / ファイアウォール内でも動作します。

```bash
source .env
go run ./cmd/stream/
```

> mise 経由の場合:
> ```bash
> source .env
> mise exec go -- go run ./cmd/stream/
> ```

正常起動時のログ:
```
time=... level=INFO msg="starting ohayo-bot (stream mode)" address=<STREAM_ADDRESS>
```

### Webhook 方式

HTTP POST でイベントを受信します。  
外部からアクセス可能な HTTPS エンドポイントが必要です。

```bash
source .env
go run ./cmd/webhook/
```

| エンドポイント | 説明 |
| :--- | :--- |
| `POST /events` | mixi2 からのイベント受信 |
| `GET /healthz` | ヘルスチェック |

### バックグラウンドで常時起動する場合

```bash
source .env
nohup go run ./cmd/stream/ > bot.log 2>&1 &
echo $! > bot.pid
```

停止するには:
```bash
kill $(cat bot.pid)
```

---

## ディレクトリ構造

```
mixi2-ohayo-bot/
├── README.md                    # このファイル
├── .env.example                 # 環境変数テンプレート（.env は Git 管理外）
├── .gitignore
├── go.mod
├── go.sum
├── cmd/
│   ├── stream/
│   │   └── main.go              # Stream API 方式エントリーポイント
│   └── webhook/
│       └── main.go              # Webhook 方式エントリーポイント
├── config/
│   └── config.go                # 環境変数の読み込み・バリデーション
├── handler/
│   ├── handler.go               # イベントハンドラ（おはよう判定・返信処理）
│   └── handler_test.go          # ユニットテスト
└── tools/
    └── get-stamps/
        └── main.go              # スタンプ ID 確認ツール
```

---

## テスト

```bash
go test ./...
```

> mise 経由の場合:
> ```bash
> mise exec go -- go test ./...
> ```

---

## セキュリティ

- `.env` は `.gitignore` で除外されています。**絶対に Git にコミットしないでください。**
- `CLIENT_SECRET` は本番環境では環境変数・シークレット管理サービスで管理してください。
- Webhook 方式では Ed25519 署名検証が SDK により自動で行われます。
- タイムスタンプ検証によりリプレイ攻撃を防止します（5分ウィンドウ）。

---

## トラブルシューティング

| 症状 | 確認事項 |
| :--- | :--- |
| 起動直後にクラッシュ | 環境変数がすべて設定されているか確認（`CLIENT_ID` / `CLIENT_SECRET` / `TOKEN_URL` / `API_ADDRESS` は必須） |
| Stream 方式で接続できない | `STREAM_ADDRESS` が正しいか、外部への gRPC (443) 通信が許可されているか確認 |
| スタンプが付かない | `STAMP_ID` が正しいか `go run ./tools/get-stamps/` で確認 |
| Bot が反応しない | mixi2 コンソールでアプリケーションが有効化されているか確認 |
| スタンプ一覧が空 | `get-stamps` ツールは言語指定 `LANGUAGE_CODE_JP` を自動で付けています。`API_ADDRESS` / 認証情報が正しいか確認 |
