package service

import (
	"errors"
	"math"
	"strings"
	"unicode/utf8"

	"medilingo/backend/common/database"
	"medilingo/backend/v1/cards/model/vo"
	"medilingo/backend/v1/cards/repository"
)

var ErrInvalidCard = errors.New("invalid card")

func List(keyword string) (vo.CardListResponse, error) {
	keyword = strings.TrimSpace(keyword)
	if utf8.RuneCountInString(keyword) > 100 {
		return vo.CardListResponse{}, ErrInvalidCard
	}
	cards, err := repository.List(keyword)
	return vo.CardListResponse{Cards: cards}, err
}

func Detail(id int) (vo.CardDetailResponse, error) {
	return repository.Detail(id)
}

func Save(id int, request vo.CardRequest) (vo.CardDetailResponse, error) {
	if !validCard(request) {
		return vo.CardDetailResponse{}, ErrInvalidCard
	}
	return repository.Save(id, request)
}

func Delete(id int) error {
	return repository.Delete(id)
}

func validCard(request vo.CardRequest) bool {
	if request.KoDisplayYn == nil && request.KoDisplayYnProvided ||
		request.KoDisplayYn != nil && *request.KoDisplayYn != database.KoDisplayEnabled && *request.KoDisplayYn != database.KoDisplayDisabled {
		return false
	}
	if request.TemplateID == nil || *request.TemplateID <= 0 ||
		request.MediName == nil || strings.TrimSpace(*request.MediName) == "" || !withinLength(request.MediName, 100) ||
		request.Price == nil || *request.Price < 0 || *request.Price > math.MaxInt32 ||
		(request.DiscountPrice != nil && (*request.DiscountPrice < math.MinInt32 || *request.DiscountPrice > math.MaxInt32)) ||
		request.DescriptionKo == nil || !withinLength(request.DescriptionKo, 500) ||
		!withinLength(request.Quantity, 100) || !withinLength(request.Capacity, 100) ||
		!validDimension(request.Width, 190) || !validDimension(request.Height, 277) ||
		request.Translations == nil || len(request.Translations) > 3 {
		return false
	}
	var seen [3]bool
	for _, item := range request.Translations {
		if item.DisplayYn != nil && *item.DisplayYn != 0 && *item.DisplayYn != 1 {
			return false
		}
		if item.LanguageCode == nil || *item.LanguageCode < 0 || *item.LanguageCode >= len(seen) ||
			item.Description == nil || !withinLength(item.Description, 500) ||
			strings.TrimSpace(*item.Description) == "" || seen[*item.LanguageCode] {
			return false
		}
		seen[*item.LanguageCode] = true
	}
	return true
}

func withinLength(value *string, max int) bool {
	return value == nil || utf8.RuneCountInString(*value) <= max
}

func validDimension(value *float64, max float64) bool {
	return value != nil && *value > 0 && *value <= max &&
		math.Abs(*value*100-math.Round(*value*100)) < 1e-8
}
