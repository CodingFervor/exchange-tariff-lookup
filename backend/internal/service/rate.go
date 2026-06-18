package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/config"
	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/model"
)

// RateService fetches exchange-rate data from the Frankfurter API, caching
// results in memory for a configurable TTL to reduce upstream calls.
type RateService struct {
	base   string
	ttl    time.Duration
	client *http.Client

	mu          sync.RWMutex
	latestCache map[string]*cachedRates // keyed by "BASE:sym1,sym2"
}

type cachedRates struct {
	data      *model.LatestRates
	fetchedAt time.Time
}

func NewRateService(cfg config.Config) *RateService {
	return &RateService{
		base: cfg.FrankfurterBase,
		ttl:  cfg.CacheTTL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		latestCache: make(map[string]*cachedRates),
	}
}

// Latest returns the most recent rates for base->symbols, using cache when fresh.
func (s *RateService) Latest(base, symbols string) (*model.LatestRates, error) {
	base = normCode(base)
	key := fmt.Sprintf("%s:%s", base, symbols)

	s.mu.RLock()
	if c, ok := s.latestCache[key]; ok && time.Since(c.fetchedAt) < s.ttl {
		s.mu.RUnlock()
		return c.data, nil
	}
	s.mu.RUnlock()

	url := fmt.Sprintf("%s/latest?base=%s", s.base, base)
	if symbols != "" {
		url += "&symbols=" + symbols
	}
	var r model.LatestRates
	if err := s.getJSON(url, &r); err != nil {
		return nil, fmt.Errorf("fetch latest rates: %w", err)
	}

	s.mu.Lock()
	s.latestCache[key] = &cachedRates{data: &r, fetchedAt: time.Now()}
	s.mu.Unlock()
	return &r, nil
}

// Convert computes the converted amount between two currencies.
func (s *RateService) Convert(from, to string, amount float64) (*model.ConvertResult, error) {
	from = normCode(from)
	to = normCode(to)
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	latest, err := s.Latest(from, to)
	if err != nil {
		return nil, err
	}
	rate, ok := latest.Rates[normCode(to)]
	if !ok {
		return nil, fmt.Errorf("rate for %s not available", to)
	}
	return &model.ConvertResult{
		From: from, To: to, Amount: amount, Rate: rate,
		Converted: round2(amount * rate), Date: latest.Date,
	}, nil
}

// Currencies returns the full list of supported currency codes and names.
func (s *RateService) Currencies() (map[string]string, error) {
	url := fmt.Sprintf("%s/currencies", s.base)
	out := map[string]string{}
	if err := s.getJSON(url, &out); err != nil {
		return nil, fmt.Errorf("fetch currencies: %w", err)
	}
	return out, nil
}

// History returns a time series of daily rates between start and end (YYYY-MM-DD).
func (s *RateService) History(base, symbols, start, end string) (*model.HistoryRates, error) {
	base = normCode(base)
	url := fmt.Sprintf("%s/%s..%s?base=%s", s.base, start, end, base)
	if symbols != "" {
		url += "&symbols=" + symbols
	}
	var r model.HistoryRates
	if err := s.getJSON(url, &r); err != nil {
		return nil, fmt.Errorf("fetch history: %w", err)
	}
	return &r, nil
}

// getJSON performs a GET and decodes JSON into target.
func (s *RateService) getJSON(url string, target any) error {
	resp, err := s.client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upstream %d: %s", resp.StatusCode, string(body))
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

func normCode(c string) string {
	// Frankfurter accepts uppercase ISO codes; tolerate lowercase input.
	out := make([]byte, 0, len(c))
	for i := 0; i < len(c); i++ {
		ch := c[i]
		if ch >= 'a' && ch <= 'z' {
			ch -= 32
		}
		out = append(out, ch)
	}
	return string(out)
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}
