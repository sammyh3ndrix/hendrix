package sim

import "slices"

// Role says what a kind of block does in a model.
type Role string

// The roles a block can have.
const (
	Revenue Role = "revenue"
	Cost    Role = "cost"
	Money   Role = "money"
	Time    Role = "time"
	Feature Role = "feature"
	Effect  Role = "effect"
)

// How real results update a number.
type learns int

const (
	never     learns = iota
	byRate           // so many out of so many
	byCount          // so many over some time
	byAverage        // the average of some observed amounts
)

// Numbers that tend to be wrong together are drawn together (see draw.go).
type group int

const (
	alone group = iota
	demandGroup
	spendingGroup
)

// Field is one number in a block. Every amount of money is in the block's currency, every share
// runs from 0 to 1, and every flow is per month unless its name says otherwise.
type Field struct {
	Name     string  `json:"name"`
	Min      float64 `json:"min"`
	Max      float64 `json:"max"`
	Required bool    `json:"required"`
	Money    bool    `json:"money"`
	Help     string  `json:"help"`

	learns learns
	group  group
}

// Kind is a type of building block.
type Kind struct {
	Name   string  `json:"name"`
	Role   Role    `json:"role"`
	Help   string  `json:"help"`
	Once   bool    `json:"once"` // at most one per model
	Fields []Field `json:"fields"`
}

// Limits that keep every total well inside what a float64 holds to the cent.
const (
	maxAmount = 1e9
	maxVolume = 1e8
)

func amount(name, help string) Field {
	return Field{Name: name, Max: maxAmount, Money: true, Help: help, learns: byAverage}
}
func volume(name, help string) Field {
	return Field{Name: name, Max: maxVolume, Help: help, learns: byCount, group: demandGroup}
}
func share(name, help string) Field { return Field{Name: name, Max: 1, Help: help, learns: byRate} }
func number(name string, limit float64, help string) Field {
	return Field{Name: name, Max: limit, Help: help}
}
func need(f Field) Field              { f.Required = true; return f }
func in(g group, f Field) Field       { f.group = g; return f }
func unlearned(f Field) Field         { f.learns = never; return f }
func learned(l learns, f Field) Field { f.learns = l; return f }

// Fields several revenue kinds share.
var (
	startsField = number("starts_month", 60, "Months after opening when this begins. Default 0.")
	rampField   = number("ramp_months", 60, "Months to climb steadily from nothing to the full level. Use it for almost every new business.")
	growthField = Field{Name: "monthly_growth", Min: -0.5, Max: 0.5, Help: "Growth per month on top, such as 0.02."}

	visitorsField       = volume("visitors_per_month", "People who see the offer: website visits or footfall. Use together with conversion, instead of a direct volume.")
	conversionField     = share("conversion", "Share of those visitors who buy.")
	costPerVisitorField = in(spendingGroup, amount("cost_per_visitor", "Advertising cost per visitor, if visitors are paid for."))

	elasticityField = Field{Name: "price_elasticity", Min: -10, Max: 0, Help: "How demand reacts to price: -2 means a 1% higher price loses 2% of sales. Leave out to use the default."}
	unitCostField   = in(spendingGroup, amount("unit_cost", "Cost of one unit: materials, shipping, packaging. Use this or gross_margin, not both."))
	marginField     = unlearned(share("gross_margin", "Share of the price left after the cost of one unit. Use this or unit_cost, not both."))
	feeField        = unlearned(share("fee_rate", "Share of each sale taken by payment providers or platforms."))
	hoursField      = learned(byAverage, number("hours_per_unit", 1000, "The owner's own hours per unit."))
	capacityField   = number("capacity_per_month", maxVolume, "The most units that can be made or served in a month.")
	paidAfterField  = number("paid_after_months", 24, "How long customers take to pay. Leave out if they pay on the spot.")
)

