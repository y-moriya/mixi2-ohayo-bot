# mixi2-ohayo-bot システム運用手順 (systemd 移行)

本リポジトリの運用および自動起動設定に関するドキュメントです。
2026年6月28日に、手動起動方式から **systemd ユーザーサービス** による常時自動起動方式へ移行しました。

---

## 🛠️ 加えた変更と構成

1. **事前コンパイル方式への変更**
   - 以前は `go run ./cmd/stream/` で動的ビルドして実行していましたが、起動速度の向上および SIGTERM/SIGINT によるグレースフルシャットダウンを確実に動作させるため、実行バイナリを事前にビルドして動かす構成に変更しました。
   - ビルド生成物: `./mixi2-ohayo-bot`

2. **systemd ユーザーサービス化**
   - `sudo` による管理者権限（パスワード入力）を不要にし、一般ユーザー（`yu`）権限で安全に管理できるようにするため、systemd ユーザーサービスとして登録しました。
   - サービス定義ファイル: `~/.config/systemd/user/mixi2-ohayo-bot.service`
   - 常時起動（linger）設定を有効化し、ユーザーがログアウトしてもシステム起動時に自動で立ち上がるようにしています (`loginctl enable-linger yu`)。

---

## ⚙️ サービス定義ファイル

`~/.config/systemd/user/mixi2-ohayo-bot.service` に配置されている定義内容は以下の通りです。

```ini
[Unit]
Description=mixi2-ohayo-bot
After=network.target

[Service]
Type=simple
WorkingDirectory=~/project/mixi2-ohayo-bot
ExecStart=/bin/bash -a -c "source .env && exec ./mixi2-ohayo-bot"
Restart=always

[Install]
WantedBy=default.target
```

---

## 🚀 起動・停止・管理コマンド

これらのコマンドはすべて、`sudo` なし（一般ユーザー権限）で実行可能です。

### ステータス確認
プロセスの動作状況やログを確認します。
```bash
systemctl --user status mixi2-ohayo-bot.service
```

### 起動
```bash
systemctl --user start mixi2-ohayo-bot.service
```

### 停止
```bash
systemctl --user stop mixi2-ohayo-bot.service
```

### 再起動 (設定変更時など)
```bash
systemctl --user restart mixi2-ohayo-bot.service
```

### 自動起動の有効化 / 無効化
```bash
# 有効化（すでに有効になっています）
systemctl --user enable mixi2-ohayo-bot.service

# 無効化
systemctl --user disable mixi2-ohayo-bot.service
```

---

## 🔄 アップデート（更新）手順

コードの修正や最新版の適用を行う場合は、以下の手順でビルドと再起動を行ってください。

### 1. コードの取得とビルド
リポジトリで作業し、新しいバイナリをコンパイルします。

```bash
cd ~/project/mixi2-ohayo-bot

# 必要に応じて最新コードを Pull
git pull

# Goバイナリの再ビルド（mise経由）
mise exec go -- go build -o mixi2-ohayo-bot ./cmd/stream/
```

### 2. サービスの再起動
バイナリが更新されたら、systemd サービスを再起動することで新しいバイナリに切り替わります。

```bash
systemctl --user restart mixi2-ohayo-bot.service
```

### 3. 環境変数 (`.env`) を変更した場合
`.env` ファイルを変更した場合は、ビルドは不要です。再起動コマンドを実行するだけで自動的に新しい環境変数が読み込まれます。

```bash
systemctl --user restart mixi2-ohayo-bot.service
```
