# Turns the cleaned data into the ranges Hendrix uses when someone doesn't know a number.
#
#   Rscript analysis/build_priors.R 2026-12
#
# Writes artifacts/priors/priors-<version>.json. The method and its limits are explained in
# methodology.qmd, which reads the file this writes.

suppressPackageStartupMessages({
  library(arrow)
  library(jsonlite)
  library(survival)
})

version <- commandArgs(trailingOnly = TRUE)[1]
if (is.na(version) || !grepl("^\\d{4}-\\d{2}$", version)) stop("usage: build_priors.R YYYY-MM")

processed <- function(name) {
  as.data.frame(read_parquet(file.path("data/processed", paste0(name, ".parquet"))))
}
industries <- read.csv("analysis/business_types.csv", colClasses = "character")
benchmarks <- read.csv("analysis/benchmarks.csv")
business_types <- unique(industries$business_type)
codes_for <- function(type, list) {
  industries$industry[industries$business_type == type & industries$list == list]
}
stop_unless <- function(ok, message) if (!isTRUE(all(ok))) stop(message, call. = FALSE)

in_type <- function(codes, type, list = "naics") {
  grepl(paste0("^(", paste(codes_for(type, list), collapse = "|"), ")"), codes)
}

# --- Ranges ---------------------------------------------------------------------------------

# One range: 10% of cases fall below `low`, 10% above `high`, 5% above `p95`.
range_from <- function(quantile_at, distribution, source, note, spread, sample) {
  q <- quantile_at(c(0.1, 0.5, 0.9, 0.95))
  stop_unless(diff(q) > 0, paste("range out of order:", note))
  list(
    low = q[1], typical = q[2], high = q[3], p95 = q[4],
    distribution = distribution, spread = spread, sample = sample, source = source, note = note
  )
}

to_scale <- list(share = function(x) qlogis(pmin(pmax(x, 5e-4), 1 - 5e-4)), margin = identity)
from_scale <- list(share = plogis, margin = identity)

# Fits one range per business type from industry averages.
#
# Shares are fitted on the logit scale, so a range can't go below 0% or above 100%. A type with
# only two or three industries can't show its own spread, so its spread is pulled toward the
# average spread of all types (empirical Bayes, worth `prior_weight` industries).
fit_types <- function(data, list_name, value, weight, kind, source, note, sample, prior_weight = 3) {
  groups <- lapply(business_types, function(type) {
    rows <- data[data$industry %in% codes_for(type, list_name) & !is.na(data[[value]]), ]
    list(x = to_scale[[kind]](rows[[value]]), w = rows[[weight]])
  })
  names(groups) <- business_types
  groups <- groups[vapply(groups, function(g) length(g$x) >= 2, logical(1))]
  stop_unless(length(groups) > 0, paste("no data for", value))

  n <- vapply(groups, function(g) length(g$x), numeric(1))
  variance <- vapply(groups, function(g) var(g$x), numeric(1))
  pooled <- sum((n - 1) * variance) / sum(n - 1)

  Map(function(g, n, variance) {
    centre <- weighted.mean(g$x, g$w)
    sd <- sqrt(((n - 1) * variance + prior_weight * pooled) / (n - 1 + prior_weight))
    range_from(
      function(p) from_scale[[kind]](qnorm(p, centre, sd)),
      if (kind == "share") "logit-normal" else "normal",
      source, note, "between industries", sprintf(sample, n)
    )
  }, groups, n, variance)
}

irs <- processed("sole_proprietors")
public <- processed("public_companies")
mapped <- function(list) industries$industry[industries$list == list]
stop_unless(mapped("irs") %in% irs$industry, paste(
  "not in the IRS table:", toString(setdiff(mapped("irs"), irs$industry))
))
stop_unless(mapped("damodaran") %in% public$industry, paste(
  "not in Damodaran's tables:", toString(setdiff(mapped("damodaran"), public$industry))
))

IRS <- "IRS Statistics of Income, sole proprietorship returns, tax year 2023"
irs_range <- function(value, kind, note) {
  fit_types(irs, "irs", value, "businesses", kind, IRS, note, "%d industries")
}
public_range <- function(value, note) {
  public$equal <- 1
  fit_types(
    public, "damodaran", value, "equal", "share",
    "Aswath Damodaran, NYU Stern, US public companies", note, "%d industries"
  )
}

