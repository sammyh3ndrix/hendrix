"""Fits the final repayment model and writes it, its test results and its model card."""

import json
import math

import polars as pl

from .loans import FIRST, HORIZON, finished, for_training
from .sba import (
    AS_OF,
    CHOOSING,
    ROOT,
    TERMS,
    TESTING,
    Line,
    Model,
    advantage,
    shift_to,
    shifted,
    test_years,
)

NAME = "sba-repayment"

# For codes the SBA's files don't name in full.
SECTORS = {
    "11": "Farming, forestry and fishing",
    "21": "Mining, oil and gas",
    "22": "Utilities",
    "23": "Construction",
    "31": "Manufacturing",
    "32": "Manufacturing",
    "33": "Manufacturing",
    "42": "Wholesale",
    "44": "Retail",
    "45": "Retail",
    "48": "Transport",
    "49": "Delivery and storage",
    "51": "Information and media",
    "52": "Finance and insurance",
    "53": "Real estate and rentals",
    "54": "Professional services",
    "55": "Company management",
    "56": "Business support services",
    "61": "Education",
    "62": "Health care and social services",
    "71": "Arts, entertainment and recreation",
    "72": "Hotels, restaurants and bars",
    "81": "Repairs, personal and other services",
    "92": "Public administration",
}


def build(version: str) -> None:
    scores, each = test_years(TESTING)
    loans = finished(pl.read_parquet(ROOT / "data/processed/sba_loans.parquet"), AS_OF)
    model = Model.fit(loans, for_training(loans))
    new = loans.filter("new_business")
    out = ROOT / "artifacts" / "models" / f"{NAME}-{version}"
    out.mkdir(parents=True, exist_ok=True)

    saved = as_json(model, loans, new, version)
    _write(out / "model.json", saved)
    # The API embeds its own copy, and a test fails if the two differ.
    _write(ROOT / "api/internal/repayment/model.json", saved)
    _write(ROOT / "api/internal/repayment/testdata/examples.json", examples(model))
    report = results(scores, each, loans, new, version)
    _write(out / "report.json", report)
    (out / "README.md").write_text(card(saved, report), encoding="utf8", newline="\n")
    print(f"wrote {out}")


def _write(path, value) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, indent=1) + "\n", encoding="utf8", newline="\n")


def _line(line: Line, average: float) -> dict:
    c = line.conditions
    return {
        "intercept": round(line.intercept, 6),
        "weights": {t: round(float(w), 6) for t, w in zip(TERMS, line.weights, strict=True)},
        "calm": round(c.calm, 4),
        "typical": round(c.typical, 4),
        "downturn": round(c.downturn, 4),
        "worst_year": c.worst_year,
        "average": round(average, 4),  # of the group, in a typical year
    }


def as_json(model: Model, loans: pl.DataFrame, new: pl.DataFrame, version: str) -> dict:
    low, high = (loans["log_amount"].quantile(q) for q in (0.01, 0.99))
    typical = model.risk(loans)["typical"]
    is_new = loans["new_business"].to_numpy()
    named = (
        loans.drop_nulls(["naics", "industry"])
        .group_by("naics", "industry")
        .len()
        .sort("len", "industry")
        .unique("naics", keep="last", maintain_order=True)
    )
    return {
        "version": f"{NAME}-{version}",
        "horizon_years": HORIZON,
        "loans": loans.height,
        "years": [loans["year"].min(), loans["year"].max()],
        "new": _line(model.new, float(typical[is_new].mean())),
        "existing": _line(model.existing, float(typical[~is_new].mean())),
        # Beyond these amounts there's little to learn from, so the edge is used instead.
        "amount": {"low": round(math.exp(low)), "high": round(math.exp(high))},
        # Used when someone hasn't said. The records' own "not reported" goes with lower risk, which
        # is about how forms were filled in, not about the business.
        "usual_jobs": round(math.exp(new["log_jobs"].median())),
        "industries": {k: round(v, 3) for k, v in sorted(model.risks.industry.ratios.items())},
        "names": dict(
            sorted((SECTORS | dict(named.select("naics", "industry").iter_rows())).items())
        ),
        "states": {k: round(v, 3) for k, v in sorted(model.risks.state.ratios.items())},
    }


