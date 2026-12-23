// Package sim is the simulation engine: plain code, no AI. The same model, seed and engine
// version always give exactly the same result.
//
// A model is a list of building blocks (kinds.go), so any business can be described without a
// fixed list of business types. Each block holds uncertain numbers as low / most likely / high.
// The engine draws every number 10,000 times (draw.go), plays out each draw on a calendar that
// steps by week and by month (calendar.go, play.go), and reports the spread (run.go). Stress tests
// (stress.go) and goals (goal.go) replay the same draws with something changed.
//
// The formulas and their sources are in package formulas and docs/solution-notes.md, 24.1.
package sim

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/sammyh3ndrix/hendrix/api/internal/repayment"
)

const (
	// Version changes whenever the same inputs would give different numbers.
	Version = "engine-1"
	// Runs is how many possible futures each simulation plays out.
	Runs = 10_000

	minMonths   = 6
	maxMonths   = 60
	maxBlocks   = 24
	maxEvidence = 50
)

var (
	currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)
	blockID      = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
)

// Range is an uncertain number: low, most likely, high.
type Range struct {
	Low    float64 `json:"low"`
	Likely float64 `json:"likely"`
	High   float64 `json:"high"`
}

// Value is one number of a block.
type Value struct {
	Name string `json:"name"`
	Range
	// Source is the ID of the benchmark this came from, or empty for an estimate.
	Source string `json:"source,omitempty"`
	// Fit says how to read the range. Empty: low and high are rare but believable extremes, drawn
	// as a PERT curve. "p10_p90": 1 in 10 is below low and 1 in 10 above high, as benchmarks are.
	Fit string `json:"fit,omitempty"`
}

// Tenths is the Fit for ranges given by their 10th and 90th percentiles.
const Tenths = "p10_p90"

// Block is one part of the business: a way it earns, spends, borrows or takes time.
type Block struct {
	ID     string  `json:"id"`
	Kind   string  `json:"kind"`
	Label  string  `json:"label"`
	Values []Value `json:"values"`
	// Season multiplies demand by calendar month, January first: 1 is normal, 0 is closed.
	Season []float64 `json:"season,omitempty"`
	// Currency is set when this block's money isn't in the model's currency.
	Currency string `json:"currency,omitempty"`
}

// Model describes a business, or a new feature inside one.
type Model struct {
	BusinessType string  `json:"business_type,omitempty"`
	Country      string  `json:"country,omitempty"` // ISO 3166-1 alpha-3
	Currency     string  `json:"currency"`          // ISO 4217
	Start        string  `json:"start"`             // opening day, YYYY-MM-DD
	Months       int     `json:"months"`
	Blocks       []Block `json:"blocks"`
	// Evidence is what really happened so far. It narrows the ranges it's about.
	Evidence []Evidence `json:"evidence,omitempty"`
	// Rates turns other currencies into the model's: 1 unit of the key is worth this much.
	Rates     map[string]float64 `json:"rates,omitempty"`
	RatesDate string             `json:"rates_date,omitempty"`
	// Priors is the version of the benchmarks that the sources refer to.
	Priors string `json:"priors,omitempty"`
	// Similar describes the business for a look at how others like it did with loans. It changes
	// none of the simulation's numbers.
	Similar *repayment.Business `json:"similar,omitempty"`
}

// IsFeature reports whether the model judges a feature rather than a business.
func (m Model) IsFeature() bool { return m.has("feature") }

func (m Model) has(kind string) bool {
	return slices.ContainsFunc(m.Blocks, func(b Block) bool { return b.Kind == kind })
}

func (b Block) value(name string) (Value, bool) {
	i := slices.IndexFunc(b.Values, func(v Value) bool { return v.Name == name })
	if i < 0 {
		return Value{}, false
	}
	return b.Values[i], true
}

// Find returns the number at an address such as "cases.price".
func (m Model) Find(target string) (Field, Value, bool) {
	id, name, _ := strings.Cut(target, ".")
	for _, b := range m.Blocks {
		if b.ID != id {
			continue
		}
		v, ok := b.value(name)
		kind, _ := KindNamed(b.Kind)
		f, known := kind.Field(name)
		return f, v, ok && known
	}
	return Field{}, Value{}, false
}