ranges <- list(
  gross_margin = irs_range("gross_margin", "share", paste(
    "Sales minus the cost of what was sold, as a share of sales. US one-person and",
    "owner-run businesses. Many service businesses report labor elsewhere, which raises this."
  )),
  net_margin = irs_range("net_margin", "margin", paste(
    "What's left after every expense, as a share of sales, before the owner pays themselves.",
    "US one-person and owner-run businesses."
  )),
  profitable_share = irs_range("profitable_share", "share",
    "Share of US one-person and owner-run businesses that made money in the year."
  ),
  advertising_share = irs_range("advertising_share", "share",
    "Advertising as a share of sales. Established businesses, so new ones usually spend more."
  ),
  rent_share = irs_range("rent_share", "share",
    "Rent for premises as a share of sales, averaged over businesses that pay none."
  ),
  inventory_share = public_range("inventory_share",
    "Money tied up in stock, as a share of yearly sales. Large public companies."
  ),
  receivables_share = public_range("receivables_share",
    "Unpaid customer invoices as a share of yearly sales. Large public companies."
  )
)
# Stock only matters to businesses that hold it.
ranges$inventory_share <- ranges$inventory_share[
  intersect(names(ranges$inventory_share), c("physical_product", "retail_store", "food_and_beverage"))
]

# Individual companies, from their SEC filings. Leaving out sales of $1 billion and up keeps them
# as close to small businesses as public companies get.
companies <- processed("sec_companies")
companies <- companies[companies$sales < 1e9, ]
# Centre and spread per type, ignoring extreme companies (median and interquartile range). Types
# with few companies lean on the average of all types, worth `prior_weight` companies.
company_spread <- function(value, transform, prior_weight = 10) {
  x <- transform(companies[[value]])
  groups <- lapply(business_types, function(t) {
    x[in_type(companies$sic, t, "sic") & is.finite(x)]
  })
  n <- lengths(groups)
  stop_unless(n >= 2, paste("too few companies for", value))
  variance <- vapply(groups, function(g) (IQR(g) / 1.349)^2, numeric(1))
  pooled <- sum((n - 1) * variance) / sum(n - 1)
  data.frame(
    row.names = business_types, n = n, centre = vapply(groups, median, numeric(1)),
    sd = sqrt(((n - 1) * variance + prior_weight * pooled) / (n - 1 + prior_weight))
  )
}

# The IRS gives the typical small business's gross margin, but only industry averages. How far
# apart individual businesses sit comes from the SEC companies instead.
margin_spread <- company_spread("gross_margin", function(m) {
  m[!is.na(m) & (m <= 0 | m >= 1)] <- NA
  qlogis(m)
})
for (type in names(ranges$gross_margin)) {
  old <- ranges$gross_margin[[type]]
  spread <- margin_spread[type, ]
  ranges$gross_margin[[type]] <- range_from(
    function(p) plogis(qnorm(p, qlogis(old$typical), spread$sd)),
    "logit-normal", paste0(IRS, "; spread from SEC filings, January to March 2026"), old$note,
    "between businesses", sprintf("%s, %d companies", old$sample, spread$n)
  )
}

growth <- company_spread("sales_growth", log1p)
ranges$sales_growth <- sapply(business_types, function(type) {
  range_from(
    function(p) expm1(qnorm(p, growth[type, "centre"], growth[type, "sd"])),
    "shifted log-normal", "SEC filings, January to March 2026",
    paste(
      "Yearly change in sales at established public companies with $1 million to $1 billion in",
      "sales. Not a guide to a new business's first years."
    ),
    "between businesses", sprintf("%d companies", growth[type, "n"])
  )
}, simplify = FALSE)

# Published churn figures are averages or medians for groups of companies by price.
churn <- benchmarks[benchmarks$metric == "monthly_churn", ]
churn_x <- qlogis(churn$value)
churn_range <- range_from(
  function(p) plogis(qnorm(p, mean(churn_x), sd(churn_x))),
  "logit-normal", "Baremetrics Open Benchmarks (2026) and ChartMogul (2022)",
  paste(
    "Share of customers who cancel each month. Software subscriptions only; subscription",
    "boxes and memberships may differ."
  ),
  "between price groups", sprintf("%d group figures", nrow(churn))
)
ranges$monthly_churn <- list(subscription = churn_range, software = churn_range)