def examples(model: Model) -> list[dict]:
    """Made-up businesses with this model's answers, so a test can hold the Go version to them."""
    made = [
        (50_000, "722511", "TX", True, False, 5, "corporation"),
        (150_000, "812112", "GA", True, True, 12, "corporation"),
        (15_000, "484110", "FL", True, False, 1, "individual"),
        (400_000, "621210", "CA", False, False, 9, "partnership"),
        (2_000_000, "721110", "WY", False, True, 40, "corporation"),
        (30_000, "54", "NY", True, False, 2, "individual"),
        (75_000, "", "", True, False, 3, "corporation"),
        (75_000, "999999", "ZZ", False, False, 3, "corporation"),
    ]
    keys = ("amount", "industry", "state", "new", "franchise", "jobs", "legal_form")
    rows = [dict(zip(keys, m, strict=True)) for m in made]
    risk = model.risk(
        pl.DataFrame(rows).select(
            pl.col("industry").alias("naics"),
            "state",
            pl.col("amount").log().alias("log_amount"),
            pl.col("new").alias("new_business"),
            pl.col("franchise").cast(pl.Float64),
            pl.col("jobs").log().alias("log_jobs"),
            (pl.col("legal_form") == "individual").cast(pl.Float64).alias("sole_owner"),
            (pl.col("legal_form") == "partnership").cast(pl.Float64).alias("partnership"),
        )
    )
    return [
        {"business": row, **{n: round(float(v[i]), 6) for n, v in risk.items() if n != "logistic"}}
        for i, row in enumerate(rows)
    ]


def results(scores, each, loans, new, version: str) -> dict:
    metrics = ["log_loss", "shape", "auc"]
    means = scores.group_by("loans", "model", maintain_order=True).agg(pl.col(metrics).mean())
    # Each year moved to its real average first, so this shows the ranking, not the economy.
    level = pl.concat(
        y.with_columns(
            fair=pl.Series(
                shifted(
                    y["logistic"].to_numpy(),
                    shift_to(y["logistic"].to_numpy(), y["written_off"].mean()),
                )
            )
        )
        for _, y in each.filter("new_business").group_by("year")
    )
    tenth = (pl.col("fair").rank("ordinal") * 10 / (pl.len() + 1)).floor().alias("tenth")
    tenths = level.group_by(tenth).agg(pl.col("fair", "written_off").mean()).sort("tenth")
    only_new = each.filter("new_business")
    ranges = scores.filter(pl.col("model").is_in(["calm", "typical", "downturn"])).pivot(
        "model", index=["year", "loans", "actual"], values="predicted"
    )
    return {
        "version": f"{NAME}-{version}",
        "trained_on": {
            "loans": loans.height,
            "new_businesses": new.height,
            "from": str(FIRST),
            "written_off": round(loans["written_off"].mean(), 4),
        },
        "chose_settings_on": CHOOSING,
        "tested_on": {"years": TESTING, "loans": each.height, "new_businesses": only_new.height},
        "scores": [_rounded(r) for r in means.iter_rows(named=True)],
        "advantage": {
            f"{group}, over {other}": advantage(rows, "logistic", other)
            for group, rows in (("all", each), ("new", only_new))
            for other in ("xgboost", "industry table")
        },
        "by_year": [_rounded(r) for r in ranges.iter_rows(named=True)],
        "written_off_by_tenth_of_risk": [
            {"estimated": round(e, 4), "actual": round(a, 4)} for _, e, a in tenths.iter_rows()
        ],
        "by_year_paid_out": [
            _rounded(r)
            for r in loans.group_by("year")
            .agg(pl.len().alias("loans"), pl.col("written_off").mean())
            .sort("year")
            .iter_rows(named=True)
        ],
    }


def _rounded(row: dict) -> dict:
    return {k: round(v, 4) if isinstance(v, float) else v for k, v in row.items()}


def _pct(x: float) -> str:
    return f"{x:.1%}"


