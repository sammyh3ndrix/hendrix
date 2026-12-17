package priors

import (
	"fmt"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
)

// Starter is where a model of one business type begins: the blocks it usually has, with every
// number that has a benchmark already filled in. Everything in ToEstimate depends on the idea
// itself, so it has to come from the conversation.
type Starter struct {
	BusinessType string      `json:"business_type"`
	Blocks       []sim.Block `json:"blocks"`
	ToEstimate   []string    `json:"to_estimate"` // addresses such as "products.price"
	Lookup
}

type part struct {
	id, kind, label string
	estimate        []string
	sourced         map[string]string // field → benchmark metric
}

// Every type gets a monthly cost block and a start-up block on top of these.
var starters = map[string][]part{
	"physical_product": {
		{"products", "sales", "Products", []string{"price", "units_per_month", "ramp_months"},
			map[string]string{"gross_margin": "gross_margin", "stock_months": "inventory_share"}},
		{"advertising", "sales_share", "Advertising", nil, map[string]string{"share_of_sales": "advertising_share"}},
	},
	"local_service": {
		{"jobs", "service", "Jobs", []string{"price", "jobs_per_month", "hours_per_unit", "ramp_months"},
			map[string]string{"gross_margin": "gross_margin"}},
		{"advertising", "sales_share", "Advertising", nil, map[string]string{"share_of_sales": "advertising_share"}},
	},
	"remote_service": {
		{"projects", "service", "Projects", []string{"price", "jobs_per_month", "hours_per_unit", "ramp_months"},
			map[string]string{"gross_margin": "gross_margin", "paid_after_months": "receivables_share"}},
		{"advertising", "sales_share", "Advertising", nil, map[string]string{"share_of_sales": "advertising_share"}},
	},
	"food_and_beverage": {
		{"orders", "sales", "Orders", []string{"price", "units_per_month", "ramp_months"},
			map[string]string{"gross_margin": "gross_margin", "stock_months": "inventory_share"}},
		{"rent", "sales_share", "Rent", nil, map[string]string{"share_of_sales": "rent_share"}},
	},
	"retail_store": {
		{"sales", "sales", "Sales", []string{"price", "units_per_month", "ramp_months"},
			map[string]string{"gross_margin": "gross_margin", "stock_months": "inventory_share"}},
		{"rent", "sales_share", "Rent", nil, map[string]string{"share_of_sales": "rent_share"}},
	},
	"subscription": {
		{"members", "subscription", "Members", []string{"price", "new_customers_per_month", "ramp_months"},
			map[string]string{"monthly_churn": "monthly_churn", "gross_margin": "gross_margin"}},
		{"advertising", "sales_share", "Advertising", nil, map[string]string{"share_of_sales": "advertising_share"}},
	},
	"marketplace": {
		{"orders", "marketplace", "Orders", []string{"orders_per_month", "order_value", "take_rate", "ramp_months"}, nil},
		{"advertising", "sales_share", "Advertising", nil, map[string]string{"share_of_sales": "advertising_share"}},
	},
	"software": {
		{"subscribers", "subscription", "Subscribers", []string{"price", "new_customers_per_month", "ramp_months"},
			map[string]string{"monthly_churn": "monthly_churn", "gross_margin": "gross_margin"}},
		{"advertising", "sales_share", "Advertising", nil, map[string]string{"share_of_sales": "advertising_share"}},
	},
	"content_creator": {
		{"views", "audience", "Views", []string{"views_per_month", "revenue_per_1000_views", "hours_per_month", "ramp_months"}, nil},
	},
}

var everyBusiness = []part{
	{"costs", "fixed", "Monthly costs", []string{"per_month"}, nil},
	{"setup", "startup", "Start-up costs", []string{"amount"}, nil},
}

// Start gives the starting point for a business type in a country (ISO 3166-1 alpha-3).
func Start(businessType, country string) (Starter, error) {
	l, err := Find(businessType, country)
	if err != nil {
		return Starter{}, err
	}
	byMetric := map[string]Benchmark{}
	for name, m := range data.BusinessTypes[businessType] {
		for _, b := range l.Benchmarks {
			if b.ID == m.ID {
				byMetric[name] = b
			}
		}
	}
	s := Starter{BusinessType: businessType, Lookup: l, Blocks: []sim.Block{}, ToEstimate: []string{}}
	for _, p := range append(append([]part{}, starters[businessType]...), everyBusiness...) {
		b := sim.Block{ID: p.id, Kind: p.kind, Label: p.label, Values: []sim.Value{}}
		for _, field := range []string{"gross_margin", "monthly_churn", "stock_months", "paid_after_months", "share_of_sales"} {
			metric, ok := p.sourced[field]
			if !ok {
				continue
			}
			bench, ok := byMetric[metric]
			if !ok {
				return Starter{}, fmt.Errorf("%s has no %s benchmark", businessType, metric)
			}
			b.Values = append(b.Values, sim.Value{Name: field, Range: bench.Range, Source: bench.ID, Fit: sim.Tenths})
		}
		for _, field := range p.estimate {
			s.ToEstimate = append(s.ToEstimate, p.id+"."+field)
		}
		s.Blocks = append(s.Blocks, b)
	}
	return s, nil
}
