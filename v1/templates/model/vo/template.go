package vo

type (
	// 카드 템플릿 목록 조회
	TemplateListResponse struct {
		Templates []TemplateItem `json:"templates"`
	}
	TemplateItem struct {
		TemplateID   *int    `json:"templateId"`
		TemplateName *string `json:"templateName"`
		TemplateKey  *string `json:"templateKey"`
	}
)
