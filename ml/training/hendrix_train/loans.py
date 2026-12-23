"""Turns SBA loan records into what the repayment model learns from.

The question: how likely is a 7(a) loan to be written off within five years?
"""

from dataclasses import dataclass
from datetime import date

import numpy as np
import polars as pl

HORIZON = 5  # years
# Before 2001 half the loans have no industry.
FIRST = date(2001, 1, 1)

# Only things a person with an idea could tell us. Left out on purpose:
# - The loan's term. It gives the outcome away: 88% of written-off loans have one that isn't whole
#   years, against 15% of the rest, so it seems to be changed after a loan goes bad.
# - The year. A model can't look up how the economy will be. See `Conditions` in sba.py.
FEATURES = [
    "log_amount",
    "new_business",
    "franchise",
    "log_jobs",
    "sole_owner",
    "partnership",
    "industry_risk",
    "state_risk",
]


def finished(loans: pl.DataFrame, as_of: date) -> pl.DataFrame:
    """7(a) loans paid out at least five years before `as_of`, so how they went is known.

    504 loans are left out: they pay for part of a building or machine, a different question. So
    are the loans that don't say whether the business was new, because new and existing businesses
    get a model each.
    """
    last = as_of.replace(year=as_of.year - HORIZON)
    return loans.filter(
        (pl.col("program") == "7a")
        & pl.col("new_business").is_not_null()
        & pl.col("disbursed").is_between(FIRST, last, closed="left")
    ).select(
        "loan",
        "naics",
        "industry",
        "state",
        pl.col("disbursed").dt.year().alias("year"),
        ((pl.col("outcome") == "charged_off") & (pl.col("years") < HORIZON)).alias("written_off"),
        pl.col("amount").log().alias("log_amount"),
        pl.col("new_business"),
        pl.col("franchise").cast(pl.Float64),
        pl.col("jobs").log().alias("log_jobs"),
        *(
            (pl.col("legal_form") == form).fill_null(False).cast(pl.Float64).alias(name)
            for form, name in (("individual", "sole_owner"), ("partnership", "partnership"))
        ),
    )


@dataclass(frozen=True)
class RiskTable:
    """How often each group's loans are written off, against the average. 1.5 is 50% more often.

    Small groups lean on the group above them: a 6-digit industry on its 4-digit one, then the
    2-digit one, then everyone. A group's own record counts for half once `PRIOR` write-offs
    would be expected in it.
    """

    ratios: dict[str, float]
    lengths: tuple[int, ...]

    PRIOR = 20

    @classmethod
    def fit(cls, loans: pl.DataFrame, column: str, lengths: tuple[int, ...]) -> "RiskTable":
        # Against the average for loans of the same year. Otherwise an industry that borrowed a
        # lot in 2007 would look risky when it was only unlucky.
        expected = pl.col("written_off").mean().over("year").alias("expected")
        rows = loans.with_columns(expected)
        ratios: dict[str, float] = {}
        for length in lengths:
            groups = (
                rows.with_columns(pl.col(column).str.slice(0, length).alias("group"))
                .filter(pl.col("group").str.len_chars() == length)
                .group_by("group")
                .agg(pl.col("written_off").sum(), pl.col("expected").sum())
            )
            above = cls(dict(ratios), lengths)
            for group, seen, expected_count in groups.iter_rows():
                start = cls.PRIOR * above.ratio(group)
                ratios[group] = (seen + start) / (expected_count + cls.PRIOR)
        return cls(ratios, lengths)

    def ratio(self, code: str | None) -> float:
        """The longest part of the code we know. Unknown codes are average."""
        for length in reversed(self.lengths):
            if code and len(code) >= length and code[:length] in self.ratios:
                return self.ratios[code[:length]]
        return 1.0

    def log_ratios(self, codes: pl.Series) -> pl.Series:
        known = {c: float(np.log(self.ratio(c))) for c in codes.unique().to_list()}
        return codes.replace_strict(known, return_dtype=pl.Float64)


@dataclass(frozen=True)
class Risks:
    industry: RiskTable
    state: RiskTable

    @classmethod
    def fit(cls, loans: pl.DataFrame) -> "Risks":
        return cls(RiskTable.fit(loans, "naics", (2, 4, 6)), RiskTable.fit(loans, "state", (2,)))

    def add(self, loans: pl.DataFrame) -> pl.DataFrame:
        return loans.with_columns(
            self.industry.log_ratios(loans["naics"]).alias("industry_risk"),
            self.state.log_ratios(loans["state"]).alias("state_risk"),
        )


def for_training(loans: pl.DataFrame, folds: int = 5) -> pl.DataFrame:
    """Adds industry and state risk, worked out for each loan from the other loans only.

    Otherwise a loan's own outcome would leak into its inputs, and the model would trust small
    industries far too much.
    """
    fold = np.random.default_rng(7).integers(folds, size=loans.height)
    parts = [Risks.fit(loans.filter(fold != i)).add(loans.filter(fold == i)) for i in range(folds)]
    return pl.concat(parts)


def matrix(loans: pl.DataFrame) -> np.ndarray:
    return loans.select(pl.col(FEATURES).cast(pl.Float32)).fill_null(np.nan).to_numpy()
