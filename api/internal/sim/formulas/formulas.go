// Package formulas holds the published formulas the engine is built on, one function each, with
// its source. Nothing here knows about businesses, blocks or simulations.
package formulas

import (
	"math"

	"gonum.org/v1/gonum/mathext"
	"gonum.org/v1/gonum/stat/distuv"
)

// PERT returns the Beta shape for a low / most likely / high estimate: a smooth curve over
// [low, high] that leans toward the most likely value. Its mean is (low + 4×likely + high) / 6.
//
// Source: Malcolm, Roseboom, Clark & Fazar (1959), "Application of a Technique for Research and
// Development Program Evaluation", Operations Research 7(5).
func PERT(low, likely, high float64) (alpha, beta float64) {
	width := high - low
	return 1 + 4*(likely-low)/width, 1 + 4*(high-likely)/width
}

// Demand is the constant-elasticity demand curve: how much the quantity sold is multiplied by
// when the price moves from reference to price. Elasticity is zero or negative.
//
// Source: Varian, Intermediate Microeconomics, chapter on market demand.
func Demand(price, reference, elasticity float64) float64 {
	if price == reference || elasticity == 0 || reference <= 0 || price <= 0 {
		return 1
	}
	return math.Pow(price/reference, elasticity)
}

// Imitation over innovation: q/p with the average p = 0.03 and q = 0.38 that Sultan, Farley &
// Lehmann (1990) found across 213 diffusion studies, "A Meta-Analysis of Applications of
// Diffusion Models", Journal of Marketing Research 27(1).
const bassRatio = 0.38 / 0.03

// Adoption is the Bass curve: the share of eventual users who have adopted after t months, when
// 90% of them have adopted after `months`. A few start on their own, the rest follow others, so it
// is slow, then fast, then slow.
//
// Source: Bass (1969), "A New Product Growth for Model Consumer Durables", Management Science 15(5).
func Adoption(t, months float64) float64 {
	switch {
	case t <= 0:
		return 0
	case months <= 0:
		return 1
	}
	// F(t) = (1 − e^(−st)) / (1 + (q/p)·e^(−st)) with s = p + q, solved for the s that makes
	// F(months) = 0.9.
	s := math.Log((1+0.9*bassRatio)/(1-0.9)) / months
	e := math.Exp(-s * t)
	return (1 - e) / (1 + bassRatio*e)
}

// LoanPayment is the level monthly payment that clears a loan.
//
// Source: the annuity formula; Brealey, Myers & Allen, Principles of Corporate Finance, ch. 2.
func LoanPayment(principal, yearlyRate float64, months int) float64 {
	if months <= 0 {
		return 0
	}
	r := yearlyRate / 12
	if r == 0 {
		return principal / float64(months)
	}
	return principal * r / (1 - math.Pow(1+r, -float64(months)))
}

// LoanBalance is what is still owed after `paid` monthly payments.
func LoanBalance(principal, yearlyRate float64, months, paid int) float64 {
	if paid >= months {
		return 0
	}
	r := yearlyRate / 12
	if r == 0 {
		return principal * (1 - float64(paid)/float64(months))
	}
	growth := math.Pow(1+r, float64(paid))
	return principal*growth - LoanPayment(principal, yearlyRate, months)*(growth-1)/r
}

// Discount is what one unit of money received after `months` is worth today.
//
// Source: net present value; Brealey, Myers & Allen, Principles of Corporate Finance, ch. 2.
func Discount(yearlyRate, months float64) float64 {
	return math.Pow(1+yearlyRate, -months/12)
}

// PoissonQuantile is the count that a Poisson variable with this mean stays at or below with
// probability Φ(z). Small means are counted up exactly; from 15 on, the Cornish–Fisher expansion
// is within about one.
//
// Source: Glasserman, Monte Carlo Methods in Financial Engineering, 2.2.1 and 3.2.
func PoissonQuantile(z, mean float64) float64 {
	if mean <= 0 {
		return 0
	}
	if mean >= 15 {
		return math.Max(0, math.Round(mean+z*math.Sqrt(mean)+(z*z-1)/6))
	}
	u := 0.5 * math.Erfc(-z/math.Sqrt2)
	p := math.Exp(-mean)
	total, k := p, 0.0
	for u > total && k < 100 {
		k++
		p *= mean / k
		total += p
	}
	return k
}

// NormalQuantile is the z with Φ(z) = p.
func NormalQuantile(p float64) float64 { return -math.Sqrt2 * math.Erfcinv(2*p) }

// NormalCDF is Φ(z).
func NormalCDF(z float64) float64 { return 0.5 * math.Erfc(-z/math.Sqrt2) }

// The updates below are conjugate: prior and evidence combine exactly, with no simulation. Each
// takes the prior as a mean and variance. Source: Gelman et al., Bayesian Data Analysis, ch. 2.

// UpdateRate combines a prior share with successes out of trials (Beta–Binomial).
func UpdateRate(mean, variance, successes, trials float64) distuv.Beta {
	strength := math.Max(mean*(1-mean)/variance-1, 1e-6)
	return distuv.Beta{
		Alpha: math.Max(mean*strength+successes, 1e-6),
		Beta:  math.Max((1-mean)*strength+trials-successes, 1e-6),
	}
}

// UpdateCount combines a prior monthly rate with a count seen over some months (Gamma–Poisson).
func UpdateCount(mean, variance, count, months float64) distuv.Gamma {
	return distuv.Gamma{Alpha: mean*mean/variance + count, Beta: mean/variance + months}
}

// UpdateAmount combines a prior amount with the average of n observed amounts whose standard
// deviation is sd (Normal–Normal).
func UpdateAmount(mean, variance, observed, sd, n float64) distuv.Normal {
	data := n / (sd * sd)
	precision := 1/variance + data
	return distuv.Normal{Mu: (mean/variance + observed*data) / precision, Sigma: math.Sqrt(1 / precision)}
}

// BetaQuantile is the value a Beta(alpha, beta) variable stays below with probability p.
func BetaQuantile(p, alpha, beta float64) float64 { return mathext.InvRegIncBeta(alpha, beta, p) }
