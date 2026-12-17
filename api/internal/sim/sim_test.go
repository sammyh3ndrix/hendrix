package sim

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func exact(v float64) Range { return Range{v, v, v} }

func val(name string, r ...float64) Value {
	if len(r) == 1 {
		return Value{Name: name, Range: exact(r[0])}
	}
	return Value{Name: name, Range: Range{r[0], r[1], r[2]}}
}

func block(id, kind string, values ...Value) Block {
	return Block{ID: id, Kind: kind, Label: id, Values: values}
}

func model(months int, blocks ...Block) Model {
	return Model{Currency: "USD", Start: "2027-01-01", Months: months, Blocks: blocks}
}

// steady plays the typical future with no luck, for examples worked by hand.
func steady(t *testing.T, m Model) (*plan, *path) {
	t.Helper()
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	p := newPlan(m)
	v, out := make([]float64, len(p.params)), p.newPath()
	for i := range p.params {
		v[i] = p.params[i].at(0)
	}
	p.play(out, v, nil, shock{})
	return p, out
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > 0.005 {
		t.Errorf("%s = %.4f, want %.4f", what, got, want)
	}
}

// cashAt checks the running total at the end of each month, opening day first.
func cashAt(t *testing.T, p *plan, out *path, want ...float64) {
	t.Helper()
	for m, w := range want {
		near(t, fmt.Sprintf("cash after month %d", m), out.cash[p.cal.monthEnd[m]], w)
	}
}

// phoneCases is a realistic plan that touches most of the engine.
func phoneCases() Model {
	cases := block("cases", "sales", val("price", 18, 25, 32), val("units_per_month", 40, 120, 300), val("unit_cost", 6, 9, 13),
		val("fee_rate", 0.03, 0.05, 0.1), val("hours_per_unit", 0.1, 0.2, 0.4), val("stock_months", 0.5, 1, 2), val("ramp_months", 2, 4, 9))
	cases.Season = []float64{0.8, 0.8, 0.9, 1, 1, 1, 1, 1, 1, 1.1, 1.4, 1.8}
	return model(24, cases,
		block("repairs", "service", val("price", 30, 40, 60), val("jobs_per_month", 5, 15, 40), val("capacity_per_month", 30), val("gross_margin", 0.4, 0.6, 0.8)),
		block("software", "fixed", val("per_month", 50, 120, 250)),
		block("ads", "marketing", val("per_month", 100, 300, 600)),
		block("kit", "startup", val("amount", 1000, 2500, 5000)),
		block("savings", "savings", val("amount", 4000)),
		block("time", "time", val("available_per_week", 15), val("other_per_week", 3, 5, 8), val("setup_hours", 20, 40, 80)))
}

func subscription() Model {
	return model(24,
		block("app", "subscription", val("price", 15, 20, 30), val("new_customers_per_month", 10, 25, 60), val("monthly_churn", 0.03, 0.06, 0.12), val("unit_cost", 2, 4, 7)),
		block("costs", "fixed", val("per_month", 200, 400, 800)),
		block("build", "startup", val("amount", 1000, 3000, 6000)))
}

func appFeature() Model {
	return model(36,
		block("app", "baseline", val("users", 10000), val("new_users_per_month", 300, 400, 500), val("monthly_churn", 0.03, 0.04, 0.05), val("revenue_per_user", 4, 5, 6), val("gross_margin", 0.7)),
		block("budgets", "feature", val("people", 3), val("monthly_cost_per_person", 9000, 11000, 14000), val("build_months", 3, 5, 9),
			val("run_cost_per_month", 500, 1500, 4000), val("adoption", 0.1, 0.25, 0.5), val("adoption_months", 6, 9, 18)),
		block("stay", "fewer_cancellations", val("churn_cut", 0.02, 0.1, 0.25)),
		block("premium", "extra_revenue", val("per_user_per_month", 0.2, 0.5, 1.5)))
}

