package dao

type (
	CardDetails struct {
		CardID       *int     `gorm:"column:card_id;primaryKey"`
		TemplateID   *int     `gorm:"column:template_id"`
		MediName     *string  `gorm:"column:medi_name"`
		Category     *string  `gorm:"column:category"`
		Capacity     *string  `gorm:"column:capacity"`
		Price        *int     `gorm:"column:price"`
		DesciptionKo *string  `gorm:"column:description_ko"`
		Width        *float64 `gorm:"column:width"`
		Height       *float64 `gorm:"column:height"`
		RegAt        *int64   `gorm:"column:reg_at;->"`
		ModAt        *int64   `gorm:"column:mod_at;->"`
	}
)
