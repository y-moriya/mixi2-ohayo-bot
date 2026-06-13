package main

import (
	"context"
	"crypto/tls"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/mixigroup/mixi2-application-sdk-go/auth"
	"github.com/mixigroup/mixi2-application-sdk-go/event/stream"
	application_apiv1 "github.com/mixigroup/mixi2-application-sdk-go/gen/go/social/mixi/application/service/application_api/v1"
	application_streamv1 "github.com/mixigroup/mixi2-application-sdk-go/gen/go/social/mixi/application/service/application_stream/v1"
	"github.com/wellk/mixi2-ohayo-bot/config"
	"github.com/wellk/mixi2-ohayo-bot/handler"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	cfg := config.GetConfig()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if cfg.StreamAddress == "" {
		log.Fatal("STREAM_ADDRESS is required for stream mode")
	}

	// OAuth2 認証クライアントを作成
	authenticator, err := auth.NewAuthenticator(cfg.ClientID, cfg.ClientSecret, cfg.TokenURL)
	if err != nil {
		log.Fatalf("failed to create authenticator: %v", err)
	}

	// Stream 用 gRPC コネクションを作成
	streamConn, err := grpc.NewClient(
		cfg.StreamAddress,
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{})),
	)
	if err != nil {
		log.Fatalf("failed to connect to stream: %v", err)
	}
	defer streamConn.Close()

	// API 用 gRPC コネクションを作成
	apiConn, err := grpc.NewClient(
		cfg.APIAddress,
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{})),
	)
	if err != nil {
		log.Fatalf("failed to connect to api: %v", err)
	}
	defer apiConn.Close()

	// Stream クライアントとウォッチャーを作成
	streamClient := application_streamv1.NewApplicationServiceClient(streamConn)
	watcher := stream.NewStreamWatcher(streamClient, authenticator, stream.WithLogger(logger))

	// API クライアントを作成
	apiClient := application_apiv1.NewApplicationServiceClient(apiConn)

	// イベントハンドラを作成
	eventHandler := handler.NewHandler(apiClient, authenticator, cfg.StampID)

	// グレースフルシャットダウンの設定
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		logger.Info("shutting down...")
		cancel()
	}()

	// Stream ウォッチを開始
	logger.Info("starting ohayo-bot (stream mode)", slog.String("address", cfg.StreamAddress))
	if err := watcher.Watch(ctx, eventHandler); err != nil {
		if err != context.Canceled {
			log.Fatalf("watcher error: %v", err)
		}
	}
	logger.Info("stopped")
}