// Customers: 10, 15, 17.5, … (half leave, 10 join). Margin 80 each, fixed 500, start-up 1000.
// Month 1: 10×80−500 = 300. Month 2: 15×80−500 = 700. Month 3: 17.5×80−500 = 900.
func TestSubscriptionByHand(t *testing.T) {
	p, out := steady(t, model(6,
		block("app", "subscription", val("price", 100), val("new_customers_per_month", 10), val("monthly_churn", 0.5), val("unit_cost", 20)),
		block("rent", "fixed", val("per_month", 500)),
		block("setup", "startup", val("amount", 1000))))
	cashAt(t, p, out, -1000, -700, 0, 900)
	if got := paidBack(p, out); got != 2 {
		t.Errorf("paid back in month %d, want 2", got)
	}
	near(t, "sales in month 3", out.sales[2], 1750)
	near(t, "most money in", deepest(out), 1000)
}

// 200 people already pay. A quarter leave each month and nobody joins: 150, 112.5, 84.375.
func TestStartingCustomersByHand(t *testing.T) {
	p, out := steady(t, model(6, block("gym", "subscription", val("price", 10), val("new_customers_per_month", 0),
		val("monthly_churn", 0.25), val("starting_customers", 200))))
	cashAt(t, p, out, 0, 1500, 2625, 3468.75)
}

// 1,000 visitors at 2% buy 20. Each brings 50 − 10% fee − 15 = 30, and each visitor costs 0.30.
// 20×30 − 300 = 300 a month.
func TestVisitorsAndFeesByHand(t *testing.T) {
	p, out := steady(t, model(6, block("shop", "sales", val("price", 50), val("visitors_per_month", 1000), val("conversion", 0.02),
		val("cost_per_visitor", 0.3), val("fee_rate", 0.1), val("gross_margin", 0.7))))
	cashAt(t, p, out, 0, 300, 600, 900)
}

// Sales climb over 2 months: the first month averages 25% of 100, the second 75%.
func TestRampAndCapacityByHand(t *testing.T) {
	p, out := steady(t, model(6, block("a", "sales", val("price", 1), val("units_per_month", 100), val("ramp_months", 2))))
	cashAt(t, p, out, 0, 25, 100, 200)
	p, out = steady(t, model(6, block("a", "service", val("price", 10), val("jobs_per_month", 100), val("capacity_per_month", 40), val("starts_month", 1))))
	cashAt(t, p, out, 0, 0, 400, 800)
}

// Opening on 1 April with sales only from May to July, at half strength in May.
func TestSeasonByHand(t *testing.T) {
	b := block("tours", "sales", val("price", 35), val("units_per_month", 100))
	b.Season = []float64{0, 0, 0, 0, 0.5, 1, 1, 0, 0, 0, 0, 0}
	m := model(6, b)
	m.Start = "2027-04-01"
	p, out := steady(t, m)
	cashAt(t, p, out, 0, 0, 1750, 5250, 8750, 8750)
}

// 100 units a month at 10, costing 4. Stock is bought 2 months ahead and customers pay a month
// late. Opening: 200 units of stock, −800. Month 1: stock for month 3, −400, nothing received.
// Month 2: +1,000 − 400.
func TestStockAndLatePaymentByHand(t *testing.T) {
	p, out := steady(t, model(6, block("a", "sales", val("price", 10), val("units_per_month", 100), val("unit_cost", 4),
		val("stock_months", 2), val("paid_after_months", 1))))
	cashAt(t, p, out, -800, -1200, -600, 0)
	near(t, "profit doesn't wait for payment", out.profit[0], 600)
}

// 5,000 orders of 40 at 10% = 20,000, less 1 per order. 200,000 views at 4 per 1,000 = 800.
func TestMarketplaceAndAudienceByHand(t *testing.T) {
	p, out := steady(t, model(6, block("m", "marketplace", val("orders_per_month", 5000), val("order_value", 40), val("take_rate", 0.1), val("unit_cost", 1))))
	cashAt(t, p, out, 0, 15000, 30000)
	p, out = steady(t, model(6, block("v", "audience", val("views_per_month", 200000), val("revenue_per_1000_views", 4))))
	cashAt(t, p, out, 0, 800, 1600)
}

