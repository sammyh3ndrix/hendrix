package sim

import (
	"math"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

func exact(v float64) Range { return Range{v, v, v} }

func sample() Assumptions {
	return Assumptions{
		Currency: "USD", Months: 24,
		Price:                   Range{15, 20, 30},
		NewCustomersPerMonth:    Range{10, 25, 60},
		MonthlyChurn:            Range{0.03, 0.06, 0.12},
		VariableCostPerCustomer: Range{2, 4, 7},
		FixedCostsPerMonth:      Range{200, 400, 800},
		StartupCost:             Range{1000, 3000, 6000},
	}
}

// Worked by hand. No uncertainty, so every percentile is the same number.
// Customers: 10, 15, 17.5, ... (half leave, 10 join). Margin 80 each, fixed 500, start-up 1000.
// Month 1: 10×80−500 = 300 → −700. Month 2: 15×80−500 = 700 → 0. Month 3: 17.5×80−500 = 900 → 900.
func TestWorkedExample(t *testing.T) {
	a := Assumptions{
		Currency: "USD", Months: 6,
		Price: exact(100), NewCustomersPerMonth: exact(10), MonthlyChurn: exact(0.5),
		VariableCostPerCustomer: exact(20), FixedCostsPerMonth: exact(500), StartupCost: exact(1000),
	}
	r, err := Run(a, 1)
	if err != nil {
		t.Fatal(err)
	}
	for m, want := range []int64{-100000, -70000, 0, 90000} {
		if got := r.Cash[m]; got != (Band{want, want, want}) {
			t.Errorf("month %d cash = %+v, want %d", m, got, want)
		}
	}
	if r.PaybackMonth == nil || *r.PaybackMonth != 2 || r.PaybackOdds != 1 {
		t.Errorf("payback = %v at odds %v, want month 2 at 1", r.PaybackMonth, r.PaybackOdds)
	}
	if r.CashNeededTypical != 100000 || r.CashNeededBadCase != 100000 {
		t.Errorf("cash needed = %d / %d, want 100000", r.CashNeededTypical, r.CashNeededBadCase)
	}
}

// Churn of 100% means one-off sales: the same customers count every month, no build-up.
func TestOneOffSales(t *testing.T) {
	a := Assumptions{
		Currency: "EUR", Months: 6,
		Price: exact(25), NewCustomersPerMonth: exact(100), MonthlyChurn: exact(1),
		VariableCostPerCustomer: exact(10), FixedCostsPerMonth: exact(500), StartupCost: exact(0),
	}
	r, err := Run(a, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Cash[6].P50; got != 6*100000 {
		t.Errorf("cash after 6 months = %d, want 600000", got)
	}
}

func TestSameSeedSameResult(t *testing.T) {
	a, _ := Run(sample(), 42)
	b, _ := Run(sample(), 42)
	c, _ := Run(sample(), 43)
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed gave different results")
	}
	if reflect.DeepEqual(a, c) {
		t.Error("different seeds gave identical results")
	}
}

func TestBandsAreOrderedAndOddsAreShares(t *testing.T) {
	r, err := Run(sample(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Cash) != 25 {
		t.Fatalf("got %d points, want 25 (opening day plus 24 months)", len(r.Cash))
	}
	for m, b := range r.Cash {
		if b.P10 > b.P50 || b.P50 > b.P90 {
			t.Errorf("month %d out of order: %+v", m, b)
		}
	}
	if r.PaybackOdds < 0 || r.PaybackOdds > 1 {
		t.Errorf("payback odds = %v", r.PaybackOdds)
	}
}

func TestHigherPriceNeverHurts(t *testing.T) {
	cheap, dear := sample(), sample()
	dear.Price = Range{25, 30, 40}
	a, _ := Run(cheap, 9)
	b, _ := Run(dear, 9)
	if b.PaybackOdds < a.PaybackOdds || b.Cash[24].P50 <= a.Cash[24].P50 {
		t.Error("raising price with nothing else changed should help")
	}
}

func TestHopelessIdeaNeverPaysBack(t *testing.T) {
	a := sample()
	a.Price = exact(1)
	a.VariableCostPerCustomer = exact(5)
	r, _ := Run(a, 3)
	if r.PaybackOdds != 0 || r.PaybackMonth != nil {
		t.Errorf("selling below cost paid back: odds %v, month %v", r.PaybackOdds, r.PaybackMonth)
	}
}

// PERT mean is (low + 4×likely + high) / 6.
func TestDrawMatchesPERTMean(t *testing.T) {
	r := Range{10, 20, 60}
	src := rand.NewPCG(5, 0)
	sum := 0.0
	const n = 200_000
	for range n {
		v := draw(r, src)
		if v < r.Low || v > r.High {
			t.Fatalf("draw %v outside range", v)
		}
		sum += v
	}
	if want := 25.0; math.Abs(sum/n-want) > 0.1 {
		t.Errorf("mean = %v, want about %v", sum/n, want)
	}
}

func TestValidateReportsEveryProblem(t *testing.T) {
	a := sample()
	a.Currency = "dollars"
	a.MonthlyChurn = Range{0.1, 0.5, 1.5}
	a.Price = Range{30, 20, 10}
	a.StartupCost = Range{math.NaN(), 1, 2}
	err := a.Validate()
	if err == nil {
		t.Fatal("expected errors")
	}
	for _, want := range []string{"currency", "monthly_churn", "price", "startup_cost"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error doesn't mention %s: %v", want, err)
		}
	}
	if _, err := Run(a, 1); err == nil {
		t.Error("Run accepted invalid assumptions")
	}
}

func BenchmarkRun(b *testing.B) {
	for b.Loop() {
		if _, err := Run(sample(), 1); err != nil {
			b.Fatal(err)
		}
	}
}
