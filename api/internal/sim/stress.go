package sim

// Stress is a plan replayed with one thing going wrong. Every draw is the same as in the normal
// run, so the whole difference comes from the shock.
type Stress struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Summary
}

// StressReport compares the plan with every shock that applies to it.
type StressReport struct {
	Normal Summary  `json:"normal"`
	Shocks []Stress `json:"shocks"`
}

type stressTest struct {
	name, label string
	shock       shock
	applies     func(p *plan) bool
}

func sells(p *plan) bool { return len(p.streams) > 0 }

func uses(targets ...string) func(*plan) bool {
	return func(p *plan) bool {
		for i := range p.params {
			for _, t := range targets {
				if p.params[i].kind+"."+p.params[i].field.Name == t {
					return true
				}
			}
		}
		return false
	}
}

func scaled(by float64, fields ...string) shock {
	s := shock{scale: map[string]float64{}}
	for _, f := range fields {
		s.scale[f] = by
	}
	return s
}

var (
	advertising = []string{"marketing.per_month", "sales.cost_per_visitor", "subscription.cost_per_visitor", "service.cost_per_visitor"}
	running     = []string{"fixed.per_month", "staff.monthly_pay", "feature.run_cost_per_month"}
	effects     = []string{"fewer_cancellations.churn_cut", "extra_revenue.per_user_per_month", "more_signups.increase", "cost_saving.saved_per_month"}
)

// stressTests are round numbers on purpose: they show how fragile a plan is, not how likely
// each shock is.
var stressTests = []stressTest{
	{"less_demand", "Demand is 30% lower throughout", shock{lessDemand: 0.3}, sells},
	{"slow_season", "Demand halves in months 4 to 6", shock{slump: 0.5, slumpFrom: 3, slumpTo: 6}, sells},
	{"price_war", "Prices drop 10% and nobody buys more", shock{priceCut: 0.1}, func(p *plan) bool {
		for _, s := range p.streams {
			if s.kind != "audience" {
				return true
			}
		}
		return false
	}},
	{"late_opening", "Sales start 3 months late, costs don't", shock{opensLate: 3}, sells},
	{"slow_payers", "Customers pay a month later", shock{paidLate: 1}, sells},
	{"dearer_supplies", "The cost of each unit rises 20%", shock{dearerUnits: 0.2}, func(p *plan) bool {
		for _, s := range p.streams {
			if s.unitCost != none || s.margin != none {
				return true
			}
		}
		return false
	}},
	{"dearer_ads", "Advertising costs double", scaled(2, advertising...), uses(advertising...)},
	{"dearer_running", "Running costs rise 20%", scaled(1.2, running...), uses(running...)},
	{"slow_build", "Building it takes 50% longer", scaled(1.5, "feature.build_months"), uses("feature.build_months")},
	{"low_adoption", "Half as many users take it up", scaled(0.5, "feature.adoption"), uses("feature.adoption")},
	{"weak_effect", "It works half as well", scaled(0.5, effects...), uses(effects...)},
}

// StressTest replays the plan under every shock that applies to it.
func StressTest(m Model, seed uint64) (StressReport, error) {
	if err := m.Validate(); err != nil {
		return StressReport{}, err
	}
	slots <- struct{}{}
	defer func() { <-slots }()

	p := newPlan(m)
	d := p.draw(seed, Runs)
	measure := func(s shock) Summary {
		t := newTally(p, d.runs)
		p.each(d, true, s, nil, func(r int, out *path) { t.add(p, r, out) })
		return t.summary()
	}
	report := StressReport{Normal: measure(shock{}), Shocks: []Stress{}}
	for _, test := range stressTests {
		if test.applies(p) {
			report.Shocks = append(report.Shocks, Stress{test.name, test.label, measure(test.shock)})
		}
	}
	return report, nil
}