// 4 leads a month, 1 in 4 signs, 2 months later: one 9,000 contract a month from month 3, at a
// margin of 60%.
func TestContractsByHand(t *testing.T) {
	p, out := steady(t, model(6, block("deals", "contracts", val("leads_per_month", 4), val("win_rate", 0.25), val("contract_value", 9000),
		val("sales_cycle_months", 2), val("gross_margin", 0.6))))
	cashAt(t, p, out, 0, 0, 0, 5400, 10800)
}

// Sales 10,000. Two staff at 2,000 plus 25% = 5,000 from month 2. Royalties 10% = 1,000. Ads 500
// in the first month only. A 3,000 machine at the end of month 2. The owner takes 1,000 a month
// from month 3.
func TestCostsByHand(t *testing.T) {
	p, out := steady(t, model(6,
		block("a", "sales", val("price", 100), val("units_per_month", 100)),
		block("team", "staff", val("people", 2), val("monthly_pay", 2000), val("payroll_rate", 0.25), val("starts_month", 1)),
		block("royalty", "sales_share", val("share_of_sales", 0.1)),
		block("ads", "marketing", val("per_month", 500), val("ends_month", 1)),
		block("machine", "startup", val("amount", 3000), val("month", 2)),
		block("me", "owner_pay", val("per_month", 1000), val("starts_month", 2))))
	cashAt(t, p, out, 0, 8500, 9500, 12500, 15500)
	near(t, "profit leaves out the machine and the owner's pay", out.profit[2], 4000)
}

// Borrow 1,200 at 12% a year over 12 months: 106.62 a month, 79.42 interest in total. The loan
// isn't income, so a business that earns nothing never counts as paid back.
func TestLoanByHand(t *testing.T) {
	p, out := steady(t, model(24, block("a", "sales", val("price", 1), val("units_per_month", 0)),
		block("bank", "loan", val("amount", 1200), val("yearly_interest", 0.12), val("term_months", 12))))
	cashAt(t, p, out, 1200, 1093.38, 986.76)
	near(t, "cash once repaid", out.cash[p.cal.monthEnd[12]], -79.42)
	near(t, "cash stays there", out.cash[p.cal.monthEnd[24]], -79.42)
	near(t, "first month's interest", out.profit[0], -12)
	if paidBack(p, out) != 0 {
		t.Error("borrowed money counted as earned")
	}
}

// 1,000 a month after 14,000 to start: year one loses 2,000, so year two is taxed on 10,000 at 20%.
func TestTaxByHand(t *testing.T) {
	p, out := steady(t, model(24, block("a", "sales", val("price", 10), val("units_per_month", 100)),
		block("shop", "startup", val("amount", 14000)), block("tax", "tax", val("rate", 0.2))))
	near(t, "cash after year one", out.cash[p.cal.monthEnd[12]], -2000)
	near(t, "cash after year two", out.cash[p.cal.monthEnd[24]], 8000)
}

// 20 jobs a month at 2 hours each and 60 profit, plus 5 hours a week and 10 to set up.
func TestHoursByHand(t *testing.T) {
	_, out := steady(t, model(12, block("a", "service", val("price", 60), val("jobs_per_month", 20), val("hours_per_unit", 2)),
		block("time", "time", val("other_per_week", 5), val("setup_hours", 10))))
	total := 10 + 40*12 + 5*365.0/7
	near(t, "hours", out.hours, total)
	near(t, "pay per hour", out.takeHome/out.hours, 60*20*12/total)
	near(t, "busiest week", out.busiestWeek, 40*7/28.0+5) // February is the shortest month
}

// Rent is invoiced in euros at 1.10 dollars.
func TestOtherCurrencyByHand(t *testing.T) {
	rent := block("rent", "fixed", val("per_month", 100))
	rent.Currency = "EUR"
	m := model(6, block("a", "sales", val("price", 1), val("units_per_month", 0)), rent)
	if m.Validate() == nil {
		t.Error("accepted a currency with no exchange rate")
	}
	m.Rates = map[string]float64{"EUR": 1.1}
	p, out := steady(t, m)
	cashAt(t, p, out, 0, -110, -220)
}

