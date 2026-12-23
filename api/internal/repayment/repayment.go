// Package repayment says how businesses like someone's did with SBA 7(a) loans: how many had the
// loan written off within five years.
//
// It's a logistic regression fitted offline (ml/training/hendrix_train/sba.py) and saved as a
// table of numbers. How it was tested, and its limits, are in artifacts/models/sba-repayment-*.
// It's context for someone weighing up their own idea, never a basis for lending decisions.
package repayment

import (
	_ "embed"
	"encoding/json"
	"errors"
	"math"
	"strings"
)

//go:embed model.json
var raw []byte

// line is the formula for one group: new businesses, or existing ones.
type line struct {
	Intercept float64            `json:"intercept"`
	Weights   map[string]float64 `json:"weights"`
	Calm      float64            `json:"calm"`
	Typical   float64            `json:"typical"`
	Downturn  float64            `json:"downturn"`
	WorstYear int                `json:"worst_year"`
	Average   float64            `json:"average"`
}

var model = func() (m struct {
	Version  string `json:"version"`
	Loans    int    `json:"loans"`
	Years    [2]int `json:"years"`
	New      line   `json:"new"`
	Existing line   `json:"existing"`
	Amount   struct {
		Low  float64 `json:"low"`
		High float64 `json:"high"`
	} `json:"amount"`
	UsualJobs  float64            `json:"usual_jobs"`
	Industries map[string]float64 `json:"industries"`
	Names      map[string]string  `json:"names"`
	States     map[string]float64 `json:"states"`
}) {
	if err := json.Unmarshal(raw, &m); err != nil {
		panic("repayment: " + err.Error())
	}
	return m
}()

// Business is what the model needs to know. Only Amount is required.
type Business struct {
	Amount    float64 `json:"amount"`   // the loan, in US dollars
	Industry  string  `json:"industry"` // NAICS code, 2 to 6 digits; empty if unknown
	State     string  `json:"state"`    // two letters; empty if unknown
	New       bool    `json:"new"`      // not open yet, or open less than about two years
	Franchise bool    `json:"franchise"`
	Jobs      int     `json:"jobs"`       // 0 if unknown
	LegalForm string  `json:"legal_form"` // corporation (the default, and LLCs), individual or partnership
}

// Risk is the share of businesses like this one whose loan was written off within five years.
type Risk struct {
	Calm     float64 `json:"calm"`     // in a good year for loans: 1 in 10 went better
	Typical  float64 `json:"typical"`  // in a middling year
	Downturn float64 `json:"downturn"` // in the worst year on record, WorstYear

	WorstYear int `json:"worst_year"`
	// Average is for every new business, or every existing one, in a typical year.
	Average float64 `json:"average"`

	// Industry is what the code means, in words, or empty if it isn't one we know.
	Industry string `json:"industry,omitempty"`

	// AmountUsed differs from the amount asked about when that was outside what the model has seen.
	AmountUsed float64 `json:"amount_used"`
	Loans      int     `json:"loans"` // how many the model learned from
	Years      [2]int  `json:"years"` // when they were paid out: first and last year
	Version    string  `json:"version"`
}

// ErrAmount means there's no loan amount to work with.
var ErrAmount = errors.New("repayment: the loan amount must be above zero")

// Estimate looks up a business. Unknown industries and states count as average.
func Estimate(b Business) (Risk, error) {
	if !(b.Amount > 0) || math.IsInf(b.Amount, 1) { // NaN fails too
		return Risk{}, ErrAmount
	}
	used := min(max(b.Amount, model.Amount.Low), model.Amount.High)
	amount := math.Log(used) - 11
	jobs := float64(b.Jobs)
	if b.Jobs <= 0 {
		jobs = model.UsualJobs
	}
	m := model.Existing
	if b.New {
		m = model.New
	}
	w := m.Weights
	z := m.Intercept +
		w["amount"]*amount + w["amount_squared"]*amount*amount +
		w["log_jobs"]*math.Log(jobs) +
		w["franchise"]*flag(b.Franchise) +
		w["sole_owner"]*flag(b.LegalForm == "individual") +
		w["partnership"]*flag(b.LegalForm == "partnership") +
		w["industry_risk"]*math.Log(industry(b.Industry)) +
		w["state_risk"]*math.Log(ratio(model.States, strings.ToUpper(b.State)))
	return Risk{
		Calm: share(z + m.Calm), Typical: share(z + m.Typical), Downturn: share(z + m.Downturn),
		WorstYear: m.WorstYear, Average: m.Average, Industry: name(b.Industry),
		AmountUsed: used, Loans: model.Loans, Years: model.Years, Version: model.Version,
	}, nil
}

// industry finds the longest part of the code the model knows.
func industry(code string) float64 {
	for _, n := range []int{6, 4, 2} {
		if len(code) >= n {
			if r, ok := model.Industries[code[:n]]; ok {
				return r
			}
		}
	}
	return 1
}

// name says what a code means: the industry itself, or failing that the sector it's in.
func name(code string) string {
	if n, ok := model.Names[code]; ok || len(code) < 2 {
		return n
	}
	return model.Names[code[:2]]
}

// KnowsState reports whether the model has loans from a state or territory.
func KnowsState(code string) bool {
	_, ok := model.States[strings.ToUpper(code)]
	return ok
}

func ratio(table map[string]float64, key string) float64 {
	if r, ok := table[key]; ok {
		return r
	}
	return 1
}

func flag(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func share(z float64) float64 { return 1 / (1 + math.Exp(-z)) }
