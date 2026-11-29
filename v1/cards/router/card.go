package router

import (
	"github.com/gin-gonic/gin"
	"medilingo/backend/v1/cards/controller"
)

func Init(r *gin.RouterGroup) {
	r.GET("/card/list", controller.List)
	r.GET("/card/detail/:id", controller.Detail)
	r.POST("/card/detail", controller.Create)
	r.PUT("/card/detail/:id", controller.Update)
	r.DELETE("/card/detail/:id", controller.Delete)
}
