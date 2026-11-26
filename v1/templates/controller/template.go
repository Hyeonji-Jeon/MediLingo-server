package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"medilingo/backend/common/errors"
	"medilingo/backend/common/response"
	"medilingo/backend/v1/templates/service"
)

func GetTemplateList(c *gin.Context) {
	result, err := service.ListActive()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.CreateResponse(errors.ERROR, gin.H{"message": "템플릿을 불러오지 못했습니다"}))
		return
	}
	c.JSON(http.StatusOK, response.CreateResponse(errors.SUCCESS, result))
}
