package sim

import (
	"math"
	"slices"

	"github.com/sammyh3ndrix/hendrix/api/internal/repayment"
)

// Band holds the 10th, 50th and 90th percentile of something. Amounts are in cents: hundredths of
// the currency, whatever the currency.
type Band struct {
	P10 int64 `json:"p10"`
	P50 int64 `json:"p50"`
	P90 int64 `json:"p90"`
}

// Spread is a Band for things that aren't money.
type Spread struct {
	P10 float64 `json:"p10"`
	P50 float64 `json:"p50"`
	P90 float64 `json:"p90"`
}

// Result is what the canvas draws and what Claude is allowed to quote.
type Result struct {
	Months int `json:"months"`
	Runs   int `json:"runs"`

	Summary
	// Cash is the running total after each month; index 0 is opening day.
	Cash []Band `json:"cash"`
	// CashWeeks is the same after each whole week.
	CashWeeks []Band `json:"cash_weeks"`
	// Sales and Profit are by month. Profit is before start-up costs, tax and the owner's pay. For
	// a feature, both are what it adds.
	Sales  []Band `json:"sales"`
	Profit []Band `json:"profit"`
	// PaidBackBy is the share of runs that have paid back by the end of each month.
	PaidBackBy []float64 `json:"paid_back_by"`

	RanOut *RanOut `json:"ran_out,omitempty"` // with a savings block
	Time   *Hours  `json:"time,omitempty"`    // with a time block
	NPV    *Band   `json:"npv,omitempty"`     // with a feature

	Streams []StreamResult `json:"streams"`
	Drivers []Driver       `json:"drivers"`
	Updates []Update       `json:"updates,omitempty"`

	Similar *repayment.Risk `json:"similar,omitempty"` // when the model has Similar
}

// Summary is the short version of a result, used to compare plans.
type Summary struct {
	// PaybackOdds is the share of runs that have earned back all the money put in, and stayed
	// there until the end.
	PaybackOdds float64 `json:"payback_odds"`
	// PaybackMonth is the first month by which at least half the runs have paid back, or nil.
	PaybackMonth *int `json:"payback_month"`
	// CashNeeded is how deep the hole gets: in a typical run, and in a bad one (1 in 10 is worse).
	CashNeededTypical int64 `json:"cash_needed_typical"`
	CashNeededBadCase int64 `json:"cash_needed_bad_case"`
	CashEnd           Band  `json:"cash_end"`
}

// RanOut says how often the owner's savings weren't enough.
type RanOut struct {
	Odds float64 `json:"odds"`
	// Month is the typical month it happens, in the runs where it does.
	Month *int `json:"month"`
}

// Hours is the owner's time.
type Hours struct {
	PerWeek     Spread `json:"per_week"`
	BusiestWeek Spread `json:"busiest_week"` // average week of the busiest month
	// HourlyPay is profit after start-up costs and tax, divided by every hour worked.
	HourlyPay *Band `json:"hourly_pay"`
	// OverOdds is the share of runs whose busiest month needs more hours than there are.
	OverOdds *float64 `json:"over_odds,omitempty"`
}

// StreamResult is how much one revenue block sells per month by the end.
type StreamResult struct {
	ID    string `json:"id"`
	Units Spread `json:"units"`
}

// Driver says how much one number matters: where the cash ends up when it alone is low or high
// (its 10th or 90th percentile) and everything else is typical.
type Driver struct {
	Target   string  `json:"target"`
	Low      float64 `json:"low"`
	High     float64 `json:"high"`
	CashLow  int64   `json:"cash_low"`
	CashHigh int64   `json:"cash_high"`
}

const maxDrivers = 8

// Simulations hold up to about 60 MB each, and the server is small, so only two run at once.
var slots = make(chan struct{}, 2)

// Run plays out the model Runs times and summarises the spread.
func Run(m Model, seed uint64) (Result, error) {
	if err := m.Validate(); err != nil {
		return Result{}, err
	}
	var similar *repayment.Risk
	if m.Similar != nil {
		risk, err := repayment.Estimate(*m.Similar)
		if err != nil {
			return Result{}, err
		}
		similar = &risk
	}
	slots <- struct{}{}
	defer func() { <-slots }()
	p := newPlan(m)
	res := p.run(p.draw(seed, Runs), true)
	res.Similar = similar
	return res, nil
}

