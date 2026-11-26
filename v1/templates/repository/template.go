package repository

import (
	"medilingo/backend/common/database"
	"medilingo/backend/v1/templates/model/dao"
)

func ListActive() ([]dao.CardTemplates, error) {
	db, cancel := database.GetDBInstance()
	defer cancel()

	var templates []dao.CardTemplates
	err := db.Table(database.CardTemplatesTable).
		Select("template_id", "template_name", "template_key").
		Where("active_yn = ?", 1).Order("template_id").Find(&templates).Error
	return templates, err
}
