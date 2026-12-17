// Package priors serves the benchmarks from the data foundation (analysis/build_priors.R): the
// ranges real businesses fall in, and how long they last. priors.json is a copy of the newest
// artifacts/priors file; `task data:priors` refreshes it and a test checks they match.
package priors

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
)

//go:embed priors.json
var raw []byte

// Widening, on the scale each range was fitted on.
const (
	// Ranges fitted from industry averages are narrower than the spread between single businesses.
	// Gross margin has both: for the nine business types, businesses spread a median 1.6 times as
	// far as industries do (docs/solution-notes.md, 24.1).
	betweenIndustries = 1.6
	// Outside the US most benchmarks are borrowed, so they're less sure. A judgement call.
	elsewhere = 1.25
)

type metric struct {
	ID           string    `json:"id"`
	Low          float64   `json:"low"`
	Typical      float64   `json:"typical"`
	High         float64   `json:"high"`
	Distribution string    `json:"distribution"`
	Spread       string    `json:"spread"`
	Sample       string    `json:"sample"`
	Source       string    `json:"source"`
	Note         string    `json:"note"`
	Shape        []float64 `json:"shape"`
}

type curve struct {
	Years     []int     `json:"years"`
	Survived  []float64 `json:"survived"`
	Worst     []float64 `json:"worst_year"`
	Best      []float64 `json:"best_year"`
	Started   int       `json:"firms_started"`
	ByType    map[string][]float64
	Oldest    int `json:"oldest_figure"`
	WriteOffs []float64
}

type file struct {
	Version       string                       `json:"version"`
	BusinessTypes map[string]map[string]metric `json:"business_types"`
	Survival      struct {
		US         map[string]curve `json:"us"`
		Workplaces curve            `json:"us_workplaces"`
		USYears    []int            `json:"us_years"`
		Countries  map[string]struct {
			Survived []float64            `json:"survived"`
			Oldest   int                  `json:"oldest_figure"`
			ByType   map[string][]float64 `json:"by_type"`
		} `json:"countries"`
	} `json:"survival"`
	Loans map[string]struct {
		Years      []int     `json:"years"`
		WrittenOff []float64 `json:"written_off"`
		Loans      int       `json:"loans"`
	} `json:"sba_loans"`
	Density map[string]struct {
		PerThousand float64 `json:"per_1000_adults"`
		Year        int     `json:"year"`
	} `json:"new_businesses"`
}

var data = func() file {
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		panic(fmt.Sprintf("priors.json: %v", err))
	}
	return f
}()

// Version is the version of the benchmarks.
func Version() string { return data.Version }