def card(model: dict, report: dict) -> str:
    names = {
        "average": "Same average for everyone",
        "industry table": "Industry alone",
        "xgboost": "XGBoost",
        "logistic": "**Logistic regression (ships)**",
    }
    table = "\n".join(
        f"| {names[r['model']]} | {r['auc']:.3f} | {r['shape']:.4f} | {r['log_loss']:.4f} |"
        for r in report["scores"]
        if r["loans"] == "new" and r["model"] in names
    )
    years = "\n".join(
        f"| {r['year']} | {_pct(r['actual'])} | {_pct(r['calm'])} | {_pct(r['typical'])} "
        f"| {_pct(r['downturn'])} |"
        for r in report["by_year"]
        if r["loans"] == "new"
    )
    tenths = report["written_off_by_tenth_of_risk"]
    worst = model["new"]["worst_year"]
    trained, tested = report["trained_on"], report["tested_on"]
    inside = sum(
        r["calm"] <= r["actual"] <= r["downturn"] for r in report["by_year"] if r["loans"] == "new"
    )
    low, _, high = report["advantage"]["new, over xgboost"]
    all_low, _, all_high = report["advantage"]["all, over xgboost"]
    return f"""# SBA repayment model ({model["version"]})

*Written by `python -m hendrix_train.sba build`. Don't edit it by hand.*

**Answers:** of businesses like this one that got an SBA 7(a) loan, how many had it written off
within five years? It gives three answers, for a calm year, a typical one and a downturn.

**It isn't for lending decisions.** It's context for someone weighing up their own idea. It must
never be used to approve, refuse or price credit.

## What it uses

Loan amount, industry, state, new or existing business, franchise or not, number of jobs, and
legal form. Nothing about the borrower: names and addresses are deleted in the first cleaning step.

**Left out: the loan's term.** It gives the outcome away. Among 2010 to 2021 loans, 88% of
written-off ones have a term that isn't whole years, against 15% of the rest, so it seems to be
changed after a loan goes bad.

## What it learned from

{trained["loans"]:,} 7(a) loans paid out from {trained["from"][:4]} to September 2021
({trained["new_businesses"]:,} to new businesses), from the SBA's public files as of 30 September
2026. {_pct(trained["written_off"])} were written off within five years. Later loans are too young
to know.

## How it was tested

Each year from {tested["years"][0]} to {tested["years"][-1]} was predicted from what was known on
1 January of that year: {tested["loans"]:,} loans, {tested["new_businesses"]:,} to new businesses.
Settings were chosen on {report["chose_settings_on"][0]} to {report["chose_settings_on"][-1]}. The
later years also picked between XGBoost and logistic regression, by a rule set beforehand: XGBoost
ships only if it's clearly better.

One change came after the first look at those years. A check on 2007 showed the model overstated
how much risk varies between new businesses. New and existing businesses now get a set of weights
each, chosen on the {report["chose_settings_on"][0]} to {report["chose_settings_on"][-1]} loans.

New businesses, average of the test years:

| Model | Ranking (AUC, higher is better) | Loss at the right level (lower is better) | Loss (lower is better) |
|:---|---:|---:|---:|
{table}

AUC is how often it puts a loan that failed above one that didn't: 0.5 is a coin toss, 1 is
perfect. This is a modest signal, not a verdict. XGBoost wasn't better: logistic regression's
advantage is {low:+.5f} to {high:+.5f} for new businesses (a tie) and {all_low:+.5f} to
{all_high:+.5f} for all loans (95% ranges).

Of new businesses, the tenth it called safest had their loans written off {_pct(tenths[0]["actual"])} of the time, and the
riskiest tenth {_pct(tenths[-1]["actual"])} (the model
said {_pct(tenths[-1]["estimated"])}, once each year's average was set right).

## Why it gives a range

Risk depends as much on the economy as on the business, and no loan record says what the economy
will do. Loans from {worst} went far worse than any others. So the model gives a calm year (1 in 10
went better), a typical one, and one as bad as {worst}.

New businesses in the test years:

| Year | Written off | Calm | Typical | Downturn |
|---:|---:|---:|---:|---:|
{years}

The real rate was inside the range in {inside} of {len(tested["years"])} years. "Typical" was too
high in all of them: these were calm years, and the government made payments on many loans during
the pandemic.

## Limits

- These businesses got past a bank. Most new businesses never apply, so this isn't the failure rate
  of new businesses.
- US loans only.
- A business can close and still repay its loan, or fail to repay and stay open.
- Amounts aren't adjusted for inflation.
- If someone hasn't said how many jobs, it uses a typical {model["usual_jobs"]}. Industry and state fall back to
  average.
- Loans under ${model["amount"]["low"]:,} or over ${model["amount"]["high"]:,} are treated as if
  they were at that edge.
"""
