package sim

import (
	"math"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim/formulas"
)

// shock is a change in the outside world, for stress tests. The zero value changes nothing.
type shock struct {
	// scale multiplies some numbers before the run is played.
	scale map[string]float64 // "kind.field" or "*.field"

	lessDemand         float64 // share of demand lost throughout
	slump              float64 // share of demand lost from slumpFrom to slumpTo
	slumpFrom, slumpTo float64
	priceCut           float64 // price falls by this share, and nobody buys more because of it
	dearerUnits        float64 // unit costs rise by this share
	opensLate          float64 // months that sales slip while costs run
	paidLate           float64 // months
}

// path is one possible future. Running totals are by calendar cut, the rest by month.
type path struct {
	cash   []float64 // money in minus money out, loans included
	owed   []float64 // what is still owed on loans
	sales  []float64
	profit []float64 // sales minus running costs and interest; before start-up costs, tax and owner's pay
	units  []float64 // per stream: units a month, averaged over the last three

	hours       float64 // the owner's, in total
	busiestWeek float64 // average hours a week in the busiest month
	takeHome    float64 // profit after start-up costs and tax: what the hours earned
	npv         float64

	// Scratch, reused between runs.
	salesTotal, earned, once, work      []float64
	visits, units1, billed, moved, rate []float64
	interest                            []float64
}

func (p *plan) newPath() *path {
	cuts := func() []float64 { return make([]float64, len(p.cal.x)) }
	months := func() []float64 { return make([]float64, p.cal.months) }
	return &path{
		cash: cuts(), owed: cuts(), sales: months(), profit: months(), units: make([]float64, len(p.streams)),
		salesTotal: cuts(), earned: cuts(), once: cuts(), work: cuts(),
		visits: cuts(), units1: cuts(), billed: cuts(), moved: cuts(), rate: cuts(), interest: months(),
	}
}

// climbed is the area under a climb from 0 to 1 that takes `ramp` months and then stays at 1:
// how many full months' worth of demand there has been after t months.
func climbed(t, ramp float64) float64 {
	if t < ramp {
		return t * t / (2 * ramp)
	}
	return t - ramp/2
}

func grown(monthly, t float64) float64 {
	if monthly == 0 {
		return 1
	}
	return math.Exp(t * math.Log1p(monthly))
}

// play works out one future from one set of values. luck holds the normal scores for how many
// customers turn up, by stream and month; nil means exactly as many as expected.
func (p *plan) play(out *path, v []float64, luck func(stream, month int) float64, s shock) {
	get := func(i int) float64 {
		if i == none {
			return 0
		}
		return v[i]
	}
	for _, a := range [][]float64{out.cash, out.owed, out.salesTotal, out.earned, out.once, out.work, out.interest} {
		clear(a)
	}
	for i := range p.streams {
		p.playStream(out, i, get, luck, s)
	}
	if p.feature != nil {
		p.playFeature(out, get)
	}
	p.playCosts(out, get)
	p.playLoans(out, get)

	c := p.cal
	for m := range c.months {
		from, to := c.monthEnd[m], c.monthEnd[m+1]
		out.sales[m] = out.salesTotal[to] - out.salesTotal[from]
		out.profit[m] = out.earned[to] - out.earned[from] - out.interest[m]
	}
	last := len(c.x) - 1
	out.takeHome = -out.once[last]
	for _, profit := range out.profit {
		out.takeHome += profit
	}
	out.takeHome -= p.playTax(out, get)
	p.playHours(out, get)

	if p.feature != nil {
		yearly := get(p.feature.discount)
		out.npv = out.cash[0]
		for i := 1; i < len(c.x); i++ {
			out.npv += (out.cash[i] - out.cash[i-1]) * formulas.Discount(yearly, c.x[i])
		}
	}
}

