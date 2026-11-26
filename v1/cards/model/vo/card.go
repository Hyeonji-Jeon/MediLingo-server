package vo

type (
	// 카드 목록 조회 및 검색
	CardListResponse struct {
		Cards []Card `json:"cards"`
	}
	Card struct {
		CardID   *int    `json:"cardId"`
		MediName *string `json:"mediName"`
		Category *string `json:"category"`
		Price    *int    `json:"price"`
		RegAt    *int64  `json:"regAt"`
	}

	// 카드 상세 조회
	CardDetailResponse struct {
		CardID        *int          `json:"cardId"`
		TemplateID    *int          `json:"templateId"`
		MediName      *string       `json:"mediName"`
		Category      *string       `json:"category"`
		Capacity      *string       `json:"capacity"`
		Price         *int          `json:"price"`
		DescriptionKo *string       `json:"descriptionKo"`
		Width         *float64      `json:"width"`
		Height        *float64      `json:"height"`
		Translations  []Translation `json:"translations"`
		RegAt         *int64        `json:"regAt"`
		ModAt         *int64        `json:"modAt"`
	}
	Translation struct {
		LanguageCode *int    `json:"languageCode"`
		Description  *string `json:"description"`
	}

	// 카드 등록 수정 요청
	CardRequest struct {
		TemplateID    *int          `json:"templateId"`
		MediName      *string       `json:"mediName"`
		Category      *string       `json:"category"`
		Capacity      *string       `json:"capacity"`
		Price         *int          `json:"price"`
		DescriptionKo *string       `json:"descriptionKo"`
		Width         *float64      `json:"width"`
		Height        *float64      `json:"height"`
		Translations  []Translation `json:"translations"`
	}
)
