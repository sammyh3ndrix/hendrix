package sim

import (
	"errors"
	"fmt"
	"math"
)

// Metric is something a goal can be about.
type Metric string

// The metrics a goal can use.
const (
	MonthlyProfit Metric = "monthly_profit" // at least Target in month ByMonth
	PaidBack      Metric = "paid_back"      // everything earned back by month ByMonth
	HourlyPay     Metric = "hourly_pay"     // at least Target per hour worked
	CashNeeded    Metric = "cash_needed"    // never more than Target of the owner's money in it
)

// Goal asks what one number would have to be for the plan to reach a target.
type Goal struct {
	Metric  Metric  `json:"metric"`
	Target  float64 `json:"target"`
	ByMonth int     `json:"by_month"`
	// Odds is how sure the plan has to be, as a share of runs. 0.5 is a typical run.
	Odds float64 `json:"odds"`
	// Vary is the address of the number to solve for, such as "cases.price".
	Vary string `json:"vary"`
}

// Answer is what that number would have to be.
type Answer struct {
	Goal Goal `json:"goal"`
	// Now is today's typical value, and OddsNow the share of runs that reach the goal with the
	// plan as it stands.
	Now     float64 `json:"now"`
	OddsNow float64 `json:"odds_now"`
	// Need is the value closest to Now that reaches the goal, or nil if none does.
	Need *float64 `json:"need"`
	// When nothing works, BestOdds is the highest share of runs any value reached, at BestAt.
	BestOdds float64 `json:"best_odds,omitempty"`
	BestAt   float64 `json:"best_at,omitempty"`
}

const (
	goalRuns = 2000
	// The search looks outwards from today's value, up to 20 times more or less, in goalSteps steps.
	goalSteps = 12
	goalReach = 20.0
)

func (g Goal) validate(m Model, p *plan) error {
	var errs []error
	if !(g.Odds >= 0.05 && g.Odds <= 0.95) {
		errs = append(errs, fmt.Errorf("odds must be between 0.05 and 0.95, got %g", g.Odds))
	}
	if !(g.Target >= -maxAmount && g.Target <= maxAmount) {
		errs = append(errs, fmt.Errorf("target is out of range: %g", g.Target))
	}
	switch g.Metric {
	case MonthlyProfit, PaidBack:
		if g.ByMonth < 1 || g.ByMonth > m.Months {
			errs = append(errs, fmt.Errorf("by_month must be between 1 and the model's %d months, got %d", m.Months, g.ByMonth))
		}
	case HourlyPay:
		hours := p.hasTime
		for _, s := range p.streams {
			hours = hours || s.hoursPerUnit != none || s.hoursPerMonth != none
		}
		if !hours {
			errs = append(errs, errors.New("hourly_pay needs the owner's hours in the model: a time block or hours_per_unit"))
		}
	case CashNeeded:
	default:
		errs = append(errs, fmt.Errorf("metric must be monthly_profit, paid_back, hourly_pay or cash_needed, got %q", g.Metric))
	}
	f, _, ok := m.Find(g.Vary)
	switch {
	case !ok:
		errs = append(errs, fmt.Errorf("vary: %q isn't a number in this model", g.Vary))
	case f.Min < 0:
		errs = append(errs, fmt.Errorf("vary: can't solve for %s", g.Vary))
	}
	return errors.Join(errs...)
}

func (g Goal) reached(p *plan, out *path) bool {
	switch g.Metric {
	case MonthlyProfit:
		return out.profit[g.ByMonth-1] >= g.Target
	case PaidBack:
		m := paidBack(p, out)
		return m > 0 && m <= g.ByMonth
	case HourlyPay:
		return out.hours > 0 && out.takeHome/out.hours >= g.Target
	default:
		return deepest(out) <= g.Target
	}
}

// Solve runs the engine backwards. It fixes one number at a value, replays the same draws, and
// moves the value until the goal is just reached. Values are tried outwards from today's, because
// more isn't always better: past some price, customers leave faster than the margin grows.
func Solve(m Model, seed uint64, g Goal) (Answer, error) {
	if err := m.Validate(); err != nil {
		return Answer{}, err
	}
	p := newPlan(m)
	if err := g.validate(m, p); err != nil {
		return Answer{}, err
	}
	slots <- struct{}{}
	defer func() { <-slots }()

	d, at := p.draw(seed, goalRuns), p.find(g.Vary)
	share := func(change func(v []float64)) float64 {
		n := 0
		p.each(d, true, shock{}, change, func(_ int, out *path) {
			if g.reached(p, out) {
				n++
			}
		})
		return float64(n) / goalRuns
	}
	q := p.params[at]
	odds := func(x float64) float64 { return share(func(v []float64) { v[at] = x }) }

	now := q.at(0) // after any evidence, in the model's currency
	a := Answer{Goal: g, Now: now, OddsNow: share(nil), BestAt: now, BestOdds: odds(now)}
	found := func(x float64) (Answer, error) {
		a.Need, a.BestOdds, a.BestAt = &x, 0, 0
		return a, nil
	}
	if a.BestOdds >= g.Odds {
		return found(now)
	}

	anchor := now
	if anchor == 0 {
		anchor = max(q.base.High, q.field.Max/1e4)
	}
	step := math.Pow(goalReach, 1.0/goalSteps)
	below, above := now, now // the values closest to today's that still fall short, on each side
	for i := 1; i <= goalSteps; i++ {
		tries := []struct {
			x    float64
			last *float64
		}{
			{min(anchor*math.Pow(step, float64(i)), q.field.Max), &above},
			{max(anchor*math.Pow(step, -float64(i)), q.field.Min), &below},
		}
		for _, try := range tries {
			if try.x == *try.last {
				continue
			}
			if o := odds(try.x); o < g.Odds {
				if o > a.BestOdds {
					a.BestOdds, a.BestAt = o, try.x
				}
				*try.last = try.x
				continue
			}
			short, works := *try.last, try.x
			for range 14 {
				middle := (short + works) / 2
				if odds(middle) >= g.Odds {
					works = middle
				} else {
					short = middle
				}
			}
			return found(works)
		}
	}
	return a, nil
}
