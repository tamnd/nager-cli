package nager

// Holiday is one public holiday record returned by Nager.Date.
type Holiday struct {
	Rank        int    `json:"rank"`
	Date        string `kit:"id" json:"date"`
	Name        string `json:"name"`
	LocalName   string `json:"local_name"`
	CountryCode string `json:"country_code"`
	Global      bool   `json:"global"`
	Types       string `json:"types"` // comma-joined list from the API (e.g. "Public")
}

// Country is one supported country returned by the AvailableCountries endpoint.
type Country struct {
	Rank        int    `json:"rank"`
	CountryCode string `kit:"id" json:"country_code"`
	Name        string `json:"name"`
}

// unexported wire types — only used inside nager.go for JSON decode

type rawHoliday struct {
	Date        string   `json:"date"`
	LocalName   string   `json:"localName"`
	Name        string   `json:"name"`
	CountryCode string   `json:"countryCode"`
	Fixed       bool     `json:"fixed"`
	Global      bool     `json:"global"`
	Types       []string `json:"types"`
}

type rawCountry struct {
	CountryCode string `json:"countryCode"`
	Name        string `json:"name"`
}
