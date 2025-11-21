# gRPC Web Demo - 総合学習カリキュラム

React/TypeScriptフロントエンドとGolang/Python/TypeScriptバックエンドによるgRPC-Web実践プロジェクト

## プロジェクト構成

```
grpc-web-demo/
├── docs/                          # 学習カリキュラム
│   ├── 01_grpc_overview.md        # gRPC概論（歴史、思想、技術原理）
│   ├── 02_grpc_features.md        # 機能一覧と詳細
│   ├── 03_hands_on_setup.md       # ハンズオン: セットアップ
│   └── 04_hands_on_implementation.md  # ハンズオン: 実装
│
├── proto/                         # Protocol Buffers定義
│   ├── user.proto                 # ユーザーサービス
│   ├── product.proto              # 商品サービス
│   └── chat.proto                 # チャットサービス（ストリーミング）
│
├── services/                      # バックエンドサービス
│   ├── go-service/                # Golangサービス
│   │   ├── main.go
│   │   ├── server/
│   │   ├── go.mod
│   │   └── Dockerfile
│   │
│   ├── python-service/            # Pythonサービス
│   │   ├── main.py
│   │   ├── server/
│   │   ├── requirements.txt
│   │   └── Dockerfile
│   │
│   └── ts-service/                # TypeScript/Node.jsサービス
│       ├── src/
│       ├── package.json
│       └── Dockerfile
│
├── frontend/                      # React/TypeScriptフロントエンド
│   ├── src/
│   │   ├── components/
│   │   ├── services/             # gRPC-Webクライアント
│   │   └── App.tsx
│   ├── package.json
│   └── Dockerfile
│
├── envoy/                         # Envoy Proxy設定
│   └── envoy.yaml
│
├── docker-compose.yml             # 全サービス統合
└── README.md
```

## 学習カリキュラム

### 1. 理論編
- **[gRPC概論](./docs/01_grpc_overview.md)**
  - 歴史と背景
  - 設計思想
  - 技術的原理
  - 公式仕様
  - RESTとの比較

- **[機能一覧と詳細](./docs/02_grpc_features.md)**
  - Protocol Buffers
  - 通信パターン（Unary, Streaming, Bidirectional）
  - 認証とセキュリティ
  - エラーハンドリング
  - メタデータ
  - インターセプター
  - 負荷分散
  - リトライ/ヘッジング
  - gRPC-Web
  - リフレクション/ヘルスチェック

### 2. 実践編
- **[ハンズオン: セットアップ](./docs/03_hands_on_setup.md)**
  - 開発環境構築
  - ツールインストール
  - プロジェクト初期化

- **[ハンズオン: 実装](./docs/04_hands_on_implementation.md)**
  - Protoファイル作成
  - Golangサービス実装
  - Pythonサービス実装
  - TypeScriptサービス実装
  - Reactフロントエンド実装
  - Envoy設定
  - Docker統合

## アーキテクチャ

```
┌─────────────────────────────────────────────────────────────┐
│                      Browser (React/TS)                     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │ User Manager │  │Product List  │  │  Chat Room   │     │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘     │
│         │                  │                  │              │
│         └──────────────────┴──────────────────┘              │
│                            │ gRPC-Web (HTTP/1.1)             │
└────────────────────────────┼─────────────────────────────────┘
                             │
┌────────────────────────────┼─────────────────────────────────┐
│                   Envoy Proxy (Port 8080)                    │
│              HTTP/1.1 ←→ HTTP/2 Translation                  │
│                       CORS Handling                          │
└────────────────────────────┼─────────────────────────────────┘
                             │ gRPC (HTTP/2)
        ┌────────────────────┼────────────────────┐
        │                    │                    │
┌───────┴────────┐  ┌────────┴───────┐  ┌────────┴────────┐
│  Go Service    │  │Python Service  │  │  TS Service     │
│  (Port 50051)  │  │  (Port 50052)  │  │  (Port 50053)   │
│                │  │                │  │                 │
│ - UserService  │  │- ProductService│  │ - ChatService   │
│ - Unary RPC    │  │- Server Stream │  │ - Bidirectional │
│ - Interceptor  │  │- Error Handle  │  │ - Metadata      │
│ - Auth         │  │- Compression   │  │ - Streaming     │
└────────────────┘  └────────────────┘  └─────────────────┘
```

## 実装する機能

### Golangサービス (UserService)
- ✅ Unary RPC（GetUser, CreateUser, UpdateUser, DeleteUser）
- ✅ 認証インターセプター
- ✅ ロギングインターセプター
- ✅ エラーハンドリング
- ✅ メタデータ処理

