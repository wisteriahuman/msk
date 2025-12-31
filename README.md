# msk

複数のマシンを一つのネットワークとして操る CLI ツール。

Tailscale などで接続された個人所有のマシン群を束ねて、任意のコマンドを並列実行できる。

## インストール

### Homebrew (macOS / Linux)

```bash
brew install wisteriahuman/tap/msk
```

### Go

```bash
go install github.com/wisteriahuman/msk/cmd/msk@latest
```

### バイナリ

[Releases](https://github.com/wisteriahuman/msk/releases) からダウンロード。

## クイックスタート

### 1. 各マシンで Worker を起動

```bash
msk daemon start
```

### 2. 設定ファイルに Worker を登録

```bash
mkdir -p ~/.config/msk
cat > ~/.config/msk/config.yaml << EOF
workers:
  - host: mac-mini.tail1234.ts.net
    port: 50051
  - host: raspi.tail1234.ts.net
    port: 50051
  - host: surface.tail1234.ts.net
    port: 50051

daemon:
  port: 50051
EOF
```

### 3. コマンドを実行

```bash
msk run "uname -a"
```

全 Worker で同時にコマンドが実行され、結果が集約表示される。

## コマンド

### daemon

```bash
msk daemon start              # Worker デーモンを起動
msk daemon start -p 50052     # ポートを指定
msk daemon start -d /var/msk  # 作業ディレクトリを指定
```

### run

```bash
msk run "command"                              # 全 Worker で同じコマンドを実行
msk run -w host:port "cmd"                     # 特定の Worker で実行
echo -e "a\nb\nc" | msk run --split "echo {}"  # 入力を分割して各 Worker に分配
```

`--split` オプションを使うと、stdin から入力を受け取り、各行を `{}` に置換して各 Worker に分配する。

```bash
# Go テストをパッケージ単位で分散
go list ./... | msk run --split "go test {}"

# 画像を並列リサイズ
find . -name "*.jpg" | msk run --split "convert {} -resize 50% out/{}"

# 複数URLを並列ダウンロード
cat urls.txt | msk run --split "curl -O {}"
```

### workers

```bash
msk workers list              # 登録済み Worker 一覧
msk workers ping host:port    # 疎通確認
```

## 設定

設定ファイルの場所:
- Linux: `~/.config/msk/config.yaml`
- macOS: `~/Library/Application Support/msk/config.yaml`
- Windows: `%APPDATA%\msk\config.yaml`

```yaml
workers:
  - host: hostname-or-ip
    port: 50051

daemon:
  port: 50051
```

## アーキテクチャ

```
[CLI 実行マシン] = Coordinator
    ├─→ [Worker 1] Mac mini   (gRPC)
    ├─→ [Worker 2] ラズパイ    (gRPC)
    └─→ [Worker 3] Surface    (gRPC)
```

- CLI を実行したマシンが Coordinator になる（固定サーバー不要）
- Worker は常駐デーモン（`msk daemon start`）
- Coordinator がタスク分配・結果集約を担当
- Tailscale ネットワーク内を信頼する設計（認証は Tailscale に委任）

## 開発

### 必要なツール

- Go 1.21+
- protoc
- protoc-gen-go
- protoc-gen-go-grpc

### ビルド

```bash
go build ./cmd/msk
```

### proto 再生成

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/msk.proto
mv proto/msk.pb.go internal/adapter/grpc/pb/
mv proto/msk_grpc.pb.go internal/adapter/grpc/pb/
```

### リリース

```bash
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions が自動でリリースを作成。

## ライセンス

MIT
