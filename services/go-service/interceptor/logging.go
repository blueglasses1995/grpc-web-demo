package interceptor

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor logs all incoming gRPC requests
func LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// リクエストログ
		log.Printf("[REQUEST] Method: %s", info.FullMethod)

		// ハンドラー実行
		resp, err := handler(ctx, req)

		// レスポンスログ
		duration := time.Since(start)
		code := status.Code(err)

		if err != nil {
			log.Printf("[RESPONSE] Method: %s, Duration: %v, Code: %s, Error: %v",
				info.FullMethod, duration, code, err)
		} else {
			log.Printf("[RESPONSE] Method: %s, Duration: %v, Code: %s",
				info.FullMethod, duration, code)
		}

		return resp, err
	}
}
