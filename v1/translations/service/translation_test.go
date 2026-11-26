package service

import (
	"context"
	"strings"
	"testing"

	"medilingo/backend/v1/translations/model/vo"
)

func TestFormatTranslations(t *testing.T) {
	result, err := formatTranslations(map[string]string{"en": "2 mg", "zh": "2 mg", "ja": "2 mg"})
	if err != nil || len(result.Translations) != 3 {
		t.Fatalf("unexpected translation result: %v", err)
	}
	for expected, item := range result.Translations {
		if *item.LanguageCode != expected || *item.Description != "2 mg" {
			t.Fatalf("incorrect language mapping at %d", expected)
		}
	}
	for _, descriptions := range []map[string]string{
		{"en": "x", "zh": "y"},
		{"en": "x", "zh": "y", "ja": " "},
		{"en": "x", "zh": "y", "ja": strings.Repeat("あ", 501)},
	} {
		if _, err := formatTranslations(descriptions); err != ErrInvalidTranslation {
			t.Fatalf("invalid provider response accepted: %v", err)
		}
	}
}

func TestRejectInvalidSource(t *testing.T) {
	for _, source := range []string{" ", strings.Repeat("약", 501)} {
		if _, err := Translate(context.Background(), vo.TranslationRequest{DescriptionKo: &source}); err != ErrInvalidSource {
			t.Fatalf("invalid source accepted: %v", err)
		}
	}
}
