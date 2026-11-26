package response

import (
	"time"

	"github.com/gin-gonic/gin"
)

func CreateResponse(code int, data any) gin.H {

	return gin.H{
		"code":          code,
		"data":          data,
		"response_time": time.Now().UnixMilli(),
	}
}
