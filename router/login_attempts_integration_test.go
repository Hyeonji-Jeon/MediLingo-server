//go:build tidb_integration

package router

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"medilingo/backend/common/database"
)

func TestTiDBLoginAttempts(t *testing.T) {
	t.Setenv("DB_MODE", "tidb")
	config, err := godotenv.Read("../.env.tidb-test")
	if err != nil {
		t.Fatal("could not read the TiDB test configuration")
	}
	for _, key := range []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME"} {
		if config[key] == "" {
			t.Fatalf("missing %s in TiDB test configuration", key)
		}
		t.Setenv(key, config[key])
	}
	if !strings.HasSuffix(config["DB_USER"], ".medilingo_render") {
		t.Fatal("use the medilingo_render account for the login limiter integration test")
	}
	if err := database.InitDatabase(); err != nil {
		t.Fatal("could not connect to TiDB with verified TLS")
	}
	db, cancel := database.GetDBInstance()
	defer cancel()
	var version string
	if err := db.Raw("SELECT VERSION()").Scan(&version).Error; err != nil ||
		!strings.Contains(strings.ToLower(version), "tidb") {
		t.Fatal("the test endpoint did not identify as TiDB")
	}
	var count int64
	if err := db.Table("login_attempts").Limit(1).Select("COUNT(*)").Row().Scan(&count); err != nil {
		var dbError *mysql.MySQLError
		if errors.As(err, &dbError) {
			var selected string
			if err := db.Raw("SELECT DATABASE()").Row().Scan(&selected); err == nil {
				t.Logf("selected database is medilingo: %t", selected == "medilingo")
			}
			if grants, err := db.Raw("SHOW GRANTS").Rows(); err == nil {
				defer grants.Close()
				hasTableGrant := false
				for grants.Next() {
					var grant string
					if grants.Scan(&grant) == nil && strings.Contains(strings.ToLower(grant), "login_attempts") {
						hasTableGrant = true
					}
				}
				t.Logf("current account has an explicit login_attempts grant: %t", hasTableGrant)
			}
			t.Fatalf("login_attempts is unavailable (SQL error %d). Check table creation and the operating account grants.", dbError.Number)
		}
		t.Fatal("login_attempts is unavailable. Check table creation and the operating account grants.")
	}
	ctx, stop := context.WithTimeout(context.Background(), 50*time.Second)
	defer stop()
	const ip = "192.0.2.10"
	key := []byte("isolated-integration-test-signing-key")
	if namespace := os.Getenv("MEDILINGO_TEST_ATTEMPT_NAMESPACE"); namespace != "" {
		store := newLoginAttempts()
		store.namespace = namespace
		store.nextCleanup.Store(1 << 62)
		if _, err := store.reserve(ctx, ip, key); !errors.Is(err, errLoginLimited) {
			t.Fatal("a separate process did not observe the persisted limit")
		}
		return
	}
	var nonce [16]byte
	rand.Read(nonce[:])
	store := newLoginAttempts()
	store.namespace = fmt.Sprintf("medilingo-test-%x", nonce)
	store.nextCleanup.Store(1 << 62)

	// Restrict test cleanup to the two cryptographically isolated bucket keys.
	globalKey, ipKey, err := store.bucketKeys(ip, key)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, cancel := database.GetDBInstance()
		defer cancel()
		if err := cleanup.Exec("DELETE FROM login_attempts WHERE attempt_key IN (?, ?)", globalKey, ipKey).Error; err != nil {
			t.Error("could not clean up the isolated test rows")
			return
		}
		var remaining int64
		if err := cleanup.Table("login_attempts").Where("attempt_key IN (?, ?)", globalKey, ipKey).
			Count(&remaining).Error; err != nil || remaining != 0 {
			t.Error("isolated test rows remain after cleanup")
		}
		t.Logf("isolated login rows remaining after cleanup: %d", remaining)
	}()

	hash, err := bcrypt.GenerateFromPassword([]byte("integration-test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	auth := sharedLogin{hash: hash, key: key, now: time.Now, reserve: store.reserve}
	engine := gin.New()
	engine.POST("/login", auth.login)
	engine.GET("/session", auth.requireSession, func(c *gin.Context) { c.Status(http.StatusNoContent) })
	engine.POST("/logout", func(c *gin.Context) { setSession(c, "", -1) })
	login := func(password string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("password="+password)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-MediLingo-Client-IP", ip)
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, req)
		return response
	}
	signedIn := login("integration-test-password")
	cookies := signedIn.Result().Cookies()
	if signedIn.Code != http.StatusNoContent || len(cookies) != 1 {
		t.Fatal("a successful login could not return its reservation")
	}
	checkSession := func(method, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		out := httptest.NewRecorder()
		engine.ServeHTTP(out, req)
		return out
	}
	if checkSession(http.MethodGet, "/session", cookies[0]).Code != http.StatusNoContent {
		t.Fatal("issued session was rejected")
	}
	signedOut := checkSession(http.MethodPost, "/logout", cookies[0])
	deleted := signedOut.Result().Cookies()
	if signedOut.Code != http.StatusNoContent || len(deleted) != 1 ||
		deleted[0].Name != sessionCookie || deleted[0].MaxAge >= 0 ||
		checkSession(http.MethodGet, "/session", nil).Code != http.StatusUnauthorized {
		t.Fatal("logout did not clear the browser session")
	}
	const concurrent = 10
	results := make(chan int, concurrent)
	for range concurrent {
		go func() { results <- login("wrong-password").Code }()
	}
	accepted := 0
	for range concurrent {
		status := <-results
		if status == http.StatusUnauthorized {
			accepted++
		} else if status != http.StatusTooManyRequests {
			t.Errorf("an attempt returned HTTP %d instead of 401 or 429", status)
		}
	}
	if accepted != loginIPLimit {
		t.Fatalf("accepted %d attempts, want %d", accepted, loginIPLimit)
	}
	t.Logf("concurrent wrong passwords: %d returned 401, %d returned 429", accepted, concurrent-accepted)
	var persisted int
	if err := db.Raw("SELECT attempt_count FROM login_attempts WHERE attempt_key = ?", ipKey).
		Row().Scan(&persisted); err != nil || persisted != loginIPLimit {
		t.Fatalf("persisted attempt count = %d, want %d", persisted, loginIPLimit)
	}
	t.Logf("persisted failure count: %d", persisted)
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTiDBLoginAttempts$")
	child.Env = append(os.Environ(), "MEDILINGO_TEST_ATTEMPT_NAMESPACE="+store.namespace)
	if out, err := child.CombinedOutput(); err != nil {
		t.Fatalf("restart verification failed: %s", out)
	}
	t.Log("separate process observed the persisted limit")
	if err := db.Exec("UPDATE login_attempts SET expires_at = UNIX_TIMESTAMP() - 1 WHERE attempt_key IN (?, ?)",
		globalKey, ipKey).Error; err != nil {
		t.Fatal("could not simulate the expiry of the isolated window")
	}
	if _, err := store.reserve(ctx, ip, key); err != nil {
		t.Fatal("an expired window did not allow a new attempt")
	}
}
