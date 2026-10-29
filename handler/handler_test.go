package handler

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPickGreeting(t *testing.T) {
	t.Parallel()

	weekdays := []time.Weekday{
		time.Sunday,
		time.Monday,
		time.Tuesday,
		time.Wednesday,
		time.Thursday,
		time.Friday,
		time.Saturday,
	}

	for _, wd := range weekdays {
		wd := wd
		t.Run(wd.String(), func(t *testing.T) {
			t.Parallel()

			testDate := time.Date(2026, time.March, 1+int(wd), 8, 30, 0, 0, jst)
			expectedPool := slices.Concat(weekdayGreetings[wd], generalGreetings)

			for i := 0; i < 20; i++ {
				got := pickGreeting(testDate)
				if got == "" {
					t.Fatalf("pickGreeting(%v) returned empty string", testDate)
				}
				if !slices.Contains(expectedPool, got) {
					t.Errorf("pickGreeting(%v) = %q, not found in expected pool", testDate, got)
				}
			}
		})
	}
}

func TestCreateReplyText(t *testing.T) {
	t.Parallel()

	monday := time.Date(2026, time.March, 2, 9, 0, 0, 0, jst)
	got := createReplyText(monday)

	if !strings.Contains(got, "\n今日の運勢は【") {
		t.Fatalf("createReplyText(%v) = %q, want fortune separator", monday, got)
	}

	parts := strings.Split(got, "\n今日の運勢は【")
	if len(parts) != 2 {
		t.Fatalf("unexpected reply text structure: %q", got)
	}

	greeting := parts[0]
	expectedPool := slices.Concat(weekdayGreetings[time.Monday], generalGreetings)
	if !slices.Contains(expectedPool, greeting) {
		t.Errorf("greeting %q not in Monday pool", greeting)
	}

	fortunePart := parts[1]
	if !strings.HasSuffix(fortunePart, "】です！") {
		t.Fatalf("fortune part %q does not have expected suffix", fortunePart)
	}
	fortune := strings.TrimSuffix(fortunePart, "】です！")
	if !slices.Contains(fortunes, fortune) {
		t.Errorf("fortune %q not in fortunes list %v", fortune, fortunes)
	}
}

func TestRandomnessVariety(t *testing.T) {
	t.Parallel()

	monday := time.Date(2026, time.March, 2, 9, 0, 0, 0, jst)
	seenGreetings := make(map[string]struct{})
	seenFortunes := make(map[string]struct{})

	const iterations = 100
	for i := 0; i < iterations; i++ {
		text := createReplyText(monday)
		parts := strings.Split(text, "\n今日の運勢は【")
		if len(parts) == 2 {
			seenGreetings[parts[0]] = struct{}{}
			fortune := strings.TrimSuffix(parts[1], "】です！")
			seenFortunes[fortune] = struct{}{}
		}
	}

	if len(seenGreetings) < 2 {
		t.Errorf("expected variety in greetings, got %d unique values over %d iterations", len(seenGreetings), iterations)
	}
	if len(seenFortunes) < 2 {
		t.Errorf("expected variety in fortunes, got %d unique values over %d iterations", len(seenFortunes), iterations)
	}
}

func TestContainsOhayo(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		input string
		want  bool
	}{
		// ── おはよ系 ──────────────────────────────────────
		{name: "おはよ（短縮）", input: "おはよ", want: true},
		{name: "おはよう（基本）", input: "おはよう", want: true},
		{name: "おはようございます（丁寧）", input: "おはようございます", want: true},
		{name: "おはよー（伸ばし棒）", input: "おはよー", want: true},
		{name: "おはよ〜（波線）", input: "おはよ〜", want: true},
		{name: "おはよ！（感嘆符）", input: "おはよ！", want: true},
		{name: "メンション付き", input: "@bot おはよう", want: true},
		{name: "文中に含む", input: "みんなおはようございます！", want: true},

		// ── おっは系 ──────────────────────────────────────
		{name: "おっはー", input: "おっはー", want: true},
		{name: "おっはよ", input: "おっはよ", want: true},
		{name: "おっはようございます", input: "おっはようございます", want: true},
		{name: "おっはー！！", input: "おっはー！！", want: true},

		// ── おは〇〇系（ひらがな続き）────────────────────
		{name: "おはこよ", input: "おはこよ", want: true},
		{name: "おはざっす", input: "おはざっす", want: true},

		// ── おは〇〇系（カタカナ続き）────────────────────
		{name: "おはスタ", input: "おはスタ", want: true},
		{name: "おはユー", input: "おはユー", want: true},

		// ── ローマ字 ─────────────────────────────────────
		{name: "ohayo（小文字）", input: "ohayo", want: true},
		{name: "ohayou", input: "ohayou", want: true},
		{name: "ohayoo", input: "ohayoo", want: true},
		{name: "OHAYO（大文字）", input: "OHAYO", want: true},
		{name: "Ohayo（先頭大文字）", input: "Ohayo!", want: true},

		// ── 英語 ─────────────────────────────────────────
		{name: "good morning（小文字）", input: "good morning", want: true},
		{name: "Good Morning（先頭大文字）", input: "Good Morning!", want: true},
		{name: "goodmorning（スペースなし）", input: "goodmorning", want: true},

		// ── 不一致（反応しないべきケース）───────────────
		{name: "おはなし", input: "おはなし", want: false},
		{name: "おはようなし（英字後）", input: "ohayooo no", want: true}, // ohayooo はマッチする
		{name: "こんにちは", input: "こんにちは", want: false},
		{name: "空文字", input: "", want: false},
		{name: "おはのみ", input: "おは", want: false},
		{name: "goodnight", input: "goodnight", want: false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := containsOhayo(tc.input)
			if got != tc.want {
				t.Errorf("containsOhayo(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}
