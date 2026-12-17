// Package fx turns one currency into another with the European Central Bank's daily reference
// rates: free to reuse with the source named, about 30 currencies, updated each working day.
package fx

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// DailyURL is the ECB's file of today's rates.
const DailyURL = "https://www.ecb.europa.eu/stats/eurofxref/eurofxref-daily.xml"

// Source names where the rates come from, wherever they're shown.
const Source = "European Central Bank euro foreign exchange reference rates"

const keep = 6 * time.Hour

// ErrUnknown means the ECB doesn't publish that currency.
var ErrUnknown = errors.New("no reference rate for that currency")

// Rates fetches and caches the rates. The zero value is not usable: use New.
type Rates struct {
	url    string
	client *http.Client

	mu      sync.Mutex
	date    string
	perEuro map[string]float64
	fetched time.Time
}

// New makes a cache that reads from url.
func New(url string) *Rates {
	return &Rates{url: url, client: &http.Client{Timeout: 10 * time.Second}}
}

// Convert gives how much one unit of `from` is worth in `to`, and the date of the rates.
func (r *Rates) Convert(ctx context.Context, from, to string) (float64, string, error) {
	if from == to {
		return 1, "", nil
	}
	perEuro, date, err := r.load(ctx)
	if err != nil {
		return 0, "", err
	}
	a, okA := perEuro[from]
	b, okB := perEuro[to]
	if !okA || !okB {
		return 0, date, fmt.Errorf("%w: %s to %s", ErrUnknown, from, to)
	}
	return b / a, date, nil
}

func (r *Rates) load(ctx context.Context) (map[string]float64, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.perEuro != nil && time.Since(r.fetched) < keep {
		return r.perEuro, r.date, nil
	}
	perEuro, date, err := r.fetch(ctx)
	if err != nil {
		if r.perEuro != nil { // yesterday's rates beat none
			return r.perEuro, r.date, nil
		}
		return nil, "", err
	}
	r.perEuro, r.date, r.fetched = perEuro, date, time.Now()
	return perEuro, date, nil
}

func (r *Rates) fetch(ctx context.Context) (map[string]float64, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url, nil)
	if err != nil {
		return nil, "", err
	}
	res, err := r.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("fetch exchange rates: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("fetch exchange rates: %s", res.Status)
	}
	var doc struct {
		Days []struct {
			Time  string `xml:"time,attr"`
			Rates []struct {
				Currency string `xml:"currency,attr"`
				Rate     string `xml:"rate,attr"`
			} `xml:"Cube"`
		} `xml:"Cube>Cube"`
	}
	if err := xml.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&doc); err != nil {
		return nil, "", fmt.Errorf("read exchange rates: %w", err)
	}
	if len(doc.Days) == 0 {
		return nil, "", errors.New("read exchange rates: none in the file")
	}
	perEuro := map[string]float64{"EUR": 1}
	for _, c := range doc.Days[0].Rates {
		if v, err := strconv.ParseFloat(c.Rate, 64); err == nil && v > 0 {
			perEuro[c.Currency] = v
		}
	}
	if len(perEuro) < 10 {
		return nil, "", errors.New("read exchange rates: too few in the file")
	}
	return perEuro, doc.Days[0].Time, nil
}
