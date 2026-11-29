//go:build tidb_integration

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	mysql "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"medilingo/backend/common/database"
	"medilingo/backend/router"
)

func TestTiDBIntegration(t *testing.T) {
	config, err := godotenv.Read(".env.tidb-test")
	if err != nil {
		t.Fatal("could not read .env.tidb-test")
	}
	for _, key := range []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME"} {
		if strings.TrimSpace(config[key]) == "" {
			t.Fatalf("fill in %s in .env.tidb-test", key)
		}
		t.Setenv(key, config[key])
	}
	if config["DB_MODE"] != "tidb" {
		t.Fatal("DB_MODE in .env.tidb-test must be tidb")
	}
	t.Setenv("DB_MODE", "tidb")
	if err := database.InitDatabase(); err != nil {
		t.Fatalf("verified TLS connection failed: %v", err)
	}
	db, cancel := database.GetDBInstance()
	defer cancel()
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx, stop := context.WithTimeout(context.Background(), 90*time.Second)
	defer stop()
	var version string
	if err := pool.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil ||
		!strings.Contains(strings.ToLower(version), "tidb") {
		t.Fatal("the configured server did not identify itself as TiDB")
	}
	var name, cipher string
	if err := pool.QueryRowContext(ctx, "SHOW SESSION STATUS LIKE 'Ssl_cipher'").Scan(&name, &cipher); err != nil || cipher == "" {
		// Successful tls=true has already verified the Go-to-endpoint handshake.
		t.Log("Go verified endpoint TLS; no SQL session cipher reported")
	} else {
		t.Logf("Go verified endpoint TLS; SQL session cipher: %s", cipher)
	}

	api := gin.New()
	router.Init(api)
	const prefix = "/api/medilingo/v1"
	request := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, prefix+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		api.ServeHTTP(res, req)
		return res
	}
	t.Run("templates", func(t *testing.T) {
		var response struct {
			Data struct {
				Templates []struct {
					ID   int    `json:"templateId"`
					Name string `json:"templateName"`
					Key  string `json:"templateKey"`
				}
			}
		}
		res := request(http.MethodGet, "/template/list", "")
		if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &response) != nil {
			t.Fatalf("template list failed: HTTP %d", res.Code)
		}
		expected := map[int][2]string{1: {"shelf-teal", "청록 헤더형"}, 2: {"shelf-coral", "코랄 중앙형"}, 3: {"shelf-navy", "네이비 가격표형"}}
		for _, item := range response.Data.Templates {
			if expected[item.ID] == [2]string{item.Key, item.Name} {
				delete(expected, item.ID)
			}
		}
		if len(expected) != 0 {
			t.Fatalf("missing or mismatched default templates: %v", expected)
		}
	})
	t.Run("advisory_lock", func(t *testing.T) { verifyTiDBLock(t, ctx, pool) })

	t.Run("cards", func(t *testing.T) {
		type card struct {
			CardID       int
			MediName     string
			RegAt        int64
			ModAt        *int64
			Translations []struct{ Description string }
		}
		read := func(res *httptest.ResponseRecorder) card {
			var response struct{ Data card }
			if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &response) != nil {
				t.Errorf("card request failed: HTTP %d", res.Code)
			}
			return response.Data
		}
		start := time.Now()
		label := fmt.Sprintf("TiDB smoke %d", start.UnixNano())
		t.Logf("temporary card label: %s", label)
		body := func(title string) string {
			return fmt.Sprintf(`{"templateId":1,"mediName":%q,"descriptionKo":"Smoke test","price":0,"width":90,"height":55,"translations":[{"languageCode":0,"description":"Test translation"}]}`, title)
		}
		const count = 4
		results := make(chan *httptest.ResponseRecorder, count)
		for range count {
			go func() { results <- request(http.MethodPost, "/card/detail", body(label)) }()
		}
		ids := make(map[int]bool)
		var first card
		for range count {
			item := read(<-results)
			if item.CardID <= 0 || ids[item.CardID] {
				t.Error("new card ID missing or duplicated")
				continue
			}
			ids[item.CardID] = true
			path := fmt.Sprintf("/card/detail/%d", item.CardID)
			t.Cleanup(func() {
				res := request(http.MethodDelete, path, "")
				if res.Code != http.StatusOK && res.Code != http.StatusNotFound {
					t.Errorf("cleanup failed for card %d: HTTP %d", item.CardID, res.Code)
				}
			})
			if item.RegAt < start.Unix() || item.RegAt > time.Now().Unix() || item.ModAt != nil {
				t.Error("new card has unexpected Unix timestamps")
			}
			first = item
		}
		if len(ids) == 0 {
			t.Fatal("no test card was created")
		}
		var list struct{ Data struct{ Cards []card } }
		res := request(http.MethodGet, "/card/list?keyword="+url.QueryEscape(label), "")
		if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &list) != nil ||
			len(list.Data.Cards) != count {
			t.Errorf("card search returned HTTP %d and %d cards", res.Code, len(list.Data.Cards))
		}
		path := fmt.Sprintf("/card/detail/%d", first.CardID)
		got := read(request(http.MethodGet, path, ""))
		if got.CardID != first.CardID || got.MediName != label || len(got.Translations) != 1 ||
			got.Translations[0].Description != "Test translation" {
			t.Error("card or translation readback mismatch")
		}
		updated := read(request(http.MethodPut, path, body(label+" updated")))
		if updated.MediName != label+" updated" || updated.RegAt != first.RegAt ||
			updated.ModAt == nil || *updated.ModAt < first.RegAt || *updated.ModAt > time.Now().Unix() {
			t.Error("updated card or Unix timestamps mismatch")
		}
		t.Run("constraints", func(t *testing.T) { verifyTiDBConstraints(t, ctx, pool, first.CardID) })
		if res := request(http.MethodDelete, path, ""); res.Code != http.StatusOK {
			t.Errorf("card deletion failed: HTTP %d", res.Code)
		}
		if res := request(http.MethodGet, path, ""); res.Code != http.StatusNotFound {
			t.Errorf("deleted card lookup returned HTTP %d", res.Code)
		}
	})
}

