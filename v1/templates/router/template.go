package router

import (
	"github.com/gin-gonic/gin"
	"medilingo/backend/v1/templates/controller"
)

func Init(r *gin.RouterGroup) {
	r.GET("/template/list", controller.GetTemplateList)
}
