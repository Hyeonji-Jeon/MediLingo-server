package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"medilingo/backend/v1/translations/model/vo"
	"medilingo/backend/v1/translations/repository"
)

func TestTranslationUsageErrorResponses(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{repository.ErrMonthlyLimit, http.StatusTooManyRequests},
		{repository.ErrUsageUnavailable, http.StatusServiceUnavailable},
	} {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		respondTranslation(c, vo.TranslationResponse{}, tc.err)
		if recorder.Code != tc.want {
			t.Errorf("%v returned HTTP %d, want %d", tc.err, recorder.Code, tc.want)
		}
	}
}
