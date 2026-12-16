// Package sim is the simulation engine: plain code, no AI. The same assumptions, seed and
// engine version always give exactly the same result.
//
// This first version models one thing: customers who pay every month.
//
//	customers(t) = customers(t-1) × (1 − churn) + new customers
//	profit(t)    = customers(t) × (price − variable cost) − fixed costs
//	cash(t)      = cash(t-1) + profit(t), starting at −start-up cost
//
// With churn at 100% every month's customers are new, which covers one-off sales too.
// These are standard cohort-retention and cash-flow identities (docs/solution-notes.md, 24.1).
package sim

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"

	"gonum.org/v1/gonum/stat/distuv"
)

const (
	// Version changes whenever the same inputs would give different numbers.
	Version = "skeleton-1"
	// Runs is how many possible futures each simulation plays out.
	Runs = 10_000

	minMonths = 6
	maxMonths = 60
	// Together these keep 60 months of customers × price inside int64 cents.
	maxAmount    = 1e7
	maxCustomers = 1e6
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// Range is an uncertain number: low, most likely, high.
type Range struct {
	Low    float64 `json:"low"`
	Likely float64 `json:"likely"`
	High   float64 `json:"high"`
}

// Assumptions describe the business. Money is in whole currency units (dollars, euros).
type Assumptions struct {
	Currency                string `json:"currency"`
	Months                  int    `json:"months"`
	Price                   Range  `json:"price"`
	NewCustomersPerMonth    Range  `json:"new_customers_per_month"`
	MonthlyChurn            Range  `json:"monthly_churn"`
	VariableCostPerCustomer Range  `json:"variable_cost_per_customer"`
	FixedCostsPerMonth      Range  `json:"fixed_costs_per_month"`
	StartupCost             Range  `json:"startup_cost"`
}

// Band holds the 10th, 50th and 90th percentile of an amount, in cents.
type Band struct {
	P10 int64 `json:"p10"`
	P50 int64 `json:"p50"`
	P90 int64 `json:"p90"`
}

// Result is what the canvas draws and what Claude is allowed to quote.
type Result struct {
	Months int `json:"months"`
	Runs   int `json:"runs"`
	// Cash is the running total after each month; index 0 is the day you open.
	Cash []Band `json:"cash"`
	// PaybackOdds is the share of runs that have earned back all the money put in by the end.
	PaybackOdds float64 `json:"payback_odds"`
	// PaybackMonth is the first month by which at least half the runs have paid back, or nil.
	PaybackMonth *int `json:"payback_month"`
	// CashNeeded is how deep the hole gets: in a typical run, and in a bad one (1 in 10 is worse).
	CashNeededTypical int64 `json:"cash_needed_typical"`
	CashNeededBadCase int64 `json:"cash_needed_bad_case"`
}

// Validate reports every problem at once, so Claude can fix them in one go.
func (a Assumptions) Validate() error {
	var errs []error
	if !currencyCode.MatchString(a.Currency) {
		errs = append(errs, fmt.Errorf("currency must be a 3-letter ISO 4217 code in capitals, got %q", a.Currency))
	}
	if a.Months < minMonths || a.Months > maxMonths {
		errs = append(errs, fmt.Errorf("months must be between %d and %d, got %d", minMonths, maxMonths, a.Months))
	}
	for _, f := range []struct {
		name string
		r    Range
		max  float64
	}{
		{"price", a.Price, maxAmount},
		{"new_customers_per_month", a.NewCustomersPerMonth, maxCustomers},
		{"monthly_churn", a.MonthlyChurn, 1},
		{"variable_cost_per_customer", a.VariableCostPerCustomer, maxAmount},
		{"fixed_costs_per_month", a.FixedCostsPerMonth, maxAmount},
		{"startup_cost", a.StartupCost, maxAmount},
	} {
		// Written so that NaN fails too.
		if !(f.r.Low >= 0 && f.r.Low <= f.r.Likely && f.r.Likely <= f.r.High && f.r.High <= f.max) {
			errs = append(errs, fmt.Errorf("%s must satisfy 0 <= low <= likely <= high <= %g, got %g / %g / %g",
				f.name, f.max, f.r.Low, f.r.Likely, f.r.High))
		}
	}
	return errors.Join(errs...)
}

// Run plays out the business Runs times and summarises the spread.
func Run(a Assumptions, seed uint64) (Result, error) {
	if err := a.Validate(); err != nil {
		return Result{}, err
	}
	src := rand.NewPCG(seed, 0)

	cash := make([][]int64, a.Months+1) // cash[month][run]
	for m := range cash {
		cash[m] = make([]int64, Runs)
	}
	needed := make([]int64, Runs)
	paidBackBy := make([]int, a.Months+1) // runs whose payback happened in this month

	for r := range Runs {
		price := draw(a.Price, src)
		newCustomers := draw(a.NewCustomersPerMonth, src)
		churn := draw(a.MonthlyChurn, src)
		variable := draw(a.VariableCostPerCustomer, src)
		fixed := draw(a.FixedCostsPerMonth, src)
		startup := draw(a.StartupCost, src)

		balance := -cents(startup)
		cash[0][r] = balance
		lowest := min(balance, 0)
		customers := 0.0
		payback := -1
		for m := 1; m <= a.Months; m++ {
			customers = customers*(1-churn) + newCustomers
			balance += cents(customers*(price-variable)) - cents(fixed)
			cash[m][r] = balance
			lowest = min(lowest, balance)
			if balance < 0 {
				payback = -1 // fell back under water: not paid back after all
			} else if payback < 0 {
				payback = m
			}
		}
		needed[r] = -lowest
		if payback > 0 {
			paidBackBy[payback]++
		}
	}

	res := Result{Months: a.Months, Runs: Runs, Cash: make([]Band, a.Months+1)}
	for m, values := range cash {
		slices.Sort(values)
		res.Cash[m] = Band{P10: percentile(values, 0.10), P50: percentile(values, 0.50), P90: percentile(values, 0.90)}
	}
	slices.Sort(needed)
	res.CashNeededTypical = percentile(needed, 0.50)
	res.CashNeededBadCase = percentile(needed, 0.90)

	total := 0
	for m, n := range paidBackBy {
		total += n
		if res.PaybackMonth == nil && total*2 >= Runs {
			month := m
			res.PaybackMonth = &month
		}
	}
	res.PaybackOdds = float64(total) / Runs
	return res, nil
}

// draw samples a PERT distribution: a Beta stretched over [low, high] and weighted toward the
// most likely value. It's the usual choice for three-point expert estimates.
func draw(r Range, src rand.Source) float64 {
	width := r.High - r.Low
	if width == 0 {
		return r.Low
	}
	b := distuv.Beta{
		Alpha: 1 + 4*(r.Likely-r.Low)/width,
		Beta:  1 + 4*(r.High-r.Likely)/width,
		Src:   src,
	}
	return r.Low + width*b.Rand()
}

func cents(amount float64) int64 { return int64(math.Round(amount * 100)) }

// percentile uses the nearest-rank method on sorted values.
func percentile(sorted []int64, p float64) int64 {
	i := int(math.Ceil(p*float64(len(sorted)))) - 1
	return sorted[max(i, 0)]
}
