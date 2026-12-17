package sim

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"time"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim/formulas"
)

// Where a range is cut for the odds it's described by: 1 in 10 is lower, 1 in 10 is higher.
const zTenth = 1.2815515655446004

// How strongly numbers in the same group move together, as a correlation between their normal
// scores. These are judgement calls, not measurements. A founder who misjudges demand tends to
// misjudge it everywhere, and the same goes for costs to a lesser degree. Treating them as
// independent would let the errors cancel out and make results look surer than they are.
var together = map[group]float64{demandGroup: 0.5, spendingGroup: 0.3}

// defaultElasticity applies when a price is uncertain and no elasticity is given. Two large
// reviews average −1.76 (Tellis 1988) and −2.62 (Bijmolt, van Heerde & Pieters 2005). The upper
// end allows for services and niche products, which those reviews barely cover.
var defaultElasticity = Range{-2.62, -1.76, -0.5}

// param is one uncertain number, ready to be drawn.
type param struct {
	target string // "block.name"
	kind   string
	field  Field
	base   Range // in the model's currency, before evidence
	fit    string
	group  group
	// table holds the value at evenly spaced normal scores, so drawing is a lookup.
	table []float64
}

const (
	tableReach = 4.0
	tableSize  = 257
)

// at returns the value whose rank matches the normal score z.
func (p *param) at(z float64) float64 {
	if len(p.table) == 1 {
		return p.table[0]
	}
	pos := (min(max(z, -tableReach), tableReach) + tableReach) * (tableSize - 1) / (2 * tableReach)
	i := min(int(pos), tableSize-2)
	w := pos - float64(i)
	return p.table[i]*(1-w) + p.table[i+1]*w
}

// build fills the table from any distribution, kept inside the field's limits.
func (p *param) build(quantile func(prob float64) float64) {
	p.table = make([]float64, tableSize)
	for i := range p.table {
		z := -tableReach + 2*tableReach*float64(i)/(tableSize-1)
		p.table[i] = min(max(quantile(formulas.NormalCDF(z)), p.field.Min), p.field.Max)
	}
}

func (p *param) setRange(r Range, fit string) {
	switch {
	case r.High == r.Low:
		p.table = []float64{r.Low}
	case fit == Tenths:
		// A split normal through the three points, on the log-odds scale for shares so it stays
		// between 0 and 1.
		to, from := func(x float64) float64 { return x }, func(x float64) float64 { return x }
		if p.field.Min == 0 && p.field.Max == 1 {
			to = func(x float64) float64 { x = min(max(x, 1e-6), 1-1e-6); return math.Log(x / (1 - x)) }
			from = func(x float64) float64 { return 1 / (1 + math.Exp(-x)) }
		}
		centre := to(r.Likely)
		below, above := (centre-to(r.Low))/zTenth, (to(r.High)-centre)/zTenth
		p.build(func(prob float64) float64 {
			z := formulas.NormalQuantile(prob)
			if z < 0 {
				return from(centre + z*below)
			}
			return from(centre + z*above)
		})
	default:
		a, b := formulas.PERT(r.Low, r.Likely, r.High)
		p.build(func(prob float64) float64 { return r.Low + (r.High-r.Low)*formulas.BetaQuantile(prob, a, b) })
	}
}

// moments gives the mean and variance of what's drawn, before evidence.
func (p *param) moments() (mean, variance float64) {
	r := p.base
	if p.fit == Tenths {
		sd := (r.High - r.Low) / (2 * zTenth)
		return r.Likely, sd * sd
	}
	mean = (r.Low + 4*r.Likely + r.High) / 6
	return mean, (mean - r.Low) * (r.High - mean) / 7
}

// Quantiles returns the 10th, 50th and 90th percentile that the engine draws from a range.
func (r Range) Quantiles() (low, typical, high float64) {
	p := param{field: Field{Min: math.Inf(-1), Max: math.Inf(1)}}
	p.setRange(r, "")
	return p.at(-zTenth), p.at(0), p.at(zTenth)
}

