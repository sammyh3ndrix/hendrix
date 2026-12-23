package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/sammyh3ndrix/hendrix/api/internal/priors"
	"github.com/sammyh3ndrix/hendrix/api/internal/repayment"
	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
)

// The tools Claude can call. Each returns text for Claude, and whether it's an error to fix.
const (
	lookUpTool   = "look_up_benchmarks"
	simulateTool = "run_simulation"
	evidenceTool = "add_evidence"
	goalTool     = "solve_for_goal"
	stressTool   = "stress_test"
	similarTool  = "check_similar_businesses"
)

// Rater converts currencies. fx.Rates is one.
type Rater interface {
	Convert(ctx context.Context, from, to string) (rate float64, date string, err error)
}

// toolbox runs the tools for one turn and keeps the model it's working on.
type toolbox struct {
	turn    Turn
	rates   Rater
	today   time.Time
	current *sim.Model
}

func (b *toolbox) run(ctx context.Context, name string, input []byte) (text string, failed bool) {
	switch name {
	case lookUpTool:
		var in struct {
			BusinessType string `json:"business_type"`
			Country      string `json:"country"`
		}
		if err := strictJSON(input, &in); err != nil {
			return err.Error(), true
		}
		s, err := priors.Start(in.BusinessType, strings.ToUpper(in.Country))
		if err != nil {
			return err.Error(), true
		}
		return compact(s), false

	case simulateTool:
		var m sim.Model
		if err := strictJSON(input, &m); err != nil {
			return err.Error(), true
		}
		m.Similar = nil // only check_similar_businesses sets it
		return b.simulate(ctx, m)

	case evidenceTool:
		if b.current == nil {
			return "There is no model yet. Run a simulation first.", true
		}
		var e sim.Evidence
		if err := strictJSON(input, &e); err != nil {
			return err.Error(), true
		}
		m := *b.current
		m.Evidence = append(slices.Clone(m.Evidence), e)
		return b.simulate(ctx, m)

	case goalTool:
		if b.current == nil {
			return "There is no model yet. Run a simulation first.", true
		}
		var in struct {
			Metric  sim.Metric `json:"metric"`
			Target  float64    `json:"target"`
			ByMonth int        `json:"by_month"`
			Odds    float64    `json:"odds"`
			Vary    []string   `json:"vary"`
		}
		if err := strictJSON(input, &in); err != nil {
			return err.Error(), true
		}
		if len(in.Vary) == 0 || len(in.Vary) > 3 {
			return "vary needs one to three numbers to solve for.", true
		}
		b.turn.Status("Working backwards from the goal")
		var answers []sim.Answer
		for _, target := range in.Vary {
			a, err := sim.Solve(*b.current, b.turn.Seed, sim.Goal{Metric: in.Metric, Target: in.Target, ByMonth: in.ByMonth, Odds: in.Odds, Vary: target})
			if err != nil {
				return "Fix these and try again:\n" + err.Error(), true
			}
			answers = append(answers, a)
		}
		b.turn.Show("goal", answers)
		return goalSummary(*b.current, answers), false

	case stressTool:
		if b.current == nil {
			return "There is no model yet. Run a simulation first.", true
		}
		b.turn.Status("Running stress tests")
		report, err := sim.StressTest(*b.current, b.turn.Seed)
		if err != nil {
			return "The stress test failed. Don't give any results.", true
		}
		b.turn.Show("stress", report)
		return stressSummary(*b.current, report), false

	case similarTool:
		if b.current == nil {
			return "There is no model yet. Run a simulation first.", true
		}
		var s repayment.Business
		if err := strictJSON(input, &s); err != nil {
			return err.Error(), true
		}
		if problem := similarProblem(*b.current, s); problem != "" {
			return problem, true
		}
		m := *b.current
		m.Similar = &s
		return b.simulate(ctx, m)
	}
	return "Unknown tool: " + name, true
}

// hasLoanRecords reports whether SBA loans say anything about this model: they're only for whole
// businesses in the US.
func hasLoanRecords(m sim.Model) bool { return m.Country == "USA" && !m.IsFeature() }

