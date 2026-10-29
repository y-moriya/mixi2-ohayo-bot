// Package handler implements the event handling logic for mixi2-ohayo-bot.
//
// このBotは「おはよう」を含むメンション・返信に対し、
// スタンプ付与とリプライ投稿で反応します。
package handler

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mixigroup/mixi2-application-sdk-go/auth"
	constv1 "github.com/mixigroup/mixi2-application-sdk-go/gen/go/social/mixi/application/const/v1"
	modelv1 "github.com/mixigroup/mixi2-application-sdk-go/gen/go/social/mixi/application/model/v1"
	application_apiv1 "github.com/mixigroup/mixi2-application-sdk-go/gen/go/social/mixi/application/service/application_api/v1"
)

var fortunes = []string{"大吉", "中吉", "小吉", "吉", "末吉"}

var jst = time.FixedZone("JST", 9*60*60)

var weekdayGreetings = map[time.Weekday][]string{
	time.Sunday: {
		"おはようございます！のんびり素敵な日曜日をお過ごしください☀️",
		"おはようございます！日曜日の朝ですね。心安らぐ良い休日を✨",
		"おはようございます！今日はいっぱい羽を伸ばしてリフレッシュしてくださいね🌿",
		"おはようございます！穏やかで楽しい日曜日になりますように☕",
	},
	time.Monday: {
		"おはようございます！新しい一週間の始まりですね。マイペースにいきましょう🌱",
		"おはようございます！月曜日の朝、今週も無理せずぼちぼちいきましょう✨",
		"おはようございます！今週も素敵な一週間になりますように☀️",
		"おはようございます！月曜日ですね。まずはあたたかい飲み物で一息ついていきましょう☕",
	},
	time.Tuesday: {
		"おはようございます！火曜日も一歩ずつ、心地よいリズムでいきましょう✨",
		"おはようございます！少しずつエンジンをかけていきましょうね☀️",
		"おはようございます！火曜日もおだやかに、良い一日になりますように🌿",
	},
	time.Wednesday: {
		"おはようございます！週の真ん中水曜日、ほどよく息抜きしながらいきましょう☕",
		"おはようございます！折り返し地点の水曜日ですね。今日も応援しています✨",
		"おはようございます！水曜日、自分のペースを大切にお過ごしください🌸",
	},
	time.Thursday: {
		"おはようございます！木曜日ですね。あと少しで週末、今日もマイペースにいきましょう✨",
		"おはようございます！週末が見えてくる木曜日、肩の力を抜いていきましょう🌿",
		"おはようございます！木曜日の朝です。今日もあたたかい一日になりますように☀️",
	},
	time.Friday: {
		"おはようございます！待ちに待った金曜日ですね。今日を駆け抜けて良い週末を迎えましょう🎉",
		"おはようございます！金曜日の朝です。今日乗り切ればお休みですね、ファイトです✨",
		"おはようございます！金曜日、気負わずマイペースに締めくくりましょう🥂",
		"おはようございます！今日一日がんばれば週末ですね。良い締めくくりになりますように☀️",
	},
	time.Saturday: {
		"おはようございます！待ち遠しかった土曜日、楽しい週末をお過ごしください✨",
		"おはようございます！土曜日の朝ですね。思い思いの素敵な休日をお過ごしください🌿",
		"おはようございます！ゆったり過ごす土曜日、心あたたまる良い一日を☕",
		"おはようございます！土曜日ですね。好きなことをしてエネルギーをチャージしましょう☀️",
	},
}

var generalGreetings = []string{
	"おはようございます！今日も良い一日になりますように☀️",
	"おはようございます！爽やかな朝ですね。今日も素敵な出会いや発見がありますように✨",
	"おはようございます！今日も無理せず、マイペースでいきましょう🌿",
	"おはようございます！笑顔あふれる一日になりますように☕",
	"おはようございます！今日も元気にいってらっしゃいませ🌸",
}

func pickGreeting(now time.Time) string {
	weekday := now.In(jst).Weekday()
	pool := slices.Concat(weekdayGreetings[weekday], generalGreetings)
	return pool[rand.IntN(len(pool))]
}

func createReplyText(now time.Time) string {
	greeting := pickGreeting(now)
	fortune := fortunes[rand.IntN(len(fortunes))]
	return greeting + "\n今日の運勢は【" + fortune + "】です！"
}

// ohayoRegexp は「おはよう」およびその表記ゆれを検出する正規表現です。
// 起動時に一度だけコンパイルされます。
//
// マッチするパターン:
//   - おはよ系   : おはよ / おはよう / おはようございます / おはよー / おはよ〜
//   - おっは系   : おっはー / おっはよ / おっはようございます
//   - おはちこよ : おはこよ などのスラング変形（おは + こよ/ざっす/ゆー/ま）
//   - カタカナ続き: おはスタ など（おは + カタカナ）
//   - ローマ字   : ohayo / ohayou / ohayoo
//   - 英語      : good morning
var ohayoRegexp = regexp.MustCompile(
	`おはよ` + // おはよ/おはよう/おはようございます/おはよー/おはよ〜 etc.
		`|おっは` + // おっはー/おっはよ/おっはようございます etc.
		`|おは[こざすゆまみ]` + // おはこよ/おはざっす/おはすー/おはゆー/おはまっす など
		`|おは[ァ-ン]` + // おはスタ/おはユー など（カタカナが続く形）
		`|ohayo` + // ohayo/ohayou/ohayoo（事前に小文字化）
		`|good\s*morning`, // good morning（事前に小文字化）
)

