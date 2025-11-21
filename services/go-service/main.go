package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/blueglasses1995/grpc-web-demo/services/go-service/interceptor"
	"github.com/blueglasses1995/grpc-web-demo/services/go-service/server"
	userv1 "github.com/blueglasses1995/grpc-web-demo/gen/go/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	port = ":50051"
)

func main() {
	// リスナー作成
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// インターセプターチェーン
	loggingInterceptor := interceptor.LoggingInterceptor()
	authInterceptor := interceptor.AuthInterceptor()

	// gRPCサーバー作成
	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingInterceptor,
			authInterceptor,
		),
	)

	// サービス登録
	userService := server.NewUserServer()
	userv1.RegisterUserServiceServer(s, userService)

	// リフレクション有効化（開発用）
	reflection.Register(s)

	log.Printf("gRPC server listening on %s", port)

	// Graceful shutdown
	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// シグナル待機
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gRPC server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan struct{})
	go func() {
		s.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Server gracefully stopped")
	case <-ctx.Done():
		log.Println("Server shutdown timeout, forcing stop")
		s.Stop()
	}
}
