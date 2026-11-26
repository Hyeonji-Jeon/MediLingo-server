package dao

type (
	CardTemplates struct {
		TemplateID   *int    `gorm:"column:template_id;primaryKey"`
		TemplateName *string `gorm:"column:template_name"`
		TemplateKey  *string `gorm:"column:template_key"`
		ActiveYn     *int    `gorm:"column:active_yn"`
		RegAt        *int64  `gorm:"column:reg_at;->"`
		ModAt        *int64  `gorm:"column:mod_at;->"`
	}
)
