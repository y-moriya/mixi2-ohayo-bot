package config

import (
	"log"

	"github.com/kelseyhightower/envconfig"
)

// Config はアプリケーションの設定を保持します。
type Config struct {
	// OAuth2 認証
	ClientID     string `envconfig:"CLIENT_ID" required:"true"`
	ClientSecret string `envconfig:"CLIENT_SECRET" required:"true"`
	TokenURL     string `envconfig:"TOKEN_URL" required:"true"`

	// API エンドポイント
	APIAddress    string `envconfig:"API_ADDRESS" required:"true"`
	StreamAddress string `envconfig:"STREAM_ADDRESS"`

	// Webhook 設定
	SignaturePublicKey string `envconfig:"SIGNATURE_PUBLIC_KEY"`
	Port               string `envconfig:"PORT" default:"8080"`

	// Bot 設定
	// StampID は AddStampToPost で使用するスタンプIDです。
	// mixi2 コンソールまたは GetStamps API で取得できる公式スタンプIDを指定してください。
	StampID string `envconfig:"STAMP_ID" required:"true"`
}

// GetConfig は環境変数から設定を読み込みます。
func GetConfig() *Config {
	var c Config
	if err := envconfig.Process("", &c); err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	return &c
}
