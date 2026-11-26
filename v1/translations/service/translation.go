package service

import (
	"context"
	"errors"
	"os"
	"strings"
	"unicode/utf8"

	"medilingo/backend/v1/translations/model/vo"
	"medilingo/backend/v1/translations/repository"
)

var ErrInvalidSource = errors.New("invalid Korean description")
var ErrInvalidTranslation = errors.New("invalid translation output")

type Translator interface {
	Translate(ctx context.Context, source string) (map[string]string, error)
}

func configuredTranslator() (Translator, error) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TRANSLATION_PROVIDER"))) {
	case "", "openai":
		return repository.OpenAITranslator{}, nil
	case "google":
		return repository.NewGoogleTranslator()
	default:
		return nil, repository.ErrNotConfigured
	}
}

func Translate(ctx context.Context, request vo.TranslationRequest) (vo.TranslationResponse, error) {
	if request.DescriptionKo == nil || !validDescription(*request.DescriptionKo) {
		return vo.TranslationResponse{}, ErrInvalidSource
	}
	translator, err := configuredTranslator()
	if err != nil {
		return vo.TranslationResponse{}, err
	}
	descriptions, err := translator.Translate(ctx, *request.DescriptionKo)
	if err != nil {
		return vo.TranslationResponse{}, err
	}
	return formatTranslations(descriptions)
}

func validDescription(value string) bool {
	return strings.TrimSpace(value) != "" && utf8.RuneCountInString(value) <= 500
}

func formatTranslations(descriptions map[string]string) (vo.TranslationResponse, error) {
	if len(descriptions) != 3 {
		return vo.TranslationResponse{}, ErrInvalidTranslation
	}

	result := vo.TranslationResponse{Translations: make([]vo.Translation, 0, 3)}
	for code, language := range []string{"en", "zh", "ja"} {
		description := descriptions[language]
		if !validDescription(description) {
			return vo.TranslationResponse{}, ErrInvalidTranslation
		}
		result.Translations = append(result.Translations, vo.Translation{
			LanguageCode: &code, Description: &description,
		})
	}
	return result, nil
}
