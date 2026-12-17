package sim

import (
	"time"
)

// plan is a model made ready to play: names resolved, money in one currency, calendar cut.
// Throughout, an int that stands for a number is its position in params, or none.
type plan struct {
	cal     *calendar
	params  []param
	updates []Update

	streams []stream
	costs   []costLine
	loans   []loan
	feature *featurePlan

	savings, ownerPay, ownerPayFrom, tax int
	available, otherHours, setupHours    int
	hasTime                              bool
}

const none = -1

// stream is one revenue block.
type stream struct {
	id, kind string
	season   []float64
	// Demand is estimated at the most likely price, so that's where the demand curve turns.
	referencePrice float64

	price, perThousand, takeRate               int // what one unit earns
	volume, visitors, conversion, winRate      int // how many units
	starts, ramp, growth, elasticity, capacity int
	churn, existing                            int // subscriptions
	unitCost, margin, fee, costPerVisitor      int // what they cost
	hoursPerUnit, hoursPerMonth                int
	salesCycle, paidAfter, stock               int // when the money moves
}

type costLine struct {
	kind                                                             string
	perMonth, people, pay, payroll, starts, ends, share, once, month int
}

type loan struct{ amount, interest, term int }

type featurePlan struct {
	users, newUsers, churn, revenue, margin                       int
	people, personCost, build, upkeep, adoption, months, discount int
	churnCuts, extraRevenue, signups, savings                     []int
}

// binder turns one block's numbers into params.
type binder struct {
	plan   *plan
	model  Model
	block  Block
	kind   Kind
	opens  time.Time
	toBase float64 // the block's currency into the model's
}

func (b binder) bind(name string) int {
	v, ok := b.block.value(name)
	if !ok {
		return none
	}
	return b.add(name, v.Range, v.Fit)
}

func (b binder) bindOr(name string, fallback Range) int {
	if i := b.bind(name); i != none {
		return i
	}
	return b.add(name, fallback, "")
}

func (b binder) add(name string, r Range, fit string) int {
	f, _ := b.kind.Field(name)
	toBase := 1.0
	if f.Money {
		toBase = b.toBase
		f.Max *= toBase
	}
	q := param{
		target: b.block.ID + "." + name, kind: b.kind.Name, field: f, group: f.group,
		base: Range{r.Low * toBase, r.Likely * toBase, r.High * toBase}, fit: fit,
	}
	q.setRange(q.base, fit)
	seen := func(e Evidence) float64 { return exposure(b.block, b.opens, e) }
	if u, changed := q.learn(b.model.Evidence, seen, toBase); changed {
		b.plan.updates = append(b.plan.updates, u)
	}
	b.plan.params = append(b.plan.params, q)
	return len(b.plan.params) - 1
}

// newPlan expects a model that has passed Validate.
func newPlan(m Model) *plan {
	opens, _ := time.Parse(time.DateOnly, m.Start)
	p := &plan{
		cal: newCalendar(opens, m.Months), savings: none, ownerPay: none, ownerPayFrom: none, tax: none,
		available: none, otherHours: none, setupHours: none,
	}
	if m.IsFeature() {
		p.feature = &featurePlan{}
	}
	for _, block := range m.Blocks {
		kind, _ := KindNamed(block.Kind)
		b := binder{p, m, block, kind, opens, 1}
		if block.Currency != "" && block.Currency != m.Currency {
			b.toBase = m.Rates[block.Currency]
		}
		p.add(b)
	}
	return p
}

