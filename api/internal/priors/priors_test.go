package priors

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
)

// The embedded copy must be the newest file the data foundation wrote.
func TestCopyIsCurrent(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "artifacts", "priors")
	newest, err := filepath.Glob(filepath.Join(dir, "priors-*.json"))
	if err != nil || len(newest) == 0 {
		t.Skip("artifacts/priors isn't here")
	}
	want, err := os.ReadFile(newest[len(newest)-1])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(want, raw) {
		t.Errorf("api/internal/priors/priors.json is out of date: run task data:priors")
	}
}

func TestEveryTypeLooksUp(t *testing.T) {
	if len(BusinessTypes()) != 9 {
		t.Fatalf("types = %v", BusinessTypes())
	}
	for _, kind := range BusinessTypes() {
		for _, country := range []string{"", "FRA", "NGA"} {
			l, err := Find(kind, country)
			if err != nil {
				t.Fatal(err)
			}
			if len(l.Benchmarks) < 6 || len(l.Survival) < 2 || len(l.LoanWriteOffs) == 0 {
				t.Errorf("%s in %q is thin: %+v", kind, country, l)
			}
			for _, b := range l.Benchmarks {
				r := b.Range
				if !(r.Low <= r.Likely && r.Likely <= r.High) || math.IsNaN(r.Low) {
					t.Errorf("%s %s: %+v", kind, b.ID, b)
				}
			}
		}
	}
	if _, err := Find("spaceship", ""); err == nil {
		t.Error("an unknown type was found")
	}
}

// The engine must draw what the benchmark says: 1 in 10 below the low end, 1 in 10 above the high.
func TestRangesMatchTheBenchmarks(t *testing.T) {
	one := sim.Range{Low: 1, Likely: 1, High: 1}
	for _, kind := range BusinessTypes() {
		l, _ := Find(kind, "FRA")
		for _, b := range l.Benchmarks {
			if b.Field == "net_margin" || b.Field == "profitable_share" {
				continue
			}
			value := sim.Value{Name: b.Field, Range: b.Range, Fit: sim.Tenths}
			sales := sim.Block{ID: "a", Kind: "sales", Label: "a", Values: []sim.Value{{Name: "price", Range: one}}}
			target := "a." + b.Field
			switch b.Kind {
			case "subscription":
				sales.Kind = "subscription"
				sales.Values = append(sales.Values, sim.Value{Name: "new_customers_per_month", Range: one}, value)
			case "sales_share":
				sales.Values = append(sales.Values, sim.Value{Name: "units_per_month", Range: one})
				target = "b." + b.Field
			default:
				if b.Field == "conversion" {
					sales.Values = append(sales.Values, sim.Value{Name: "visitors_per_month", Range: one}, value)
				} else {
					sales.Values = append(sales.Values, sim.Value{Name: "units_per_month", Range: one}, value)
				}
			}
			m := sim.Model{Currency: "USD", Start: "2027-01-01", Months: 6, Blocks: []sim.Block{sales}}
			if b.Kind == "sales_share" {
				m.Blocks = append(m.Blocks, sim.Block{ID: "b", Kind: "sales_share", Label: "b", Values: []sim.Value{value}})
			}
			lo, mid, hi, err := sim.Drawn(m, target)
			if err != nil {
				t.Fatalf("%s %s: %v", kind, b.ID, err)
			}
			for _, pair := range [][2]float64{{lo, b.Range.Low}, {mid, b.Range.Likely}, {hi, b.Range.High}} {
				if math.Abs(pair[0]-pair[1]) > 0.01*(b.Range.High-b.Range.Low)+1e-6 {
					t.Errorf("%s %s: draws %.4f / %.4f / %.4f, benchmark %+v", kind, b.ID, lo, mid, hi, b.Range)
					break
				}
			}
		}
	}
}

func TestWidening(t *testing.T) {
	// Churn comes from group averages, so it's widened. Conversion is from single stores, so it isn't.
	churn, _ := ByID("subscription", "", "P47")
	if churn.Widened == "" || churn.Range.Low >= 0.03447 || churn.Range.High <= 0.1008 {
		t.Errorf("churn = %+v", churn)
	}
	conv, _ := ByID("retail_store", "", "P39")
	if conv.Widened != "" || conv.Range.Low != 0.00308 {
		t.Errorf("conversion = %+v", conv)
	}
	abroad, _ := ByID("retail_store", "FRA", "P39")
	if abroad.Widened == "" || abroad.Range.Low >= conv.Range.Low {
		t.Errorf("conversion in France = %+v", abroad)
	}
	// Stock is a share of a year's sales at cost: 11.24% of sales at a 50.07% margin is 2.7 months.
	stock, _ := ByID("retail_store", "", "P36")
	if stock.Field != "stock_months" || math.Abs(stock.Range.Likely-12*0.1124/(1-0.5007)) > 0.2 {
		t.Errorf("stock = %+v", stock)
	}
}
