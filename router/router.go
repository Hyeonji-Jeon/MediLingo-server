package router

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	codes "medilingo/backend/common/errors"
	"medilingo/backend/common/response"
	cardRouter "medilingo/backend/v1/cards/router"
	templateRouter "medilingo/backend/v1/templates/router"
	translationController "medilingo/backend/v1/translations/controller"
)

func Init(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	api := r.Group("/api/medilingo/v1")
	if origins := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); origins != "" {
		api.Use(allowOrigins(origins))
		api.OPTIONS("/*path", func(c *gin.Context) {
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Status(http.StatusNoContent)
		})
	}
	templateRouter.Init(api)
	cardRouter.Init(api)
	api.POST("/card/translation", requireTranslationToken(os.Getenv("RENDER") == "true",
		strings.TrimSpace(os.Getenv("TRANSLATION_ACCESS_TOKEN"))), translationController.Translate)
}

func requireTranslationToken(render bool, token string) gin.HandlerFunc {
	expected := sha256.Sum256([]byte(token))
	return func(c *gin.Context) {
		if !render && token == "" {
			return
		}
		scheme, value, found := strings.Cut(c.GetHeader("Authorization"), " ")
		actual := sha256.Sum256([]byte(value))
		if token == "" || !found || !strings.EqualFold(scheme, "Bearer") ||
			subtle.ConstantTimeCompare(expected[:], actual[:]) != 1 {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				response.CreateResponse(codes.ERROR, gin.H{"message": "번역 요청에 인증이 필요합니다."}))
		}
	}
}

func allowOrigins(origins string) gin.HandlerFunc {
	allowed := make(map[string]bool)
	for _, origin := range strings.Split(origins, ",") {
		if value := strings.TrimSpace(origin); value != "" && value != "*" && value != "null" {
			allowed[value] = true
		}
	}
	return func(c *gin.Context) {
		c.Header("Vary", "Origin")
		origin := c.GetHeader("Origin")
		if origin == "" {
			return
		}
		if !allowed[origin] {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Header("Access-Control-Allow-Origin", origin)
	}
}
