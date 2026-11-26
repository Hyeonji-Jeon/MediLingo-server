package router

import (
	"github.com/gin-gonic/gin"
	templateRouter "medilingo/backend/v1/templates/router"
	translationController "medilingo/backend/v1/translations/controller"
)

func Init(r *gin.Engine) {
	api := r.Group("/api/medilingo/v1")
	templateRouter.Init(api)
	api.POST("/card/translation", translationController.Translate)
}