# Littledata publishes how stores are spread out, so this one range covers real stores.
conversion <- benchmarks[benchmarks$metric == "online_conversion", ]
at <- as.numeric(sub("p", "", conversion$statistic)) / 100
miss <- function(par) {
  sum((log(qbeta(at, exp(par[1]), exp(par[2]))) - log(conversion$value))^2)
}
beta <- optim(c(0, 4), miss)
stop_unless(beta$convergence == 0 && beta$value < 0.1, "conversion: no Beta curve fits")
shape <- exp(beta$par)
conversion_range <- range_from(
  function(p) qbeta(p, shape[1], shape[2]), "beta", "Littledata (2026)",
  paste(
    "Share of online store visits (sessions, not people) that end in a purchase. Shopify",
    "stores that already sell, so a brand-new store is likely lower."
  ),
  "between businesses", "461 stores"
)
conversion_range$shape <- shape
ranges$online_conversion <- list(physical_product = conversion_range, retail_store = conversion_range)

# --- US survival, from Census counts ----------------------------------------------------------

closures <- processed("us_firm_closures")
closures <- closures[closures$age >= 1 & !is.na(closures$firms) & !is.na(closures$closed), ]
last_year <- max(closures$year)
recent <- closures[closures$year > last_year - 10, ]

# Share of firms still open after each year: the product of each year's chance of staying open.
# `firms` counts firms that made it to that age, so firms + closed is how many could have.
survival_curve <- function(rows) {
  firms <- tapply(rows$firms, rows$age, sum)
  closed <- tapply(rows$closed, rows$age, sum)
  stop_unless(identical(names(firms), as.character(1:5)), "survival needs ages 1 to 5")
  cumprod(firms / (firms + closed))
}
us_survival <- function(rows) {
  by_year <- vapply(split(rows, rows$year), survival_curve, numeric(5))
  typical <- survival_curve(rows)
  list(
    years = 1:5, survived = unname(typical),
    worst_year = unname(apply(by_year, 1, min)), best_year = unname(apply(by_year, 1, max)),
    firms_started = sum(rows$firms[rows$age == 1] + rows$closed[rows$age == 1])
  )
}
survival_us <- c(
  list(all = us_survival(recent)),
  sapply(business_types, function(t) us_survival(recent[in_type(recent$naics, t), ]), simplify = FALSE)
)

# The BLS follows workplaces, not firms, but for 30 years. Each step averages the ten newest groups.
workplaces <- processed("us_workplace_survival")
workplaces <- workplaces[!is.na(workplaces$kept_from_last_year), ]
long_run <- cumprod(vapply(1:20, function(age) {
  kept <- workplaces[workplaces$age == age, ]
  mean(head(kept$kept_from_last_year[order(-kept$opened)], 10))
}, numeric(1)))
stop_unless(
  abs(long_run[5] - survival_us$all$survived[5]) < 0.05,
  "BLS and Census disagree about five-year survival"
)

# --- Survival by country, from Eurostat and the OECD -------------------------------------------

# The chance of making it from one birthday to the next, following the same group of businesses
# from one year's figures to the next year's, using the newest pair available.
country_curve <- function(rows) {
  value <- function(year, age) {
    if (age == 0) return(1)
    v <- rows$survived[rows$year == year & rows$age == age]
    if (length(v) == 1) v else NA_real_
  }
  step <- function(age) {
    for (year in sort(unique(rows$year[rows$age == age]), decreasing = TRUE)) {
      kept <- value(year, age) / value(year - 1, age - 1)
      if (!is.na(kept) && kept > 0 && kept <= 1) return(c(kept, year))
    }
    c(NA, NA)
  }
  steps <- vapply(1:5, step, numeric(2))
  if (anyNA(steps)) return(NULL)
  list(survived = cumprod(steps[1, ]), oldest_figure = min(steps[2, ]))
}

eu <- processed("survival_eurostat")
oecd <- processed("survival_oecd")
eu$source <- "Eurostat"
oecd$source <- "OECD"
# Both publish a whole-economy figure, on an older and a newer industry list. The newer one
# starts in 2022, so ages 4 and 5 still come from the older list.
whole_economy <- rbind(
  transform(eu[eu$industry == "total", ], rank = 1),
  transform(oecd[oecd$industry == "BTSXO_S94", ], rank = 2),
  transform(oecd[oecd$industry == "BTSX642", ], rank = 3),
  transform(oecd[oecd$industry == "_T", ], rank = 4)
)
whole_economy <- whole_economy[order(whole_economy$rank), ]
whole_economy <- whole_economy[!duplicated(whole_economy[c("country", "year", "age")]), ]
by_country <- lapply(split(whole_economy, whole_economy$country), country_curve)
by_country <- Filter(Negate(is.null), by_country)
stop_unless(length(by_country) >= 25, "fewer than 25 countries have a survival curve")

