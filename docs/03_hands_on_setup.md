# ハンズオン: セットアップ編

このドキュメントでは、gRPC-Webデモプロジェクトの開発環境をセットアップします。

## 目次

1. [前提条件](#1-前提条件)
2. [ツールのインストール](#2-ツールのインストール)
3. [プロジェクトクローン](#3-プロジェクトクローン)
4. [Protocol Buffersコード生成](#4-protocol-buffersコード生成)
5. [動作確認](#5-動作確認)

---

## 1. 前提条件

### 1.1 必要な環境

- **OS**: macOS, Linux, Windows (WSL2推奨)
- **Docker**: 20.10以上
- **Docker Compose**: 2.0以上

### 1.2 推奨環境（ローカル開発用）

- **Go**: 1.21以上
- **Python**: 3.11以上
- **Node.js**: 18以上
- **npm**: 9以上

---

## 2. ツールのインストール

### 2.1 Protocol Buffers コンパイラ

#### macOS (Homebrew)
```bash
brew install protobuf
protoc --version  # libprotoc 3.19.0以上であることを確認
```

#### Linux (Ubuntu/Debian)
```bash
sudo apt update
sudo apt install -y protobuf-compiler
protoc --version
```

#### Windows (Chocolatey)
```powershell
choco install protoc
protoc --version
```

#### 手動インストール
```bash
# 最新版をGitHubからダウンロード
PROTOC_VERSION=25.1
curl -LO "https://github.com/protocolbuffers/protobuf/releases/download/v${PROTOC_VERSION}/protoc-${PROTOC_VERSION}-linux-x86_64.zip"
unzip protoc-${PROTOC_VERSION}-linux-x86_64.zip -d $HOME/.local
export PATH="$PATH:$HOME/.local/bin"
```

### 2.2 Protocol Buffers プラグイン

#### Go用プラグイン
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# パス確認
which protoc-gen-go
which protoc-gen-go-grpc
```

#### Python用プラグイン
```bash
pip install grpcio-tools
```

#### TypeScript/JavaScript用プラグイン
```bash
npm install -g protoc-gen-grpc-web
npm install -g ts-protoc-gen

# パス確認
which protoc-gen-grpc-web
which protoc-gen-ts
```

### 2.3 grpcurl (gRPCテストツール)

```bash
# macOS
brew install grpcurl

# Linux
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# 確認
grpcurl --version
```

---

## 3. プロジェクトクローン

```bash
git clone <repository-url>
cd grpc-web-demo

# ディレクトリ構造確認
tree -L 2
```

---

## 4. Protocol Buffersコード生成

### 4.1 生成スクリプトの作成

```bash
# 生成スクリプトを作成
cat > scripts/generate-proto.sh << 'EOF'
#!/bin/bash

set -e

# ディレクトリ作成
mkdir -p gen/go gen/python gen/ts

echo "Generating Go code..."
protoc \
  --proto_path=proto \
  --go_out=gen/go \
  --go_opt=paths=source_relative \
  --go-grpc_out=gen/go \
  --go-grpc_opt=paths=source_relative \
  proto/*.proto

echo "Generating Python code..."
python -m grpc_tools.protoc \
  --proto_path=proto \
  --python_out=gen/python \
  --grpc_python_out=gen/python \
  proto/*.proto

echo "Generating TypeScript code (gRPC-Web)..."
protoc \
  --proto_path=proto \
  --js_out=import_style=commonjs:gen/ts \
  --grpc-web_out=import_style=typescript,mode=grpcwebtext:gen/ts \
  proto/*.proto

echo "Proto generation complete!"
EOF

chmod +x scripts/generate-proto.sh
```

### 4.2 コード生成実行

```bash
./scripts/generate-proto.sh
```

### 4.3 生成されたファイル確認

```bash
# Go
ls -la gen/go/user/v1/
ls -la gen/go/product/v1/
ls -la gen/go/chat/v1/

# Python
ls -la gen/python/

# TypeScript
ls -la gen/ts/
```

---

## 5. 動作確認

### 5.1 Dockerでの起動

```bash
# 全サービスをビルド・起動
docker-compose up --build

# バックグラウンド起動
docker-compose up -d

# ログ確認
docker-compose logs -f

# 特定のサービスのログ
docker-compose logs -f go-service
```

### 5.2 サービス起動確認

```bash
# Envoy Admin
curl http://localhost:9901/stats

# Go Service (直接アクセス)
grpcurl -plaintext localhost:50051 list

# Python Service
grpcurl -plaintext localhost:50052 list

# TypeScript Service
grpcurl -plaintext localhost:50053 list
```

### 5.3 gRPCurlでテスト

#### ユーザー取得（Go Service）
```bash
grpcurl -plaintext -d '{"user_id": 1}' \
  localhost:50051 \
  example.user.v1.UserService/GetUser
```

#### ユーザー一覧（Go Service）
```bash
grpcurl -plaintext -d '{"page_size": 10, "page": 1}' \
  localhost:50051 \
  example.user.v1.UserService/ListUsers
```

#### 商品ストリーミング（Python Service）
```bash
grpcurl -plaintext -d '{"limit": 5}' \
  localhost:50052 \
  example.product.v1.ProductService/ListProducts
```

#### チャットルーム一覧（TypeScript Service）
```bash
grpcurl -plaintext -d '{}' \
  localhost:50053 \
  example.chat.v1.ChatService/ListRooms
```

### 5.4 ローカル開発環境での起動

#### Go Service
```bash
cd services/go-service
go mod tidy
go run main.go
```

#### Python Service
```bash
cd services/python-service
pip install -r requirements.txt
python main.py
```

#### TypeScript Service
```bash
cd services/ts-service
npm install
npm run dev
```

---

## トラブルシューティング

### Protocol Buffers生成エラー

#### エラー: `protoc-gen-go: program not found`
```bash
# Goのbinディレクトリがパスに含まれているか確認
echo $PATH | grep go/bin

# 含まれていない場合
export PATH="$PATH:$(go env GOPATH)/bin"

# .bashrc または .zshrc に追加
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc
```

#### エラー: `protoc-gen-grpc-web: program not found`
```bash
# グローバルnpmパッケージのパス確認
npm root -g

# パスに追加
export PATH="$PATH:$(npm root -g)/.bin"
```

### Docker関連エラー

#### エラー: `port is already allocated`
```bash
# ポート使用状況確認
lsof -i :8080
lsof -i :50051

# 使用中のプロセスを停止
kill -9 <PID>

# または別のポートを使用
# docker-compose.ymlのportsセクションを変更
```

#### エラー: `build failed`
```bash
# Dockerキャッシュをクリア
docker-compose down
docker system prune -a

# 再ビルド
docker-compose up --build --force-recreate
```

### gRPC接続エラー

#### エラー: `connection refused`
```bash
# サービスが起動しているか確認
docker-compose ps

# ログを確認
docker-compose logs <service-name>

# ネットワーク確認
docker network inspect grpc-web-demo_grpc-network
```

---

## 次のステップ

セットアップが完了したら、次のドキュメントに進みます:

- [ハンズオン: 実装編](./04_hands_on_implementation.md) - 実際のコード実装とカスタマイズ
- [機能詳細](./02_grpc_features.md) - 各機能の詳細な解説

---

## 参考資料

- [Protocol Buffers Documentation](https://protobuf.dev/)
- [gRPC Official Documentation](https://grpc.io/docs/)
- [Docker Documentation](https://docs.docker.com/)
- [Envoy Proxy Documentation](https://www.envoyproxy.io/docs/)