// Validate reports every problem at once, so Claude can fix them in one go.
func (m Model) Validate() error {
	var errs []error
	bad := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if !currencyCode.MatchString(m.Currency) {
		bad("currency must be a 3-letter ISO 4217 code in capitals, got %q", m.Currency)
	}
	if m.Months < minMonths || m.Months > maxMonths {
		bad("months must be between %d and %d, got %d", minMonths, maxMonths, m.Months)
	}
	if d, err := time.Parse(time.DateOnly, m.Start); err != nil || d.Year() < 2000 || d.Year() > 2100 {
		bad("start must be a date like 2027-03-01, got %q", m.Start)
	}
	if len(m.Blocks) > maxBlocks {
		bad("at most %d blocks, got %d", maxBlocks, len(m.Blocks))
	}

	seen := map[string]bool{}
	kinds := map[string]int{}
	roles := map[Role]int{}
	for _, b := range m.Blocks {
		if !blockID.MatchString(b.ID) {
			bad("block id %q must be lower-case letters, digits and underscores, starting with a letter", b.ID)
		}
		if seen[b.ID] {
			bad("two blocks are called %q", b.ID)
		}
		seen[b.ID] = true
		if n := len([]rune(b.Label)); n == 0 || n > 60 {
			bad("%s: label needs 1 to 60 characters", b.ID)
		}
		kind, ok := KindNamed(b.Kind)
		if !ok {
			bad("%s: unknown kind %q", b.ID, b.Kind)
			continue
		}
		kinds[b.Kind]++
		roles[kind.Role]++
		if kind.Once && kinds[b.Kind] > 1 {
			bad("only one %s block is allowed", b.Kind)
		}
		if b.Currency != "" && b.Currency != m.Currency && !(m.Rates[b.Currency] > 0) {
			bad("%s: no exchange rate from %q to %s, so give its amounts in %s", b.ID, b.Currency, m.Currency, m.Currency)
		}
		errs = append(errs, b.validate(kind)...)
	}

	switch {
	case roles[Feature] > 0 || roles[Effect] > 0:
		if kinds["baseline"] == 0 || kinds["feature"] == 0 || roles[Effect] == 0 {
			bad("a feature needs one baseline block, one feature block and at least one effect")
		}
		if roles[Revenue] > 0 || roles[Money] > 0 || roles[Time] > 0 {
			bad("a feature model can't also have revenue, money or time blocks")
		}
	case roles[Revenue] == 0:
		bad("add at least one revenue block")
	}

	if len(m.Evidence) > maxEvidence {
		bad("at most %d pieces of evidence, got %d", maxEvidence, len(m.Evidence))
	}
	for i, e := range m.Evidence {
		if err := e.validate(m); err != nil {
			bad("evidence %d: %w", i+1, err)
		}
	}
	return errors.Join(errs...)
}

func (b Block) validate(kind Kind) (errs []error) {
	bad := func(format string, args ...any) { errs = append(errs, fmt.Errorf(b.ID+": "+format, args...)) }
	has := map[string]bool{}
	for _, v := range b.Values {
		f, ok := kind.Field(v.Name)
		if !ok {
			bad("a %s block has no %q", kind.Name, v.Name)
			continue
		}
		if has[v.Name] {
			bad("%s is there twice", v.Name)
		}
		has[v.Name] = true
		if v.Fit != "" && v.Fit != Tenths {
			bad("%s: fit must be empty or %q, got %q", v.Name, Tenths, v.Fit)
		}
		// Written so that NaN fails too.
		if !(f.Min <= v.Low && v.Low <= v.Likely && v.Likely <= v.High && v.High <= f.Max) {
			bad("%s must satisfy %g <= low <= likely <= high <= %g, got %g / %g / %g", v.Name, f.Min, f.Max, v.Low, v.Likely, v.High)
		}
	}
	for _, f := range kind.Fields {
		if f.Required && !has[f.Name] {
			bad("%s is missing", f.Name)
		}
	}

	if _, ok := kind.Field("visitors_per_month"); ok {
		direct := volumeField[kind.Name]
		switch {
		case has[direct] && (has["visitors_per_month"] || has["conversion"]):
			bad("use %s, or visitors_per_month with conversion, not both", direct)
		case !has[direct] && !(has["visitors_per_month"] && has["conversion"]):
			bad("needs %s, or visitors_per_month with conversion", direct)
		case has["cost_per_visitor"] && !has["visitors_per_month"]:
			bad("cost_per_visitor needs visitors_per_month")
		}
	}
	if has["unit_cost"] && has["gross_margin"] {
		bad("use unit_cost or gross_margin, not both")
	}
	if b.Season != nil {
		if kind.Role != Revenue {
			bad("only revenue blocks have a season")
		}
		if len(b.Season) != 12 {
			bad("season needs 12 numbers, January first, got %d", len(b.Season))
		}
		for _, s := range b.Season {
			if !(s >= 0 && s <= 10) {
				bad("season numbers must be between 0 and 10, got %g", s)
				break
			}
		}
	}
	return errs
}
