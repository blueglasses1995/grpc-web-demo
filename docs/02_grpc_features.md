# gRPC 機能一覧と詳細

## 目次

1. [コア機能](#1-コア機能)
2. [通信パターン](#2-通信パターン)
3. [認証とセキュリティ](#3-認証とセキュリティ)
4. [エラーハンドリング](#4-エラーハンドリング)
5. [メタデータとコンテキスト](#5-メタデータとコンテキスト)
6. [インターセプター](#6-インターセプター)
7. [負荷分散とサービスディスカバリ](#7-負荷分散とサービスディスカバリ)
8. [デッドライン/タイムアウト](#8-デッドライン・タイムアウト)
9. [圧縮](#9-圧縮)
10. [リトライとヘッジング](#10-リトライとヘッジング)
11. [gRPC-Web](#11-grpc-web)
12. [リフレクションとヘルスチェック](#12-リフレクションとヘルスチェック)

---

## 1. コア機能

### 1.1 Protocol Buffers (Protobuf)

#### 基本型

```protobuf
syntax = "proto3";

message DataTypes {
  // 数値型
  int32 int_32 = 1;           // 可変長エンコーディング
  int64 int_64 = 2;
  uint32 uint_32 = 3;         // 符号なし
  uint64 uint_64 = 4;
  sint32 sint_32 = 5;         // 符号付き可変長（負数に効率的）
  sint64 sint_64 = 6;
  fixed32 fixed_32 = 7;       // 固定4バイト
  fixed64 fixed_64 = 8;       // 固定8バイト
  sfixed32 sfixed_32 = 9;     // 符号付き固定4バイト
  sfixed64 sfixed_64 = 10;    // 符号付き固定8バイト

  // 浮動小数点
  float float_val = 11;       // 32ビット
  double double_val = 12;     // 64ビット

  // ブール
  bool bool_val = 13;

  // 文字列とバイト
  string string_val = 14;     // UTF-8またはASCII
  bytes bytes_val = 15;       // 任意のバイト列
}
```

#### 複合型

```protobuf
// Enum
enum Status {
  UNKNOWN = 0;     // デフォルト値は0必須
  PENDING = 1;
  ACTIVE = 2;
  INACTIVE = 3;
}

// ネストメッセージ
message User {
  int32 id = 1;
  string name = 2;

  message Address {
    string street = 1;
    string city = 2;
    string country = 3;
  }

  Address address = 3;
  Status status = 4;
}

// Repeated（配列）
message Users {
  repeated User users = 1;
}

// Map
message UserPreferences {
  map<string, string> settings = 1;
  map<int32, User> user_map = 2;
}

// Oneof（排他的選択）
message SearchRequest {
  oneof query {
    string text = 1;
    int32 page_number = 2;
    bytes raw_query = 3;
  }
}
```

#### Any型（動的型）

```protobuf
import "google/protobuf/any.proto";

message Response {
  google.protobuf.Any data = 1;  // 任意の型を格納
}

// 使用例
User user = ...;
Response response;
response.data.PackFrom(user);

// 展開
if (response.data.Is<User>()) {
  User user;
  response.data.UnpackTo(&user);
}
```

### 1.2 サービス定義

```protobuf
syntax = "proto3";

package example.v1;

// オプション設定
option go_package = "example.com/api/v1;apiv1";
option java_package = "com.example.api.v1";
option java_multiple_files = true;

// サービス定義
service UserService {
  // Unary RPC
  rpc GetUser(GetUserRequest) returns (User);

  // Server streaming
  rpc ListUsers(ListUsersRequest) returns (stream User);

  // Client streaming
  rpc CreateUsers(stream CreateUserRequest) returns (CreateUsersResponse);

  // Bidirectional streaming
  rpc Chat(stream ChatMessage) returns (stream ChatMessage);
}

message GetUserRequest {
  int32 user_id = 1;
}

message User {
  int32 id = 1;
  string name = 2;
  string email = 3;
}
```

---

## 2. 通信パターン

### 2.1 Unary RPC（単一リクエスト/レスポンス）

```
シーケンス:
Client                          Server
  |                               |
  |── GetUser(req) ────────────→ |
  |                               | (処理)
  |← ──────────── User(res) ─────|
  |                               |
```

#### 実装例

**サーバー側（Go）:**
```go
func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    // コンテキストのキャンセルチェック
    select {
    case <-ctx.Done():
        return nil, status.Error(codes.Canceled, "request canceled")
    default:
    }

    // ビジネスロジック
    user, err := s.db.GetUserByID(req.UserId)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
    }

    return &pb.User{
        Id:    user.ID,
        Name:  user.Name,
        Email: user.Email,
    }, nil
}
```

**クライアント側（Go）:**
```go
func getUser(client pb.UserServiceClient, userID int32) (*pb.User, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    req := &pb.GetUserRequest{UserId: userID}
    user, err := client.GetUser(ctx, req)
    if err != nil {
        return nil, fmt.Errorf("GetUser failed: %w", err)
    }

    return user, nil
}
```

### 2.2 Server Streaming RPC

```
シーケンス:
Client                          Server
  |                               |
  |── ListUsers(req) ───────────→|
  |                               | (検索)
  |←─────── User1 ────────────── |
  |←─────── User2 ────────────── |
  |←─────── User3 ────────────── |
  |←─────── EOF ─────────────── |
  |                               |
```

#### 実装例

**サーバー側（Go）:**
```go
func (s *server) ListUsers(req *pb.ListUsersRequest, stream pb.UserService_ListUsersServer) error {
    users, err := s.db.ListUsers()
    if err != nil {
        return status.Errorf(codes.Internal, "failed to list users: %v", err)
    }

    for _, user := range users {
        // コンテキストキャンセルチェック
        if err := stream.Context().Err(); err != nil {
            return status.Error(codes.Canceled, "stream canceled")
        }

        // ストリーム送信
        if err := stream.Send(&pb.User{
            Id:    user.ID,
            Name:  user.Name,
            Email: user.Email,
        }); err != nil {
            return status.Errorf(codes.Internal, "failed to send: %v", err)
        }

        // レート制限（オプション）
        time.Sleep(100 * time.Millisecond)
    }

    return nil
}
```

**クライアント側（Go）:**
```go
func listUsers(client pb.UserServiceClient) error {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    stream, err := client.ListUsers(ctx, &pb.ListUsersRequest{})
    if err != nil {
        return fmt.Errorf("ListUsers failed: %w", err)
    }

    for {
        user, err := stream.Recv()
        if err == io.EOF {
            break  // ストリーム終了
        }
        if err != nil {
            return fmt.Errorf("stream receive failed: %w", err)
        }

        fmt.Printf("Received user: %v\n", user)
    }

    return nil
}
```

### 2.3 Client Streaming RPC

```
シーケンス:
Client                          Server
  |                               |
  |── CreateUsers(stream) ───────→|
  |── User1 ─────────────────────→|
  |── User2 ─────────────────────→|
  |── User3 ─────────────────────→|
  |── CloseAndRecv ──────────────→| (全て処理)
  |←───── Response ───────────── |
  |                               |
```

#### 実装例

**サーバー側（Go）:**
```go
func (s *server) CreateUsers(stream pb.UserService_CreateUsersServer) error {
    var count int32

    for {
        req, err := stream.Recv()
        if err == io.EOF {
            // ストリーム終了、レスポンス送信
            return stream.SendAndClose(&pb.CreateUsersResponse{
                Count: count,
            })
        }
        if err != nil {
            return status.Errorf(codes.Internal, "receive failed: %v", err)
        }

        // ユーザー作成
        if err := s.db.CreateUser(req.User); err != nil {
            return status.Errorf(codes.Internal, "create user failed: %v", err)
        }

        count++
    }
}
```

**クライアント側（Go）:**
```go
func createUsers(client pb.UserServiceClient, users []*pb.User) error {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    stream, err := client.CreateUsers(ctx)
    if err != nil {
        return fmt.Errorf("CreateUsers failed: %w", err)
    }

    for _, user := range users {
        if err := stream.Send(&pb.CreateUserRequest{User: user}); err != nil {
            return fmt.Errorf("send failed: %w", err)
        }
    }

    resp, err := stream.CloseAndRecv()
    if err != nil {
        return fmt.Errorf("close and receive failed: %w", err)
    }

    fmt.Printf("Created %d users\n", resp.Count)
    return nil
}
```

### 2.4 Bidirectional Streaming RPC

```
シーケンス:
Client                          Server
  |                               |
  |── Chat(stream) ──────────────→|
  |── Message1 ──────────────────→|
  |←────────────── Message1' ──── | (即座に返信可能)
  |── Message2 ──────────────────→|
  |── Message3 ──────────────────→|
  |←────────────── Message2' ──── |
  |←────────────── Message3' ──── |
  |                               |
```

#### 実装例

**サーバー側（Go）:**
```go
func (s *server) Chat(stream pb.UserService_ChatServer) error {
    for {
        msg, err := stream.Recv()
        if err == io.EOF {
            return nil
        }
        if err != nil {
            return status.Errorf(codes.Internal, "receive failed: %v", err)
        }

        // メッセージ処理
        response := &pb.ChatMessage{
            User:      "Server",
            Message:   fmt.Sprintf("Echo: %s", msg.Message),
            Timestamp: time.Now().Unix(),
        }

        // 送信
        if err := stream.Send(response); err != nil {
            return status.Errorf(codes.Internal, "send failed: %v", err)
        }
    }
}
```

**クライアント側（Go）:**
```go
func chat(client pb.UserServiceClient) error {
    ctx := context.Background()
    stream, err := client.Chat(ctx)
    if err != nil {
        return fmt.Errorf("Chat failed: %w", err)
    }

    // 送信goroutine
    go func() {
        messages := []string{"Hello", "How are you?", "Goodbye"}
        for _, msg := range messages {
            if err := stream.Send(&pb.ChatMessage{
                User:    "Client",
                Message: msg,
            }); err != nil {
                log.Printf("Send error: %v", err)
                return
            }
            time.Sleep(1 * time.Second)
        }
        stream.CloseSend()
    }()

    // 受信loop
    for {
        msg, err := stream.Recv()
        if err == io.EOF {
            break
        }
        if err != nil {
            return fmt.Errorf("receive failed: %w", err)
        }
        fmt.Printf("Received: %s\n", msg.Message)
    }

    return nil
}
```

---

## 3. 認証とセキュリティ

### 3.1 TLS/SSL

```go
// サーバー側
creds, err := credentials.NewServerTLSFromFile("server.crt", "server.key")
if err != nil {
    log.Fatalf("Failed to load TLS keys: %v", err)
}

s := grpc.NewServer(grpc.Creds(creds))

// クライアント側
creds, err := credentials.NewClientTLSFromFile("ca.crt", "")
if err != nil {
    log.Fatalf("Failed to load CA cert: %v", err)
}

conn, err := grpc.Dial(address, grpc.WithTransportCredentials(creds))
```

### 3.2 トークンベース認証

```go
// カスタム認証情報
type tokenAuth struct {
    token string
}

func (t tokenAuth) GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error) {
    return map[string]string{
        "authorization": "Bearer " + t.token,
    }, nil
}

func (t tokenAuth) RequireTransportSecurity() bool {
    return true
}

// クライアント使用
conn, err := grpc.Dial(
    address,
    grpc.WithPerRPCCredentials(tokenAuth{token: "your-token"}),
)
```

### 3.3 相互TLS認証（mTLS）

```go
// サーバー側
cert, err := tls.LoadX509KeyPair("server.crt", "server.key")
caCert, err := ioutil.ReadFile("ca.crt")
caCertPool := x509.NewCertPool()
caCertPool.AppendCertsFromPEM(caCert)

creds := credentials.NewTLS(&tls.Config{
    Certificates: []tls.Certificate{cert},
    ClientCAs:    caCertPool,
    ClientAuth:   tls.RequireAndVerifyClientCert,
})

s := grpc.NewServer(grpc.Creds(creds))

// クライアント側
cert, err := tls.LoadX509KeyPair("client.crt", "client.key")
caCert, err := ioutil.ReadFile("ca.crt")
caCertPool := x509.NewCertPool()
caCertPool.AppendCertsFromPEM(caCert)

creds := credentials.NewTLS(&tls.Config{
    Certificates: []tls.Certificate{cert},
    RootCAs:      caCertPool,
})

conn, err := grpc.Dial(address, grpc.WithTransportCredentials(creds))
```

---

## 4. エラーハンドリング

### 4.1 エラーの作成と返却

```go
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    // シンプルなエラー
    if req.UserId <= 0 {
        return nil, status.Error(codes.InvalidArgument, "user_id must be positive")
    }

    // フォーマット付きエラー
    user, err := s.db.GetUser(req.UserId)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "user %d not found: %v", req.UserId, err)
    }

    return user, nil
}
```

### 4.2 詳細エラー情報

```go
import (
    "google.golang.org/genproto/googleapis/rpc/errdetails"
)

func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
    // バリデーションエラーの詳細
    st := status.New(codes.InvalidArgument, "invalid user data")

    v := &errdetails.BadRequest_FieldViolation{
        Field:       "email",
        Description: "must be a valid email address",
    }

    br := &errdetails.BadRequest{}
    br.FieldViolations = append(br.FieldViolations, v)

    st, err := st.WithDetails(br)
    if err != nil {
        return nil, status.Error(codes.Internal, "unexpected error")
    }

    return nil, st.Err()
}
```

### 4.3 エラーのハンドリング（クライアント）

```go
user, err := client.GetUser(ctx, req)
if err != nil {
    // ステータスコード取得
    st, ok := status.FromError(err)
    if !ok {
        // gRPCエラーでない
        log.Printf("Non-gRPC error: %v", err)
        return
    }

    switch st.Code() {
    case codes.NotFound:
        log.Printf("User not found: %s", st.Message())
    case codes.InvalidArgument:
        // 詳細エラー情報の取得
        for _, detail := range st.Details() {
            if v, ok := detail.(*errdetails.BadRequest); ok {
                for _, violation := range v.GetFieldViolations() {
                    log.Printf("Field %s: %s", violation.Field, violation.Description)
                }
            }
        }
    default:
        log.Printf("Unexpected error: %v", st.Message())
    }
}
```

---

## 5. メタデータとコンテキスト

### 5.1 メタデータの送信（クライアント）

```go
import "google.golang.org/grpc/metadata"

// 送信メタデータ設定
md := metadata.Pairs(
    "authorization", "Bearer token123",
    "request-id", uuid.New().String(),
)
ctx := metadata.NewOutgoingContext(context.Background(), md)

// RPC呼び出し
user, err := client.GetUser(ctx, req)

// または Append
ctx = metadata.AppendToOutgoingContext(ctx, "key", "value")
```

### 5.2 メタデータの受信（サーバー）

```go
func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    // メタデータ取得
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return nil, status.Error(codes.Internal, "no metadata")
    }

    // 値取得
    if auth := md.Get("authorization"); len(auth) > 0 {
        token := auth[0]
        // トークン検証
    }

    // レスポンスヘッダー設定
    header := metadata.Pairs("response-id", uuid.New().String())
    grpc.SendHeader(ctx, header)

    // トレーラー設定（最後に送信）
    trailer := metadata.Pairs("status", "success")
    grpc.SetTrailer(ctx, trailer)

    return user, nil
}
```

### 5.3 メタデータの受信（クライアント）

```go
var header, trailer metadata.MD

user, err := client.GetUser(
    ctx,
    req,
    grpc.Header(&header),   // ヘッダー受信
    grpc.Trailer(&trailer), // トレーラー受信
)

if err != nil {
    return err
}

// ヘッダー値取得
if responseID := header.Get("response-id"); len(responseID) > 0 {
    log.Printf("Response ID: %s", responseID[0])
}
```

---

## 6. インターセプター

### 6.1 Unary Server Interceptor

```go
func loggingInterceptor(
    ctx context.Context,
    req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (interface{}, error) {
    start := time.Now()

    log.Printf("Method: %s, Request: %v", info.FullMethod, req)

    // ハンドラー実行
    resp, err := handler(ctx, req)

    duration := time.Since(start)
    log.Printf("Method: %s, Duration: %v, Error: %v", info.FullMethod, duration, err)

    return resp, err
}

// サーバー登録
s := grpc.NewServer(
    grpc.UnaryInterceptor(loggingInterceptor),
)
```

### 6.2 Stream Server Interceptor

```go
func streamLoggingInterceptor(
    srv interface{},
    ss grpc.ServerStream,
    info *grpc.StreamServerInfo,
    handler grpc.StreamHandler,
) error {
    start := time.Now()

    log.Printf("Stream started: %s", info.FullMethod)

    err := handler(srv, ss)

    duration := time.Since(start)
    log.Printf("Stream ended: %s, Duration: %v, Error: %v", info.FullMethod, duration, err)

    return err
}

s := grpc.NewServer(
    grpc.StreamInterceptor(streamLoggingInterceptor),
)
```

### 6.3 Client Interceptor

```go
func clientLoggingInterceptor(
    ctx context.Context,
    method string,
    req, reply interface{},
    cc *grpc.ClientConn,
    invoker grpc.UnaryInvoker,
    opts ...grpc.CallOption,
) error {
    start := time.Now()

    err := invoker(ctx, method, req, reply, cc, opts...)

    log.Printf("Call: %s, Duration: %v, Error: %v", method, time.Since(start), err)

    return err
}

conn, err := grpc.Dial(
    address,
    grpc.WithUnaryInterceptor(clientLoggingInterceptor),
)
```

### 6.4 インターセプターチェーン

```go
import "github.com/grpc-ecosystem/go-grpc-middleware"

s := grpc.NewServer(
    grpc.UnaryInterceptor(grpc_middleware.ChainUnaryServer(
        loggingInterceptor,
        authInterceptor,
        metricsInterceptor,
    )),
)
```

---

## 7. 負荷分散とサービスディスカバリ

### 7.1 クライアントサイド負荷分散

```go
import "google.golang.org/grpc/balancer/roundrobin"

// ラウンドロビン
conn, err := grpc.Dial(
    "dns:///my-service:50051",
    grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
)
```

### 7.2 カスタムリゾルバー

```go
import (
    "google.golang.org/grpc/resolver"
)

// カスタムリゾルバー実装
type customResolver struct {
    target     resolver.Target
    cc         resolver.ClientConn
    addrsStore map[string][]string
}

func (r *customResolver) ResolveNow(resolver.ResolveNowOptions) {
    // サービスディスカバリロジック
    addrs := r.discoverServices()

    r.cc.UpdateState(resolver.State{
        Addresses: addrs,
    })
}

// 使用
resolver.Register(&customResolverBuilder{})
conn, err := grpc.Dial("custom:///my-service")
```

---

## 8. デッドライン・タイムアウト

### 8.1 クライアント側タイムアウト

```go
// コンテキストタイムアウト
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

user, err := client.GetUser(ctx, req)

// デッドライン指定
deadline := time.Now().Add(5 * time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()
```

### 8.2 サーバー側デッドライン確認

```go
func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    // デッドライン取得
    deadline, ok := ctx.Deadline()
    if ok {
        remaining := time.Until(deadline)
        if remaining < 100*time.Millisecond {
            return nil, status.Error(codes.DeadlineExceeded, "insufficient time")
        }
    }

    // 長時間処理中のキャンセルチェック
    select {
    case <-ctx.Done():
        return nil, status.Error(codes.Canceled, "request canceled")
    case result := <-s.doWork(req):
        return result, nil
    }
}
```

---

## 9. 圧縮

### 9.1 メッセージ圧縮

```go
import "google.golang.org/grpc/encoding/gzip"

// サーバー側（全RPC）
s := grpc.NewServer()

// クライアント側（全RPC）
conn, err := grpc.Dial(address, grpc.WithDefaultCallOptions(
    grpc.UseCompressor(gzip.Name),
))

// 個別RPC
user, err := client.GetUser(ctx, req, grpc.UseCompressor(gzip.Name))
```

### 9.2 カスタム圧縮

```go
import "google.golang.org/grpc/encoding"

type customCompressor struct{}

func (c *customCompressor) Compress(w io.Writer) (io.WriteCloser, error) {
    return snappy.NewWriter(w), nil
}

func (c *customCompressor) Decompress(r io.Reader) (io.Reader, error) {
    return snappy.NewReader(r), nil
}

func (c *customCompressor) Name() string {
    return "custom-snappy"
}

// 登録
encoding.RegisterCompressor(&customCompressor{})
```

---

## 10. リトライとヘッジング

### 10.1 リトライポリシー

```json
{
  "methodConfig": [{
    "name": [{"service": "example.UserService"}],
    "retryPolicy": {
      "maxAttempts": 5,
      "initialBackoff": "0.1s",
      "maxBackoff": "10s",
      "backoffMultiplier": 2,
      "retryableStatusCodes": ["UNAVAILABLE", "DEADLINE_EXCEEDED"]
    }
  }]
}
```

```go
// クライアント設定
serviceConfig := `{
  "methodConfig": [{
    "name": [{"service": "example.UserService"}],
    "retryPolicy": {
      "maxAttempts": 5,
      "initialBackoff": "0.1s",
      "maxBackoff": "10s",
      "backoffMultiplier": 2,
      "retryableStatusCodes": ["UNAVAILABLE"]
    }
  }]
}`

conn, err := grpc.Dial(
    address,
    grpc.WithDefaultServiceConfig(serviceConfig),
)
```

### 10.2 ヘッジングポリシー

```json
{
  "methodConfig": [{
    "name": [{"service": "example.UserService"}],
    "hedgingPolicy": {
      "maxAttempts": 3,
      "hedgingDelay": "0.5s",
      "nonFatalStatusCodes": ["UNAVAILABLE"]
    }
  }]
}
```

---

## 11. gRPC-Web

### 11.1 アーキテクチャ

```
Browser                 Envoy Proxy              gRPC Server
  |                          |                         |
  |-- gRPC-Web Request ----> |                         |
  |    (HTTP/1.1)            |-- gRPC Request -------> |
  |                          |    (HTTP/2)             |
  |                          | <----- gRPC Response ---|
  | <-- gRPC-Web Response ---|                         |
  |                          |                         |
```

### 11.2 Envoy設定

```yaml
static_resources:
  listeners:
  - name: listener_0
    address:
      socket_address:
        address: 0.0.0.0
        port_value: 8080
    filter_chains:
    - filters:
      - name: envoy.filters.network.http_connection_manager
        typed_config:
          "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
          codec_type: AUTO
          stat_prefix: ingress_http
          route_config:
            name: local_route
            virtual_hosts:
            - name: backend
              domains: ["*"]
              routes:
              - match:
                  prefix: "/"
                route:
                  cluster: grpc_backend
              cors:
                allow_origin_string_match:
                - safe_regex:
                    regex: \.*
                allow_methods: "GET, POST, OPTIONS"
                allow_headers: "content-type,x-grpc-web,x-user-agent"
                expose_headers: "grpc-status,grpc-message"
                max_age: "1728000"
          http_filters:
          - name: envoy.filters.http.grpc_web
          - name: envoy.filters.http.cors
          - name: envoy.filters.http.router

  clusters:
  - name: grpc_backend
    type: LOGICAL_DNS
    lb_policy: ROUND_ROBIN
    dns_lookup_family: V4_ONLY
    typed_extension_protocol_options:
      envoy.extensions.upstreams.http.v3.HttpProtocolOptions:
        "@type": type.googleapis.com/envoy.extensions.upstreams.http.v3.HttpProtocolOptions
        explicit_http_config:
          http2_protocol_options: {}
    load_assignment:
      cluster_name: grpc_backend
      endpoints:
      - lb_endpoints:
        - endpoint:
            address:
              socket_address:
                address: grpc-server
                port_value: 50051
```

### 11.3 TypeScriptクライアント

```typescript
import { UserServiceClient } from './generated/user_grpc_web_pb';
import { GetUserRequest } from './generated/user_pb';

const client = new UserServiceClient('http://localhost:8080');

const request = new GetUserRequest();
request.setUserId(123);

client.getUser(request, {}, (err, response) => {
  if (err) {
    console.error('Error:', err.message);
    return;
  }
  console.log('User:', response.toObject());
});

// Promise版
const getUser = (userId: number): Promise<User> => {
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
};
```

---

## 12. リフレクションとヘルスチェック

### 12.1 サーバーリフレクション

```go
import "google.golang.org/grpc/reflection"

s := grpc.NewServer()
pb.RegisterUserServiceServer(s, &server{})

// リフレクション有効化
reflection.Register(s)

s.Serve(lis)
```

```bash
# grpcurlでリフレクション使用
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 describe example.UserService
grpcurl -plaintext -d '{"user_id": 1}' localhost:50051 example.UserService/GetUser
```

### 12.2 ヘルスチェック

```protobuf
// google/rpc/health/v1/health.proto
service Health {
  rpc Check(HealthCheckRequest) returns (HealthCheckResponse);
  rpc Watch(HealthCheckRequest) returns (stream HealthCheckResponse);
}

message HealthCheckRequest {
  string service = 1;
}

message HealthCheckResponse {
  enum ServingStatus {
    UNKNOWN = 0;
    SERVING = 1;
    NOT_SERVING = 2;
    SERVICE_UNKNOWN = 3;
  }
  ServingStatus status = 1;
}
```

```go
import "google.golang.org/grpc/health"
import healthpb "google.golang.org/grpc/health/grpc_health_v1"

s := grpc.NewServer()
healthServer := health.NewServer()
healthpb.RegisterHealthServer(s, healthServer)

// サービスステータス設定
healthServer.SetServingStatus("example.UserService", healthpb.HealthCheckResponse_SERVING)
healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING) // 全体
```

---

## まとめ

このドキュメントでは、gRPCの主要機能を網羅的に解説しました。次は実際のハンズオンで、これらの機能を実装していきます。

**次のステップ:**
- [ハンズオン: セットアップ](./03_hands_on_setup.md)
- [ハンズオン: 実装](./04_hands_on_implementation.md)
