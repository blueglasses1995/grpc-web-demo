# ハンズオン: 実装編

このドキュメントでは、gRPC-Webを使ったReact/TypeScriptフロントエンドの実装と、各サービスのカスタマイズ方法を学びます。

## 目次

1. [学習の流れ](#1-学習の流れ)
2. [実装済みサービスの理解](#2-実装済みサービスの理解)
3. [React フロントエンド実装](#3-react-フロントエンド実装)
4. [カスタマイズ演習](#4-カスタマイズ演習)
5. [本番環境への準備](#5-本番環境への準備)

---

## 1. 学習の流れ

### 推奨学習パス

```
1. 理論学習 (2-3時間)
   ├─ gRPC概論を読む
   └─ 機能詳細を確認

2. 環境構築 (30分)
   ├─ セットアップガイドに従う
   └─ サービス起動確認

3. コードリーディング (2-3時間) ★ここから
   ├─ Goサービスを理解
   ├─ Pythonサービスを理解
   └─ TypeScriptサービスを理解

4. フロントエンド実装 (3-4時間)
   ├─ gRPC-Webクライアント作成
   ├─ UI実装
   └─ 統合テスト

5. カスタマイズ (2-3時間)
   └─ 独自機能を追加
```

---

## 2. 実装済みサービスの理解

### 2.1 Go Service (UserService) の解説

#### アーキテクチャ
```
services/go-service/
├── main.go                    # エントリーポイント
├── server/
│   └── user_server.go         # ビジネスロジック
├── interceptor/
│   ├── logging.go             # ロギングインターセプター
│   └── auth.go                # 認証インターセプター
└── go.mod
```

#### 重要ポイント

**1. インターセプターチェーン (main.go:27-30)**
```go
s := grpc.NewServer(
    grpc.ChainUnaryInterceptor(
        loggingInterceptor,  // 先に実行
        authInterceptor,     // 後に実行
    ),
)
```

**2. エラーハンドリング (server/user_server.go:78-80)**
```go
if !exists {
    return nil, status.Errorf(codes.NotFound, "user with id %d not found", req.UserId)
}
```

**3. メタデータ処理 (server/user_server.go:67-73)**
```go
md, ok := metadata.FromIncomingContext(ctx)
if ok {
    if requestID := md.Get("request-id"); len(requestID) > 0 {
        log.Printf("Processing request ID: %s", requestID[0])
    }
}
```

#### 演習: 新しいRPCメソッドを追加

**課題**: パスワード変更メソッドを実装せよ

```go
// 1. protoに定義追加
message ChangePasswordRequest {
  int32 user_id = 1;
  string old_password = 2;
  string new_password = 3;
}

message ChangePasswordResponse {
  bool success = 1;
  string message = 2;
}

service UserService {
  rpc ChangePassword(ChangePasswordRequest) returns (ChangePasswordResponse);
}

// 2. サーバー実装 (server/user_server.go)
func (s *UserServer) ChangePassword(ctx context.Context, req *userv1.ChangePasswordRequest) (*userv1.ChangePasswordResponse, error) {
    // TODO: 実装してください
    // 1. ユーザーの存在確認
    // 2. 旧パスワードの検証
    // 3. 新パスワードのバリデーション
    // 4. パスワード更新
    return &userv1.ChangePasswordResponse{
        Success: true,
        Message: "Password changed successfully",
    }, nil
}
```

### 2.2 Python Service (ProductService) の解説

#### Server Streaming の実装

**重要ポイント (server/product_service.py:78-101)**

```python
def ListProducts(self, request, context):
    """Server Streaming RPC"""
    # フィルタリング
    filtered_products = []
    for product in self.products.values():
        if request.category and product['category'] != request.category:
            continue
        filtered_products.append(product)

    # ストリーミング送信
    for product in filtered_products:
        if context.is_active():  # クライアントが接続中か確認
            time.sleep(0.1)      # 処理をシミュレート
            yield product
        else:
            break  # クライアント切断時
```

#### 演習: カスタムフィルタの実装

**課題**: 在庫アラート機能を実装せよ（在庫が閾値以下の商品をストリーミング）

```python
def GetLowStockProducts(self, request, context):
    """在庫が少ない商品を取得（Server Streaming）"""
    threshold = request.threshold or 10

    for product in self.products.values():
        if product['stock'] <= threshold and product['status'] == 1:
            # TODO: メタデータに警告レベルを追加
            context.send_initial_metadata([
                ('alert-level', 'warning' if product['stock'] > 5 else 'critical')
            ])
            yield product
```

### 2.3 TypeScript Service (ChatService) の解説

#### Bidirectional Streaming の実装

**重要ポイント (src/server/chat-service.ts:52-90)**

```typescript
chat(call: grpc.ServerDuplexStream<ChatMessage, ChatMessage>): void {
  // 受信ハンドラー
  call.on('data', (message: ChatMessage) => {
    // メッセージ処理
    this.broadcastToRoom(message.room_id, message);
  });

  // 切断ハンドラー
  call.on('end', () => {
    // クリーンアップ処理
  });

  call.on('error', (error) => {
    console.error('Stream error:', error);
  });
}
```

#### 演習: プライベートメッセージ機能

**課題**: 1対1のダイレクトメッセージ機能を実装せよ

```typescript
sendDirectMessage(
  call: grpc.ServerDuplexStream<DirectMessage, DirectMessage>
): void {
  // TODO: 実装してください
  // 1. 送信者と受信者のIDを管理
  // 2. 特定ユーザーにのみメッセージを送信
  // 3. オンライン状態を管理
}
```

---

## 3. React フロントエンド実装

### 3.1 プロジェクトセットアップ

```bash
# Reactアプリ作成
npx create-react-app frontend --template typescript
cd frontend

# gRPC-Web関連パッケージ
npm install grpc-web google-protobuf
npm install --save-dev @types/google-protobuf
```

### 3.2 ディレクトリ構造

```
frontend/
├── src/
│   ├── components/
│   │   ├── UserManagement.tsx    # ユーザーCRUD
│   │   ├── ProductList.tsx        # 商品一覧（ストリーミング）
│   │   └── ChatRoom.tsx           # チャット（双方向）
│   ├── services/
│   │   ├── userService.ts         # User gRPC client
│   │   ├── productService.ts      # Product gRPC client
│   │   └── chatService.ts         # Chat gRPC client
│   ├── proto/                     # 生成されたprotoファイル
│   └── App.tsx
├── package.json
└── tsconfig.json
```

### 3.3 gRPC-Webクライアント実装

#### UserService クライアント

```typescript
// src/services/userService.ts
import { UserServiceClient } from '../proto/UserServiceClientPb';
import {
  GetUserRequest,
  CreateUserRequest,
  User
} from '../proto/user_pb';

const client = new UserServiceClient('http://localhost:8080', null, null);

export class UserService {
  async getUser(userId: number): Promise<User> {
    return new Promise((resolve, reject) => {
      const request = new GetUserRequest();
      request.setUserId(userId);

      client.getUser(request, {}, (err, response) => {
        if (err) {
          reject(err);
        } else {
          resolve(response);
        }
      });
    });
  }

  async createUser(
    username: string,
    email: string,
    fullName: string,
    password: string
  ): Promise<User> {
    return new Promise((resolve, reject) => {
      const request = new CreateUserRequest();
      request.setUsername(username);
      request.setEmail(email);
      request.setFullName(fullName);
      request.setPassword(password);

      client.createUser(request, {}, (err, response) => {
        if (err) {
          reject(err);
        } else {
          resolve(response);
        }
      });
    });
  }

  // ListUsers with streaming
  listUsers(
    pageSize: number,
    page: number,
    onData: (user: User) => void,
    onEnd: () => void,
    onError: (error: Error) => void
  ) {
    const request = new ListUsersRequest();
    request.setPageSize(pageSize);
    request.setPage(page);

    const stream = client.listUsers(request, {});

    stream.on('data', (response) => {
      response.getUsersList().forEach(onData);
      onEnd();
    });

    stream.on('error', onError);
  }
}

export const userService = new UserService();
```

#### ProductService クライアント (Server Streaming)

```typescript
// src/services/productService.ts
import { ProductServiceClient } from '../proto/ProductServiceClientPb';
import { ListProductsRequest, Product } from '../proto/product_pb';

const client = new ProductServiceClient('http://localhost:8080', null, null);

export class ProductService {
  listProducts(
    onData: (product: Product) => void,
    onEnd: () => void,
    onError: (error: Error) => void,
    options?: { category?: number; limit?: number }
  ) {
    const request = new ListProductsRequest();

    if (options?.category) {
      request.setCategory(options.category);
    }
    if (options?.limit) {
      request.setLimit(options.limit);
    }

    const stream = client.listProducts(request, {});

    stream.on('data', onData);
    stream.on('end', onEnd);
    stream.on('error', onError);

    return stream;
  }
}

export const productService = new ProductService();
```

#### ChatService クライアント (Bidirectional Streaming)

```typescript
// src/services/chatService.ts
import { ChatServiceClient } from '../proto/ChatServiceClientPb';
import { ChatMessage } from '../proto/chat_pb';

const client = new ChatServiceClient('http://localhost:8080', null, null);

export class ChatService {
  chat(
    onMessage: (message: ChatMessage) => void,
    onError: (error: Error) => void
  ) {
    const stream = client.chat({});

    stream.on('data', onMessage);
    stream.on('error', onError);
    stream.on('end', () => {
      console.log('Chat stream ended');
    });

    return {
      send: (message: ChatMessage) => {
        stream.write(message);
      },
      end: () => {
        stream.end();
      }
    };
  }
}

export const chatService = new ChatService();
```

### 3.4 Reactコンポーネント実装

#### UserManagement コンポーネント

```typescript
// src/components/UserManagement.tsx
import React, { useState, useEffect } from 'react';
import { userService } from '../services/userService';
import { User } from '../proto/user_pb';

export const UserManagement: React.FC = () => {
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [formData, setFormData] = useState({
    username: '',
    email: '',
    fullName: '',
    password: ''
  });

  const loadUsers = () => {
    setLoading(true);
    setError(null);

    userService.listUsers(
      10,
      1,
      (user) => {
        setUsers((prev) => [...prev, user]);
      },
      () => {
        setLoading(false);
      },
      (err) => {
        setError(err.message);
        setLoading(false);
      }
    );
  };

  const handleCreateUser = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      await userService.createUser(
        formData.username,
        formData.email,
        formData.fullName,
        formData.password
      );

      // リセット
      setFormData({ username: '', email: '', fullName: '', password: '' });
      loadUsers();
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadUsers();
  }, []);

  return (
    <div className="user-management">
      <h2>User Management</h2>

      {/* Create User Form */}
      <form onSubmit={handleCreateUser}>
        <input
          type="text"
          placeholder="Username"
          value={formData.username}
          onChange={(e) => setFormData({ ...formData, username: e.target.value })}
          required
        />
        <input
          type="email"
          placeholder="Email"
          value={formData.email}
          onChange={(e) => setFormData({ ...formData, email: e.target.value })}
          required
        />
        <input
          type="text"
          placeholder="Full Name"
          value={formData.fullName}
          onChange={(e) => setFormData({ ...formData, fullName: e.target.value })}
          required
        />
        <input
          type="password"
          placeholder="Password"
          value={formData.password}
          onChange={(e) => setFormData({ ...formData, password: e.target.value })}
          required
        />
        <button type="submit" disabled={loading}>
          {loading ? 'Creating...' : 'Create User'}
        </button>
      </form>

      {/* Error Display */}
      {error && <div className="error">{error}</div>}

      {/* User List */}
      <div className="user-list">
        <h3>Users</h3>
        {users.map((user) => (
          <div key={user.getId()} className="user-card">
            <h4>{user.getFullName()}</h4>
            <p>Username: {user.getUsername()}</p>
            <p>Email: {user.getEmail()}</p>
            <p>Role: {user.getRole()}</p>
          </div>
        ))}
      </div>
    </div>
  );
};
```

#### ProductList コンポーネント (Server Streaming)

```typescript
// src/components/ProductList.tsx
import React, { useState, useEffect } from 'react';
import { productService } from '../services/productService';
import { Product } from '../proto/product_pb';

export const ProductList: React.FC = () => {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(false);
  const [streamActive, setStreamActive] = useState(false);

  const startStreaming = () => {
    setLoading(true);
    setStreamActive(true);
    setProducts([]);

    productService.listProducts(
      (product) => {
        // 商品が1つずつストリーミングされる
        setProducts((prev) => [...prev, product]);
      },
      () => {
        setLoading(false);
        setStreamActive(false);
        console.log('Product streaming completed');
      },
      (error) => {
        console.error('Stream error:', error);
        setLoading(false);
        setStreamActive(false);
      },
      { limit: 10 }
    );
  };

  return (
    <div className="product-list">
      <h2>Product List (Server Streaming Demo)</h2>

      <button onClick={startStreaming} disabled={streamActive}>
        {streamActive ? 'Streaming...' : 'Start Streaming Products'}
      </button>

      <div className="products">
        {products.map((product, index) => (
          <div
            key={product.getId()}
            className="product-card"
            style={{
              animation: `fadeIn 0.3s ease-in ${index * 0.1}s both`
            }}
          >
            <h3>{product.getName()}</h3>
            <p>{product.getDescription()}</p>
            <p className="price">${product.getPrice().toFixed(2)}</p>
            <p className="stock">Stock: {product.getStock()}</p>
          </div>
        ))}
      </div>

      <style>{`
        @keyframes fadeIn {
          from {
            opacity: 0;
            transform: translateY(20px);
          }
          to {
            opacity: 1;
            transform: translateY(0);
          }
        }
      `}</style>
    </div>
  );
};
```

#### ChatRoom コンポーネント (Bidirectional Streaming)

```typescript
// src/components/ChatRoom.tsx
import React, { useState, useEffect, useRef } from 'react';
import { chatService } from '../services/chatService';
import { ChatMessage } from '../proto/chat_pb';

export const ChatRoom: React.FC = () => {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [inputMessage, setInputMessage] = useState('');
  const [connected, setConnected] = useState(false);
  const [username] = useState(`User${Math.floor(Math.random() * 1000)}`);
  const streamRef = useRef<any>(null);

  const connect = () => {
    const stream = chatService.chat(
      (message) => {
        // 新しいメッセージを受信
        setMessages((prev) => [...prev, message]);
      },
      (error) => {
        console.error('Chat error:', error);
        setConnected(false);
      }
    );

    streamRef.current = stream;
    setConnected(true);

    // 参加メッセージ送信
    const joinMessage = new ChatMessage();
    joinMessage.setRoomId(1);
    joinMessage.setUserId(Math.floor(Math.random() * 10000));
    joinMessage.setUsername(username);
    joinMessage.setContent(`${username} joined the chat`);
    joinMessage.setType(5); // JOIN
    stream.send(joinMessage);
  };

  const sendMessage = () => {
    if (!inputMessage.trim() || !connected) return;

    const message = new ChatMessage();
    message.setRoomId(1);
    message.setUserId(Math.floor(Math.random() * 10000));
    message.setUsername(username);
    message.setContent(inputMessage);
    message.setType(1); // TEXT

    streamRef.current?.send(message);
    setInputMessage('');
  };

  const disconnect = () => {
    streamRef.current?.end();
    setConnected(false);
  };

  useEffect(() => {
    return () => {
      disconnect();
    };
  }, []);

  return (
    <div className="chat-room">
      <h2>Chat Room (Bidirectional Streaming)</h2>

      {!connected ? (
        <button onClick={connect}>Connect to Chat</button>
      ) : (
        <>
          <div className="messages">
            {messages.map((msg, index) => (
              <div
                key={index}
                className={`message ${msg.getType() !== 1 ? 'system' : ''}`}
              >
                <strong>{msg.getUsername()}:</strong> {msg.getContent()}
              </div>
            ))}
          </div>

          <div className="input-area">
            <input
              type="text"
              value={inputMessage}
              onChange={(e) => setInputMessage(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && sendMessage()}
              placeholder="Type a message..."
            />
            <button onClick={sendMessage}>Send</button>
            <button onClick={disconnect}>Disconnect</button>
          </div>
        </>
      )}
    </div>
  );
};
```

---

## 4. カスタマイズ演習

### 演習1: 認証フロー実装

**目標**: ログイン機能を実装し、認証トークンをメタデータに含める

```typescript
// 実装すべき機能:
// 1. Login コンポーネント
// 2. トークンの保存 (localStorage)
// 3. gRPC呼び出し時にトークンをヘッダーに追加

const metadata = {
  'authorization': `Bearer ${token}`
};

client.getUser(request, metadata, callback);
```

### 演習2: エラーハンドリング強化

**目標**: グローバルエラーハンドラーを実装

```typescript
// src/utils/grpcErrorHandler.ts
export const handleGrpcError = (error: any): string => {
  // gRPCステータスコードに応じたメッセージ
  switch (error.code) {
    case 1: // CANCELLED
      return 'Request was cancelled';
    case 3: // INVALID_ARGUMENT
      return 'Invalid input provided';
    case 5: // NOT_FOUND
      return 'Resource not found';
    case 16: // UNAUTHENTICATED
      return 'Authentication required';
    default:
      return `Error: ${error.message}`;
  }
};
```

### 演習3: リトライ機構

**目標**: 失敗時の自動リトライを実装

```typescript
async function retryableRequest<T>(
  request: () => Promise<T>,
  maxRetries: number = 3,
  delay: number = 1000
): Promise<T> {
  for (let i = 0; i < maxRetries; i++) {
    try {
      return await request();
    } catch (error: any) {
      if (i === maxRetries - 1) throw error;

      // リトライ可能なエラーかチェック
      if (error.code === 14) { // UNAVAILABLE
        await new Promise(resolve => setTimeout(resolve, delay * (i + 1)));
        continue;
      }
      throw error;
    }
  }
  throw new Error('Max retries exceeded');
}
```

---

## 5. 本番環境への準備

### 5.1 環境変数設定

```typescript
// .env.production
REACT_APP_GRPC_ENDPOINT=https://api.example.com
REACT_APP_USE_TLS=true

// src/config.ts
export const config = {
  grpcEndpoint: process.env.REACT_APP_GRPC_ENDPOINT || 'http://localhost:8080',
  useTLS: process.env.REACT_APP_USE_TLS === 'true'
};
```

### 5.2 TLS設定

```typescript
import { grpc } from '@grpc/grpc-js';

const credentials = config.useTLS
  ? grpc.credentials.createSsl()
  : grpc.credentials.createInsecure();

const client = new UserServiceClient(config.grpcEndpoint, credentials);
```

### 5.3 パフォーマンス最適化

```typescript
// Lazy loading
const ProductList = React.lazy(() => import('./components/ProductList'));
const ChatRoom = React.lazy(() => import('./components/ChatRoom'));

// Connection pooling
const clientOptions = {
  'grpc.keepalive_time_ms': 10000,
  'grpc.keepalive_timeout_ms': 5000,
  'grpc.keepalive_permit_without_calls': 1,
  'grpc.http2.max_pings_without_data': 0
};
```

---

## まとめ

このハンズオンで学んだこと:

1. ✅ gRPC-Webクライアントの実装方法
2. ✅ Unary/Streaming/Bidirectional RPCの使い分け
3. ✅ Reactとの統合
4. ✅ エラーハンドリングとリトライ
5. ✅ 本番環境への準備

次のステップ:
- メトリクス収集 (Prometheus)
- 分散トレーシング (Jaeger)
- 負荷テスト (ghz)
- セキュリティ強化 (mTLS)
