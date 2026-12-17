package fx

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

const sample = `<?xml version="1.0" encoding="UTF-8"?>
<gesmes:Envelope xmlns:gesmes="http://www.gesmes.org/xml/2002-08-01" xmlns="http://www.ecb.int/vocabulary/2002-08-01/eurofxref">
<Cube><Cube time='2026-12-16'>
<Cube currency='USD' rate='1.0704'/><Cube currency='JPY' rate='173.42'/><Cube currency='GBP' rate='0.83885'/>
<Cube currency='CHF' rate='0.9326'/><Cube currency='SEK' rate='11.3685'/><Cube currency='NOK' rate='10.8365'/>
<Cube currency='PLN' rate='4.4683'/><Cube currency='CAD' rate='1.5461'/><Cube currency='AUD' rate='1.6723'/>
<Cube currency='INR' rate='98.5785'/>
</Cube></Cube></gesmes:Envelope>`

func TestConvert(t *testing.T) {
	calls, broken := 0, false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if broken {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(sample))
	}))
	defer srv.Close()
	r, ctx := New(srv.URL), context.Background()

	rate, date, err := r.Convert(ctx, "EUR", "USD")
	if err != nil || rate != 1.0704 || date != "2026-12-16" {
		t.Fatalf("EUR to USD = %v on %q (%v)", rate, date, err)
	}
	// One pound is 1.0704 / 0.83885 dollars.
	if rate, _, _ := r.Convert(ctx, "GBP", "USD"); math.Abs(rate-1.27603) > 1e-5 {
		t.Errorf("GBP to USD = %v", rate)
	}
	if _, _, err := r.Convert(ctx, "NGN", "USD"); !errors.Is(err, ErrUnknown) {
		t.Errorf("naira: %v", err)
	}
	if calls != 1 {
		t.Errorf("fetched %d times, want once", calls)
	}
	// If the ECB is down later, the last rates still work.
	broken, r.fetched = true, r.fetched.Add(-2*keep)
	if rate, _, err := r.Convert(ctx, "EUR", "JPY"); err != nil || rate != 173.42 {
		t.Errorf("with the ECB down: %v, %v", rate, err)
	}
	if _, _, err := New(srv.URL).Convert(ctx, "EUR", "JPY"); err == nil {
		t.Error("no rates at all should fail")
	}
}
