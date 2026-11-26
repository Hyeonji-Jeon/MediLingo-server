package vo

type (
	// 카드 번역
	TranslationRequest struct {
		DescriptionKo *string `json:"descriptionKo"`
	}
	TranslationResponse struct {
		Translations []Translation `json:"translations"`
	}
	Translation struct {
		LanguageCode *int    `json:"languageCode"`
		Description  *string `json:"description"`
	}
)