// 1,000 users, nobody joins or leaves, 10 each at a margin of 50%. Two people at 5,000 build for
// a month. From launch, the 40% who use it pay 5 more each, less 100 a month of upkeep:
// 400 × 5 × 50% − 100 = 900 a month.
func TestFeatureByHand(t *testing.T) {
	p, out := steady(t, model(12,
		block("app", "baseline", val("users", 1000), val("new_users_per_month", 0), val("monthly_churn", 0), val("revenue_per_user", 10), val("gross_margin", 0.5)),
		block("new", "feature", val("people", 2), val("monthly_cost_per_person", 5000), val("build_months", 1), val("run_cost_per_month", 100),
			val("adoption", 0.4), val("adoption_months", 0)),
		block("pay", "extra_revenue", val("per_user_per_month", 5))))
	cashAt(t, p, out, 0, -10000, -9100, -8200)
	near(t, "extra sales", out.sales[5], 2000)

	// Keeping users: 10% churn becomes 8%. Over the month the gap grows from 0 to 20 users:
	// ∫ 1000 × (0.92^t − 0.9^t) dt = 10.315 users, each paying 10.
	_, out = steady(t, model(6,
		block("app", "baseline", val("users", 1000), val("new_users_per_month", 0), val("monthly_churn", 0.1), val("revenue_per_user", 10), val("gross_margin", 1)),
		block("new", "feature", val("people", 0), val("monthly_cost_per_person", 0), val("build_months", 0), val("adoption", 1), val("adoption_months", 0)),
		block("stay", "fewer_cancellations", val("churn_cut", 0.2))))
	if math.Abs(out.sales[0]-103.15) > 0.3 {
		t.Errorf("gain in month 1 = %v, want 103.15", out.sales[0])
	}
}

// 1,200 saved evenly over a year at 10% is worth 1,200 × (1 − 1/1.1) / ln 1.1 = 1,144.6 today.
func TestNPVByHand(t *testing.T) {
	_, out := steady(t, model(12,
		block("app", "baseline", val("users", 1), val("new_users_per_month", 0), val("monthly_churn", 0), val("revenue_per_user", 0), val("gross_margin", 1)),
		block("new", "feature", val("people", 0), val("monthly_cost_per_person", 0), val("build_months", 0), val("adoption", 1), val("adoption_months", 0)),
		block("save", "cost_saving", val("saved_per_month", 100))))
	if math.Abs(out.npv-1144.6) > 2 { // counted at the end of each week, so a little lower
		t.Errorf("npv = %v, want about 1144.6", out.npv)
	}
}

func TestCalendar(t *testing.T) {
	for _, start := range []string{"2027-01-01", "2028-01-31", "2027-03-17"} {
		day, _ := time.Parse(time.DateOnly, start)
		c := newCalendar(day, 26)
		days, months := 0.0, 0.0
		for i := 1; i < len(c.x); i++ {
			days += c.days[i]
			months += c.x[i] - c.x[i-1]
			if c.x[i] <= c.x[i-1] || c.days[i] > 7 {
				t.Fatalf("%s: bad piece %d", start, i)
			}
		}
		if want := addMonths(day, 26).Sub(day).Hours() / 24; days != want || math.Abs(months-26) > 1e-9 {
			t.Errorf("%s: %v days and %v months, want %v and 26", start, days, months, want)
		}
		if got := len(c.weekEnd) - 1; got != int(days)/7 {
			t.Errorf("%s: %d weeks in %v days", start, got, days)
		}
	}
	if d := addMonths(time.Date(2028, 1, 31, 0, 0, 0, 0, time.UTC), 1); d.Day() != 29 || d.Month() != 2 {
		t.Errorf("a month after 31 January 2028 = %v, want 29 February", d)
	}
}

func run(t *testing.T, m Model, seed uint64) Result {
	t.Helper()
	r, err := Run(m, seed)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSameSeedSameResult(t *testing.T) {
	a, b, c := run(t, phoneCases(), 42), run(t, phoneCases(), 42), run(t, phoneCases(), 43)
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed gave different results")
	}
	if reflect.DeepEqual(a, c) {
		t.Error("different seeds gave identical results")
	}
}

