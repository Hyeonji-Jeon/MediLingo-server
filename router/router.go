package router

import (
	"github.com/gin-gonic/gin"
	cardRouter "medilingo/backend/v1/cards/router"
	templateRouter "medilingo/backend/v1/templates/router"
	translationController "medilingo/backend/v1/translations/controller"
)

func Init(r *gin.Engine) {
	api := r.Group("/api/medilingo/v1")
	templateRouter.Init(api)
	cardRouter.Init(api)
	api.POST("/card/translation", translationController.Translate)
}
