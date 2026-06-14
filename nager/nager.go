// Package nager is the library behind the nager command line:
// the HTTP client, request shaping, and the typed data models for the
// Nager.Date public holiday API (date.nager.at).
//
// No API key or authentication is required. The API provides public holiday
// data for 123 countries.
package nager

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultUserAgent identifies the client to the server.
	DefaultUserAgent = "nager-cli/dev (+https://github.com/tamnd/nager-cli)"

	// Host is the site this client talks to.
	Host = "date.nager.at"
)

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults for the Nager.Date API.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://date.nager.at/api/v3",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Timeout:   15 * time.Second,
		Retries:   3,
	}
}

// Client talks to the Nager.Date API over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Holidays fetches public holidays for the given country and year.
// Pass limit=0 for all results.
func (c *Client) Holidays(ctx context.Context, year int, countryCode string, limit int) ([]Holiday, error) {
	u := fmt.Sprintf("%s/PublicHolidays/%d/%s", c.cfg.BaseURL, year, countryCode)
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var raw []rawHoliday
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("decode holidays: %w", err)
	}
	items := make([]Holiday, 0, len(raw))
	for i, r := range raw {
		items = append(items, Holiday{
			Rank:        i + 1,
			Date:        r.Date,
			LocalName:   r.LocalName,
			Name:        r.Name,
			CountryCode: r.CountryCode,
			Global:      r.Global,
			Types:       strings.Join(r.Types, ","),
		})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Next fetches upcoming public holidays (next 365 days) for the given country.
// Pass limit=0 for all results.
func (c *Client) Next(ctx context.Context, countryCode string, limit int) ([]Holiday, error) {
	u := fmt.Sprintf("%s/NextPublicHolidays/%s", c.cfg.BaseURL, countryCode)
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var raw []rawHoliday
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("decode next holidays: %w", err)
	}
	items := make([]Holiday, 0, len(raw))
	for i, r := range raw {
		items = append(items, Holiday{
			Rank:        i + 1,
			Date:        r.Date,
			LocalName:   r.LocalName,
			Name:        r.Name,
			CountryCode: r.CountryCode,
			Global:      r.Global,
			Types:       strings.Join(r.Types, ","),
		})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Countries returns all available countries supported by the API.
func (c *Client) Countries(ctx context.Context) ([]Country, error) {
	u := fmt.Sprintf("%s/AvailableCountries", c.cfg.BaseURL)
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var raw []rawCountry
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("decode countries: %w", err)
	}
	items := make([]Country, 0, len(raw))
	for i, r := range raw {
		items = append(items, Country{
			Rank:        i + 1,
			CountryCode: r.CountryCode,
			Name:        r.Name,
		})
	}
	return items, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}
