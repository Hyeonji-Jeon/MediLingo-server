package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	codes "medilingo/backend/common/errors"
	"medilingo/backend/common/response"
	"medilingo/backend/v1/cards/model/vo"
	"medilingo/backend/v1/cards/repository"
	"medilingo/backend/v1/cards/service"
)

func List(c *gin.Context) {
	result, err := service.List(c.Query("keyword"))
	respond(c, result, err)
}

func Detail(c *gin.Context) {
	if id, ok := cardID(c); ok {
		result, err := service.Detail(id)
		respond(c, result, err)
	}
}

func Create(c *gin.Context) {
	save(c, 0)
}

func Update(c *gin.Context) {
	if id, ok := cardID(c); ok {
		save(c, id)
	}
}

func Delete(c *gin.Context) {
	if id, ok := cardID(c); ok {
		respond(c, gin.H{}, service.Delete(id))
	}
}

func save(c *gin.Context, id int) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 24<<10)
	var request vo.CardRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respond(c, nil, service.ErrInvalidCard)
		return
	}
	result, err := service.Save(id, request)
	respond(c, result, err)
}

func cardID(c *gin.Context) (int, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil || id <= 0 {
		respond(c, nil, service.ErrInvalidCard)
		return 0, false
	}
	return int(id), true
}

func respond(c *gin.Context, data any, err error) {
	if err == nil {
		c.JSON(http.StatusOK, response.CreateResponse(codes.SUCCESS, data))
		return
	}
	status, message := http.StatusInternalServerError, "카드 요청을 처리하지 못했습니다."
	switch {
	case errors.Is(err, service.ErrInvalidCard):
		status, message = http.StatusBadRequest, "카드 정보의 형식과 길이를 확인하세요."
	case errors.Is(err, repository.ErrTemplate):
		status, message = http.StatusBadRequest, "선택한 디자인을 사용할 수 없습니다."
	case errors.Is(err, gorm.ErrRecordNotFound):
		status, message = http.StatusNotFound, "카드를 찾을 수 없습니다."
	}
	c.JSON(status, response.CreateResponse(codes.ERROR, gin.H{"message": message}))
}
