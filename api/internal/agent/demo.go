package agent

import (
	"context"
	"strings"
	"time"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

// Demo stands in for Claude when no API key is set, so the app runs offline and in tests.
// It doesn't read the idea, and it says so.
type Demo struct {
	// Delay between words, so streaming looks real. Zero in tests.
	Delay time.Duration
}

// DemoAssumptions are sample numbers, not a judgement about anyone's idea.
var DemoAssumptions = sim.Assumptions{
	Currency: "USD", Months: 24,
	Price:                   sim.Range{Low: 15, Likely: 20, High: 30},
	NewCustomersPerMonth:    sim.Range{Low: 5, Likely: 15, High: 40},
	MonthlyChurn:            sim.Range{Low: 0.03, Likely: 0.06, High: 0.12},
	VariableCostPerCustomer: sim.Range{Low: 2, Likely: 4, High: 7},
	FixedCostsPerMonth:      sim.Range{Low: 300, Likely: 600, High: 1200},
	StartupCost:             sim.Range{Low: 1000, Likely: 3000, High: 8000},
}

const demoReply = "Demo mode: Claude isn't connected, so I haven't read your idea. " +
	"The chart uses sample numbers for a small monthly subscription. " +
	"The engine, the saving and the live updates are real. " +
	"Connect Claude and the numbers will come from your idea instead."

// Model names this agent in the usage log.
func (Demo) Model() string { return "demo" }

// Reply runs the real engine on sample assumptions.
func (d Demo) Reply(ctx context.Context, t Turn) (store.Usage, error) {
	t.Status(runningStatus)
	if _, err := t.Simulate(ctx, DemoAssumptions); err != nil {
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
