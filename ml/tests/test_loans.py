import json
from datetime import date
from pathlib import Path

import numpy as np
import polars as pl
import pytest

from hendrix_train.loans import FEATURES, RiskTable, finished, for_training
from hendrix_train.sba import Conditions, Model, shifted, terms

ROOT = Path(__file__).parents[2]


def records(n: int, **changes) -> pl.DataFrame:
    row = {
        "program": "7a",
        "amount": 50_000.0,
        "disbursed": date(2015, 6, 1),
        "outcome": "repaid",
        "years": 6.0,
        "naics": "722511",
        "industry": "Full-Service Restaurants",
        "state": "TX",
        "new_business": True,
        "legal_form": "corporation",
        "franchise": False,
        "jobs": 4.0,
        **changes,
    }
    return pl.DataFrame({k: v if isinstance(v, list) else [v] * n for k, v in row.items()}).select(
        pl.int_range(pl.len()).alias("loan"), pl.all()
    )


@pytest.fixture(scope="module")
def made_up() -> pl.DataFrame:
    """Loans where trucking fails more than dentistry, small loans more than big, and 2007 most."""
    rng = np.random.default_rng(1)
    n = 60_000
    naics = rng.choice(["484110", "621210"], n)
    amount = np.exp(rng.normal(11, 1, n))
    year = rng.choice([2005, 2007, 2010], n)
    new = rng.random(n) < 0.5
    z = (
        -3
        + 0.6 * new
        + 1.2 * (naics == "484110")
        - 0.5 * (np.log(amount) - 11)
        + 1.5 * (year == 2007)
    )
    bad = rng.random(n) < 1 / (1 + np.exp(-z))
    return finished(
        records(
            n,
            naics=naics.tolist(),
            new_business=new.tolist(),
            amount=amount.tolist(),
            disbursed=[date(int(y), 6, 1) for y in year],
            outcome=np.where(bad, "charged_off", "repaid").tolist(),
            years=np.where(bad, 2.0, 6.0).tolist(),
        ),
        date(2026, 9, 30),
    )


def test_only_loans_with_five_full_years_count():
    days = [date(2000, 12, 31), date(2015, 1, 1), date(2020, 12, 31), date(2021, 1, 1)]
    kept = finished(records(4, disbursed=days), date(2026, 1, 1))
    assert kept["loan"].to_list() == [1, 2]
    assert finished(records(2, program=["7a", "504"]), date(2026, 1, 1)).height == 1
    assert finished(records(2, new_business=[True, None]), date(2026, 1, 1)).height == 1


def test_written_off_means_within_five_years():
    loans = records(4, outcome=["charged_off", "charged_off", "repaid", "open"], years=[4.9, 5.1, 2.0, 9.0])  # fmt: skip
    assert finished(loans, date(2026, 1, 1))["written_off"].to_list() == [True, False, False, False]


def test_the_term_and_year_never_reach_the_model():
    assert not {"term_months", "year", "program", "charged_off_amount"} & set(FEATURES)


def test_small_groups_lean_on_the_group_above():
    codes = ["111111"] * 1000 + ["222222"] * 1000 + ["222233"]
    bad = [False] * 1000 + [True] * 200 + [False] * 800 + [True]
    loans = pl.DataFrame({"naics": codes, "written_off": bad, "year": [2015] * len(codes)})
    table = RiskTable.fit(loans, "naics", (2, 4, 6))
    assert table.ratio("222222") > 1.5
    assert table.ratio("111111") < 0.5
    # One loan that failed says little: close to its 2-digit industry, not 10 times the average.
    assert table.ratio("222233") == pytest.approx(table.ratio("22"), rel=0.1)
    assert table.ratio("222299") == table.ratio("2222")  # unseen: the longest part we know
    assert table.ratio("99") == table.ratio(None) == 1.0


def test_an_industry_isnt_blamed_for_a_bad_year():
    # Both industries match their year's average, but one borrowed only in the bad year.
    loans = pl.DataFrame(
        {
            "naics": ["111111"] * 1000 + ["222222"] * 1000,
            "year": [2007] * 1000 + [2015] * 1000,
            "written_off": ([True] * 300 + [False] * 700) + ([True] * 30 + [False] * 970),
        }
    )
    table = RiskTable.fit(loans, "naics", (2,))
    assert table.ratio("11") == pytest.approx(1) == table.ratio("22")


def test_a_loan_never_informs_its_own_inputs():
    # Every industry has one loan, so what other loans say about it is always "average".
    n = 500
    loans = pl.DataFrame(
        {
            "loan": range(n),
            "naics": [str(100_000 + i * 1000) for i in range(n)],
            "state": ["TX"] * n,
            "year": [2015] * n,
            "written_off": [i % 2 == 0 for i in range(n)],
        }
    )
    rows = for_training(loans)
    hinted = rows.group_by("written_off").agg(pl.col("industry_risk").mean())
    gap = np.ptp(hinted["industry_risk"].to_numpy())
    leaky = RiskTable.fit(loans, "naics", (2, 4, 6)).log_ratios(loans["naics"])
    leaky_gap = leaky.filter(loans["written_off"]).mean() - leaky.filter(~loans["written_off"]).mean()  # fmt: skip
    assert gap < leaky_gap / 2


def test_it_finds_what_was_put_in(made_up):
    model = Model.fit(made_up, for_training(made_up))
    risk = pl.Series(model.risk(made_up)["logistic"])
    trucks = made_up["naics"] == "484110"
    assert risk.filter(trucks).mean() > 2 * risk.filter(~trucks).mean()
    small = made_up["log_amount"] < 11
    assert risk.filter(small).mean() > 1.3 * risk.filter(~small).mean()
    # Right on average, and the worst year stands out.
    assert risk.mean() == pytest.approx(made_up["written_off"].mean(), rel=0.02)
    is_new = made_up["new_business"]
    assert risk.filter(is_new).mean() > 1.4 * risk.filter(~is_new).mean()
    for c in (model.new.conditions, model.existing.conditions):
        assert c.calm < c.typical < c.downturn and c.worst_year == 2007


def test_conditions_move_the_average_to_that_years_rate(made_up):
    risk = np.full(made_up.height, 0.1)
    c = Conditions.fit(made_up, risk)
    bad_year = made_up.filter(pl.col("year") == 2007)["written_off"].mean()
    assert shifted(risk, c.downturn).mean() == pytest.approx(bad_year, abs=1e-6)


def test_gaps_become_flags():
    row = np.array([[11, 1, 0, np.nan, 0, 0, 0, 0]], dtype=float)
    assert not np.isnan(terms(row)).any()
    assert terms(row)[0].tolist() == [0, 0, 0, 1, 0, 0, 0, 0, 0]


def test_the_api_has_the_current_model():
    ours = max((ROOT / "artifacts/models").glob("sba-repayment-*/model.json"))
    assert json.loads(ours.read_text()) == json.loads(
        (ROOT / "api/internal/repayment/model.json").read_text()
    )
