package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRenderRoutes(t *testing.T) {
	t.Setenv("RENDER", "true")
	t.Setenv("TRANSLATION_ACCESS_TOKEN", "")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://pharmacy.example")
	r := gin.New()
	Init(r)
	for _, tc := range []struct {
		method, path, origin string
		status               int
	}{
		{http.MethodGet, "/healthz", "", 200},
		{http.MethodPost, "/api/medilingo/v1/card/translation", "", 401},
		{http.MethodPost, "/api/medilingo/v1/card/translation", "https://pharmacy.example", 401},
		{http.MethodOptions, "/api/medilingo/v1/card/translation", "https://pharmacy.example", 204},
		{http.MethodOptions, "/api/medilingo/v1/card/translation", "https://other.example", 403},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Origin", tc.origin)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != tc.status {
			t.Errorf("%s %s origin %q: status %d, want %d", tc.method, tc.path, tc.origin, res.Code, tc.status)
		}
		if tc.origin == "https://pharmacy.example" && res.Header().Get("Access-Control-Allow-Origin") != tc.origin {
			t.Error("configured origin was not returned")
		}
	}
}

func TestTranslationAuthorization(t *testing.T) {
	for _, tc := range []struct {
		render        bool
		token, header string
		want          int
	}{
		{false, "", "", 204},
		{true, "", "Bearer arbitrary", 401},
		{true, "test-only", "", 401},
		{true, "test-only", "Bearer wrong", 401},
		{true, "test-only", "Bearer test-only", 204},
	} {
		r := gin.New()
		r.POST("/", requireTranslationToken(tc.render, tc.token), func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		})
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", tc.header)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != tc.want {
			t.Errorf("status %d, want %d", res.Code, tc.want)
		}
	}
}
