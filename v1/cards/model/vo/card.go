package vo

import "encoding/json"

type (
	// 카드 목록 조회 및 검색
	CardListResponse struct {
		Cards []Card `json:"cards"`
	}
	Card struct {
		CardID   *int    `json:"cardId"`
		MediName *string `json:"mediName"`
		Price    *int    `json:"price"`
		RegAt    *int64  `json:"regAt"`
	}

	// 카드 상세 조회
	CardDetailResponse struct {
		CardID        *int          `json:"cardId"`
		TemplateID    *int          `json:"templateId"`
		MediName      *string       `json:"mediName"`
		Quantity      *string       `json:"quantity"`
		Capacity      *string       `json:"capacity"`
		Price         *int          `json:"price"`
		DiscountPrice *int          `json:"discountPrice"`
		DescriptionKo *string       `json:"descriptionKo"`
		KoDisplayYn   int           `json:"koDisplayYn"`
		Width         *float64      `json:"width"`
		Height        *float64      `json:"height"`
		Translations  []Translation `json:"translations"`
		RegAt         *int64        `json:"regAt"`
		ModAt         *int64        `json:"modAt"`
	}
	Translation struct {
		LanguageCode *int    `json:"languageCode"`
		Description  *string `json:"description"`
		DisplayYn    *int    `json:"displayYn"`
	}

	// 카드 등록 수정 요청
	CardRequest struct {
		TemplateID            *int          `json:"templateId"`
		MediName              *string       `json:"mediName"`
		Quantity              *string       `json:"quantity"`
		Capacity              *string       `json:"capacity"`
		Price                 *int          `json:"price"`
		DiscountPrice         *int          `json:"discountPrice"`
		DescriptionKo         *string       `json:"descriptionKo"`
		KoDisplayYn           *int          `json:"koDisplayYn"`
		Width                 *float64      `json:"width"`
		Height                *float64      `json:"height"`
		Translations          []Translation `json:"translations"`
		QuantityProvided      bool          `json:"-"`
		DiscountPriceProvided bool          `json:"-"`
		KoDisplayYnProvided   bool          `json:"-"`
	}
)

func (request *CardRequest) UnmarshalJSON(data []byte) error {
	type cardRequest CardRequest
	var decoded cardRequest
	fields := struct {
		*cardRequest
		Quantity      json.RawMessage `json:"quantity"`
		DiscountPrice json.RawMessage `json:"discountPrice"`
		KoDisplayYn   json.RawMessage `json:"koDisplayYn"`
	}{cardRequest: &decoded}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields.Quantity != nil {
		decoded.QuantityProvided = true
		if err := json.Unmarshal(fields.Quantity, &decoded.Quantity); err != nil {
			return err
		}
	}
	if fields.DiscountPrice != nil {
		decoded.DiscountPriceProvided = true
		if err := json.Unmarshal(fields.DiscountPrice, &decoded.DiscountPrice); err != nil {
			return err
		}
	}
	if fields.KoDisplayYn != nil {
		decoded.KoDisplayYnProvided = true
		if err := json.Unmarshal(fields.KoDisplayYn, &decoded.KoDisplayYn); err != nil {
			return err
		}
	}
	*request = CardRequest(decoded)
	return nil
}
