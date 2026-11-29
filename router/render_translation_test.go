package router

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
	"medilingo/backend/common/database"
)

type mockTranslationTransport struct {
	destination *url.URL
	transport   http.RoundTripper
}

func (mock mockTranslationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" || req.URL.Host != "translation.googleapis.com" ||
		req.URL.Path != "/language/translate/v2" {
		return nil, fmt.Errorf("unexpected provider URL")
	}
	copy := req.Clone(req.Context())
	copy.URL.Scheme, copy.URL.Host = mock.destination.Scheme, mock.destination.Host
	copy.Host = mock.destination.Host
	return mock.transport.RoundTrip(copy)
}

func configureRenderTranslationTest(t *testing.T) sharedLogin {
	t.Setenv("RENDER", "true")
	t.Setenv("API_PROXY_TOKEN", "test-proxy-token")
	t.Setenv("AUTH_PASSWORD_HASH", "$2a$12$000000000000000000000.0000000000000000000000000000000")
	t.Setenv("AUTH_SESSION_KEY", strings.Repeat("A", 43))
	t.Setenv("TRANSLATION_PROVIDER", "google")
	t.Setenv("GOOGLE_TRANSLATE_API_KEY", "mock-provider-key")
	t.Setenv("GOOGLE_TRANSLATE_MONTHLY_LIMIT", "9")
	t.Setenv("DB_MODE", "tidb")
	return newSharedLogin(nil)
}

func performTranslation(r *gin.Engine, token string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/medilingo/v1/card/translation", strings.NewReader(`{"descriptionKo":"약 💊"}`))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	return res
}

func TestRenderTranslationConfiguration(t *testing.T) {
	a := configureRenderTranslationTest(t)
	cookie := &http.Cookie{Name: sessionCookie, Value: a.issue()}
	for _, tc := range []struct {
		key, value string
	}{
		{"TRANSLATION_ENABLED", ""},
		{"TRANSLATION_ENABLED", "false"},
		{"TRANSLATION_ENABLED", "1"},
		{"TRANSLATION_PROVIDER", ""},
		{"TRANSLATION_PROVIDER", "openai"},
		{"GOOGLE_TRANSLATE_API_KEY", ""},
		{"GOOGLE_TRANSLATE_MONTHLY_LIMIT", "450001"},
		{"DB_MODE", "mariadb"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Setenv("TRANSLATION_ENABLED", "true")
			t.Setenv(tc.key, tc.value)
			r := gin.New()
			Init(r)
			if res := performTranslation(r, "test-proxy-token", cookie); res.Code != http.StatusServiceUnavailable {
				t.Fatalf("translation returned %d, want 503", res.Code)
			}
		})
	}
}

func TestRenderTranslationWithMockGoogle(t *testing.T) {
	port := os.Getenv("MEDILINGO_USAGE_TEST_PORT")
	if port == "" {
		t.Skip("requires an isolated loopback MySQL-compatible test database")
	}
	if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
		t.Fatal("invalid loopback database port")
	}
	a := configureRenderTranslationTest(t)
	t.Setenv("TRANSLATION_ENABLED", "true")
	// Use the test-only loopback database for SQL; exercise the Render gate separately.
	t.Setenv("DB_MODE", "mariadb")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", port)
	t.Setenv("DB_USER", "root")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "medilingo_usage_test")
	if err := database.InitDatabase(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DB_MODE", "tidb")
	db, cancel := database.GetDBInstance()
	defer cancel()
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var used sql.NullInt64
		err := pool.QueryRow("SELECT MAX(reserved_chars) FROM translation_monthly_usage WHERE provider = 'google_basic_nmt'").Scan(&used)
		if err != nil || !used.Valid || used.Int64 != 9 || r.Header.Get("X-Goog-Api-Key") != "mock-provider-key" {
			t.Errorf("provider received a request without committed quota: %v, %v", used, err)
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"translations": []map[string]string{{"translatedText": "mock translation"}},
		}})
	}))
	defer server.Close()
	destination, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	originalTransport := http.DefaultTransport
	defer func() { http.DefaultTransport = originalTransport }()
	http.DefaultTransport = mockTranslationTransport{destination: destination, transport: server.Client().Transport}
	cookie := &http.Cookie{Name: sessionCookie, Value: a.issue()}
	t.Setenv("TRANSLATION_ENABLED", "false")
	disabled := gin.New()
	Init(disabled)
	if got := performTranslation(disabled, "test-proxy-token", cookie).Code; got != 503 || calls.Load() != 0 {
		t.Fatalf("disabled translation touched the provider: HTTP %d", got)
	}
	t.Setenv("TRANSLATION_ENABLED", "true")
	r := gin.New()
	Init(r)
	for _, got := range []int{
		performTranslation(r, "test-proxy-token", nil).Code,
		performTranslation(r, "", cookie).Code,
	} {
		if got != 401 || calls.Load() != 0 {
			t.Fatalf("unauthenticated request touched the provider: HTTP %d", got)
		}
	}
	if got := performTranslation(r, "test-proxy-token", cookie).Code; got != 200 || calls.Load() != 3 {
		t.Fatalf("enabled translation returned HTTP %d with %d provider calls", got, calls.Load())
	}
	if got := performTranslation(r, "test-proxy-token", cookie).Code; got != 429 || calls.Load() != 3 {
		t.Fatalf("quota failure returned HTTP %d with %d provider calls", got, calls.Load())
	}
	if err := pool.Close(); err != nil {
		t.Fatal(err)
	}
	if got := performTranslation(r, "test-proxy-token", cookie).Code; got != 503 || calls.Load() != 3 {
		t.Fatalf("database failure returned HTTP %d with %d provider calls", got, calls.Load())
	}
}