// each plays every run and hands it to visit. The path is reused, so visit must copy what it keeps.
func (p *plan) each(d *draws, lucky bool, s shock, change func(v []float64), visit func(run int, out *path)) {
	out, v := p.newPath(), make([]float64, len(p.params))
	for r := range d.runs {
		p.values(v, d, r)
		p.apply(v, s)
		if change != nil {
			change(v)
		}
		var luck func(int, int) float64
		if lucky {
			luck = func(stream, month int) float64 { return float64(d.luck[stream][r*p.cal.months+month]) }
		}
		p.play(out, v, luck, s)
		visit(r, out)
	}
}

// apply scales the numbers a shock touches.
func (p *plan) apply(v []float64, s shock) {
	if s.scale == nil {
		return
	}
	for i := range p.params {
		if by, ok := s.scale[p.params[i].kind+"."+p.params[i].field.Name]; ok {
			v[i] = min(v[i]*by, p.params[i].field.Max)
		}
	}
}

// tally collects what a Summary needs.
type tally struct {
	end, needed []int64
	paidBackIn  []int // runs that paid back in each month
}

func newTally(p *plan, runs int) *tally {
	return &tally{make([]int64, runs), make([]int64, runs), make([]int, p.cal.months+1)}
}

func (t *tally) add(p *plan, run int, out *path) {
	t.end[run] = cents(out.cash[len(out.cash)-1])
	t.needed[run] = cents(deepest(out))
	if m := paidBack(p, out); m > 0 {
		t.paidBackIn[m]++
	}
}

func (t *tally) summary() Summary {
	runs := len(t.end)
	s := Summary{CashEnd: band(t.end)}
	slices.Sort(t.needed)
	s.CashNeededTypical, s.CashNeededBadCase = percentile(t.needed, 0.5), percentile(t.needed, 0.9)
	total := 0
	for m, n := range t.paidBackIn {
		total += n
		if s.PaybackMonth == nil && total*2 >= runs {
			s.PaybackMonth = &m
		}
	}
	s.PaybackOdds = float64(total) / float64(runs)
	return s
}

// deepest is the most of the owner's own money that is ever in the business.
func deepest(out *path) float64 {
	low := 0.0
	for _, c := range out.cash {
		low = min(low, c)
	}
	return -low
}

// paidBack is the first month from which everything put in, and everything borrowed, stays
// covered. 0 means never.
func paidBack(p *plan, out *path) int {
	month := 0
	for m := p.cal.months; m > 0; m-- {
		i := p.cal.monthEnd[m]
		if cents(out.cash[i]-out.owed[i]) < 0 {
			break
		}
		month = m
	}
	return month
}