### Pythonサービス (ProductService)
- ✅ Server Streaming RPC（ListProducts）
- ✅ Unary RPC（GetProduct, CreateProduct）
- ✅ 圧縮サポート
- ✅ 詳細エラー情報
- ✅ ヘルスチェック

### TypeScriptサービス (ChatService)
- ✅ Bidirectional Streaming RPC（Chat）
- ✅ メタデータとコンテキスト
- ✅ デッドライン/タイムアウト
- ✅ リアルタイム双方向通信

### Reactフロントエンド
- ✅ gRPC-Webクライアント統合
- ✅ ユーザー管理UI（CRUD操作）
- ✅ 商品リストUI（ストリーミング表示）
- ✅ チャットUI（リアルタイム通信）
- ✅ エラー表示とリトライ
- ✅ ローディング状態管理

## クイックスタート

### 前提条件
- Docker & Docker Compose
- Node.js 18+
- Go 1.21+
- Python 3.11+

### 起動方法

```bash
# 1. リポジトリクローン
git clone <repository-url>
cd grpc-web-demo

# 2. Protocol Buffers生成
./scripts/generate-proto.sh

# 3. 全サービス起動
docker-compose up --build

# 4. ブラウザでアクセス
open http://localhost:3000
```

### 個別サービス開発

#### Golangサービス
```bash
cd services/go-service
go mod download
go run main.go
```

#### Pythonサービス
```bash
cd services/python-service
pip install -r requirements.txt
python main.py
```

#### TypeScriptサービス
```bash
cd services/ts-service
npm install
npm run dev
```

#### フロントエンド
```bash
cd frontend
npm install
npm start
```

## エンドポイント

| サービス | エンドポイント | プロトコル |
|---------|---------------|-----------|
| Envoy Proxy | http://localhost:8080 | HTTP/1.1 (gRPC-Web) |
| Go Service | localhost:50051 | gRPC (HTTP/2) |
| Python Service | localhost:50052 | gRPC (HTTP/2) |
| TS Service | localhost:50053 | gRPC (HTTP/2) |
| Frontend | http://localhost:3000 | HTTP |

## 学習の進め方

### ステップ1: 理論学習（2-3時間）
1. [gRPC概論](./docs/01_grpc_overview.md)を読む
2. [機能一覧](./docs/02_grpc_features.md)で各機能を理解

### ステップ2: 環境構築（30分）
1. [セットアップガイド](./docs/03_hands_on_setup.md)に従う
2. 必要なツールをインストール

### ステップ3: 実装（4-6時間）
1. [実装ガイド](./docs/04_hands_on_implementation.md)に従う
2. 各サービスを順番に実装
3. フロントエンドを実装
4. 統合テスト

### ステップ4: 実験と拡張
- リトライポリシーの調整
- カスタムインターセプター作成
- 負荷テスト実施
- メトリクス収集（Prometheus/Grafana）
- トレーシング（Jaeger）

## テスト

### gRPCurlによるテスト

```bash
# リフレクション有効化されている場合
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 example.UserService/GetUser

# リクエスト送信
grpcurl -plaintext -d '{"user_id": 1}' \
  localhost:50051 example.UserService/GetUser
```

### ブラウザテスト
1. http://localhost:3000 にアクセス
2. ユーザー作成・取得・更新・削除を試す
3. 商品リストのストリーミング表示を確認
4. チャット機能で双方向通信を体験

## トラブルシューティング

### Envoyが起動しない
```bash
# 設定ファイル検証
docker run --rm -v $(pwd)/envoy:/etc/envoy \
  envoyproxy/envoy:v1.28-latest \
  --mode validate --config-path /etc/envoy/envoy.yaml
```

### Protoコンパイルエラー
```bash
# Protoc version確認
protoc --version  # libprotoc 3.19.0以上

# パス確認
which protoc-gen-go
which protoc-gen-grpc-web
```

### CORS エラー
- Envoy設定でCORSが有効か確認
- ブラウザコンソールでエラー詳細を確認

## 参考リソース

### 公式ドキュメント
- [gRPC Official](https://grpc.io/)
- [Protocol Buffers](https://protobuf.dev/)
- [gRPC-Web](https://github.com/grpc/grpc-web)
- [Envoy Proxy](https://www.envoyproxy.io/)

### 追加学習
- [gRPC Best Practices](https://grpc.io/docs/guides/performance/)
- [Protocol Buffers Style Guide](https://protobuf.dev/programming-guides/style/)
- [Envoy gRPC-Web Filter](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/grpc_web_filter)

## ライセンス

MIT License

## コントリビューション

Issue、Pull Requestを歓迎します。