func (p *plan) playStream(out *path, index int, get func(int) float64, luck func(int, int) float64, s shock) {
	c, st := p.cal, &p.streams[index]
	last := len(c.x) - 1

	// How many people want it in each piece of the calendar, at full interest.
	price, appetite := get(st.price), 1-s.lessDemand
	if st.elasticity != none {
		appetite *= formulas.Demand(price, st.referencePrice, get(st.elasticity))
	}
	starts, ramp, growth := get(st.starts)+s.opensLate, get(st.ramp), get(st.growth)
	level := get(st.volume)
	switch {
	case st.visitors != none:
		level = get(st.visitors)
		appetite = min(appetite*get(st.conversion), 1)
	case st.winRate != none:
		appetite *= get(st.winRate)
	}
	capacity := math.Inf(1)
	if st.capacity != none {
		capacity = get(st.capacity)
	}

	visits, sold := out.visits, out.units1
	visits[0], sold[0] = 0, 0
	for m := range c.months {
		expected := 0.0
		for i := c.monthEnd[m] + 1; i <= c.monthEnd[m+1]; i++ {
			from, to := max(c.x[i-1]-starts, 0), c.x[i]-starts
			seen := 0.0
			if to > 0 {
				seen = level * (climbed(to, ramp) - climbed(from, ramp)) * grown(growth, (from+to)/2)
				if st.season != nil {
					seen *= st.season[c.season[i]]
				}
			}
			visits[i] = visits[i-1] + seen
			buyers := seen * appetite
			if s.slump > 0 && c.x[i] > s.slumpFrom && c.x[i-1] < s.slumpTo {
				buyers *= 1 - s.slump
			}
			out.rate[i] = buyers
			expected += buyers
		}
		turnout := 1.0
		if luck != nil && expected > 0 && st.kind != "audience" {
			turnout = formulas.PoissonQuantile(luck(index, m), expected) / expected
		}
		for i := c.monthEnd[m] + 1; i <= c.monthEnd[m+1]; i++ {
			sold[i] = sold[i-1] + min(out.rate[i]*turnout, capacity*(c.x[i]-c.x[i-1]))
		}
	}

	// What gets billed: the units themselves, every customer again each month, or signed deals.
	billed := sold
	switch {
	case st.churn != none:
		billed = out.billed
		stay, existing := 1-get(st.churn), get(st.existing)
		for i, x := range c.x {
			// Everyone billed a month ago who stayed, plus everyone new.
			if x < 1 {
				billed[i] = sold[i] + stay*existing*x
			} else {
				billed[i] = sold[i] + stay*(existing+c.monthEarlier(billed, i))
			}
		}
	case st.salesCycle != none:
		billed = out.billed
		c.moved(billed, sold, -get(st.salesCycle))
	}

	earns := price * (1 - s.priceCut)
	switch st.kind {
	case "marketplace":
		earns *= get(st.takeRate)
	case "audience":
		earns = get(st.perThousand) / 1000
	}
	costs := get(st.unitCost)
	if st.margin != none {
		// The margin describes the usual price. Charging more doesn't make the unit dearer.
		usual := st.referencePrice
		if st.kind == "contracts" { // each one is different, and its cost goes with its size
			usual = price
		}
		costs = usual * (1 - get(st.margin))
	}
	costs *= 1 + s.dearerUnits
	fee, perVisitor, perUnit := get(st.fee)*earns, get(st.costPerVisitor), get(st.hoursPerUnit)

	for i := range c.x {
		out.salesTotal[i] += billed[i] * earns
		out.earned[i] += billed[i]*(earns-fee-costs) - visits[i]*perVisitor
		out.cash[i] -= billed[i]*fee + visits[i]*perVisitor
		out.work[i] += billed[i]*perUnit + c.x[i]*get(st.hoursPerMonth)
	}
	c.moved(out.moved, billed, -get(st.paidAfter)-s.paidLate)
	for i, n := range out.moved {
		out.cash[i] += n * earns
	}
	if st.stock == none {
		copy(out.moved, billed)
	} else {
		c.moved(out.moved, billed, get(st.stock))
	}
	for i, n := range out.moved {
		out.cash[i] -= n * costs
	}
	out.units[index] = (billed[last] - billed[c.monthEnd[c.months-3]]) / 3
}

func (p *plan) playCosts(out *path, get func(int) float64) {
	x := p.cal.x
	for _, l := range p.costs {
		switch l.kind {
		case "startup":
			month := get(l.month)
			for i := range x {
				if x[i] >= month {
					out.once[i] += get(l.once)
					out.cash[i] -= get(l.once)
				}
			}
		case "sales_share":
			for i := range x {
				cost := out.salesTotal[i] * get(l.share)
				out.earned[i] -= cost
				out.cash[i] -= cost
			}
		default:
			perMonth := get(l.perMonth)
			if l.kind == "staff" {
				perMonth = get(l.people) * get(l.pay) * (1 + get(l.payroll))
			}
			ends := math.Inf(1)
			if l.ends != none {
				ends = get(l.ends)
			}
			for i := range x {
				cost := perMonth * max(min(x[i], ends)-get(l.starts), 0)
				out.earned[i] -= cost
				out.cash[i] -= cost
			}
		}
	}
	if p.ownerPay != none {
		for i := range x {
			out.cash[i] -= get(p.ownerPay) * max(x[i]-get(p.ownerPayFrom), 0)
		}
	}
}