// BusinessTypes lists the business types with benchmarks.
func BusinessTypes() []string {
	out := make([]string, 0, len(data.BusinessTypes))
	for t := range data.BusinessTypes {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// Benchmark is a range from real businesses, ready to put in a model: 1 in 10 businesses are
// below Range.Low and 1 in 10 above Range.High, so it goes in with the fit sim.Tenths.
type Benchmark struct {
	ID string `json:"id"`
	// Kind and Field say where it goes in a model. Kind is empty for figures that only describe
	// what happened to others.
	Kind  string    `json:"kind,omitempty"`
	Field string    `json:"field"`
	Range sim.Range `json:"range"`
	// Widened says the published range was stretched, and why.
	Widened string `json:"widened,omitempty"`
	Sample  string `json:"sample"`
	Source  string `json:"source"`
	Note    string `json:"note"`
}

// Survival is the share of new businesses still open after each year.
type Survival struct {
	Where    string    `json:"where"`
	Years    []int     `json:"years"`
	Survived []float64 `json:"survived"`
	Source   string    `json:"source"`
}

// Lookup is everything known about one kind of business in one country.
type Lookup struct {
	Version      string      `json:"version"`
	BusinessType string      `json:"business_type"`
	Country      string      `json:"country"`
	Benchmarks   []Benchmark `json:"benchmarks"`
	Survival     []Survival  `json:"survival"`
	// LoanWriteOffs is the share of US small-business loans to new businesses of this type that
	// were written off within each year.
	LoanWriteOffs []float64 `json:"loan_write_offs,omitempty"`
	// NewPerThousand is how many new companies register per 1,000 working-age adults a year.
	NewPerThousand float64 `json:"new_per_thousand_adults,omitempty"`
	Caveat         string  `json:"caveat,omitempty"`
}

// Where each benchmark goes in a model, and how to turn it into that field's unit.
var placement = map[string]struct {
	kind, field string
	convert     func(x float64, typicalMargin float64) float64
}{
	"gross_margin":      {"", "gross_margin", nil},
	"monthly_churn":     {"subscription", "monthly_churn", nil},
	"online_conversion": {"", "conversion", nil},
	"advertising_share": {"sales_share", "share_of_sales", nil},
	"rent_share":        {"sales_share", "share_of_sales", nil},
	// Stock and unpaid invoices are a share of a year's sales. Stock sits at cost, not price.
	"inventory_share":   {"sales", "stock_months", func(x, margin float64) float64 { return 12 * x / (1 - margin) }},
	"receivables_share": {"", "paid_after_months", func(x, _ float64) float64 { return 12 * x }},
	"sales_growth":      {"", "monthly_growth", func(x, _ float64) float64 { return math.Pow(1+x, 1.0/12) - 1 }},
	"net_margin":        {"", "net_margin", nil},
	"profitable_share":  {"", "profitable_share", nil},
}

// Find looks a business type up. Country is ISO 3166-1 alpha-3; empty means the US.
func Find(businessType, country string) (Lookup, error) {
	metrics, ok := data.BusinessTypes[businessType]
	if !ok {
		return Lookup{}, fmt.Errorf("unknown business type %q; use one of %v", businessType, BusinessTypes())
	}
	if country == "" {
		country = "USA"
	}
	l := Lookup{Version: data.Version, BusinessType: businessType, Country: country, Benchmarks: []Benchmark{}}
	margin := metrics["gross_margin"].Typical
	for name, m := range metrics {
		l.Benchmarks = append(l.Benchmarks, benchmark(name, m, margin, country != "USA"))
	}
	slices.SortFunc(l.Benchmarks, func(a, b Benchmark) int { return compareIDs(a.ID, b.ID) })

	us := data.Survival.US[businessType]
	from, to := data.Survival.USYears[0], data.Survival.USYears[1]
	l.Survival = append(l.Survival, Survival{"USA", us.Years, us.Survived,
		fmt.Sprintf("US Census Bureau, Business Dynamics Statistics: businesses opened %d to %d", from-4, to)})
	if c, ok := data.Survival.Countries[country]; ok {
		survived := c.ByType[businessType]
		if survived == nil {
			survived = c.Survived
		}
		l.Survival = append(l.Survival, Survival{country, []int{1, 2, 3, 4, 5}, survived,
			fmt.Sprintf("Eurostat and OECD business demography, latest figures (oldest %d)", c.Oldest)})
	}
	w := data.Survival.Workplaces
	l.Survival = append(l.Survival, Survival{"USA, all workplaces, 20 years", w.Years, w.Survived,
		"US Bureau of Labor Statistics, Business Employment Dynamics"})
	l.LoanWriteOffs = data.Loans[businessType].WrittenOff
	l.NewPerThousand = data.Density[country].PerThousand
	if country != "USA" {
		l.Caveat = "Most of these ranges come from US businesses, so they are widened and rougher here."
	}
	return l, nil
}

// ByID finds one benchmark, as Find would give it.
func ByID(businessType, country, id string) (Benchmark, bool) {
	l, err := Find(businessType, country)
	if err != nil {
		return Benchmark{}, false
	}
	i := slices.IndexFunc(l.Benchmarks, func(b Benchmark) bool { return b.ID == id })
	if i < 0 {
		return Benchmark{}, false
	}
	return l.Benchmarks[i], true
}

func benchmark(name string, m metric, margin float64, abroad bool) Benchmark {
	place := placement[name]
	b := Benchmark{ID: m.ID, Kind: place.kind, Field: place.field, Sample: m.Sample, Source: m.Source, Note: m.Note}
	stretch, why := 1.0, ""
	// Stock and unpaid invoices describe large companies; stretching them further would mean nothing.
	if m.Spread != "between businesses" && place.convert == nil {
		stretch, why = betweenIndustries, "The published range shows how industries differ; single businesses differ more."
	}
	if abroad {
		stretch *= elsewhere
		why += " Wider again because the figures are from elsewhere."
	}
	low, typical, high := widen(m, stretch)
	if place.convert != nil {
		low, typical, high = place.convert(low, margin), place.convert(typical, margin), place.convert(high, margin)
	}
	b.Range = sim.Range{Low: low, Likely: typical, High: high}
	b.Widened = strings.TrimSpace(why)
	return b
}

// widen stretches a range around its middle on the scale it was fitted on.
func widen(m metric, by float64) (low, typical, high float64) {
	if by == 1 {
		return m.Low, m.Typical, m.High
	}
	switch m.Distribution {
	case "logit-normal":
		logit := func(p float64) float64 { return math.Log(p / (1 - p)) }
		back := func(x float64) float64 { return 1 / (1 + math.Exp(-x)) }
		c := logit(m.Typical)
		return back(c - (c-logit(m.Low))*by), m.Typical, back(c + (logit(m.High)-c)*by)
	default:
		return m.Typical - (m.Typical-m.Low)*by, m.Typical, m.Typical + (m.High-m.Typical)*by
	}
}

func compareIDs(a, b string) int {
	var x, y int
	_, _ = fmt.Sscanf(a, "P%d", &x)
	_, _ = fmt.Sscanf(b, "P%d", &y)
	return x - y
}
