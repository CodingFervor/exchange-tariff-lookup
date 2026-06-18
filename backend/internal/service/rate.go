package service

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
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
	curCache    *currenciesCache
}

type cachedRates struct {
	data      *model.LatestRates
	fetchedAt time.Time
}

type currenciesCache struct {
	data      map[string]string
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

// currencyRe matches a single ISO-4217 code (3 uppercase letters).
var currencyRe = regexp.MustCompile(`^[A-Z]{3}$`)

// dateRe matches a YYYY-MM-DD calendar date.
var dateRe = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

// Latest returns the most recent rates for base->symbols, using cache when fresh.
func (s *RateService) Latest(base, symbols string) (*model.LatestRates, error) {
	b, err := normCode(base)
	if err != nil {
		return nil, fmt.Errorf("invalid base currency: %w", err)
	}
	sym, err := normSymbols(symbols)
	if err != nil {
		return nil, fmt.Errorf("invalid symbols: %w", err)
	}
	key := fmt.Sprintf("%s:%s", b, sym)

	s.mu.RLock()
	if c, ok := s.latestCache[key]; ok && time.Since(c.fetchedAt) < s.ttl {
		out := copyLatest(c.data)
		s.mu.RUnlock()
		return out, nil
	}
	s.mu.RUnlock()

	v := url.Values{}
	v.Set("base", b)
	if sym != "" {
		v.Set("symbols", sym)
	}
	urlStr := s.base + "/latest?" + v.Encode()

	var r model.LatestRates
	if err := s.getJSON(urlStr, &r); err != nil {
		return nil, fmt.Errorf("fetch latest rates: %w", err)
	}

	s.mu.Lock()
	s.latestCache[key] = &cachedRates{data: &r, fetchedAt: time.Now()}
	s.mu.Unlock()
	return &r, nil
}

// Convert computes the converted amount between two currencies.
func (s *RateService) Convert(from, to string, amount float64) (*model.ConvertResult, error) {
	f, err := normCode(from)
	if err != nil {
		return nil, fmt.Errorf("invalid from currency: %w", err)
	}
	t, err := normCode(to)
	if err != nil {
		return nil, fmt.Errorf("invalid to currency: %w", err)
	}
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	// Same-currency conversion is identity (Frankfurter omits the base currency
	// from its rates map, so a lookup would otherwise fail).
	if f == t {
		return &model.ConvertResult{
			From: f, To: t, Amount: amount, Rate: 1,
			Converted: round2(amount), Date: today(),
		}, nil
	}
	latest, err := s.Latest(f, t)
	if err != nil {
		return nil, err
	}
	rate, ok := latest.Rates[t]
	if !ok {
		return nil, fmt.Errorf("rate for %s not available", t)
	}
	return &model.ConvertResult{
		From: f, To: t, Amount: amount, Rate: rate,
		Converted: round2(amount * rate), Date: latest.Date,
	}, nil
}

// Currencies returns the full list of supported currency codes and names.
// Currency lists change rarely, so this is cached under the same TTL.
func (s *RateService) Currencies() (map[string]string, error) {
	s.mu.RLock()
	if s.curCache != nil && time.Since(s.curCache.fetchedAt) < s.ttl {
		out := make(map[string]string, len(s.curCache.data))
		for k, v := range s.curCache.data {
			out[k] = v
		}
		s.mu.RUnlock()
		return out, nil
	}
	s.mu.RUnlock()

	urlStr := s.base + "/currencies"
	out := map[string]string{}
	if err := s.getJSON(urlStr, &out); err != nil {
		return nil, fmt.Errorf("fetch currencies: %w", err)
	}

	// Defensive copy for the cache so callers cannot mutate the stored map.
	stored := make(map[string]string, len(out))
	for k, v := range out {
		stored[k] = v
	}
	s.mu.Lock()
	s.curCache = &currenciesCache{data: stored, fetchedAt: time.Now()}
	s.mu.Unlock()
	return out, nil
}

// History returns a time series of daily rates between start and end (YYYY-MM-DD).
func (s *RateService) History(base, symbols, start, end string) (*model.HistoryRates, error) {
	b, err := normCode(base)
	if err != nil {
		return nil, fmt.Errorf("invalid base currency: %w", err)
	}
	sym, err := normSymbols(symbols)
	if err != nil {
		return nil, fmt.Errorf("invalid symbols: %w", err)
	}
	if !dateRe.MatchString(start) || !dateRe.MatchString(end) {
		return nil, fmt.Errorf("start and end must be YYYY-MM-DD")
	}
	if start > end {
		return nil, fmt.Errorf("start date must not be after end date")
	}

	v := url.Values{}
	v.Set("base", b)
	if sym != "" {
		v.Set("symbols", sym)
	}
	urlStr := fmt.Sprintf("%s/%s..%s?%s", s.base, start, end, v.Encode())

	var r model.HistoryRates
	if err := s.getJSON(urlStr, &r); err != nil {
		return nil, fmt.Errorf("fetch history: %w", err)
	}
	return &r, nil
}

// getJSON performs a GET and decodes JSON into target.
func (s *RateService) getJSON(urlStr string, target any) error {
	resp, err := s.client.Get(urlStr)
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

// normCode uppercases and validates a single ISO-4217 currency code.
func normCode(c string) (string, error) {
	out := make([]byte, 0, len(c))
	for i := 0; i < len(c); i++ {
		ch := c[i]
		if ch >= 'a' && ch <= 'z' {
			ch -= 32
		}
		out = append(out, ch)
	}
	code := string(out)
	if !currencyRe.MatchString(code) {
		return "", fmt.Errorf("%q is not a valid 3-letter currency code", c)
	}
	return code, nil
}

// normSymbols uppercases and validates a comma-separated code list ("" is allowed).
func normSymbols(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	parts := splitComma(s)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		c, err := normCode(p)
		if err != nil {
			return "", err
		}
		out = append(out, c)
	}
	return joinComma(out), nil
}

func splitComma(s string) []string {
	out := []string{}
	cur := []byte{}
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			out = append(out, string(cur))
			cur = cur[:0]
			continue
		}
		cur = append(cur, s[i])
	}
	out = append(out, string(cur))
	return out
}

func joinComma(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ","
		}
		out += p
	}
	return out
}

// copyLatest returns a shallow copy of r (including its Rates map) so a cached
// entry is never shared mutably with callers.
func copyLatest(r *model.LatestRates) *model.LatestRates {
	if r == nil {
		return nil
	}
	dup := *r
	if r.Rates != nil {
		dup.Rates = make(map[string]float64, len(r.Rates))
		for k, v := range r.Rates {
			dup.Rates[k] = v
		}
	}
	return &dup
}

func today() string {
	return time.Now().UTC().Format("2006-01-02")
}

// round2 rounds v to 2 decimal places using math.Round (half-away-from-zero),
// avoiding the float-representation errors of int truncation.
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