func (p *plan) run(d *draws, lucky bool) Result {
	c := p.cal
	table := func(rows int) [][]int64 {
		t := make([][]int64, rows)
		for i := range t {
			t[i] = make([]int64, d.runs)
		}
		return t
	}
	cash, weeks := table(c.months+1), table(len(c.weekEnd))
	sales, profit := table(c.months), table(c.months)
	units := make([][]float64, len(p.streams))
	for i := range units {
		units[i] = make([]float64, d.runs)
	}
	perWeek, busiest, npv := make([]float64, d.runs), make([]float64, d.runs), make([]int64, d.runs)
	var hourly []int64
	var ranOutIn []int64
	over, totalWeeks := 0, 0.0
	for _, days := range c.days {
		totalWeeks += days / 7
	}

	t := newTally(p, d.runs)
	v := make([]float64, len(p.params))
	p.each(d, lucky, shock{}, nil, func(r int, out *path) {
		t.add(p, r, out)
		for m, i := range c.monthEnd {
			cash[m][r] = cents(out.cash[i])
		}
		for w, i := range c.weekEnd {
			weeks[w][r] = cents(out.cash[i])
		}
		for m := range c.months {
			sales[m][r], profit[m][r] = cents(out.sales[m]), cents(out.profit[m])
		}
		for s := range units {
			units[s][r] = out.units[s]
		}
		npv[r] = cents(out.npv)
		if p.hasTime || p.savings != none {
			p.values(v, d, r)
		}
		if p.hasTime {
			perWeek[r], busiest[r] = out.hours/totalWeeks, out.busiestWeek
			if p.available != none && out.busiestWeek > v[p.available] {
				over++
			}
			if out.hours > 0 {
				hourly = append(hourly, cents(out.takeHome/out.hours))
			}
		}
		if p.savings != none {
			for i, money := range out.cash {
				if money < -v[p.savings] {
					ranOutIn = append(ranOutIn, int64(math.Ceil(c.x[i])))
					break
				}
			}
		}
	})

	res := Result{
		Months: c.months, Runs: d.runs, Summary: t.summary(), Updates: p.updates, Drivers: p.drivers(),
		Cash: bands(cash), CashWeeks: bands(weeks), Sales: bands(sales), Profit: bands(profit),
		PaidBackBy: make([]float64, c.months), Streams: []StreamResult{},
	}
	total := 0
	for m := range c.months {
		total += t.paidBackIn[m+1]
		res.PaidBackBy[m] = float64(total) / float64(d.runs)
	}
	for i, st := range p.streams {
		res.Streams = append(res.Streams, StreamResult{st.id, spread(units[i])})
	}
	if p.savings != none {
		res.RanOut = &RanOut{Odds: float64(len(ranOutIn)) / float64(d.runs)}
		if len(ranOutIn) > 0 {
			slices.Sort(ranOutIn)
			month := int(percentile(ranOutIn, 0.5))
			res.RanOut.Month = &month
		}
	}
	if p.hasTime {
		res.Time = &Hours{PerWeek: spread(perWeek), BusiestWeek: spread(busiest)}
		if len(hourly) > 0 {
			b := band(hourly)
			res.Time.HourlyPay = &b
		}
		if p.available != none {
			odds := float64(over) / float64(d.runs)
			res.Time.OverOdds = &odds
		}
	}
	if p.feature != nil {
		b := band(npv)
		res.NPV = &b
	}
	return res
}

// drivers ranks the numbers by how far each one alone moves the cash at the end.
func (p *plan) drivers() []Driver {
	out, v := p.newPath(), make([]float64, len(p.params))
	endAt := func(i int, z float64) int64 {
		for j := range p.params {
			v[j] = p.params[j].at(0)
		}
		v[i] = p.params[i].at(z)
		p.play(out, v, nil, shock{})
		return cents(out.cash[len(out.cash)-1])
	}
	all := []Driver{}
	for i := range p.params {
		q := &p.params[i]
		if len(q.table) == 1 {
			continue
		}
		d := Driver{q.target, q.at(-zTenth), q.at(zTenth), endAt(i, -zTenth), endAt(i, zTenth)}
		if d.CashLow != d.CashHigh {
			all = append(all, d)
		}
	}
	slices.SortStableFunc(all, func(a, b Driver) int {
		return int(max(min(swing(b)-swing(a), 1), -1))
	})
	return all[:min(len(all), maxDrivers)]
}

func swing(d Driver) int64 {
	if d.CashHigh > d.CashLow {
		return d.CashHigh - d.CashLow
	}
	return d.CashLow - d.CashHigh
}

// cents rounds a running total once, at the end, so rounding never builds up. Absurd plans are
// capped at the largest whole number a browser can hold.
func cents(amount float64) int64 {
	const most = 1 << 53
	return int64(min(max(math.Round(amount*100), -most), most))
}

func bands(table [][]int64) []Band {
	out := make([]Band, len(table))
	for i, row := range table {
		out[i] = band(row)
	}
	return out
}

// band sorts values in place.
func band(values []int64) Band {
	slices.Sort(values)
	return Band{percentile(values, 0.1), percentile(values, 0.5), percentile(values, 0.9)}
}

func spread(values []float64) Spread {
	slices.Sort(values)
	return Spread{percentile(values, 0.1), percentile(values, 0.5), percentile(values, 0.9)}
}

// percentile uses the nearest-rank method on sorted values.
func percentile[T int64 | float64](sorted []T, p float64) T {
	i := int(math.Ceil(p*float64(len(sorted)))) - 1
	return sorted[max(i, 0)]
}
