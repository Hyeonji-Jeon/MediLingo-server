package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestGooglePlainTextAndMonthlyLimit(t *testing.T) {
	targets := make(chan string, 6)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input map[string]string
		if r.Method != http.MethodPost || r.Header.Get("X-Goog-Api-Key") != "mock-key" ||
			json.NewDecoder(r.Body).Decode(&input) != nil || input["q"] != "약 💊" ||
			input["source"] != "ko" || input["format"] != "text" || input["model"] != "nmt" {
			t.Error("unexpected Google request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		targets <- input["target"]
		fmt.Fprintf(w, `{"data":{"translations":[{"translatedText":%q}]}}`, input["target"])
	}))
	defer server.Close()

	budget := monthlyBudget{directory: t.TempDir(), limit: 9}
	translator := GoogleTranslator{key: "mock-key", endpoint: server.URL, client: server.Client(), budget: budget}
	result, err := translator.Translate(context.Background(), "약 💊")
	if err != nil || result["en"] != "en" || result["zh"] != "zh-CN" || result["ja"] != "ja" {
		t.Fatalf("unexpected translations: %v, %v", result, err)
	}
	for _, want := range []string{"en", "zh-CN", "ja"} {
		select {
		case target := <-targets:
			if target != want {
				t.Fatalf("expected %s, got %s", want, target)
			}
		default:
			t.Fatal("missing Google call")
		}
	}
	if _, err := translator.Translate(context.Background(), "약 💊"); !errors.Is(err, ErrMonthlyLimit) {
		t.Fatalf("expected monthly limit, got %v", err)
	}
	if len(targets) != 0 {
		t.Fatal("sent a Google request after reaching the budget")
	}
}

func TestMonthlyBudgetPersistsAndResetsInPacificTime(t *testing.T) {
	directory := t.TempDir()
	before := time.Date(2026, 2, 1, 7, 58, 0, 0, time.UTC)
	budget := monthlyBudget{directory: directory, limit: 10}
	if err := budget.reserve(before, 10); err != nil {
		t.Fatal(err)
	}
	restarted := monthlyBudget{directory: directory, limit: 10}
	if err := restarted.reserve(before, 1); !errors.Is(err, ErrMonthlyLimit) {
		t.Fatalf("expected persisted limit, got %v", err)
	}
	if err := restarted.reserve(before.Add(3*time.Minute), 10); err != nil {
		t.Fatalf("new Pacific month did not reset the budget: %v", err)
	}
}

func TestMonthlyBudgetConcurrentReservationsAndCorruption(t *testing.T) {
	directory := t.TempDir()
	now := time.Date(2026, 2, 10, 10, 0, 0, 0, time.UTC)
	budget := monthlyBudget{directory: directory, limit: 5}
	var wg sync.WaitGroup
	results := make(chan error, 10)
	for i := 0; i < cap(results); i++ {
		wg.Go(func() { results <- budget.reserve(now, 1) })
	}
	wg.Wait()
	close(results)
	accepted := 0
	for err := range results {
		if err == nil {
			accepted++
		} else if !errors.Is(err, ErrMonthlyLimit) {
			t.Fatal(err)
		}
	}
	if accepted != 5 {
		t.Fatalf("expected 5 reservations, got %d", accepted)
	}
	if err := os.WriteFile(filepath.Join(directory, "2026-02.usage"), []byte("2\n1"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := budget.reserve(now, 1); !errors.Is(err, ErrUsageUnavailable) {
		t.Fatalf("expected corrupted ledger to block requests, got %v", err)
	}
}