by_industry <- rbind(eu, oecd)
by_industry <- by_industry[!duplicated(by_industry[c("country", "industry", "year", "age")]), ]
for (country in names(by_country)) {
  here <- by_industry[by_industry$country == country, ]
  types <- lapply(business_types, function(type) {
    curves <- lapply(codes_for(type, "nace"), function(code) {
      country_curve(here[here$industry == code, ])$survived
    })
    curves <- Filter(Negate(is.null), curves)
    if (length(curves)) Reduce(`+`, curves) / length(curves)
  })
  names(types) <- business_types
  by_country[[country]]$by_type <- Filter(Negate(is.null), types)
}

# --- Loan repayment, from SBA records -----------------------------------------------------------

# A loan can end two ways, repaid or written off, and many are still open. Competing-risks
# survival analysis (Aalen-Johansen) handles all three; a plain share of finished loans would
# overcount failures, because bad loans end sooner.
loans <- processed("sba_loans")
loans <- loans[!is.na(loans$new_business) & loans$new_business & loans$disbursed >= as.Date("2010-01-01"), ]
loans$event <- factor(loans$outcome, levels = c("open", "repaid", "charged_off"))
loans$years <- pmax(loans$years, 1 / 365)

written_off <- function(rows) {
  fit <- summary(survfit(Surv(years, event) ~ 1, data = rows), times = 1:7, extend = FALSE)
  at <- which(fit$states == "charged_off")
  stop_unless(length(fit$time) == 7, "fewer than 7 years of loans")
  list(
    years = 1:7, written_off = fit$pstate[, at],
    low = fit$lower[, at], high = fit$upper[, at], loans = nrow(rows)
  )
}
loan_risk <- c(
  list(all = written_off(loans)),
  sapply(business_types, function(t) {
    written_off(loans[!is.na(loans$naics) & in_type(loans$naics, t), ])
  }, simplify = FALSE)
)

# --- New businesses per 1,000 adults -------------------------------------------------------------

density <- processed("new_business_density")
density <- density[order(density$country, -density$year), ]
density <- density[!duplicated(density$country) & density$year >= max(density$year) - 5, ]
new_businesses <- lapply(split(density, density$country), function(r) {
  list(per_1000_adults = r$new_per_1000, year = r$year)
})

# --- Checks, then write ---------------------------------------------------------------------------

for (metric in names(ranges)) for (r in ranges[[metric]]) {
  limits <- if (metric %in% c("net_margin", "sales_growth")) c(-1, 2) else c(0, 1)
  stop_unless(c(r$low, r$p95) >= limits[1] & c(r$low, r$p95) <= limits[2], paste(metric, "impossible"))
}
for (s in c(survival_us, by_country)) {
  ok <- all(s$survived > 0.1, s$survived < 1, diff(s$survived) <= 0)
  stop_unless(ok, "impossible survival curve")
}
stop_unless(
  vapply(loan_risk, function(r) all(diff(r$written_off) >= 0) && max(r$written_off) < 0.5, logical(1)),
  "impossible loan risk"
)

types <- sapply(business_types, function(type) {
  Filter(Negate(is.null), lapply(ranges, function(metric) metric[[type]]))
}, simplify = FALSE)
# IDs are what Claude cites. They hold within one version, which every saved run records.
next_id <- 0
for (type in names(types)) for (metric in names(types[[type]])) {
  next_id <- next_id + 1
  types[[type]][[metric]] <- c(id = paste0("P", next_id), types[[type]][[metric]])
}

manifest <- read_json("artifacts/priors/manifest.json")
out <- file.path("artifacts/priors", paste0("priors-", version, ".json"))
write_json(list(
  version = version,
  range = list(low = 0.1, typical = 0.5, high = 0.9, p95 = 0.95),
  business_types = types,
  survival = list(
    us = survival_us, us_workplaces = list(years = 1:20, survived = long_run), us_years = c(last_year - 9, last_year), countries = by_country
  ),
  sba_loans = loan_risk,
  new_businesses = new_businesses,
  inputs = lapply(manifest, function(f) f[c("url", "downloaded", "sha256")])
), out, auto_unbox = TRUE, pretty = TRUE, digits = 5)
cat("wrote", out, "with", next_id, "ranges and", length(by_country), "countries\n")