func similarProblem(m sim.Model, s repayment.Business) string {
	switch {
	case m.IsFeature():
		return "These records are about whole businesses, not features. Carry on without them."
	case !hasLoanRecords(m):
		return "These records only cover the US, and this model isn't set in the USA. Carry on without them, " +
			"and if the user asks, say there's no loan data for their country."
	case s.State != "" && !repayment.KnowsState(s.State):
		return fmt.Sprintf("%q isn't a US state. Use two letters, such as GA, or leave it empty.", s.State)
	}
	r, err := repayment.Estimate(s)
	if err != nil {
		return "amount must be above zero: the loan they'd need, in US dollars."
	}
	if s.Industry != "" && r.Industry == "" {
		return fmt.Sprintf("%q isn't a NAICS code. Use 2 to 6 digits, or leave it empty.", s.Industry)
	}
	return ""
}

func (b *toolbox) simulate(ctx context.Context, m sim.Model) (string, bool) {
	if err := prepare(ctx, &m, b.current, b.rates, b.today); err != nil {
		return "Fix these and try again:\n" + err.Error(), true
	}
	if err := m.Validate(); err != nil {
		return "Fix these and try again:\n" + err.Error(), true
	}
	b.turn.Status(runningStatus)
	res, err := b.turn.Simulate(ctx, m)
	if err != nil {
		return "The simulation failed. Tell the user it couldn't run, and don't give any results.", true
	}
	b.current = &m
	return summary(m, res), false
}

// prepare fills in what the server knows better than Claude: the opening day if none was given,
// the benchmarks behind every cited source, exchange rates, and evidence from earlier runs.
func prepare(ctx context.Context, m *sim.Model, current *sim.Model, rates Rater, today time.Time) error {
	var errs []error
	m.Country = strings.ToUpper(m.Country)
	m.Priors = priors.Version()
	if m.Start == "" {
		m.Start = firstOfNextMonth(today)
		if current != nil {
			m.Start = current.Start
		}
	}
	for i := range m.Blocks {
		b := &m.Blocks[i]
		if len(b.Season) == 0 {
			b.Season = nil
		}
		if b.Currency == m.Currency {
			b.Currency = ""
		}
		for j := range b.Values {
			v := &b.Values[j]
			v.Fit = ""
			if v.Source == "" {
				continue
			}
			// The numbers always come from the benchmark itself, never from what Claude remembers.
			bench, ok := priors.ByID(m.BusinessType, m.Country, v.Source)
			if !ok || bench.Field != v.Name {
				errs = append(errs, fmt.Errorf("%s.%s: %q isn't a %s benchmark for %s; leave source empty for your own estimate",
					b.ID, v.Name, v.Source, v.Name, m.BusinessType))
				continue
			}
			v.Range, v.Fit = bench.Range, sim.Tenths
		}
	}

	// Rates already in the model stay, so its numbers don't move every day.
	if current != nil && current.Currency == m.Currency {
		m.Rates, m.RatesDate = current.Rates, current.RatesDate
	}
	for _, b := range m.Blocks {
		if b.Currency == "" || m.Rates[b.Currency] > 0 {
			continue
		}
		if rates == nil {
			errs = append(errs, fmt.Errorf("%s: exchange rates aren't available; give its amounts in %s", b.ID, m.Currency))
			continue
		}
		rate, date, err := rates.Convert(ctx, b.Currency, m.Currency)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: no exchange rate from %s to %s; give its amounts in %s", b.ID, b.Currency, m.Currency, m.Currency))
			continue
		}
		rates := map[string]float64{b.Currency: rate}
		for k, v := range m.Rates {
			rates[k] = v
		}
		m.Rates, m.RatesDate = rates, date
	}

	// Evidence belongs to the idea, not to one version of the model: keep what still applies.
	if current != nil && m.Evidence == nil {
		for _, e := range current.Evidence {
			if _, _, ok := m.Find(e.Target); ok {
				m.Evidence = append(m.Evidence, e)
			}
		}
	}
	// So does the look at similar businesses, as long as it still makes sense.
	if current != nil && m.Similar == nil {
		m.Similar = current.Similar
	}
	if !hasLoanRecords(*m) {
		m.Similar = nil
	}
	return errors.Join(errs...)
}

// strictJSON decodes tool input, refusing fields the schema doesn't have.
func strictJSON(input []byte, into any) error {
	d := json.NewDecoder(strings.NewReader(string(input)))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return fmt.Errorf("Unreadable input: %w", err)
	}
	return nil
}

