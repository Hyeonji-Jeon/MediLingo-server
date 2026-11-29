package repository

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func TestMonthlyUsageSQL(t *testing.T) {
	port := os.Getenv("MEDILINGO_USAGE_TEST_PORT")
	if port == "" {
		t.Skip("requires an isolated loopback MySQL-compatible test database")
	}
	if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
		t.Fatal("invalid loopback database port")
	}
	config := mysql.NewConfig()
	config.Net = "tcp"
	config.Addr = net.JoinHostPort("127.0.0.1", port)
	config.User = "root"
	config.DBName = "medilingo_usage_test"
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	open := func() *sql.DB {
		db, err := sql.Open("mysql", config.FormatDSN())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	db := open()
	before := time.Date(2026, 7, 1, 6, 58, 0, 0, time.UTC)
	store := func(db *sql.DB) monthlyBudget {
		return monthlyBudget{limit: 15, write: func(ctx context.Context, month string, stamp int64, chars, limit int) error {
			return reserveMonthlyUsage(ctx, db, month, stamp, chars, limit)
		}}
	}
	budget := store(db)
	results := make(chan error, 10)
	for range cap(results) {
		go func() { results <- budget.reserve(ctx, before, 3) }()
	}
	allowed := 0
	for range cap(results) {
		err := <-results
		switch {
		case err == nil:
			allowed++
		case !errors.Is(err, ErrMonthlyLimit):
			t.Errorf("unexpected reservation error: %v", err)
		}
	}
	if allowed != 5 {
		t.Fatalf("allowed %d concurrent reservations, want 5", allowed)
	}
	var used int
	if err := db.QueryRowContext(ctx, `SELECT reserved_chars FROM translation_monthly_usage
		WHERE provider = ? AND usage_month = '2026-06'`, googleUsageProvider).Scan(&used); err != nil || used != 15 {
		t.Fatalf("June usage = %d, err = %v", used, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := budget.reserve(ctx, before, 1); !errors.Is(err, ErrUsageUnavailable) {
		t.Fatalf("closed database should block reservations: %v", err)
	}
	restarted := store(open())
	if err := restarted.reserve(ctx, before, 1); !errors.Is(err, ErrMonthlyLimit) {
		t.Fatalf("new database connection lost persisted history: %v", err)
	}
	if err := restarted.reserve(ctx, before.Add(3*time.Minute), 15); err != nil {
		t.Fatalf("new Pacific month did not receive a separate budget: %v", err)
	}
}
