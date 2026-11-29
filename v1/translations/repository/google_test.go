package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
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

	used := 0
	budget := monthlyBudget{limit: 9, write: func(_ context.Context, _ string, _ int64, characters, limit int) error {
		if characters != 9 {
			t.Fatalf("expected 9 code points across three languages, got %d", characters)
		}
		if used+characters > limit {
			return ErrMonthlyLimit
		}
		used += characters
		return nil
	}}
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

func TestMonthlyBudgetUsesPacificMonth(t *testing.T) {
	before := time.Date(2026, 2, 1, 7, 58, 0, 0, time.UTC)
	var months []string
	budget := monthlyBudget{limit: 10, write: func(_ context.Context, month string, _ int64, _, _ int) error {
		months = append(months, month)
		return nil
	}}
	ctx := context.Background()
	if err := budget.reserve(ctx, before, 10); err != nil {
		t.Fatal(err)
	}
	if err := budget.reserve(ctx, before.Add(90*time.Second), 1); !errors.Is(err, ErrUsageUnavailable) {
		t.Fatalf("expected month-boundary block, got %v", err)
	}
	if err := budget.reserve(ctx, before.Add(3*time.Minute), 10); err != nil {
		t.Fatal(err)
	}
	if len(months) != 2 || months[0] != "2026-01" || months[1] != "2026-02" {
		t.Fatalf("unexpected monthly rows: %v", months)
	}
}

func TestGoogleProviderFailureKeepsReservation(t *testing.T) {
	for _, timeout := range []bool{false, true} {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			if timeout {
				_, _ = io.Copy(io.Discard, r.Body)
				<-r.Context().Done()
				return
			}
			w.WriteHeader(http.StatusBadGateway)
		}))
		client := server.Client()
		client.Timeout = 100 * time.Millisecond
		used := 0
		translator := GoogleTranslator{key: "test-key", endpoint: server.URL, client: client,
			budget: monthlyBudget{limit: 3, write: func(_ context.Context, _ string, _ int64, chars, limit int) error {
				if used+chars > limit {
					return ErrMonthlyLimit
				}
				used += chars
				return nil
			}}}
		_, err := translator.Translate(context.Background(), "약")
		_, next := translator.Translate(context.Background(), "약")
		server.Close()
		if err == nil || (timeout && !errors.Is(err, context.DeadlineExceeded)) ||
			!errors.Is(next, ErrMonthlyLimit) || used != 3 || calls.Load() != 1 {
			t.Fatalf("failed request changed the reservation: err=%v, next=%v, used=%d, calls=%d", err, next, used, calls.Load())
		}
	}
}

func TestGoogleStorageErrorPreventsAnyProviderCall(t *testing.T) {
	var called atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Store(true)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	translator := GoogleTranslator{key: "test-key", endpoint: server.URL, client: server.Client(),
		budget: monthlyBudget{limit: 9, write: func(context.Context, string, int64, int, int) error {
			return ErrUsageUnavailable
		}}}
	if _, err := translator.Translate(context.Background(), "약"); !errors.Is(err, ErrUsageUnavailable) || called.Load() {
		t.Fatalf("storage failure must stop before Google: %v", err)
	}
}

func TestGoogleMonthlyLimitConfiguration(t *testing.T) {
	t.Setenv("GOOGLE_TRANSLATE_API_KEY", "test-key")
	for _, tc := range []struct {
		value string
		want  int
	}{{"", 450_000}, {"100", 100}, {"450000", 450_000}, {"450001", 0}, {"0", 0}} {
		t.Setenv("GOOGLE_TRANSLATE_MONTHLY_LIMIT", tc.value)
		translator, err := NewGoogleTranslator()
		if tc.want == 0 {
			if !errors.Is(err, ErrNotConfigured) {
				t.Fatalf("expected invalid limit for %q, got %v", tc.value, err)
			}
		} else if err != nil || translator.budget.limit != tc.want {
			t.Fatalf("wrong limit for %q: %d, %v", tc.value, translator.budget.limit, err)
		}
	}
}
