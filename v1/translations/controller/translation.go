package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	codes "medilingo/backend/common/errors"
	"medilingo/backend/common/response"
	"medilingo/backend/v1/translations/model/vo"
	"medilingo/backend/v1/translations/repository"
	"medilingo/backend/v1/translations/service"
)

func Translate(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var request vo.TranslationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, response.CreateResponse(codes.ERROR, gin.H{"message": "번역 요청 형식이 올바르지 않습니다"}))
		return
	}
	result, err := service.Translate(c.Request.Context(), request)
	respondTranslation(c, result, err)
}

func respondTranslation(c *gin.Context, result vo.TranslationResponse, err error) {
	switch {
	case err == nil:
		c.JSON(http.StatusOK, response.CreateResponse(codes.SUCCESS, result))
	case errors.Is(err, service.ErrInvalidSource):
		c.JSON(http.StatusBadRequest, response.CreateResponse(codes.ERROR, gin.H{"message": "한국어 설명을 1~500자로 입력하세요"}))
	case errors.Is(err, repository.ErrNotConfigured):
		c.JSON(http.StatusServiceUnavailable, response.CreateResponse(codes.ERROR, gin.H{"message": "서버에 번역 서비스 설정이 필요합니다"}))
	case errors.Is(err, repository.ErrMonthlyLimit):
		c.JSON(http.StatusTooManyRequests, response.CreateResponse(codes.ERROR, gin.H{"message": "이번 달 자동 번역 글자 수 한도에 도달했습니다. 번역을 직접 입력할 수 있습니다."}))
	case errors.Is(err, repository.ErrUsageUnavailable):
		c.JSON(http.StatusServiceUnavailable, response.CreateResponse(codes.ERROR, gin.H{"message": "번역 사용량을 확인할 수 없습니다. 잠시 후 다시 시도하세요."}))
	default:
		c.JSON(http.StatusBadGateway, response.CreateResponse(codes.ERROR, gin.H{"message": "번역을 완료하지 못했습니다. 원문을 확인하고 다시 시도하세요"}))
	}
}
