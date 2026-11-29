//go:build tidb_integration

package repository

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"medilingo/backend/common/database"
)

func TestTiDBTranslationUsage(t *testing.T) {
	config, err := godotenv.Read("../../../.env.tidb-test")
	if err != nil || !strings.HasSuffix(config["DB_USER"], ".medilingo_render") {
		t.Fatal("use the TiDB test configuration and the medilingo_render account")
	}
	for _, key := range []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME"} {
		if config[key] == "" {
			t.Fatalf("missing %s", key)
		}
		t.Setenv(key, config[key])
	}
	t.Setenv("DB_MODE", "tidb")
	if err := database.InitDatabase(); err != nil {
		t.Fatal("verified TLS connection could not be established")
	}
	db, release := database.GetDBInstance()
	defer release()
	pool, err := db.DB()
	if err != nil {
		t.Fatal("database pool unavailable")
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var version, schema string
	if err := pool.QueryRowContext(ctx, "SELECT VERSION(), DATABASE()").Scan(&version, &schema); err != nil ||
		!strings.Contains(strings.ToLower(version), "tidb") || schema != "medilingo" {
		t.Fatal("unexpected target database")
	}
	before := time.Date(2099, 2, 1, 7, 58, 0, 0, time.UTC)
	provider := os.Getenv("MEDILINGO_TEST_USAGE_PROVIDER")
	child := provider != ""
	if !child {
		var nonce [12]byte
		rand.Read(nonce[:])
		provider = fmt.Sprintf("test_%x", nonce)
	}
	if !regexp.MustCompile(`^test_[0-9a-f]{24}$`).MatchString(provider) {
		t.Fatal("incorrect test data namespace")
	}
	store := monthlyBudget{limit: 15, write: func(ctx context.Context, month string, stamp int64, chars, limit int) error {
		return reserveProviderUsage(ctx, pool, provider, month, stamp, chars, limit)
	}}
	if child {
		if err := store.reserve(ctx, before, 1); !errors.Is(err, ErrMonthlyLimit) {
			t.Fatal("separate process did not observe persisted limit")
		}
		return
	}
	t.Logf("isolated provider key for root cleanup: %s", provider)
	used := func(month string) int {
		var count int
		if err := pool.QueryRowContext(ctx, `SELECT reserved_chars FROM translation_monthly_usage
			WHERE provider = ? AND usage_month = ?`, provider, month).Scan(&count); err != nil {
			t.Fatal("could not read the isolated usage row")
		}
		return count
	}
	results := make(chan error, 10)
	for range cap(results) {
		go func() { results <- store.reserve(ctx, before, 3) }()
	}
	admitted := 0
	for range cap(results) {
		err := <-results
		if err == nil {
			admitted++
		} else if !errors.Is(err, ErrMonthlyLimit) {
			t.Errorf("unexpected reservation error: %v", err)
		}
	}
	if admitted != 5 || used("2099-01") != 15 {
		t.Fatal("concurrent reservations exceeded the limit or lost usage")
	}
	t.Log("10 concurrent attempts: 5 committed / 5 limited; persisted 15 characters")
	process := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTiDBTranslationUsage$")
	process.Env = append(os.Environ(), "MEDILINGO_TEST_USAGE_PROVIDER="+provider)
	if output, err := process.CombinedOutput(); err != nil {
		t.Fatalf("new process persistence test failed: %s", output)
	}
	t.Log("new process and TLS connection observed the existing limit")
	if err := store.reserve(ctx, before.Add(90*time.Second), 1); !errors.Is(err, ErrUsageUnavailable) {
		t.Fatalf("month boundary returned %v", err)
	}
	if err := store.reserve(ctx, before.Add(3*time.Minute), 3); err != nil || used("2099-02") != 3 {
		t.Fatalf("new month failed: %v", err)
	}

	var calls atomic.Int32
	var timeout atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if timeout.Load() {
			time.Sleep(300 * time.Millisecond)
		}
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	client := server.Client()
	client.Timeout = 150 * time.Millisecond
	translator := GoogleTranslator{key: "mock-key", endpoint: server.URL, client: client, budget: store}
	if _, err := translator.Translate(ctx, "약"); err == nil || calls.Load() != 1 {
		t.Fatalf("mock provider failure was not observed: %v", err)
	}
	month := time.Now().In(pacificTime).Format("2006-01")
	if used(month) != 3 {
		t.Fatal("provider failure lost reserved usage")
	}
	timeout.Store(true)
	if _, err := translator.Translate(ctx, "약"); !errors.Is(err, context.DeadlineExceeded) || used(month) != 6 {
		t.Fatalf("timeout did not preserve usage: %v", err)
	}
	if pool.Close() != nil {
		t.Fatal("could not simulate a database disconnect")
	}
	if _, err := translator.Translate(ctx, "약"); !errors.Is(err, ErrUsageUnavailable) || calls.Load() != 2 {
		t.Fatalf("database error reached the mock provider: %v", err)
	}
	t.Log("mock failure and timeout kept 6 characters; closed pool blocked provider calls")
}
