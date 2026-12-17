package priors

import (
	"strings"
	"testing"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
)

// Every starting point runs once its estimates are filled in.
func TestEveryStarterRuns(t *testing.T) {
	for _, kind := range BusinessTypes() {
		s, err := Start(kind, "GBR")
		if err != nil {
			t.Fatal(err)
		}
		if len(s.ToEstimate) < 3 {
			t.Errorf("%s: only %v to estimate", kind, s.ToEstimate)
		}
		for _, target := range s.ToEstimate {
			id, name, _ := strings.Cut(target, ".")
			for i := range s.Blocks {
				if s.Blocks[i].ID == id {
					v := sim.Range{Low: 10, Likely: 20, High: 40}
					if name == "take_rate" {
						v = sim.Range{Low: 0.05, Likely: 0.1, High: 0.15}
					}
					s.Blocks[i].Values = append(s.Blocks[i].Values, sim.Value{Name: name, Range: v})
				}
			}
		}
		m := sim.Model{BusinessType: kind, Country: "GBR", Currency: "GBP", Start: "2027-02-01", Months: 24, Blocks: s.Blocks}
		r, err := sim.Run(m, 1)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if len(r.Drivers) == 0 {
			t.Errorf("%s: no drivers", kind)
		}
	}
}
