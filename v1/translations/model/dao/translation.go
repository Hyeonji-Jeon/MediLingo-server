package dao

type (
	CardTranslations struct {
		TranslationID *int    `gorm:"column:translation_id;primaryKey"`
		CardID        *int    `gorm:"column:card_id"`
		LanguageCode  *int    `gorm:"column:language_code"`
		Description   *string `gorm:"column:description"`
		DisplayYn     *int    `gorm:"column:display_yn"`
	}
)