func (p *plan) playLoans(out *path, get func(int) float64) {
	c := p.cal
	for _, l := range p.loans {
		principal, yearly, term := get(l.amount), get(l.interest), int(math.Round(get(l.term)))
		payment := formulas.LoanPayment(principal, yearly, term)
		balance, paid, m := principal, 0.0, 0
		for i := range c.x {
			if m < c.months && i == c.monthEnd[m+1] {
				if m < term {
					out.interest[m] += balance * yearly / 12
					paid += payment
					balance = formulas.LoanBalance(principal, yearly, term, m+1)
				}
				m++
			}
			out.cash[i] += principal - paid
			out.owed[i] += balance
		}
	}
}

// playTax charges a share of each year's profit, once earlier losses are used up. The last,
// unfinished year is settled at the horizon.
func (p *plan) playTax(out *path, get func(int) float64) (total float64) {
	if p.tax == none {
		return 0
	}
	c, rate, losses := p.cal, get(p.tax), 0.0
	for from := 0; from < c.months; from += 12 {
		to := min(from+12, c.months)
		start := c.monthEnd[from]
		taxable := -(out.once[c.monthEnd[to]] - out.once[start])
		if from == 0 {
			taxable -= out.once[0]
		}
		for m := from; m < to; m++ {
			taxable += out.profit[m]
		}
		taxable -= losses
		losses = max(-taxable, 0)
		due := rate * max(taxable, 0)
		for i := c.monthEnd[to]; i < len(c.x); i++ {
			out.cash[i] -= due
		}
		total += due
	}
	return total
}

func (p *plan) playHours(out *path, get func(int) float64) {
	c := p.cal
	out.hours, out.busiestWeek = get(p.setupHours), 0
	for m := range c.months {
		days := 0.0
		for i := c.monthEnd[m] + 1; i <= c.monthEnd[m+1]; i++ {
			days += c.days[i]
		}
		worked := out.work[c.monthEnd[m+1]] - out.work[c.monthEnd[m]] + get(p.otherHours)*days/7
		out.hours += worked
		out.busiestWeek = max(out.busiestWeek, worked*7/days)
	}
}

// playFeature plays the product twice, with and without the feature, and keeps the difference.
func (p *plan) playFeature(out *path, get func(int) float64) {
	sum := func(all []int) (total float64) {
		for _, i := range all {
			total += get(i)
		}
		return total
	}
	c, f := p.cal, p.feature
	cut, extra, signups, saving := min(sum(f.churnCuts), 1), sum(f.extraRevenue), sum(f.signups), sum(f.savings)
	build, adoption, revenue := get(f.build), get(f.adoption), get(f.revenue)
	team := get(f.people) * get(f.personCost)
	churn, joins := get(f.churn), get(f.newUsers)
	staysWithout := math.Log1p(-churn)

	with, without := get(f.users), get(f.users)
	sales, earned := 0.0, 0.0
	for i := 1; i < len(c.x); i++ {
		length := c.x[i] - c.x[i-1]
		live := max(c.x[i]-max(c.x[i-1], build), 0) // how much of this piece comes after launch
		takeUp := formulas.Adoption((c.x[i]+c.x[i-1])/2-build, get(f.months))
		users := adoption * takeUp // share of users on the feature

		nextWithout := without*math.Exp(length*staysWithout) + joins*length
		nextWith := with*math.Exp(length*math.Log1p(-churn*(1-users*cut))) + joins*(1+signups*takeUp)*length
		gain := ((with+nextWith)/2*(revenue+users*extra) - (without+nextWithout)/2*revenue) * length
		with, without = nextWith, nextWithout

		sales += gain
		earned += gain*get(f.margin) + saving*takeUp*length - get(f.upkeep)*live
		out.salesTotal[i] += sales
		out.earned[i] += earned
		out.once[i] += team * min(c.x[i], build)
		out.cash[i] += earned - team*min(c.x[i], build)
	}
}