// Adding a cost must not reshuffle everything else, or every edit would move every number.
func TestDrawsDontDependOnOtherBlocks(t *testing.T) {
	before := run(t, phoneCases(), 1)
	m := phoneCases()
	m.Blocks = append([]Block{block("free", "fixed", val("per_month", 0))}, m.Blocks...)
	after := run(t, m, 1)
	if !reflect.DeepEqual(before.Cash, after.Cash) {
		t.Error("a block that costs nothing moved the numbers")
	}
}

func TestResultIsWellFormed(t *testing.T) {
	for name, m := range map[string]Model{"cases": phoneCases(), "subscription": subscription(), "feature": appFeature()} {
		r := run(t, m, 7)
		if len(r.Cash) != m.Months+1 || len(r.Sales) != m.Months || len(r.Profit) != m.Months || len(r.CashWeeks) < 104 {
			t.Errorf("%s: wrong lengths", name)
		}
		for _, all := range [][]Band{r.Cash, r.CashWeeks, r.Sales, r.Profit} {
			for i, b := range all {
				if b.P10 > b.P50 || b.P50 > b.P90 {
					t.Errorf("%s: band %d out of order: %+v", name, i, b)
				}
			}
		}
		if r.CashEnd != r.Cash[m.Months] {
			t.Errorf("%s: two versions of the cash at the end", name)
		}
		for i := 1; i < len(r.PaidBackBy); i++ {
			if r.PaidBackBy[i] < r.PaidBackBy[i-1] {
				t.Errorf("%s: payback odds fell", name)
			}
		}
		if r.PaybackOdds != r.PaidBackBy[m.Months-1] || r.PaybackOdds < 0 || r.PaybackOdds > 1 {
			t.Errorf("%s: payback odds %v", name, r.PaybackOdds)
		}
		if len(r.Drivers) == 0 || (name == "feature") != (r.NPV != nil) {
			t.Errorf("%s: drivers %v, npv %v", name, r.Drivers, r.NPV)
		}
	}
	r := run(t, phoneCases(), 7)
	if r.RanOut == nil || r.Time == nil || r.Time.HourlyPay == nil || r.Time.OverOdds == nil || len(r.Streams) != 2 {
		t.Errorf("missing parts: %+v %+v %+v", r.RanOut, r.Time, r.Streams)
	}
}

func scale(m Model, target string, by float64) Model {
	id, name, _ := strings.Cut(target, ".")
	for i, b := range m.Blocks {
		if b.ID != id {
			continue
		}
		for j, v := range b.Values {
			if v.Name == name {
				m.Blocks[i].Values[j].Range = Range{v.Low * by, v.Likely * by, v.High * by}
			}
		}
	}
	return m
}

// Rules that must hold whatever the numbers are: compare the same draws with one thing changed.
func TestMoreIsMore(t *testing.T) {
	for seed := range uint64(4) {
		base := run(t, phoneCases(), seed)
		for target, sign := range map[string]int64{
			"cases.units_per_month": 1, "repairs.jobs_per_month": 1, "cases.unit_cost": -1, "software.per_month": -1, "ads.per_month": -1, "kit.amount": -1,
		} {
			r := run(t, scale(phoneCases(), target, 1.5), seed)
			for q, pair := range [][2]int64{{base.CashEnd.P10, r.CashEnd.P10}, {base.CashEnd.P50, r.CashEnd.P50}, {base.CashEnd.P90, r.CashEnd.P90}} {
				if (pair[1]-pair[0])*sign <= 0 {
					t.Errorf("seed %d: 50%% more %s moved quantile %d from %d to %d", seed, target, q, pair[0], pair[1])
				}
			}
		}
	}
}