// Handler は event.EventHandler インターフェースを実装します。
type Handler struct {
	logger        *slog.Logger
	apiClient     application_apiv1.ApplicationServiceClient
	authenticator auth.Authenticator
	stampID       string
}

// NewHandler は新しい Handler を生成します。
func NewHandler(
	apiClient application_apiv1.ApplicationServiceClient,
	authenticator auth.Authenticator,
	stampID string,
) *Handler {
	return &Handler{
		logger:        slog.Default(),
		apiClient:     apiClient,
		authenticator: authenticator,
		stampID:       stampID,
	}
}

// Handle は mixi2 からのイベントを処理します。
func (h *Handler) Handle(ctx context.Context, ev *modelv1.Event) error {
	switch ev.EventType {
	case constv1.EventType_EVENT_TYPE_POST_CREATED:
		h.logger.Info("received POST_CREATED event",
			slog.String("event_id", ev.EventId),
		)
		return h.handlePostCreated(ctx, ev.GetPostCreatedEvent())

	default:
		h.logger.Info("received event (no handler)",
			slog.String("event_id", ev.EventId),
			slog.Int("event_type", int(ev.EventType)),
		)
	}
	return nil
}

// handlePostCreated は POST_CREATED イベントを処理します。
// メンション・返信で「おはよう」を含む場合にのみ反応します。
func (h *Handler) handlePostCreated(ctx context.Context, ev *modelv1.PostCreatedEvent) error {
	if ev == nil {
		return nil
	}

	// メンション または 返信 のみ処理する
	reasons := ev.GetEventReasonList()
	isMentionedOrReplied := slices.Contains(reasons, constv1.EventReason_EVENT_REASON_POST_MENTIONED) ||
		slices.Contains(reasons, constv1.EventReason_EVENT_REASON_POST_REPLY)
	if !isMentionedOrReplied {
		h.logger.Info("skipping: not a mention or reply",
			slog.Any("reasons", reasons),
		)
		return nil
	}

	post := ev.GetPost()
	if post == nil {
		return nil
	}

	postID := post.GetPostId()
	text := post.GetText()

	h.logger.Info("checking post for ohayo",
		slog.String("post_id", postID),
		slog.String("text", text),
	)

	// 「おはよう」を含まない場合はスキップ
	if !containsOhayo(text) {
		h.logger.Info("skipping: text does not contain おはよう",
			slog.String("post_id", postID),
		)
		return nil
	}

	// 認証済みコンテキストを取得
	authCtx, err := h.authenticator.AuthorizedContext(ctx)
	if err != nil {
		return err
	}

	// スタンプを付与
	if err := h.addStamp(authCtx, postID); err != nil {
		// スタンプ付与が失敗してもリプライは試みる
		h.logger.Error("failed to add stamp",
			slog.String("post_id", postID),
			slog.Any("error", err),
		)
	}

	// リプライを投稿
	if err := h.createReply(authCtx, postID); err != nil {
		return err
	}

	h.logger.Info("responded to ohayo",
		slog.String("post_id", postID),
	)
	return nil
}

// addStamp は指定ポストにスタンプを付与します。
func (h *Handler) addStamp(ctx context.Context, postID string) error {
	_, err := h.apiClient.AddStampToPost(ctx, &application_apiv1.AddStampToPostRequest{
		PostId:  postID,
		StampId: h.stampID,
	})
	if err != nil {
		return err
	}
	h.logger.Info("stamp added",
		slog.String("post_id", postID),
		slog.String("stamp_id", h.stampID),
	)
	return nil
}

// createReply は指定ポストへの返信を投稿します。
func (h *Handler) createReply(ctx context.Context, inReplyToPostID string) error {
	reply := createReplyText(time.Now())
	_, err := h.apiClient.CreatePost(ctx, &application_apiv1.CreatePostRequest{
		Text:            reply,
		InReplyToPostId: &inReplyToPostID,
	})
	if err != nil {
		return err
	}
	h.logger.Info("reply posted",
		slog.String("in_reply_to_post_id", inReplyToPostID),
		slog.String("text", reply),
	)
	return nil
}

// containsOhayo はテキストに「おはよう」またはその表記ゆれが含まれるか判定します。
// ASCII 部分は小文字化して判定します（ローマ字・英語の大文字小文字を吸収）。
func containsOhayo(text string) bool {
	// ASCII 部分のみ小文字化（日本語文字はそのまま）
	normalized := strings.ToLower(text)
	return ohayoRegexp.MatchString(normalized)
}
