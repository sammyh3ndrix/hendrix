package agent

import (
	"context"
	"strings"
	"time"

	"github.com/sammyh3ndrix/hendrix/api/internal/repayment"
	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

// Demo stands in for Claude when no API key is set, so the app runs offline and in tests.
// It doesn't read the idea, and it says so.
type Demo struct {
	// Delay between words, so streaming looks real. Zero in tests.
	Delay time.Duration
}

func r(low, likely, high float64) sim.Range { return sim.Range{Low: low, Likely: likely, High: high} }

// DemoModel is a sample, not a judgement about anyone's idea. It opens on the first of next month.
func DemoModel(today time.Time) sim.Model {
	return sim.Model{
		BusinessType: "subscription", Country: "USA", Currency: "USD", Months: 24,
		Start:   firstOfNextMonth(today),
		Similar: &repayment.Business{Amount: 10_000, Industry: "713940", State: "GA", New: true, Jobs: 2, LegalForm: "corporation"},
		Blocks: []sim.Block{
			{ID: "members", Kind: "subscription", Label: "Members", Values: []sim.Value{
				{Name: "price", Range: r(15, 20, 30)},
				{Name: "new_customers_per_month", Range: r(5, 15, 40)},
				{Name: "monthly_churn", Range: r(0.03, 0.06, 0.12)},
				{Name: "unit_cost", Range: r(2, 4, 7)},
				{Name: "ramp_months", Range: r(1, 3, 6)},
			}},
			{ID: "costs", Kind: "fixed", Label: "Monthly costs", Values: []sim.Value{{Name: "per_month", Range: r(300, 600, 1200)}}},
			{ID: "setup", Kind: "startup", Label: "Start-up costs", Values: []sim.Value{{Name: "amount", Range: r(1000, 3000, 8000)}}},
		},
	}
}

func firstOfNextMonth(today time.Time) string {
	return time.Date(today.Year(), today.Month()+1, 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

const demoReply = "Demo mode: Claude isn't connected, so I haven't read your idea. " +
	"The chart uses sample numbers for a small monthly subscription. " +
	"The engine, the saving and the live updates are real. " +
	"Connect Claude and the numbers will come from your idea instead."

// Model names this agent in the usage log.
func (Demo) Model() string { return "demo" }

// Reply runs the real engine on the sample, keeping its opening day once it has one.
func (d Demo) Reply(ctx context.Context, t Turn) (store.Usage, error) {
	m := DemoModel(time.Now())
	if t.Current != nil && t.Current.Start != "" {
		m.Start = t.Current.Start
	}
	t.Status(runningStatus)
	if _, err := t.Simulate(ctx, m); err != nil {
		return store.Usage{}, err
	}
	for _, word := range strings.SplitAfter(demoReply, " ") {
		select {
		case <-ctx.Done():
			return store.Usage{}, ctx.Err()
		case <-time.After(d.Delay):
			t.Text(word)
		}
	}
	return store.Usage{}, nil
}
