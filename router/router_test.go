package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func TestRenderRoutes(t *testing.T) {
	t.Setenv("RENDER", "true")
	t.Setenv("API_PROXY_TOKEN", "test-proxy-token")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://pharmacy.example")
	r := gin.New()
	Init(r)
	for _, tc := range []struct {
		method, path, origin string
		status               int
	}{
		{http.MethodGet, "/healthz", "", 200},
		{http.MethodPost, "/internal/auth/login", "", 401},
		{http.MethodGet, "/api/medilingo/v1/template/list", "", 401},
		{http.MethodGet, "/api/medilingo/v1/card/list", "", 401},
		{http.MethodGet, "/api/medilingo/v1/card/detail/1", "", 401},
		{http.MethodPost, "/api/medilingo/v1/card/detail", "", 401},
		{http.MethodPut, "/api/medilingo/v1/card/detail/1", "", 401},
		{http.MethodDelete, "/api/medilingo/v1/card/detail/1", "", 401},
		{http.MethodPost, "/api/medilingo/v1/card/translation", "", 401},
		{http.MethodPost, "/api/medilingo/v1/card/translation", "https://pharmacy.example", 401},
		{http.MethodOptions, "/api/medilingo/v1/card/translation", "https://pharmacy.example", 204},
		{http.MethodOptions, "/api/medilingo/v1/card/translation", "https://other.example", 403},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-MediLingo-Client-IP", "192.0.2.10")
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != tc.status {
			t.Errorf("%s %s origin %q: status %d, want %d", tc.method, tc.path, tc.origin, res.Code, tc.status)
		}
		if tc.origin == "https://pharmacy.example" && res.Header().Get("Access-Control-Allow-Origin") != tc.origin {
			t.Error("configured origin was not returned")
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/api/medilingo/v1/card/translation", nil)
	req.Header.Set("Authorization", "Bearer test-proxy-token")
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("proxy token without session must be rejected, got %d", res.Code)
	}
}

func TestSessionAndDisabledTranslation(t *testing.T) {
	t.Setenv("RENDER", "true")
	t.Setenv("TRANSLATION_ENABLED", "")
	t.Setenv("API_PROXY_TOKEN", "test-proxy-token")
	t.Setenv("AUTH_PASSWORD_HASH", "$2a$12$000000000000000000000.0000000000000000000000000000000")
	t.Setenv("AUTH_SESSION_KEY", strings.Repeat("A", 43))
	a := newSharedLogin(nil)
	r := gin.New()
	Init(r)
	req := httptest.NewRequest(http.MethodPost, "/api/medilingo/v1/card/translation", nil)
	req.Header.Set("Authorization", "Bearer test-proxy-token")
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: a.issue()})
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("authenticated translation must remain disabled, got %d", res.Code)
	}
	a.now = func() time.Time { return time.Unix(1_000_000, 0) }
	value := a.issue()
	if !a.valid(value) || a.valid(value+"forged") {
		t.Fatal("session signature validation failed")
	}
	a.now = func() time.Time { return time.Unix(1_000_000, 0).Add(sessionDuration) }
	if a.valid(value) {
		t.Fatal("expired session was accepted")
	}
}

func TestAPIAuthorization(t *testing.T) {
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
		r.POST("/", requireAPIToken(tc.render, tc.token), func(c *gin.Context) {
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

func TestSharedLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("shared-test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	remaining := 2
	a := sharedLogin{hash: hash, key: []byte("test signing key"), now: time.Now,
		reserve: func(_ context.Context, ip string, _ []byte) (func() error, error) {
			if ip != "192.0.2.10" {
				t.Fatalf("unexpected client IP: %s", ip)
			}
			remaining--
			if remaining < 0 {
				return nil, errLoginLimited
			}
			return func() error { return nil }, nil
		}}
	r := gin.New()
	r.POST("/login", a.login)
	r.POST("/logout", func(c *gin.Context) { setSession(c, "", -1) })
	post := func(path, password string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("password="+password))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-MediLingo-Client-IP", "192.0.2.10")
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		return res
	}
	if got := post("/login", "wrong").Code; got != http.StatusUnauthorized {
		t.Fatalf("wrong password returned %d", got)
	}
	res := post("/login", "shared-test-password")
	cookies := res.Result().Cookies()
	if res.Code != http.StatusNoContent || len(cookies) != 1 {
		t.Fatalf("login returned %d with %d cookies", res.Code, len(cookies))
	}
	cookie := cookies[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode ||
		cookie.Path != "/" || cookie.Domain != "" || cookie.MaxAge != 604800 || !a.valid(cookie.Value) {
		t.Fatal("session cookie attributes or value are invalid")
	}
	if got := post("/login", "shared-test-password").Code; got != http.StatusTooManyRequests {
		t.Fatalf("exhausted limit returned %d", got)
	}
	cookies = post("/logout", "").Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookie || cookies[0].MaxAge >= 0 {
		t.Fatal("logout did not expire the session cookie")
	}
}