func compact(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// units turns cents into whole currency units, which is what Claude may quote.
func units(cents int64) int64 { return int64(math.Round(float64(cents) / 100)) }

func wholeBand(b sim.Band) map[string]int64 {
	return map[string]int64{"bad_case_1_in_10": units(b.P10), "typical": units(b.P50), "good_case_1_in_10": units(b.P90)}
}

func percent(share float64) string { return fmt.Sprintf("%.0f%%", share*100) }

// summary gives Claude the numbers it may quote, in whole currency units.
func summary(m sim.Model, r sim.Result) string {
	out := map[string]any{
		"currency":                       m.Currency,
		"opens":                          m.Start,
		"months":                         r.Months,
		"odds_of_earning_the_money_back": percent(r.PaybackOdds),
		"typical_payback_month":          r.PaybackMonth, // null: fewer than half the runs get there
		"cash_needed":                    map[string]int64{"typical": units(r.CashNeededTypical), "bad_case_1_in_10": units(r.CashNeededBadCase)},
		"cash_at_end":                    wholeBand(r.CashEnd),
		"profit_in_last_month":           wholeBand(r.Profit[len(r.Profit)-1]),
		"sales_in_last_month":            wholeBand(r.Sales[len(r.Sales)-1]),
		"cash_totals_include_startup":    true,
	}
	if r.RanOut != nil {
		out["odds_savings_run_out"] = percent(r.RanOut.Odds)
		out["typical_month_they_run_out"] = r.RanOut.Month
	}
	if t := r.Time; t != nil {
		hours := map[string]any{"typical_hours_per_week": math.Round(t.PerWeek.P50), "busiest_month_hours_per_week": math.Round(t.BusiestWeek.P50)}
		if t.HourlyPay != nil {
			hours["pay_per_hour"] = wholeBand(*t.HourlyPay)
		}
		if t.OverOdds != nil {
			hours["odds_of_needing_more_hours_than_available"] = percent(*t.OverOdds)
		}
		out["owner_time"] = hours
	}
	if r.NPV != nil {
		out["net_present_value"] = wholeBand(*r.NPV)
		out["note"] = "This is a feature: sales, profit and cash are what it adds compared with not building it."
	}
	var drivers []map[string]any
	for _, d := range r.Drivers[:min(len(r.Drivers), 5)] {
		drivers = append(drivers, map[string]any{
			"number": d.Target, "if_low": d.Low, "if_high": d.High,
			"cash_at_end_if_low": units(d.CashLow), "cash_at_end_if_high": units(d.CashHigh),
		})
	}
	out["what_matters_most"] = drivers
	if len(r.Updates) > 0 {
		out["changed_by_evidence"] = r.Updates
	}
	if m.Similar != nil && r.Similar != nil {
		out["similar_businesses_with_sba_loans"] = similarSummary(*m.Similar, *r.Similar)
	}
	return compact(out)
}

func similarSummary(b repayment.Business, r repayment.Risk) map[string]any {
	industry := "all industries"
	if r.Industry != "" {
		industry = fmt.Sprintf("%s (%s)", r.Industry, b.Industry)
	}
	group := "average_existing_business_in_a_typical_year"
	if b.New {
		group = "average_new_business_in_a_typical_year"
	}
	out := map[string]any{
		"industry": industry,
		"loan_usd": math.Round(b.Amount),
		"loan_written_off_within_five_years": map[string]string{
			"calm_year": smallPercent(r.Calm), "typical_year": smallPercent(r.Typical),
			fmt.Sprintf("downturn_like_%d", r.WorstYear): smallPercent(r.Downturn),
			group: smallPercent(r.Average),
		},
		"note": "Check that the industry is right. This is about loans that weren't repaid, not businesses that failed, " +
			"and only covers businesses a bank said yes to. It says nothing about whether this person would get a loan.",
	}
	if r.AmountUsed != b.Amount {
		out["worked_out_for_loan_usd"] = r.AmountUsed
	}
	return out
}

func smallPercent(share float64) string {
	if share < 0.01 {
		return "under 1%"
	}
	return percent(share)
}

func goalSummary(m sim.Model, answers []sim.Answer) string {
	var out []map[string]any
	for _, a := range answers {
		one := map[string]any{"number": a.Goal.Vary, "today": a.Now, "odds_of_reaching_it_today": percent(a.OddsNow)}
		if a.Need != nil {
			one["it_would_need_to_be"] = *a.Need
		} else {
			one["no_value_reaches_it"] = true
			one["best_odds"], one["best_at"] = percent(a.BestOdds), a.BestAt
		}
		out = append(out, one)
	}
	return compact(map[string]any{"currency": m.Currency, "answers": out,
		"note": "Each answer changes only that number and keeps the rest of the plan as it is."})
}

func stressSummary(m sim.Model, r sim.StressReport) string {
	brief := func(s sim.Summary) map[string]any {
		return map[string]any{
			"odds_of_earning_the_money_back": percent(s.PaybackOdds),
			"typical_cash_at_end":            units(s.CashEnd.P50),
			"typical_cash_needed":            units(s.CashNeededTypical),
		}
	}
	shocks := map[string]any{}
	for _, s := range r.Shocks {
		shocks[s.Label] = brief(s.Summary)
	}
	return compact(map[string]any{"currency": m.Currency, "as_planned": brief(r.Normal), "if": shocks})
}

// tools describes every tool. The model tool's description is written from the engine's own list
// of blocks, so the two can't disagree.
func tools() []anthropic.BetaToolUnionParam {
	str := map[string]any{"type": "string"}
	num := map[string]any{"type": "number"}
	object := func(props map[string]any) map[string]any {
		required := make([]string, 0, len(props))
		for k := range props {
			required = append(required, k)
		}
		slices.Sort(required)
		return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	}
	tool := func(name, description string, props map[string]any) anthropic.BetaToolUnionParam {
		required := make([]string, 0, len(props))
		for k := range props {
			required = append(required, k)
		}
		slices.Sort(required)
		return anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{
			Name: name, Description: anthropic.String(description), Strict: anthropic.Bool(true),
			InputSchema: anthropic.BetaToolInputSchemaParam{
				Properties: props, Required: required, ExtraFields: map[string]any{"additionalProperties": false},
			},
		}}
	}

	var kinds, fields []string
	for _, k := range sim.Kinds {
		kinds = append(kinds, k.Name)
		for _, f := range k.Fields {
			if !slices.Contains(fields, f.Name) {
				fields = append(fields, f.Name)
			}
		}
	}
	types := append(priors.BusinessTypes(), "other")

	value := object(map[string]any{
		"name": map[string]any{"type": "string", "enum": fields},
		"low":  num, "likely": num, "high": num,
		"source": map[string]any{"type": "string", "description": "A benchmark ID from look_up_benchmarks, such as P47, or empty for your own estimate. With an ID, the server puts in the benchmark's numbers itself."},
	})
	block := object(map[string]any{
		"id":       map[string]any{"type": "string", "description": "Short lower-case name, such as cases or rent. Other tools address numbers as id.name."},
		"kind":     map[string]any{"type": "string", "enum": kinds},
		"label":    map[string]any{"type": "string", "description": "What the user would call it, at most 60 characters."},
		"currency": map[string]any{"type": "string", "description": "Empty, or a different ISO 4217 code if this block's money is in another currency."},
		"season":   map[string]any{"type": "array", "items": num, "description": "Empty, or 12 demand multipliers for January to December: 1 normal, 0 closed."},
		"values":   map[string]any{"type": "array", "items": value},
	})

	return []anthropic.BetaToolUnionParam{
		tool(lookUpTool, "Benchmarks from real businesses for one business type, and a starting set of blocks with them filled in. "+
			"Call it once an idea's type is clear, before the first simulation. Returns ranges with IDs (cite them as [P47]), "+
			"how many similar businesses survive each year, and which numbers you still need to estimate.", map[string]any{
			"business_type": map[string]any{"type": "string", "enum": priors.BusinessTypes()},
			"country":       map[string]any{"type": "string", "description": "ISO 3166-1 alpha-3, such as FRA, or empty for the US."},
		}),
		tool(simulateTool, modelDescription(), map[string]any{
			"business_type": map[string]any{"type": "string", "enum": types},
			"country":       map[string]any{"type": "string", "description": "ISO 3166-1 alpha-3 where it operates, or empty if unknown."},
			"currency":      map[string]any{"type": "string", "description": "ISO 4217 code for where it operates, such as USD or EUR."},
			"start":         map[string]any{"type": "string", "description": "Opening day as YYYY-MM-DD, or empty to keep the current one (the first of next month for a new model)."},
			"months":        map[string]any{"type": "integer", "description": "How far ahead to look: 6 to 60. Use 24 unless there is a reason not to."},
			"blocks":        map[string]any{"type": "array", "items": block},
		}),
		tool(evidenceTool, "Record something that really happened, such as sales, website visits, or interview and poll answers. "+
			"The engine narrows that number's range with it (Bayesian updating) and reruns. Evidence stays with the idea. "+
			"Weights by source: sales 1, website 0.5, interviews 0.25, poll 0.1. "+
			"For a share such as conversion: count out of trials. For a volume such as jobs_per_month: count over months, or between from and to dates. "+
			"For an amount such as price: average of count observations, with sd if known. Use 0 or empty for fields that don't apply.", map[string]any{
			"target": map[string]any{"type": "string", "description": "The number, as block_id.name."},
			"source": map[string]any{"type": "string", "enum": []string{"sales", "website", "interviews", "poll"}},
			"count":  num, "trials": num, "months": num, "average": num, "sd": num,
			"from": map[string]any{"type": "string", "description": "First day counted, YYYY-MM-DD, or empty."},
			"to":   map[string]any{"type": "string", "description": "Last day counted, YYYY-MM-DD, or empty."},
			"note": map[string]any{"type": "string", "description": "What happened, in a few words."},
		}),
		tool(goalTool, "Work backwards from a goal: what would one number have to be, with everything else as planned? "+
			"Metrics: monthly_profit (at least target in month by_month), paid_back (everything earned back by month by_month; target 0), "+
			"hourly_pay (at least target per hour of the owner's work), cash_needed (never more than target of the owner's money). "+
			"odds is how sure: 0.5 for a typical outcome, 0.8 for a safe one.", map[string]any{
			"metric":   map[string]any{"type": "string", "enum": []string{"monthly_profit", "paid_back", "hourly_pay", "cash_needed"}},
			"target":   num,
			"by_month": map[string]any{"type": "integer", "description": "The month, for monthly_profit and paid_back; 0 otherwise."},
			"odds":     num,
			"vary":     map[string]any{"type": "array", "items": str, "description": "One to three numbers to solve for, each as block_id.name. Each gets its own answer."},
		}),
		tool(stressTool, "Replay the current model with one thing going wrong at a time: less demand, a slow season, a price war, "+
			"opening late, slow payers, dearer supplies, ads or running costs, and for a feature, a slow build, low adoption or a weak effect. "+
			"Shows how fragile the plan is. The results appear on the canvas.", map[string]any{}),
		tool(similarTool, "How US businesses like this one did with SBA-backed loans: the share whose loan was written off within five years, "+
			"in a calm year, a typical one and a downturn, from about a million real loans. US businesses only, not features. "+
			"Needs a model first. The answer appears on the canvas and stays with the idea, so call it again only if what you sent changes.", map[string]any{
			"amount":     map[string]any{"type": "number", "description": "The loan they'd need, in US dollars. If they haven't said, use the loan in the model, or else the typical cash needed."},
			"industry":   map[string]any{"type": "string", "description": "NAICS code, as many digits as you're sure of (2 to 6), or empty. The result names it in words: check it's right."},
			"state":      map[string]any{"type": "string", "description": "Two letters, such as GA, or empty if unknown."},
			"new":        map[string]any{"type": "boolean", "description": "True if it hasn't opened yet or is under two years old."},
			"franchise":  map[string]any{"type": "boolean"},
			"jobs":       map[string]any{"type": "integer", "description": "People working in it, the owner included, or 0 if unknown."},
			"legal_form": map[string]any{"type": "string", "enum": []string{"corporation", "individual", "partnership"}, "description": "corporation covers LLCs, and is the one to use if unknown. individual means a sole proprietor."},
		}),
	}
}