func (p *plan) add(b binder) {
	switch b.kind.Name {
	case "fixed", "marketing", "staff", "sales_share", "startup":
		p.costs = append(p.costs, costLine{
			kind: b.kind.Name, perMonth: b.bind("per_month"), people: b.bind("people"), pay: b.bind("monthly_pay"),
			payroll: b.bind("payroll_rate"), starts: b.bind("starts_month"), ends: b.bind("ends_month"),
			share: b.bind("share_of_sales"), once: b.bind("amount"), month: b.bind("month"),
		})
	case "savings":
		p.savings = b.bind("amount")
	case "loan":
		p.loans = append(p.loans, loan{b.bind("amount"), b.bind("yearly_interest"), b.bind("term_months")})
	case "owner_pay":
		p.ownerPay, p.ownerPayFrom = b.bind("per_month"), b.bind("starts_month")
	case "tax":
		p.tax = b.bind("rate")
	case "time":
		p.hasTime = true
		p.available, p.otherHours, p.setupHours = b.bind("available_per_week"), b.bind("other_per_week"), b.bind("setup_hours")
	case "baseline":
		f := p.feature
		f.users, f.newUsers, f.churn = b.bind("users"), b.bind("new_users_per_month"), b.bind("monthly_churn")
		f.revenue, f.margin = b.bind("revenue_per_user"), b.bind("gross_margin")
	case "feature":
		f := p.feature
		f.people, f.personCost, f.build = b.bind("people"), b.bind("monthly_cost_per_person"), b.bind("build_months")
		f.upkeep, f.adoption, f.months = b.bind("run_cost_per_month"), b.bind("adoption"), b.bind("adoption_months")
		f.discount = b.bindOr("yearly_discount_rate", Range{0.1, 0.1, 0.1})
	case "fewer_cancellations":
		p.feature.churnCuts = append(p.feature.churnCuts, b.bind("churn_cut"))
	case "extra_revenue":
		p.feature.extraRevenue = append(p.feature.extraRevenue, b.bind("per_user_per_month"))
	case "more_signups":
		p.feature.signups = append(p.feature.signups, b.bind("increase"))
	case "cost_saving":
		p.feature.savings = append(p.feature.savings, b.bind("saved_per_month"))
	default:
		p.streams = append(p.streams, newStream(b))
	}
}

func newStream(b binder) stream {
	s := stream{
		id: b.block.ID, kind: b.kind.Name, season: b.block.Season,
		price: b.bind("price"), perThousand: b.bind("revenue_per_1000_views"), takeRate: b.bind("take_rate"),
		volume: b.bind(volumeField[b.kind.Name]), visitors: b.bind("visitors_per_month"),
		conversion: b.bind("conversion"), winRate: b.bind("win_rate"),
		starts: b.bind("starts_month"), ramp: b.bind("ramp_months"), growth: b.bind("monthly_growth"),
		elasticity: none, capacity: b.bind("capacity_per_month"),
		churn: b.bind("monthly_churn"), existing: b.bind("starting_customers"),
		unitCost: b.bind("unit_cost"), margin: b.bind("gross_margin"), fee: b.bind("fee_rate"),
		costPerVisitor: b.bind("cost_per_visitor"), hoursPerUnit: b.bind("hours_per_unit"), hoursPerMonth: b.bind("hours_per_month"),
		salesCycle: b.bind("sales_cycle_months"), paidAfter: b.bind("paid_after_months"), stock: b.bind("stock_months"),
	}
	switch b.kind.Name {
	case "marketplace":
		s.price = b.bind("order_value")
	case "contracts":
		s.price = b.bind("contract_value")
	case "audience":
	default:
		s.elasticity = b.bindOr("price_elasticity", defaultElasticity)
	}
	if s.price != none {
		s.referencePrice = b.plan.params[s.price].base.Likely
	}
	return s
}

// find returns the position of the number at an address, or none.
func (p *plan) find(target string) int {
	for i := range p.params {
		if p.params[i].target == target {
			return i
		}
	}
	return none
}

// exposure is how many normal, fully established months a count was made over. Twelve bookings in
// the first week of a three-month climb say much more than twelve in a normal week.
func exposure(b Block, opens time.Time, e Evidence) float64 {
	if e.From == "" {
		return e.Months
	}
	from, _ := time.Parse(time.DateOnly, e.From)
	to, _ := time.Parse(time.DateOnly, e.To)
	likely := func(name string) float64 {
		v, _ := b.value(name)
		return v.Likely
	}
	starts, climb, rise := likely("starts_month"), likely("ramp_months"), likely("monthly_growth")
	const daysPerMonth = 365.25 / 12
	total := 0.0
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		day := 1 / daysPerMonth
		if b.Season != nil {
			day *= b.Season[d.Month()-1]
		}
		if t := float64(daysBetween(opens, d)) / daysPerMonth; !d.Before(opens) {
			t = max(t-starts, 0)
			day *= (climbed(t+1/daysPerMonth, climb) - climbed(t, climb)) * daysPerMonth * grown(rise, t)
		}
		total += day
	}
	// A closed season still passes; avoid dividing by nothing.
	return max(total, 1/daysPerMonth/10)
}
