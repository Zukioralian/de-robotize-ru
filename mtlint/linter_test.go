package main

import (
	"testing"
)

func TestLintRules(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		wantCode string
	}{
		{"banned", "В современном мире это так работает, и тут длинный хвост текста.", "BANNED"},
		{"yavl", "Кот является домашним животным, которое любит спать на диване.", "YAVL"},
		{"conn", "Тем не менее, это так. Тем не менее, мы продолжаем работать дальше.", "CONN"},
		{"quotes", "Он сказал «привет» и пошёл домой по длинной дороге вечером.", "QUOTES"},
		{"emdash", "Это — тире в длинном предложении, чтобы не сработал финал.", "EMDASH"},
		{"ellipsis", "Ну вот... И снова мы возвращаемся к этой длинной истории.", "ELLIPSIS"},
		{"excl", "Привет! Как дела! Вот такой вот длинный итоговый абзац получился.", "EXCL"},
		{"spacing", "Два  пробела внутри достаточно длинного обычного предложения.", "SPACING"},
		{"yo_mix", "Ёжик и еще раз ежик бегали по большому зеленому лесу весь день.", "YO-MIX"},
		{"homoglyph", "Пpивет мир, это длинное предложение для проверки одной буквы.", "HOMOGLYPH"},
		{"latin_svc", "Пиши в Telegram, если вдруг не сможешь найти нужную ссылку.", "LATIN-SVC"},
		{"finale", "Первый абзац.\n\nИтак, мы разобрали эту длинную историю до самого конца.", "FINALE"},
		{"qa_finale", "Первый абзац.\n\nСтоило оно того? Да.", "QA-FINALE"},
		{"punch", "Первый абзац.\n\nИтог один.", "PUNCH"},
		{"notjust", "Это не просто тест, а пример. Это не просто код, а длинная строка.", "NOTJUST"},
		{"triple", "Быстро, качественно и недорого. Просто, легко и понятно для всех.", "TRIPLE"},
		{"emoji", "Привет 😀 мир, это длинное предложение для проверки эмодзи.", "EMOJI"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := Lint(tc.text, map[string]bool{})
			found := false
			for _, iss := range issues {
				if iss.Code == tc.wantCode {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected code %s, got %+v", tc.wantCode, issues)
			}
		})
	}
}

func TestIgnoredRegions(t *testing.T) {
	text := "<!-- mtlint:ignore -->\nВ современном мире — «привет»!"
	if got := Lint(text, map[string]bool{}); len(got) != 0 {
		t.Fatalf("expected 0 issues with ignore comment, got %+v", got)
	}

	masked := "Обычный текст с примером `В современном мире` и длинным финалом без резюме."
	if got := Lint(masked, map[string]bool{}); len(got) != 0 {
		t.Fatalf("expected 0 issues for backticked phrase, got %+v", got)
	}
}