// modelDescription documents every block from the engine's own definitions.
func modelDescription() string {
	var s strings.Builder
	s.WriteString("Run 10,000 simulations of the whole business and update the canvas. Call it for the first description of an idea " +
		"and after any change, with the complete model every time. A model is a list of blocks; use as many as the business needs. " +
		"Every number is a range: low and high are rare but believable, likely is the most likely. Money is per month unless the name says otherwise, " +
		"shares run from 0 to 1, months count from opening day. Demand climbs over ramp_months, follows the season, and reacts to price. " +
		"Results include odds of earning the money back, cash needed, cash at the end, hours and pay per hour if there is a time block, " +
		"and which numbers matter most. A feature inside an existing product uses baseline, feature and effect blocks only.\n\nBlocks (* required):\n")
	for _, k := range sim.Kinds {
		fmt.Fprintf(&s, "- %s (%s): %s", k.Name, k.Role, k.Help)
		if k.Once {
			s.WriteString(" One at most.")
		}
		s.WriteString(" Values: ")
		for i, f := range k.Fields {
			if i > 0 {
				s.WriteString("; ")
			}
			s.WriteString(f.Name)
			if f.Required {
				s.WriteString("*")
			}
			s.WriteString(" ")
			s.WriteString(f.Help)
		}
		s.WriteString("\n")
	}
	return s.String()
}
