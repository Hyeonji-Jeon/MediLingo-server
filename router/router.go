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
	translationRepository "medilingo/backend/v1/translations/repository"
)

func Init(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	api := r.Group("/api/medilingo/v1")
	render := os.Getenv("RENDER") == "true"
	proxyToken := strings.TrimSpace(os.Getenv("API_PROXY_TOKEN"))
	if origins := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); origins != "" {
		api.Use(allowOrigins(origins))
		api.OPTIONS("/*path", func(c *gin.Context) {
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Status(http.StatusNoContent)
		})
	}
	api.Use(requireAPIToken(render, proxyToken))
	if render {
		auth := newSharedLogin(newLoginAttempts().reserve)
		api.Use(auth.requireSession)
		authRoutes := r.Group("/internal/auth", requireAPIToken(true, proxyToken))
		authRoutes.POST("/login", auth.login)
		authRoutes.GET("/session", auth.requireSession, func(c *gin.Context) { c.Status(http.StatusNoContent) })
		authRoutes.POST("/logout", func(c *gin.Context) { setSession(c, "", -1) })
	}
	templateRouter.Init(api)
	cardRouter.Init(api)
	if render {
		api.POST("/card/translation", renderTranslationHandler())
	} else {
		api.POST("/card/translation", requireAPIToken(false,
			strings.TrimSpace(os.Getenv("TRANSLATION_ACCESS_TOKEN"))), translationController.Translate)
	}
}

func renderTranslationHandler() gin.HandlerFunc {
	message := "자동 번역은 아직 사용할 수 없습니다."
	if strings.EqualFold(strings.TrimSpace(os.Getenv("TRANSLATION_ENABLED")), "true") {
		if strings.EqualFold(strings.TrimSpace(os.Getenv("TRANSLATION_PROVIDER")), "google") &&
			strings.EqualFold(strings.TrimSpace(os.Getenv("DB_MODE")), "tidb") {
			if _, err := translationRepository.NewGoogleTranslator(); err == nil {
				return translationController.Translate
			}
		}
		message = "서버에 번역 서비스 설정이 필요합니다"
	}
	return func(c *gin.Context) {
		c.JSON(http.StatusServiceUnavailable,
			response.CreateResponse(codes.ERROR, gin.H{"message": message}))
	}
}

func requireAPIToken(required bool, token string) gin.HandlerFunc {
	expected := sha256.Sum256([]byte(token))
	return func(c *gin.Context) {
		if !required && token == "" {
			return
		}
		scheme, value, found := strings.Cut(c.GetHeader("Authorization"), " ")
		actual := sha256.Sum256([]byte(value))
		if token == "" || !found || !strings.EqualFold(scheme, "Bearer") ||
			subtle.ConstantTimeCompare(expected[:], actual[:]) != 1 {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				response.CreateResponse(codes.ERROR, gin.H{"message": "API 요청에 인증이 필요합니다."}))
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
