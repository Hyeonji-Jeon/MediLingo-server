package service

import (
	"medilingo/backend/v1/templates/model/vo"
	"medilingo/backend/v1/templates/repository"
)

func ListActive() (vo.TemplateListResponse, error) {
	rows, err := repository.ListActive()
	result := vo.TemplateListResponse{Templates: make([]vo.TemplateItem, 0, len(rows))}
	if err != nil {
		return result, err
	}
	for _, row := range rows {
		result.Templates = append(result.Templates, vo.TemplateItem{
			TemplateID: row.TemplateID, TemplateName: row.TemplateName, TemplateKey: row.TemplateKey,
		})
	}
	return result, nil
}