// Kinds is every block the engine knows.
var Kinds = []Kind{
	{Name: "sales", Role: Revenue, Help: "Things sold one at a time: products, meals, tickets.", Fields: []Field{
		need(amount("price", "What one unit sells for, without sales tax or VAT.")),
		volume("units_per_month", "Units sold in a normal month once established."),
		visitorsField, conversionField, costPerVisitorField, elasticityField, unitCostField, marginField, feeField, hoursField, capacityField,
		number("stock_months", 24, "Months of stock paid for before it sells."),
		paidAfterField, startsField, rampField, growthField,
	}},
	{Name: "subscription", Role: Revenue, Help: "Customers who pay every month until they leave.", Fields: []Field{
		need(amount("price", "What one customer pays per month, without sales tax or VAT.")),
		volume("new_customers_per_month", "Customers who join in a normal month once established."),
		need(share("monthly_churn", "Share of customers who leave each month.")),
		unlearned(volume("starting_customers", "Customers who already pay on day one.")),
		visitorsField, conversionField, costPerVisitorField, elasticityField,
		in(spendingGroup, amount("unit_cost", "Cost to serve one customer for a month. Use this or gross_margin, not both.")),
		marginField, feeField, learned(byAverage, number("hours_per_unit", 1000, "The owner's own hours per customer per month.")),
		paidAfterField, startsField, rampField, growthField,
	}},
	{Name: "service", Role: Revenue, Help: "Jobs, bookings or billed hours, limited by how many can be done.", Fields: []Field{
		need(amount("price", "What one job earns, without sales tax or VAT.")),
		volume("jobs_per_month", "Jobs customers ask for in a normal month once established."),
		visitorsField, conversionField, costPerVisitorField, elasticityField, unitCostField, marginField, feeField, hoursField, capacityField, paidAfterField, startsField, rampField, growthField,
	}},
	{Name: "marketplace", Role: Revenue, Help: "A cut of what other people sell to each other.", Fields: []Field{
		need(volume("orders_per_month", "Orders in a normal month once established.")),
		need(amount("order_value", "Average order between buyer and seller.")),
		need(share("take_rate", "Share of each order the platform keeps.")),
		in(spendingGroup, amount("unit_cost", "Cost per order: payment processing, support, refunds.")),
		hoursField, paidAfterField, startsField, rampField, growthField,
	}},
	{Name: "audience", Role: Revenue, Help: "Views paid for by ads, sponsors or affiliates.", Fields: []Field{
		need(volume("views_per_month", "Views, listens or readers in a normal month once established.")),
		need(amount("revenue_per_1000_views", "Earnings per 1,000 views.")),
		learned(byAverage, number("hours_per_month", 744, "The owner's hours per month making content.")),
		paidAfterField, startsField, rampField, growthField,
	}},
	{Name: "contracts", Role: Revenue, Help: "Larger deals won one by one, often after a long sales process.", Fields: []Field{
		need(volume("leads_per_month", "Serious conversations started in a normal month.")),
		need(share("win_rate", "Share of those that become a contract.")),
		need(amount("contract_value", "Value of one contract.")),
		number("sales_cycle_months", 36, "Months from first conversation to signature."),
		in(spendingGroup, amount("unit_cost", "Cost to deliver one contract. Use this or gross_margin, not both.")),
		marginField, hoursField, paidAfterField, startsField, rampField, growthField,
	}},

	{Name: "fixed", Role: Cost, Help: "A monthly cost that doesn't depend on sales: rent, software, insurance.", Fields: []Field{
		need(in(spendingGroup, amount("per_month", "Cost per month."))), startsField, endsField,
	}},
	{Name: "marketing", Role: Cost, Help: "A monthly advertising budget that isn't per visitor.", Fields: []Field{
		need(in(spendingGroup, amount("per_month", "Cost per month."))), startsField, endsField,
	}},
	{Name: "staff", Role: Cost, Help: "Employees. Not the owner: use owner_pay.", Fields: []Field{
		need(number("people", 10_000, "How many people, full-time equivalent.")),
		need(in(spendingGroup, amount("monthly_pay", "Gross pay per person per month."))),
		unlearned(share("payroll_rate", "Employer taxes and benefits on top of pay, as a share of pay.")), startsField, endsField,
	}},
	{Name: "sales_share", Role: Cost, Help: "A cost that rises and falls with all sales: rent as a share of sales, royalties, franchise fees.", Fields: []Field{
		need(unlearned(share("share_of_sales", "Share of all sales."))),
	}},
	{Name: "startup", Role: Cost, Help: "Money spent once: equipment, licences, deposits, building the product.", Fields: []Field{
		need(in(spendingGroup, amount("amount", "Total amount."))),
		number("month", 60, "Months after opening when it's paid. Default 0, before the first sale."),
	}},

	{Name: "savings", Role: Money, Once: true, Help: "The owner's money set aside for this. Gives the odds of running out.", Fields: []Field{
		need(unlearned(amount("amount", "Amount available."))),
	}},
	{Name: "loan", Role: Money, Help: "A loan received on opening day and repaid monthly.", Fields: []Field{
		need(unlearned(amount("amount", "Amount borrowed."))),
		need(unlearned(share("yearly_interest", "Interest rate per year."))),
		need(Field{Name: "term_months", Min: 1, Max: 360, Help: "Months to repay it."}),
	}},
	{Name: "owner_pay", Role: Money, Once: true, Help: "What the owner takes out each month. Only if they ask for it.", Fields: []Field{
		need(unlearned(amount("per_month", "Amount per month."))), startsField,
	}},
	{Name: "tax", Role: Money, Once: true, Help: "A rough tax on yearly profit, after earlier losses.", Fields: []Field{
		need(unlearned(share("rate", "Share of profit."))),
	}},
	{Name: "time", Role: Time, Once: true, Help: "The owner's hours. Gives what the business pays per hour.", Fields: []Field{
		number("available_per_week", 168, "Hours per week the owner can give."),
		learned(byAverage, number("other_per_week", 168, "Hours per week not tied to a sale: admin, marketing, travel.")),
		number("setup_hours", 100_000, "Hours of work before opening."),
	}},

	{Name: "baseline", Role: Feature, Once: true, Help: "An existing product, for judging a new feature: how it does without it.", Fields: []Field{
		need(unlearned(volume("users", "Active users today."))),
		need(unlearned(volume("new_users_per_month", "Users who join each month."))),
		need(share("monthly_churn", "Share of users who leave each month.")),
		need(amount("revenue_per_user", "Revenue per user per month.")),
		need(unlearned(share("gross_margin", "Share of revenue left after the cost of serving it."))),
	}},
	{Name: "feature", Role: Feature, Once: true, Help: "The new feature: what it costs and how fast users take it up.", Fields: []Field{
		need(number("people", 1000, "People building it, full-time equivalent.")),
		need(in(spendingGroup, amount("monthly_cost_per_person", "Full cost of one person per month."))),
		need(number("build_months", 48, "Months until launch. Include reviews and compliance.")),
		in(spendingGroup, amount("run_cost_per_month", "Upkeep, vendors and support per month after launch.")),
		need(in(demandGroup, share("adoption", "Share of users who end up using it."))),
		need(number("adoption_months", 60, "Months from launch until nine in ten of those users have started.")),
		unlearned(share("yearly_discount_rate", "The return the money could earn elsewhere, for net present value. Default 0.10.")),
	}},
	{Name: "fewer_cancellations", Role: Effect, Help: "Users of the feature stay longer.", Fields: []Field{
		need(unlearned(share("churn_cut", "How much lower churn is among users of the feature because of it: 0.1 turns 5% into 4.5%. Keen users stay longer anyway, so be modest."))),
	}},
	{Name: "extra_revenue", Role: Effect, Help: "Users of the feature pay more.", Fields: []Field{
		need(amount("per_user_per_month", "Extra revenue per user of the feature per month.")),
	}},
	{Name: "more_signups", Role: Effect, Help: "The feature brings in new users.", Fields: []Field{
		need(unlearned(Field{Name: "increase", Max: 10, Help: "Extra sign-ups as a share of today's: 0.05 is 5% more."})),
	}},
	{Name: "cost_saving", Role: Effect, Help: "The feature saves the company work or fees.", Fields: []Field{
		need(amount("saved_per_month", "Amount saved per month once fully taken up.")),
	}},
}

var endsField = number("ends_month", 60, "Months after opening when this stops. Leave out if it doesn't.")

// KindNamed finds a kind of block.
func KindNamed(name string) (Kind, bool) {
	i := slices.IndexFunc(Kinds, func(k Kind) bool { return k.Name == name })
	if i < 0 {
		return Kind{}, false
	}
	return Kinds[i], true
}

// Field finds one of the kind's numbers.
func (k Kind) Field(name string) (Field, bool) {
	i := slices.IndexFunc(k.Fields, func(f Field) bool { return f.Name == name })
	if i < 0 {
		return Field{}, false
	}
	return k.Fields[i], true
}

// volumeField is the direct way to state demand, for kinds that can also use visitors.
var volumeField = map[string]string{
	"sales": "units_per_month", "subscription": "new_customers_per_month", "service": "jobs_per_month",
	"marketplace": "orders_per_month", "audience": "views_per_month", "contracts": "leads_per_month",
}
