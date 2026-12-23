package repayment

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"testing"
)

// The Go version must give the answers the model gave in Python when it was fitted.
func TestMatchesPython(t *testing.T) {
	b, err := os.ReadFile("testdata/examples.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []struct {
		Business                Business
		Calm, Typical, Downturn float64
	}
	if err := json.Unmarshal(b, &examples); err != nil || len(examples) < 5 {
		t.Fatalf("%d examples, %v", len(examples), err)
	}
	for _, e := range examples {
		got, err := Estimate(e.Business)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]float64{{got.Calm, e.Calm}, {got.Typical, e.Typical}, {got.Downturn, e.Downturn}} {
			if math.Abs(pair[0]-pair[1]) > 0.0005 {
				t.Errorf("%+v: got %+v, Python says %v", e.Business, got, e)
				break
			}
		}
	}
}

func TestEveryAnswerIsPossibleAndInOrder(t *testing.T) {
	for code := range model.Industries {
		for _, amount := range []float64{1, 20_000, 500_000, 1e9} {
			r, err := Estimate(Business{Amount: amount, Industry: code, State: "CA", New: true})
			if err != nil || !(0 < r.Calm && r.Calm < r.Typical && r.Typical < r.Downturn && r.Downturn < 1) {
				t.Fatalf("%s, %v: %+v %v", code, amount, r, err)
			}
		}
	}
}

func TestNamesTheIndustry(t *testing.T) {
	for code, want := range map[string]string{
		"722511": "Full-Service Restaurants", "7225": "Hotels, restaurants and bars",
		"722599": "Hotels, restaurants and bars", "": "", "7": "", "99": "",
	} {
		if r, _ := Estimate(Business{Amount: 50_000, Industry: code}); r.Industry != want {
			t.Errorf("%q = %q, want %q", code, r.Industry, want)
		}
	}
	if !KnowsState("ga") || KnowsState("ZZ") || KnowsState("") {
		t.Error("states are wrong")
	}
	if r, _ := Estimate(Business{Amount: 50_000}); r.Average <= 0 || r.Years[0] != 2001 || r.Years[1] < 2020 {
		t.Errorf("%+v", r)
	}
}

func TestGapsAndEdges(t *testing.T) {
	known, _ := Estimate(Business{Amount: 50_000, New: true, Jobs: int(model.UsualJobs)})
	if unknown, _ := Estimate(Business{Amount: 50_000, New: true}); unknown != known {
		t.Errorf("not saying how many jobs changed the answer: %+v, %+v", unknown, known)
	}
	if r, _ := Estimate(Business{Amount: 1e9}); r.AmountUsed != model.Amount.High {
		t.Errorf("used %v", r.AmountUsed)
	}
	// A longer code nobody has seen falls back to its 4-digit industry.
	a, _ := Estimate(Business{Amount: 50_000, Industry: "722599"})
	if b, _ := Estimate(Business{Amount: 50_000, Industry: "7225"}); a != b {
		t.Errorf("722599 = %+v, 7225 = %+v", a, b)
	}
	for _, amount := range []float64{0, -5, math.NaN(), math.Inf(1)} {
		if _, err := Estimate(Business{Amount: amount}); !errors.Is(err, ErrAmount) {
			t.Errorf("%v: %v", amount, err)
		}
	}
}
