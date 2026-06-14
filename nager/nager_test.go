package nager_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/nager-cli/nager"
)

const fakeHolidaysJSON = `[
  {"date":"2026-01-01","localName":"New Year's Day","name":"New Year's Day","countryCode":"US","fixed":true,"global":true,"counties":null,"launchYear":null,"types":["Public"]},
  {"date":"2026-01-19","localName":"Martin Luther King, Jr. Day","name":"Martin Luther King, Jr. Day","countryCode":"US","fixed":false,"global":true,"counties":null,"launchYear":null,"types":["Public"]}
]`

const fakeCountriesJSON = `[
  {"countryCode":"AD","name":"Andorra"},
  {"countryCode":"AL","name":"Albania"},
  {"countryCode":"US","name":"United States"}
]`

func newTestClient(ts *httptest.Server) *nager.Client {
	cfg := nager.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return nager.NewClient(cfg)
}

func TestHolidaysSendsUA(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = fmt.Fprint(w, fakeHolidaysJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Holidays(context.Background(), 2026, "US", 0)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA == "" {
		t.Error("User-Agent not sent")
	}
}

func TestHolidaysParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeHolidaysJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Holidays(context.Background(), 2026, "US", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].Date != "2026-01-01" {
		t.Errorf("items[0].Date = %q, want 2026-01-01", items[0].Date)
	}
	if items[0].Name != "New Year's Day" {
		t.Errorf("items[0].Name = %q, want New Year's Day", items[0].Name)
	}
	if items[0].CountryCode != "US" {
		t.Errorf("items[0].CountryCode = %q, want US", items[0].CountryCode)
	}
}

func TestHolidaysLimitRespected(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeHolidaysJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Holidays(context.Background(), 2026, "US", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Errorf("len(items) = %d, want 1", len(items))
	}
}

func TestHolidaysRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, fakeHolidaysJSON)
	}))
	defer ts.Close()

	cfg := nager.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := nager.NewClient(cfg)

	_, err := c.Holidays(context.Background(), 2026, "US", 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

func TestCountriesParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeCountriesJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Countries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("len(items) = %d, want 3", len(items))
	}
	if items[0].CountryCode != "AD" {
		t.Errorf("items[0].CountryCode = %q, want AD", items[0].CountryCode)
	}
	if items[2].CountryCode != "US" {
		t.Errorf("items[2].CountryCode = %q, want US", items[2].CountryCode)
	}
}