func verifyTiDBLock(t *testing.T, ctx context.Context, pool *sql.DB) {
	a, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	const acquire = "SELECT GET_LOCK(SHA2(CONCAT(DATABASE(), ':medilingo-cards'), 256), 5)"
	const release = "SELECT RELEASE_LOCK(SHA2(CONCAT(DATABASE(), ':medilingo-cards'), 256))"
	check := func(conn *sql.Conn, query string, want int) {
		var got int
		if err := conn.QueryRowContext(ctx, query).Scan(&got); err != nil || got != want {
			t.Fatalf("lock result = %d, want %d: %v", got, want, err)
		}
	}
	defer a.ExecContext(ctx, release)
	defer b.ExecContext(ctx, release)
	check(a, acquire, 1)
	check(b, acquire, 0)
	check(a, release, 1)
	check(b, acquire, 1)
	check(b, release, 1)
}

func verifyTiDBConstraints(t *testing.T, ctx context.Context, pool *sql.DB, id int) {
	probes := []struct {
		label, query string
		code         uint16
		args         []any
	}{
		{"template CHECK", "INSERT INTO card_templates (template_id, template_name, active_yn, reg_at) VALUES (?, 'TiDB smoke', 2, ?)", 3819, []any{-id, time.Now().Unix()}},
		{"language CHECK", "UPDATE card_translations SET language_code = 3 WHERE card_id = ?", 3819, []any{id}},
		{"card template FK", "UPDATE card_details SET template_id = ? WHERE card_id = ?", 1452, []any{-id, id}},
		{"translation card FK", "UPDATE card_translations SET card_id = ? WHERE card_id = ?", 1452, []any{-id, id}},
	}
	for _, probe := range probes {
		t.Run(probe.label, func(t *testing.T) {
			tx, err := pool.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			_, err = tx.ExecContext(ctx, probe.query, probe.args...)
			var dbError *mysql.MySQLError
			if !errors.As(err, &dbError) || dbError.Number != probe.code {
				t.Errorf("expected constraint error %d, got %v", probe.code, err)
			}
		})
	}
}