// Cash at the end is everything received minus everything paid, in every single run.
func TestCashAddsUp(t *testing.T) {
	m := phoneCases()
	for i, b := range m.Blocks { // leave out timing, which moves money past the horizon
		var kept []Value
		for _, v := range b.Values {
			if v.Name != "stock_months" {
				kept = append(kept, v)
			}
		}
		m.Blocks[i].Values = kept
	}
	p := newPlan(m)
	d := p.draw(3, 500)
	p.each(d, true, shock{}, nil, func(r int, out *path) {
		if got := out.cash[len(out.cash)-1]; math.Abs(got-out.takeHome) > 1e-6 {
			t.Fatalf("run %d: cash %v, profit minus start-up costs %v", r, got, out.takeHome)
		}
	})
}

// What's drawn matches the range, and linked numbers move together as much as they should.
func TestDraws(t *testing.T) {
	m := model(6,
		block("a", "sales", val("price", 10), val("units_per_month", 10, 20, 60)),
		block("b", "sales", val("price", 10), val("units_per_month", 5, 50, 80)),
		block("c", "fixed", val("per_month", 1, 2, 3)))
	p := newPlan(m)
	const runs = 100_000
	d := p.draw(5, runs)
	a, b, c := p.find("a.units_per_month"), p.find("b.units_per_month"), p.find("c.per_month")
	corr := func(i, j int) float64 {
		sum := 0.0
		for r := range runs {
			sum += float64(d.score[i][r]) * float64(d.score[j][r])
		}
		return sum / runs
	}
	if got := corr(a, b); math.Abs(got-0.5) > 0.02 {
		t.Errorf("two kinds of demand correlate at %v, want 0.5", got)
	}
	if got := corr(a, c); math.Abs(got) > 0.02 {
		t.Errorf("demand and costs correlate at %v, want 0", got)
	}
	sum := 0.0
	for r := range runs {
		v := p.params[a].at(float64(d.score[a][r]))
		if v < 10 || v > 60 {
			t.Fatalf("draw %v outside its range", v)
		}
		sum += v
	}
	if got := sum / runs; math.Abs(got-25) > 0.15 { // (10 + 4×20 + 60) / 6
		t.Errorf("mean = %v, want 25", got)
	}
}

// 10 expected sales a month is sometimes 6 and sometimes 14, even when every number is certain.
func TestLuck(t *testing.T) {
	r := run(t, model(12, block("a", "sales", val("price", 1), val("units_per_month", 10))), 1)
	// Poisson with mean 10: the 10th and 90th percentiles are 6 and 14.
	if b := r.Sales[0]; b != (Band{600, 1000, 1400}) {
		t.Errorf("sales in month 1 = %+v, want 600 / 1000 / 1400", b)
	}
}

func TestPriceTurnsCustomersAway(t *testing.T) {
	sales := func(price float64) float64 {
		pl := newPlan(model(6, block("a", "sales", val("price", 5, 10, 20), val("units_per_month", 100), val("price_elasticity", -2))))
		v, out := make([]float64, len(pl.params)), pl.newPath()
		for i := range pl.params {
			v[i] = pl.params[i].at(0)
		}
		v[pl.find("a.price")] = price
		pl.play(out, v, nil, shock{})
		return out.sales[0]
	}
	near(t, "at the usual price", sales(10), 1000)
	near(t, "at double", sales(20), 500) // a quarter of the customers, paying twice as much
}

func TestDrivers(t *testing.T) {
	r := run(t, subscription(), 1)
	if top := r.Drivers[0]; top.Target != "app.new_customers_per_month" || top.CashLow >= top.CashHigh {
		t.Errorf("biggest driver = %+v", top)
	}
	for i := 1; i < len(r.Drivers); i++ {
		if swing(r.Drivers[i]) > swing(r.Drivers[i-1]) {
			t.Error("drivers aren't in order")
		}
	}
	for _, d := range r.Drivers {
		if d.Target == "app.monthly_churn" && d.CashLow <= d.CashHigh {
			t.Errorf("more churn helped: %+v", d)
		}
	}
}

