# gRPC 総合カリキュラム - 概論

## 目次

1. [gRPCの歴史と背景](#1-grpcの歴史と背景)
2. [gRPCの思想と設計哲学](#2-grpcの思想と設計哲学)
3. [技術的原理とアーキテクチャ](#3-技術的原理とアーキテクチャ)
4. [公式仕様](#4-公式仕様)
5. [RESTとの比較](#5-restとの比較)

---

## 1. gRPCの歴史と背景

### 1.1 誕生の経緯

- **2015年**: Googleが社内で使用していたStubby RPCシステムをオープンソース化
- **背景**: マイクロサービスアーキテクチャの普及により、効率的なサービス間通信の需要が高まった
- **目的**: 言語間の相互運用性、高性能、スケーラビリティの実現

### 1.2 発展の歴史

```
2015年2月  - gRPC 0.1 リリース（C, Java, Go対応）
2016年8月  - gRPC 1.0 安定版リリース
2017年     - gRPC-Web プロジェクト開始
2018年     - Cloud Native Computing Foundation (CNCF) に寄贈
2020年     - CNCF Graduated プロジェクトに昇格
2023年以降 - 多数の言語サポート、エコシステム拡大
```

### 1.3 Googleにおける利用

- **Stubby**: Google内部で10年以上使用されてきた前身システム
- **規模**: 毎秒100億回以上のRPC呼び出し
- **実績**: YouTube, Google Cloud Platform, Google Adsなど多数のサービスで使用

---

## 2. gRPCの思想と設計哲学

### 2.1 コアバリュー

#### 2.1.1 シンプルさと生産性
- **IDL（Interface Definition Language）**: Protocol Buffersによる明確なAPI定義
- **コード生成**: サーバー/クライアントのボイラープレートを自動生成
- **型安全**: 強い型付けによるコンパイル時のエラー検出

#### 2.1.2 パフォーマンス
- **HTTP/2ベース**: 多重化、ヘッダー圧縮、サーバープッシュ
- **バイナリプロトコル**: Protocol Buffersによる効率的なシリアライゼーション
- **ストリーミング**: 単一接続での双方向データフロー

#### 2.1.3 相互運用性
- **言語中立**: 10以上の言語で公式サポート
- **プラットフォーム横断**: モバイル、デスクトップ、サーバー、ブラウザ
- **標準化**: IETF標準に準拠

### 2.2 設計原則

```
┌────────────────────────────────────────┐
│     設計原則の4本柱                     │
├────────────────────────────────────────┤
│ 1. サービス指向                         │
│    - サービスとメソッドの明確な定義      │
│    - インターフェースファーストアプローチ │
│                                        │
│ 2. レイヤー化                          │
│    - トランスポート層の抽象化           │
│    - プラグイン可能なコンポーネント      │
│                                        │
│ 3. 拡張性                              │
│    - メタデータ（ヘッダー）のサポート    │
│    - インターセプター/ミドルウェア       │
│                                        │
│ 4. セキュリティ                        │
│    - TLS/SSLネイティブサポート          │
│    - 認証・認可の組み込み               │
└────────────────────────────────────────┘
```

---

## 3. 技術的原理とアーキテクチャ

### 3.1 全体アーキテクチャ

```
┌─────────────────────────────────────────────────────────┐
│                    gRPC Stack                           │
├─────────────────────────────────────────────────────────┤
│  Application Layer                                      │
│  ┌─────────────────────────────────────────────────┐   │
│  │  Service Definition (Protocol Buffers)          │   │
│  │  message UserRequest { string name = 1; }       │   │
│  │  service UserService { rpc GetUser(...) }       │   │
│  └─────────────────────────────────────────────────┘   │
├─────────────────────────────────────────────────────────┤
│  gRPC Layer                                             │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │ Stub/Client │  │ Interceptors │  │ Load Balance │  │
│  └─────────────┘  └──────────────┘  └──────────────┘  │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │   Server    │  │   Metadata   │  │   Channel    │  │
│  └─────────────┘  └──────────────┘  └──────────────┘  │
├─────────────────────────────────────────────────────────┤
│  Protocol Layer                                         │
│  ┌─────────────────────────────────────────────────┐   │
│  │  HTTP/2                                         │   │
│  │  - Multiplexing                                 │   │
│  │  - Header Compression (HPACK)                   │   │
│  │  - Server Push                                  │   │
│  │  - Flow Control                                 │   │
│  └─────────────────────────────────────────────────┘   │
├─────────────────────────────────────────────────────────┤
│  Transport Layer                                        │
│  ┌─────────────────────────────────────────────────┐   │
│  │  TCP/IP  +  TLS/SSL (optional)                  │   │
│  └─────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

### 3.2 HTTP/2の活用

#### 3.2.1 多重化（Multiplexing）
```
従来のHTTP/1.1:
Request 1  ──────────> Response 1
                        Request 2  ──────────> Response 2

HTTP/2 (gRPC):
┌─ Request 1  ──┐
├─ Request 2  ──┤ ──> 単一TCP接続
├─ Request 3  ──┤
└─ Request 4  ──┘
     ↓
┌─ Response 1 ─┐
├─ Response 3 ─┤ <── 順序不同で返却可能
├─ Response 2 ─┤
└─ Response 4 ─┘
```

#### 3.2.2 ヘッダー圧縮（HPACK）
- **静的テーブル**: 一般的なヘッダーをインデックス化
- **動的テーブル**: 接続ごとのヘッダーをキャッシュ
- **効果**: ヘッダーサイズを85-95%削減

#### 3.2.3 フロー制御
```
Client                          Server
  |                               |
  |-- SETTINGS (initial window) ->|
  |                               |
  |-- DATA frame (consumes) ----->|
  |<- WINDOW_UPDATE (replenish) --|
  |                               |
```

### 3.3 Protocol Buffers（Protobuf）

#### 3.3.1 シリアライゼーション効率

```
JSON vs Protobuf の比較:

JSON (72 bytes):
{
  "id": 12345,
  "name": "John Doe",
  "email": "john@example.com",
  "active": true
}

Protobuf (33 bytes - 54%削減):
08 B9 60 12 08 4A 6F 68 6E 20 44 6F 65 1A 11
6A 6F 68 6E 40 65 78 61 6D 70 6C 65 2E 63 6F
6D 20 01
```

#### 3.3.2 スキーマ進化

```protobuf
// Version 1
message User {
  int32 id = 1;
  string name = 2;
}

// Version 2 - 後方互換性を保持
message User {
  int32 id = 1;
  string name = 2;
  string email = 3;        // 新規フィールド追加
  reserved 4;              // 将来の予約
  reserved "old_field";    // 削除されたフィールド名を予約
}
```

### 3.4 通信パターン

```
┌─────────────────────────────────────────────────────────┐
│ 1. Unary RPC (単一リクエスト/レスポンス)                  │
│    Client: ───Request──→  Server                        │
│    Client: ←──Response───  Server                       │
│    例: ユーザー情報取得、ログイン                         │
└─────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────┐
│ 2. Server Streaming RPC                                 │
│    Client: ───Request──→  Server                        │
│    Client: ←─Response1───  Server                       │
│    Client: ←─Response2───  Server                       │
│    Client: ←─Response3───  Server                       │
│    例: ログストリーム、通知配信                           │
└─────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────┐
│ 3. Client Streaming RPC                                 │
│    Client: ──Request1──→  Server                        │
│    Client: ──Request2──→  Server                        │
│    Client: ──Request3──→  Server                        │
│    Client: ←──Response───  Server                       │
│    例: ファイルアップロード、メトリクス送信               │
└─────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────┐
│ 4. Bidirectional Streaming RPC                          │
│    Client: ──Request1──→  Server                        │
│    Client: ←─Response1───  Server                       │
│    Client: ──Request2──→  Server                        │
│    Client: ←─Response2───  Server                       │
│    例: チャット、リアルタイムゲーム                       │
└─────────────────────────────────────────────────────────┘
```

---

## 4. 公式仕様

### 4.1 主要仕様ドキュメント

| 仕様名 | 説明 | リンク |
|--------|------|--------|
| **gRPC over HTTP/2** | コアプロトコル仕様 | [grpc/grpc - protocol](https://github.com/grpc/grpc/blob/master/doc/PROTOCOL-HTTP2.md) |
| **Protocol Buffers v3** | IDL仕様 | [protobuf - proto3](https://protobuf.dev/programming-guides/proto3/) |
| **gRPC-Web** | ブラウザサポート仕様 | [grpc/grpc-web](https://github.com/grpc/grpc-web) |
| **Service Config** | クライアント設定 | [Service Config](https://github.com/grpc/grpc/blob/master/doc/service_config.md) |

### 4.2 メッセージフォーマット

```
gRPC Message Frame:

┌────────────────────────────────────────┐
│ Compressed-Flag (1 byte)               │  0 = 非圧縮, 1 = 圧縮
├────────────────────────────────────────┤
│ Message-Length (4 bytes, big-endian)   │  メッセージサイズ
├────────────────────────────────────────┤
│ Message (variable length)              │  Protobufエンコード
│ ...                                    │  されたデータ
└────────────────────────────────────────┘
```

### 4.3 ステータスコード

| コード | 名前 | 説明 | HTTPマッピング |
|--------|------|------|----------------|
| 0 | OK | 成功 | 200 |
| 1 | CANCELLED | キャンセル | 499 |
| 2 | UNKNOWN | 不明なエラー | 500 |
| 3 | INVALID_ARGUMENT | 無効な引数 | 400 |
| 4 | DEADLINE_EXCEEDED | タイムアウト | 504 |
| 5 | NOT_FOUND | 未検出 | 404 |
| 6 | ALREADY_EXISTS | 既に存在 | 409 |
| 7 | PERMISSION_DENIED | 権限なし | 403 |
| 8 | RESOURCE_EXHAUSTED | リソース枯渇 | 429 |
| 9 | FAILED_PRECONDITION | 前提条件失敗 | 400 |
| 10 | ABORTED | 中止 | 409 |
| 11 | OUT_OF_RANGE | 範囲外 | 400 |
| 12 | UNIMPLEMENTED | 未実装 | 501 |
| 13 | INTERNAL | 内部エラー | 500 |
| 14 | UNAVAILABLE | 利用不可 | 503 |
| 15 | DATA_LOSS | データ損失 | 500 |
| 16 | UNAUTHENTICATED | 未認証 | 401 |

### 4.4 メタデータ仕様

```
ヘッダーフォーマット:

Custom-Metadata = Custom-ASCII | Custom-Binary
Custom-ASCII = 1*( %x20-%x7E ) ; 印字可能ASCII
Custom-Binary = {バイナリデータをBase64エンコード}

例:
- ASCII: "authorization: Bearer token123"
- Binary: "trace-bin: <binary trace data>"

予約ヘッダー (grpc- プレフィックス):
- grpc-timeout: "1S" (タイムアウト)
- grpc-encoding: "gzip" (圧縮方式)
- grpc-message: "error description" (エラーメッセージ)
- grpc-status: "0" (ステータスコード)
```

---

## 5. RESTとの比較

### 5.1 機能比較表

| 観点 | REST | gRPC |
|------|------|------|
| **プロトコル** | HTTP/1.1 | HTTP/2 |
| **データ形式** | JSON (主), XML | Protocol Buffers |
| **API契約** | OpenAPI/Swagger (任意) | .proto (必須) |
| **ストリーミング** | Server-Sent Events, WebSocket | ネイティブサポート |
| **ブラウザサポート** | ネイティブ | gRPC-Web経由 |
| **コード生成** | ツール依存 | 公式サポート |
| **型安全性** | 弱い（JSONスキーマ） | 強い（Protobuf） |
| **パフォーマンス** | 標準 | 高速（2-10倍） |

### 5.2 パフォーマンス比較

```
ベンチマーク例 (1000件のリクエスト):

REST/JSON:
├─ レイテンシ: 45ms (平均)
├─ スループット: 22 req/sec
├─ データサイズ: 2.3 MB
└─ CPU使用率: 65%

gRPC/Protobuf:
├─ レイテンシ: 12ms (平均) ▼ 73%削減
├─ スループット: 83 req/sec ▲ 277%向上
├─ データサイズ: 0.8 MB ▼ 65%削減
└─ CPU使用率: 35% ▼ 46%削減
```

### 5.3 使い分けの指針

#### REST が適している場合
- ブラウザから直接アクセス（パブリックAPI）
- 既存のHTTPインフラを活用
- 人間が読めるデータ形式が重要
- シンプルなCRUD操作

#### gRPC が適している場合
- マイクロサービス間通信
- 低レイテンシ・高スループットが必要
- リアルタイム双方向通信
- ポリグロット環境（多言語）
- 型安全性が重要

### 5.4 ハイブリッドアプローチ

```
┌──────────────────────────────────────────┐
│         Modern Architecture              │
├──────────────────────────────────────────┤
│  Browser/Mobile                          │
│       │                                  │
│       ├─ REST/GraphQL ─→ API Gateway    │
│       │                       │          │
│       └─ gRPC-Web ────→ Envoy Proxy     │
│                               │          │
├───────────────────────────────┼──────────┤
│  Internal Services            │          │
│       ┌───────────────────────┘          │
│       │                                  │
│   ┌───┴───┐   ┌────────┐   ┌────────┐  │
│   │Service│←─→│Service │←─→│Service │  │
│   │   A   │   │   B    │   │   C    │  │
│   └───────┘   └────────┘   └────────┘  │
│        └────── gRPC ──────────┘         │
└──────────────────────────────────────────┘
```

---

## 次のステップ

1. [機能一覧と詳細](./02_grpc_features.md) - gRPCの全機能を網羅的に学ぶ
2. [ハンズオン: セットアップ](./03_hands_on_setup.md) - 実践環境の構築
3. [ハンズオン: 実装](./04_hands_on_implementation.md) - 実際のコーディング

---

## 参考資料

- [gRPC Official Documentation](https://grpc.io/docs/)
- [Protocol Buffers Documentation](https://protobuf.dev/)
- [HTTP/2 RFC 7540](https://httpwg.org/specs/rfc7540.html)
- [gRPC GitHub Repository](https://github.com/grpc/grpc)