// Evidence is something that really happened, about one number in the model. Which fields it needs
// depends on the number:
//
//	a share (conversion, win_rate):     Count out of Trials
//	a volume (jobs_per_month):          Count over Months, or between From and To
//	an amount (price, hours_per_unit):  Average of Count observations, and their SD if known
type Evidence struct {
	Target  string  `json:"target"`
	Source  string  `json:"source"`
	Count   float64 `json:"count"`
	Trials  float64 `json:"trials,omitempty"`
	Months  float64 `json:"months,omitempty"`
	From    string  `json:"from,omitempty"` // first day, YYYY-MM-DD
	To      string  `json:"to,omitempty"`   // last day, included
	Average float64 `json:"average,omitempty"`
	SD      float64 `json:"sd,omitempty"`
	Note    string  `json:"note,omitempty"`
}

// EvidenceWeight is how much one observation counts, by where it comes from. What people pay is
// the real thing; what they say they'd do is a much weaker sign. Scaling the observations like
// this is a power prior (Ibrahim & Chen 2000). The weights themselves are judgement calls.
var EvidenceWeight = map[string]float64{"sales": 1, "website": 0.5, "interviews": 0.25, "poll": 0.1}

// maxCount is the most a count over time can weigh. Counting 5,000 visitors says a lot about that
// week and much less about other months, so a volume is never known to better than about ±10%.
const maxCount = 100

func (e Evidence) validate(m Model) error {
	f, v, ok := m.Find(e.Target)
	if !ok {
		return fmt.Errorf("%q isn't a number in this model", e.Target)
	}
	if f.learns == never {
		return fmt.Errorf("%s can't be updated from evidence; change its range instead", e.Target)
	}
	if v.Low == v.High {
		return fmt.Errorf("%s is fixed; give it a range before adding evidence", e.Target)
	}
	if _, ok := EvidenceWeight[e.Source]; !ok {
		return fmt.Errorf("source must be sales, website, interviews or poll, got %q", e.Source)
	}
	if !(e.Count >= 0 && e.Count <= 1e9) {
		return fmt.Errorf("count must be 0 or more, got %g", e.Count)
	}
	switch f.learns {
	case byRate:
		if !(e.Trials > 0 && e.Count <= e.Trials && e.Trials <= 1e9) {
			return fmt.Errorf("%s needs a count out of trials, got %g out of %g", e.Target, e.Count, e.Trials)
		}
	case byCount:
		if e.From != "" || e.To != "" {
			from, err1 := time.Parse(time.DateOnly, e.From)
			to, err2 := time.Parse(time.DateOnly, e.To)
			if err1 != nil || err2 != nil || to.Before(from) || daysBetween(from, to) > 3660 {
				return fmt.Errorf("from and to must be dates in order, got %q and %q", e.From, e.To)
			}
		} else if !(e.Months > 0 && e.Months <= 120) {
			return fmt.Errorf("%s needs how long it was counted for: months, or from and to", e.Target)
		}
	case byAverage:
		if !(e.Count >= 1 && e.Average >= 0 && e.Average <= f.Max && e.SD >= 0 && e.SD <= maxAmount) {
			return fmt.Errorf("%s needs an average and how many observations it's of", e.Target)
		}
	}
	return nil
}

// Update shows what evidence did to one number: the range it had and the range it has now, each
// from the 10th to the 90th percentile with the median as the likely value.
type Update struct {
	Target string `json:"target"`
	Before Range  `json:"before"`
	After  Range  `json:"after"`
}