func TestStressTest(t *testing.T) {
	r, err := StressTest(phoneCases(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if normal := run(t, phoneCases(), 1); !reflect.DeepEqual(r.Normal, normal.Summary) {
		t.Errorf("the normal case differs from a normal run:\n%+v\n%+v", r.Normal, normal.Summary)
	}
	names := map[string]bool{}
	for _, s := range r.Shocks {
		names[s.Name] = true
		if s.CashEnd.P50 >= r.Normal.CashEnd.P50 && s.Name != "slow_payers" {
			t.Errorf("%s didn't hurt: %d vs %d", s.Name, s.CashEnd.P50, r.Normal.CashEnd.P50)
		}
	}
	for _, want := range []string{"less_demand", "price_war", "dearer_supplies", "dearer_ads", "dearer_running"} {
		if !names[want] {
			t.Errorf("%s is missing", want)
		}
	}
	if names["slow_build"] || names["dearer_ads"] && !names["dearer_running"] {
		t.Error("shocks that don't apply were run")
	}

	f, err := StressTest(appFeature(), 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range f.Shocks {
		if s.Name == "less_demand" {
			t.Error("a feature has no demand to lose")
		}
	}
	if len(f.Shocks) != 4 { // slow build, low adoption, weak effect, dearer running
		t.Errorf("feature shocks = %+v", f.Shocks)
	}
}

func TestSolve(t *testing.T) {
	m := subscription()
	// How many new customers a month for a typical month 18 to make half as much again?
	target := float64(run(t, m, 1).Profit[17].P50) / 100 * 1.5
	g := Goal{Metric: MonthlyProfit, Target: target, ByMonth: 18, Odds: 0.5, Vary: "app.new_customers_per_month"}
	a, err := Solve(m, 1, g)
	if err != nil {
		t.Fatal(err)
	}
	if a.Need == nil || *a.Need <= a.Now {
		t.Fatalf("answer = %+v", a)
	}
	// Check it: with that many customers, about half the runs make it.
	m2 := m
	m2.Blocks = append([]Block{}, m.Blocks...)
	m2.Blocks[0].Values = append([]Value{}, m.Blocks[0].Values...)
	m2.Blocks[0].Values[1].Range = exact(*a.Need)
	if check, _ := Solve(m2, 1, g); check.OddsNow < 0.45 || check.OddsNow > 0.6 {
		t.Errorf("at %v the odds are %v, want about 0.5", *a.Need, check.OddsNow)
	}

	// Already there: the answer is today's value.
	easy := g
	easy.Target = -1e6
	if a, _ := Solve(m, 1, easy); a.Need == nil || *a.Need != a.Now {
		t.Errorf("reachable goal = %+v", a)
	}
	// Impossible: no price makes a million a month.
	hard := g
	hard.Target, hard.Vary = 1e6, "app.price"
	if a, _ := Solve(m, 1, hard); a.Need != nil || a.BestAt == 0 {
		t.Errorf("impossible goal = %+v", a)
	}
	// Cutting a cost works too.
	cheaper := Goal{Metric: CashNeeded, Target: 3000, Odds: 0.5, Vary: "build.amount"}
	if a, _ := Solve(m, 1, cheaper); a.Need == nil || *a.Need >= a.Now {
		t.Errorf("cash goal = %+v", a)
	}

	for _, bad := range []Goal{
		{Metric: "fame", Odds: 0.5, Vary: "app.price"},
		{Metric: MonthlyProfit, ByMonth: 99, Odds: 0.5, Vary: "app.price"},
		{Metric: HourlyPay, Odds: 0.5, Vary: "app.price"},
		{Metric: CashNeeded, Odds: 2, Vary: "app.nothing"},
	} {
		if _, err := Solve(m, 1, bad); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestEvidence(t *testing.T) {
	m := model(12, block("shop", "sales", val("price", 20, 25, 30), val("visitors_per_month", 500, 1000, 2000), val("conversion", 0.01, 0.03, 0.08)))
	before := run(t, m, 1)
	// 640 visitors, 20 bought: 3.1%. Sales are worth more than a poll.
	m.Evidence = []Evidence{{Target: "shop.conversion", Source: "sales", Count: 20, Trials: 640}}
	after := run(t, m, 1)
	if len(after.Updates) != 1 {
		t.Fatalf("updates = %+v", after.Updates)
	}
	u := after.Updates[0]
	if !(u.After.Low > u.Before.Low && u.After.High < u.Before.High) || math.Abs(u.After.Likely-0.031) > 0.005 {
		t.Errorf("conversion went from %+v to %+v", u.Before, u.After)
	}
	if before.CashEnd == after.CashEnd {
		t.Error("evidence didn't change the result")
	}
	m.Evidence[0].Source = "poll"
	if poll := run(t, m, 1).Updates[0]; poll.After.High-poll.After.Low <= u.After.High-u.After.Low {
		t.Error("a poll narrowed the range as much as real sales")
	}

	// 12 visits in a week of a normal month is about 52 a month, a lot less than expected.
	m.Evidence = []Evidence{{Target: "shop.visitors_per_month", Source: "website", Count: 12, From: "2027-03-01", To: "2027-03-07"}}
	if u := run(t, m, 1).Updates[0]; u.After.Likely >= u.Before.Likely/2 {
		t.Errorf("visitors went from %+v to %+v", u.Before, u.After)
	}
	// The price people paid.
	m.Evidence = []Evidence{{Target: "shop.price", Source: "sales", Count: 30, Average: 22, SD: 2}}
	if u := run(t, m, 1).Updates[0]; math.Abs(u.After.Likely-22) > 0.5 {
		t.Errorf("price went from %+v to %+v", u.Before, u.After)
	}

	for _, bad := range []Evidence{
		{Target: "shop.conversion", Source: "sales", Count: 5},
		{Target: "shop.conversion", Source: "sales", Count: 5, Trials: 3},
		{Target: "shop.visitors_per_month", Source: "sales", Count: 5},
		{Target: "shop.price", Source: "sales", Average: 20},
	} {
		m.Evidence = []Evidence{bad}
		if m.Validate() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestValidateReportsEveryProblem(t *testing.T) {
	m := phoneCases()
	m.Currency, m.Start, m.Months = "dollars", "soon", 3
	m.Blocks[0].Values = append(m.Blocks[0].Values, val("gross_margin", 0.5), val("visitors_per_month", 10), val("wings", 1))
	m.Blocks[0].Season = []float64{1, 1}
	m.Blocks[1].Values[0].Range = Range{30, 20, 10}
	m.Blocks[2].Values = nil
	m.Blocks[3].Kind = "magic"
	m.Blocks[4].Values[0].Low = math.NaN()
	m.Blocks[5].ID = "time"
	m.Evidence = []Evidence{{Target: "cases.price", Source: "rumour", Count: 1}, {Target: "kit.nothing", Source: "sales"}}
	err := m.Validate()
	if err == nil {
		t.Fatal("expected errors")
	}
	for _, want := range []string{"currency", "start must", "months must", "unit_cost or gross_margin", "not both", `no "wings"`, "season needs 12",
		"repairs: price", "per_month is missing", `kind "magic"`, "kit: amount", `two blocks are called "time"`, `"rumour"`, `"kit.nothing"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error doesn't mention %s:\n%v", want, err)
		}
	}
	for name, bad := range map[string]Model{
		"nothing to sell":    model(12, block("rent", "fixed", val("per_month", 1))),
		"half a feature":     model(12, appFeature().Blocks[0], appFeature().Blocks[1]),
		"feature and shop":   model(12, append(appFeature().Blocks, phoneCases().Blocks[0])...),
		"two time blocks":    model(12, append(phoneCases().Blocks, block("more", "time"))...),
		"visitors, no sales": model(12, block("a", "sales", val("price", 1), val("visitors_per_month", 5))),
	} {
		if _, err := Run(bad, 1); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func BenchmarkRun(b *testing.B) {
	for name, m := range map[string]Model{"cases": phoneCases(), "subscription": subscription(), "feature": appFeature()} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if _, err := Run(m, 1); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run("stress", func(b *testing.B) {
		for b.Loop() {
			_, _ = StressTest(phoneCases(), 1)
		}
	})
	b.Run("goal", func(b *testing.B) {
		for b.Loop() {
			_, _ = Solve(phoneCases(), 1, Goal{Metric: MonthlyProfit, Target: 1e6, ByMonth: 12, Odds: 0.5, Vary: "cases.units_per_month"})
		}
	})
}
