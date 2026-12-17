package formulas

import (
	"math"
	"testing"

	"gonum.org/v1/gonum/stat/distuv"
)

func near(t *testing.T, what string, got, want, tolerance float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tolerance {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestPERT(t *testing.T) {
	a, b := PERT(10, 20, 60) // mean (10 + 80 + 60) / 6 = 25, which is 30% of the way along
	near(t, "mean", 10+50*a/(a+b), 25, 1e-12)
}

func TestDemand(t *testing.T) {
	near(t, "double the price at −1", Demand(20, 10, -1), 0.5, 1e-12)
	near(t, "double the price at −2", Demand(20, 10, -2), 0.25, 1e-12)
	near(t, "same price", Demand(10, 10, -2), 1, 0)
	near(t, "free", Demand(0, 10, -2), 1, 0) // the curve has no value at zero
}

func TestAdoption(t *testing.T) {
	near(t, "launch", Adoption(0, 12), 0, 0)
	near(t, "by the stated month", Adoption(12, 12), 0.9, 1e-12)
	near(t, "instant", Adoption(1, 0), 1, 0)
	if early, middle := Adoption(3, 12), Adoption(9, 12)-Adoption(6, 12); early > middle {
		t.Errorf("should start slowly: first quarter %v, third %v", early, middle)
	}
	// Bass's closed form at p = 0.03, q = 0.38: the peak comes at ln(q/p)/(p+q) = 6.19 years,
	// when (q−p)/2q = 46.05% have adopted. Time is rescaled here, so check the share at the peak.
	s := math.Log((1+0.9*bassRatio)/0.1) / 12
	near(t, "share at the peak", Adoption(math.Log(bassRatio)/s, 12), 0.35/0.76, 1e-9)
}

// $200,000 over 30 years at 6%: $1,199.10 a month, a figure in most mortgage tables.
func TestLoan(t *testing.T) {
	near(t, "payment", LoanPayment(200_000, 0.06, 360), 1199.10, 0.005)
	near(t, "interest-free", LoanPayment(1200, 0, 12), 100, 0)
	near(t, "owed at the start", LoanBalance(200_000, 0.06, 360, 0), 200_000, 1e-6)
	// After one payment: 200,000 + 1,000 interest − 1,199.10.
	near(t, "owed after one", LoanBalance(200_000, 0.06, 360, 1), 199_800.90, 0.005)
	near(t, "owed one before the end", LoanBalance(200_000, 0.06, 360, 359), 1199.10/1.005, 0.01)
	near(t, "owed at the end", LoanBalance(200_000, 0.06, 360, 360), 0, 0)
}

func TestDiscount(t *testing.T) {
	near(t, "110 in a year at 10%", 110*Discount(0.10, 12), 100, 1e-9)
}

func TestPoissonQuantile(t *testing.T) {
	// Mean 2: P(0) = 13.5%, P(≤1) = 40.6%, P(≤2) = 67.7%, P(≤3) = 85.7%.
	for z, want := range map[float64]float64{-1.2: 0, -0.5: 1, 0: 2, 1: 3} {
		near(t, "quantile", PoissonQuantile(z, 2), want, 0)
	}
	exact := distuv.Poisson{Lambda: 40}
	for z := -2.5; z <= 2.5; z += 0.25 {
		q := PoissonQuantile(z, 40)
		if u := NormalCDF(z); exact.CDF(q+1) < u || exact.CDF(q-2) > u {
			t.Errorf("z = %v gave %v, far from the exact quantile", z, q)
		}
	}
	previous := 0.0
	for mean := 0.1; mean < 30; mean += 0.1 { // more demand never means fewer sales
		q := PoissonQuantile(0.7, mean)
		if q < previous {
			t.Fatalf("quantile fell from %v to %v at mean %v", previous, q, mean)
		}
		previous = q
	}
}

func TestUpdates(t *testing.T) {
	// Beta(2, 8) has mean 0.2 and variance 16/1100. Add 3 of 10 and it's Beta(5, 15).
	b := UpdateRate(0.2, 16.0/1100, 3, 10)
	near(t, "alpha", b.Alpha, 5, 1e-9)
	near(t, "beta", b.Beta, 15, 1e-9)
	// Gamma(4, 2) has mean 2 and variance 1. Add 11 events in 3 months and it's Gamma(15, 5).
	g := UpdateCount(2, 1, 11, 3)
	near(t, "alpha", g.Alpha, 15, 1e-9)
	near(t, "mean", g.Mean(), 3, 1e-9)
	// Equal precision on both sides lands half-way, with half the variance.
	n := UpdateAmount(10, 4, 20, 4, 4)
	near(t, "mean", n.Mu, 15, 1e-9)
	near(t, "variance", n.Sigma*n.Sigma, 2, 1e-9)
}

func TestBetaQuantile(t *testing.T) {
	near(t, "uniform", BetaQuantile(0.3, 1, 1), 0.3, 1e-9)
}
