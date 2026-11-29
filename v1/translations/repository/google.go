package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const googleEndpoint = "https://translation.googleapis.com/language/translate/v2"
const googleTimeout = 45 * time.Second

var googleClient = &http.Client{
	Timeout: googleTimeout,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type GoogleTranslator struct {
	key      string
	endpoint string
	client   *http.Client
	budget   monthlyBudget
}

func NewGoogleTranslator() (GoogleTranslator, error) {
	key := strings.TrimSpace(os.Getenv("GOOGLE_TRANSLATE_API_KEY"))
	if key == "" {
		return GoogleTranslator{}, ErrNotConfigured
	}
	limit := maxMonthlyCharacters
	if configured := strings.TrimSpace(os.Getenv("GOOGLE_TRANSLATE_MONTHLY_LIMIT")); configured != "" {
		value, err := strconv.Atoi(configured)
		if err != nil || value < 1 || value > maxMonthlyCharacters {
			return GoogleTranslator{}, ErrNotConfigured
		}
		limit = value
	}
	return GoogleTranslator{
		key: key, endpoint: googleEndpoint, client: googleClient,
		budget: monthlyBudget{limit: limit, write: writeMonthlyUsage},
	}, nil
}

func (g GoogleTranslator) Translate(ctx context.Context, source string) (map[string]string, error) {
	targets := [...]struct{ code, target string }{
		{"en", "en"}, {"zh", "zh-CN"}, {"ja", "ja"},
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	now := time.Now()
	ctx, cancel := context.WithDeadline(ctx, now.Add(googleTimeout))
	defer cancel()
	if err := g.budget.reserve(ctx, now, utf8.RuneCountInString(source)*len(targets)); err != nil {
		return nil, err
	}

	result := make(map[string]string, len(targets))
	for _, language := range targets {
		text, err := g.translateTarget(ctx, source, language.target)
		if err != nil {
			return nil, err
		}
		result[language.code] = text
	}
	return result, nil
}

func (g GoogleTranslator) translateTarget(ctx context.Context, source, target string) (string, error) {
	body, err := json.Marshal(map[string]string{
		"q": source, "source": "ko", "target": target, "format": "text", "model": "nmt",
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", g.key)

	res, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", errors.New("Google Translation returned an error")
	}
	var result struct {
		Data struct {
			Translations []struct {
				Text string `json:"translatedText"`
			} `json:"translations"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 128<<10)).Decode(&result); err != nil {
		return "", err
	}
	if len(result.Data.Translations) != 1 {
		return "", errors.New("Google Translation returned an unexpected result count")
	}
	return result.Data.Translations[0].Text, nil
}
