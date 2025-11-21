package interceptor

import (
	"context"
	"log"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// 認証不要のメソッド
var publicMethods = map[string]bool{
	"/example.user.v1.UserService/Authenticate": true,
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo": true,
}

// AuthInterceptor validates authentication tokens
func AuthInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// パブリックメソッドは認証スキップ
		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		// メタデータからトークン取得
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "metadata not found")
		}

		authHeaders := md.Get("authorization")
		if len(authHeaders) == 0 {
			// 開発用: authorizationヘッダーがなくても許可
			log.Printf("[AUTH] No authorization header, allowing request (dev mode)")
			return handler(ctx, req)
		}

		token := authHeaders[0]

		// Bearer トークン検証
		if !strings.HasPrefix(token, "Bearer ") {
			return nil, status.Error(codes.Unauthenticated, "invalid token format")
		}

		tokenValue := strings.TrimPrefix(token, "Bearer ")

		// トークン検証（実際はJWT検証など）
		// デモ用: "token_" で始まればOK
		if !strings.HasPrefix(tokenValue, "token_") {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		log.Printf("[AUTH] Valid token for method: %s", info.FullMethod)

		// コンテキストにユーザー情報を追加（実際はトークンから取得）
		ctx = context.WithValue(ctx, "user_id", "extracted_from_token")

		return handler(ctx, req)
	}
}