// learn narrows the parameter with everything observed about it. The prior is the low / likely /
// high range, reduced to its mean and variance.
func (p *param) learn(all []Evidence, exposure func(Evidence) float64, toModel float64) (Update, bool) {
	mean, variance := p.moments()

	var count, size, months, sum, sumWeight float64
	for _, e := range all {
		if e.Target != p.target {
			continue
		}
		w := EvidenceWeight[e.Source]
		switch p.field.learns {
		case byRate:
			count += w * e.Count
			size += w * e.Trials
		case byCount:
			w = min(w, maxCount/max(e.Count, 1))
			count += w * e.Count
			months += w * exposure(e)
		case byAverage:
			sd := e.SD * toModel
			if sd == 0 { // unknown: assume observations vary as much as the estimate did
				sd = math.Sqrt(variance)
			}
			precision := w * e.Count / (sd * sd)
			sum += precision * e.Average * toModel
			sumWeight += precision
		}
	}

	before := Range{p.at(-zTenth), p.at(0), p.at(zTenth)}
	switch {
	case size > 0:
		d := formulas.UpdateRate(mean, variance, count, size)
		p.build(func(prob float64) float64 { return formulas.BetaQuantile(prob, d.Alpha, d.Beta) })
	case months > 0:
		p.build(formulas.UpdateCount(mean, variance, count, months).Quantile)
	case sumWeight > 0:
		p.build(formulas.UpdateAmount(mean, variance, sum/sumWeight, math.Sqrt(1/sumWeight), 1).Quantile)
	default:
		return Update{}, false
	}
	return Update{p.target, before, Range{p.at(-zTenth), p.at(0), p.at(zTenth)}}, true
}

// draws holds everything random about a simulation. Each number has its own generator, seeded by
// its address, so adding a block or changing a range never reshuffles the luck of the others, and
// two versions of a plan can be compared draw by draw (common random numbers).
type draws struct {
	runs int
	// score[param][run] is a normal score, turned into a value by param.at.
	score [][]float32
	// luck[stream][run*months+month] is a normal score for how many customers really turn up.
	luck [][]float32
}

func source(seed uint64, name string) *rand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	return rand.New(rand.NewPCG(seed, h.Sum64())) // #nosec G404 -- simulation, not security
}

func (p *plan) draw(seed uint64, runs int) *draws {
	d := &draws{runs: runs}
	shared := map[group][]float64{}
	for g := range together {
		src := source(seed, fmt.Sprintf("group %d", g))
		shared[g] = make([]float64, runs)
		for r := range runs {
			shared[g][r] = src.NormFloat64()
		}
	}
	for i := range p.params {
		q := &p.params[i]
		scores := make([]float32, runs)
		if len(q.table) > 1 {
			// A one-factor Gaussian copula: part shared with the group, part its own.
			both, own := math.Sqrt(together[q.group]), math.Sqrt(1-together[q.group])
			src, common := source(seed, q.target), shared[q.group]
			for r := range scores {
				z := own * src.NormFloat64()
				if common != nil {
					z += both * common[r]
				}
				scores[r] = float32(z)
			}
		}
		d.score = append(d.score, scores)
	}
	for i := range p.streams {
		src := source(seed, "luck "+p.streams[i].id)
		luck := make([]float32, runs*p.cal.months)
		for r := range luck {
			luck[r] = float32(src.NormFloat64())
		}
		d.luck = append(d.luck, luck)
	}
	return d
}

// values fills v with the parameters of one run.
func (p *plan) values(v []float64, d *draws, run int) {
	for i := range p.params {
		v[i] = p.params[i].at(float64(d.score[i][run]))
	}
}

// Drawn gives the 10th, 50th and 90th percentile the engine draws for one number of a model,
// after any evidence, in the model's currency.
func Drawn(m Model, target string) (low, typical, high float64, err error) {
	if err := m.Validate(); err != nil {
		return 0, 0, 0, err
	}
	p := newPlan(m)
	i := p.find(target)
	if i == none {
		return 0, 0, 0, fmt.Errorf("%q isn't a number in this model", target)
	}
	q := &p.params[i]
	return q.at(-zTenth), q.at(0), q.at(zTenth), nil
}
