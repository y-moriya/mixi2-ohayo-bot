// get-stamps は利用可能なスタンプ一覧を表示するデバッグツールです。
// STAMP_ID の設定前に実行して、使いたいスタンプの ID を確認してください。
//
// 使い方:
//
//	source .env
//	mise exec go -- go run ./tools/get-stamps/
package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"os"

	"github.com/mixigroup/mixi2-application-sdk-go/auth"
	constv1 "github.com/mixigroup/mixi2-application-sdk-go/gen/go/social/mixi/application/const/v1"
	application_apiv1 "github.com/mixigroup/mixi2-application-sdk-go/gen/go/social/mixi/application/service/application_api/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	tokenURL := os.Getenv("TOKEN_URL")
	apiAddress := os.Getenv("API_ADDRESS")

	if clientID == "" || clientSecret == "" || tokenURL == "" || apiAddress == "" {
		log.Fatal("CLIENT_ID, CLIENT_SECRET, TOKEN_URL, API_ADDRESS を設定してください")
	}

	authenticator, err := auth.NewAuthenticator(clientID, clientSecret, tokenURL)
	if err != nil {
		log.Fatalf("authenticator 作成失敗: %v", err)
	}

	conn, err := grpc.NewClient(
		apiAddress,
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{})),
	)
	if err != nil {
		log.Fatalf("gRPC 接続失敗: %v", err)
	}
	defer conn.Close()

	apiClient := application_apiv1.NewApplicationServiceClient(conn)

	ctx, err := authenticator.AuthorizedContext(context.Background())
	if err != nil {
		log.Fatalf("認証失敗: %v", err)
	}

	// NOTE: OfficialStampLanguage を指定しないと公式スタンプは空で返る（API 仕様）
	lang := constv1.LanguageCode_LANGUAGE_CODE_JP
	resp, err := apiClient.GetStamps(ctx, &application_apiv1.GetStampsRequest{
		OfficialStampLanguage: &lang,
	})
	if err != nil {
		log.Fatalf("GetStamps 失敗: %v", err)
	}

	fmt.Println("=== 公式スタンプセット一覧 (JP) ===")
	if len(resp.GetOfficialStampSets()) == 0 {
		fmt.Println("  （公式スタンプセットなし）")
	}
	for _, set := range resp.GetOfficialStampSets() {
		fmt.Printf("\n[セット] %s (stamp_set_id: %s)\n", set.GetName(), set.GetStampSetId())
		for _, stamp := range set.GetStamps() {
			fmt.Printf("  stamp_id: %-40s  index: %d  tags: %v\n",
				stamp.GetStampId(), stamp.GetIndex(), stamp.GetSearchTags())
		}
	}

	fmt.Println("\n=== コミュニティスタンプセット一覧 ===")
	if len(resp.GetCommunityStampSets()) == 0 {
		fmt.Println("  （コミュニティスタンプセットなし）")
	}
	for _, set := range resp.GetCommunityStampSets() {
		fmt.Printf("\n[コミュニティセット] community_id: %s\n", set.GetCommunityId())
		for _, stamp := range set.GetStamps() {
			fmt.Printf("  stamp_id: %-40s  tags: %v\n",
				stamp.GetStampId(), stamp.GetSearchTags())
		}
	}
}
