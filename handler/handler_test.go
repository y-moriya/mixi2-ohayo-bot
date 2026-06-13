package handler

import "testing"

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
