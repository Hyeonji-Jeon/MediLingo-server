package dao

type (
	CardDetails struct {
		CardID        *int     `gorm:"column:card_id;primaryKey"`
		TemplateID    *int     `gorm:"column:template_id"`
		MediName      *string  `gorm:"column:medi_name"`
		Category      *string  `gorm:"column:category"`
		Quantity      *string  `gorm:"column:quantity"`
		Capacity      *string  `gorm:"column:capacity"`
		Price         *int     `gorm:"column:price"`
		DiscountPrice *int     `gorm:"column:discount_price"`
		DesciptionKo  *string  `gorm:"column:description_ko"`
		KoDisplayYn   int      `gorm:"column:ko_display_yn"`
		Width         *float64 `gorm:"column:width"`
		Height        *float64 `gorm:"column:height"`
		RegAt         *int64   `gorm:"column:reg_at;->"`
		ModAt         *int64   `gorm:"column:mod_at;->"`
	}
)
