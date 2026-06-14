package nager

import (
	"context"
	"strconv"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes nager as a kit Domain driver.
//
// A multi-domain host (ant) enables it with a single blank import:
//
//	import _ "github.com/tamnd/nager-cli/nager"
//
// The same Domain also builds the standalone nager binary (see cli.NewApp).
func init() { kit.Register(Domain{}) }

// Domain is the nager driver.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "nager",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "nager",
			Short:  "Public holiday data for 123 countries (date.nager.at)",
			Long: `nager fetches public holiday data from date.nager.at.
No API key required. Covers 123 countries.`,
			Site: Host,
			Repo: "https://github.com/tamnd/nager-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// holidays: list public holidays for a country and year
	kit.Handle(app, kit.OpMeta{
		Name:    "holidays",
		Group:   "read",
		List:    true,
		Summary: "List public holidays for a country and year",
		Args: []kit.Arg{
			{Name: "country", Help: "ISO 3166-1 alpha-2 country code (e.g. US, GB, DE)"},
			{Name: "year", Help: "4-digit year, e.g. 2025 (default: current year)", Optional: true},
		},
	}, holidaysOp)

	// next: list upcoming public holidays for a country
	kit.Handle(app, kit.OpMeta{
		Name:    "next",
		Group:   "read",
		List:    true,
		Summary: "List upcoming public holidays (next 365 days) for a country",
		Args:    []kit.Arg{{Name: "country", Help: "ISO 3166-1 alpha-2 country code (e.g. US, GB, DE)"}},
	}, nextOp)

	// countries: list all available countries
	kit.Handle(app, kit.OpMeta{
		Name:    "countries",
		Group:   "read",
		List:    true,
		Summary: "List all 123 countries supported by the API",
	}, countriesOp)
}

// newClient builds the client from host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type holidaysInput struct {
	Country string        `kit:"arg" help:"ISO 3166-1 alpha-2 country code (e.g. US, GB, DE)"`
	Year    string        `kit:"arg,optional" help:"year, e.g. 2025 (default: current year)"`
	Limit   int           `kit:"flag,inherit" help:"max results"`
	Delay   time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client  *Client       `kit:"inject"`
}

type nextInput struct {
	Country string        `kit:"arg" help:"ISO 3166-1 alpha-2 country code (e.g. US, GB, DE)"`
	Limit   int           `kit:"flag,inherit" help:"max results"`
	Delay   time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client  *Client       `kit:"inject"`
}

type countriesInput struct {
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

// --- handlers ---

func holidaysOp(ctx context.Context, in holidaysInput, emit func(Holiday) error) error {
	year := 2026 // current year default
	if in.Year != "" {
		y, err := strconv.Atoi(in.Year)
		if err != nil || y < 1900 || y > 2100 {
			return errs.Usage("year must be a 4-digit number, got %q", in.Year)
		}
		year = y
	}
	items, err := in.Client.Holidays(ctx, year, in.Country, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func nextOp(ctx context.Context, in nextInput, emit func(Holiday) error) error {
	items, err := in.Client.Next(ctx, in.Country, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func countriesOp(ctx context.Context, in countriesInput, emit func(Country) error) error {
	items, err := in.Client.Countries(ctx)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver ---

// Classify turns an input into the canonical (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	if input == "" {
		return "", "", errs.Usage("empty nager reference")
	}
	return "country", input, nil
}

// Locate returns the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "country":
		return "https://date.nager.at/CountryInfo/" + id, nil
	default:
		return "", errs.Usage("nager has no resource type %q", uriType)
	}
}

// mapErr converts a library error into the kit error kind.
func mapErr(err error) error {
	return err
}
