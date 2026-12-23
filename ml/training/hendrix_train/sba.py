"""The SBA repayment model: tests it against others, then fits and saves it.

    python -m hendrix_train.sba compare   # the years used to choose settings
    python -m hendrix_train.sba build     # the later test years, then the final model

It's a logistic regression. XGBoost was the plan, but had to clearly beat it on the test years to
ship, and didn't. It stays in the tests as a challenger.

New and existing businesses get a set of weights each. One set for both overstated how much risk
varies between new businesses.

Every test predicts a year's loans from what was known on 1 January of that year. A loan's outcome
takes five years to know, so predicting 2018 learns from loans paid out before 2013.
"""

import argparse
from concurrent.futures import ProcessPoolExecutor
from dataclasses import dataclass
from datetime import date
from pathlib import Path

import numpy as np
import polars as pl
from scipy.optimize import brentq
from scipy.special import expit, logit
from sklearn.linear_model import LogisticRegression
from sklearn.metrics import log_loss, roc_auc_score
from sklearn.pipeline import make_pipeline
from sklearn.preprocessing import StandardScaler
from xgboost import XGBClassifier

from .loans import FEATURES, Risks, finished, for_training, matrix

ROOT = Path(__file__).parents[3]
AS_OF = date(2026, 9, 30)  # when the SBA made the files

CHOOSING = [2010, 2011, 2012]
TESTING = [2018, 2019, 2020, 2021]

XGBOOST = {
    "n_estimators": 200,
    "max_depth": 5,
    "learning_rate": 0.08,
    "min_child_weight": 50,
    "reg_lambda": 10,
    "subsample": 0.8,
    "colsample_bytree": 0.8,
    "tree_method": "hist",
    "random_state": 0,
}


def shift_to(risk: np.ndarray, rate: float) -> float:
    """How far to move every risk, on the log-odds scale, so they average `rate`."""
    z = logit(np.clip(risk, 1e-6, 1 - 1e-6))
    return float(brentq(lambda b: expit(z + b).mean() - rate, -8, 8))


def shifted(risk: np.ndarray, shift: float) -> np.ndarray:
    return expit(logit(np.clip(risk, 1e-6, 1 - 1e-6)) + shift)


@dataclass(frozen=True)
class Conditions:
    """How much better or worse whole years went than the model's average, as log-odds shifts.

    What the economy does next can't be read off a loan, so the model gives a range over the years
    it has seen: a calm year (1 in 10 went better), a typical one, and the worst.
    """

    calm: float
    typical: float
    downturn: float
    worst_year: int

    @classmethod
    def fit(cls, loans: pl.DataFrame, risk: np.ndarray) -> "Conditions":
        years = loans["year"].to_numpy()
        actual = loans["written_off"].to_numpy()
        # A year needs a couple of thousand loans for its rate to mean anything.
        shifts = {
            int(y): shift_to(risk[years == y], actual[years == y].mean())
            for y in np.unique(years)
            if (years == y).sum() >= 2_000
        }
        values = list(shifts.values())
        worst = max(shifts, key=shifts.get)
        return cls(float(np.quantile(values, 0.1)), float(np.median(values)), shifts[worst], worst)


TERMS = [
    "amount",  # log of the amount, less 11 (about $60,000)
    "amount_squared",
    "log_jobs",
    "jobs_unknown",
    "franchise",
    "sole_owner",
    "partnership",
    "industry_risk",
    "state_risk",
]


def terms(x: np.ndarray) -> np.ndarray:
    """The features as a straight-line model needs them: a curve for amount, flags for gaps."""
    column = dict(zip(FEATURES, x.T, strict=True))
    amount, jobs = column["log_amount"] - 11, column["log_jobs"]
    made = {
        **column,
        "amount": amount,
        "amount_squared": amount**2,
        "log_jobs": np.nan_to_num(jobs),
        "jobs_unknown": np.isnan(jobs),
    }
    return np.column_stack([made[t] for t in TERMS]).astype(np.float64)


@dataclass(frozen=True)
class Line:
    """The model for one group: new businesses, or existing ones."""

    intercept: float
    weights: np.ndarray
    conditions: Conditions

    @classmethod
    def fit(cls, rows: pl.DataFrame) -> "Line":
        x = terms(matrix(rows))
        line = make_pipeline(StandardScaler(), LogisticRegression(max_iter=300))
        line.fit(x, rows["written_off"].to_numpy())
        scale, fitted = line[0], line[1]
        weights = fitted.coef_[0] / scale.scale_
        intercept = float(fitted.intercept_[0] - weights @ scale.mean_)
        return cls(intercept, weights, Conditions.fit(rows, expit(intercept + x @ weights)))


@dataclass(frozen=True)
class Model:
    new: Line
    existing: Line
    risks: Risks

    @classmethod
    def fit(cls, loans: pl.DataFrame, rows: pl.DataFrame) -> "Model":
        """`rows` is `loans` prepared by `for_training`."""
        is_new = pl.col("new_business")
        return cls(Line.fit(rows.filter(is_new)), Line.fit(rows.filter(~is_new)), Risks.fit(loans))

    def risk(self, loans: pl.DataFrame) -> dict[str, np.ndarray]:
        """The average over all years ("logistic"), then each kind of year."""
        x = terms(matrix(self.risks.add(loans)))
        is_new = loans["new_business"].to_numpy()
        z = np.where(
            is_new,
            self.new.intercept + x @ self.new.weights,
            self.existing.intercept + x @ self.existing.weights,
        )
        shifts = {"logistic": 0.0} | {
            kind: np.where(
                is_new, getattr(self.new.conditions, kind), getattr(self.existing.conditions, kind)
            )
            for kind in ("calm", "typical", "downturn")
        }
        return {name: expit(z + shift) for name, shift in shifts.items()}


def predictions(train: pl.DataFrame, test: pl.DataFrame, jobs: int) -> dict[str, np.ndarray]:
    rows = for_training(train)
    actual = rows["written_off"].to_numpy()
    average = actual.mean()
    model = Model.fit(train, rows)
    test_x = matrix(model.risks.add(test))
    industry = np.exp(test_x[:, FEATURES.index("industry_risk")])
    trees = XGBClassifier(**XGBOOST, n_jobs=jobs).fit(matrix(rows), actual)
    return {
        "average": np.full(test.height, average),
        "industry table": np.minimum(average * industry, 0.99),
        "xgboost": trees.predict_proba(test_x)[:, 1],
        **model.risk(test),
    }


def score(actual: np.ndarray, risk: np.ndarray) -> dict[str, float]:
    # Log loss mixes two things: who is riskier, and how bad the year was. The second is luck, so
    # `shape` measures the first alone, after moving every model to the year's real average.
    flat = np.ptp(risk) == 0
    return {
        "log_loss": log_loss(actual, risk),
        "shape": log_loss(actual, shifted(risk, shift_to(risk, actual.mean()))),
        "auc": 0.5 if flat else roc_auc_score(actual, risk),
        "predicted": float(risk.mean()),
        "actual": float(actual.mean()),
    }


def test_year(year: int, jobs: int) -> tuple[pl.DataFrame, pl.DataFrame]:
    """Scores, and each loan's predictions."""
    loans = pl.read_parquet(ROOT / "data/processed/sba_loans.parquet")
    train = finished(loans, date(year, 1, 1))
    test = finished(loans, AS_OF).filter(pl.col("year") == year)
    risks = predictions(train, test, jobs)
    actual = test["written_off"].to_numpy()
    new = test["new_business"].to_numpy()
    rows = [
        {"year": year, "loans": name, "model": model, **score(actual[keep], risk[keep])}
        for name, keep in (("all", np.ones(test.height, bool)), ("new", new))
        for model, risk in risks.items()
    ]
    each = test.select("year", "written_off", "new_business").with_columns(
        **{k: pl.Series(v) for k, v in risks.items()}
    )
    return pl.DataFrame(rows), each


def test_years(years: list[int]) -> tuple[pl.DataFrame, pl.DataFrame]:
    with ProcessPoolExecutor(len(years)) as pool:
        done = list(pool.map(test_year, years, [3] * len(years)))
    return pl.concat(d[0] for d in done), pl.concat(d[1] for d in done)


def advantage(each: pl.DataFrame, model: str, over: str, draws: int = 300) -> list[float]:
    """How much lower `model`'s shape loss is than `over`'s: 2.5%, middle and 97.5% of resamples."""
    gains = []
    for _, year in each.group_by("year"):
        actual = year["written_off"].to_numpy()
        loss = {}
        for name in (model, over):
            p = year[name].to_numpy()
            p = shifted(p, shift_to(p, actual.mean()))
            loss[name] = -np.where(actual, np.log(p), np.log1p(-p))
        gains.append(loss[over] - loss[model])
    gain = np.concatenate(gains)
    rng = np.random.default_rng(0)
    means = [gain[rng.integers(gain.size, size=gain.size)].mean() for _ in range(draws)]
    return [round(float(q), 6) for q in np.quantile(means, [0.025, 0.5, 0.975])]


def show(scores: pl.DataFrame) -> None:
    columns = ["log_loss", "shape", "auc", "predicted", "actual"]
    table = scores.group_by("loans", "model", maintain_order=True).agg(pl.col(columns).mean())
    print(f"{'':6}{'':24}" + "".join(f"{c:>11}" for c in columns))
    for row in table.iter_rows():
        print(f"{row[0]:6}{row[1]:24}" + "".join(f"{v:11.4f}" for v in row[2:]))


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("step", choices=["compare", "build"])
    parser.add_argument("--version", default="2026-12")
    args = parser.parse_args()
    if args.step == "compare":
        scores, each = test_years(CHOOSING)
        show(scores)
        for other in ("xgboost", "industry table"):
            print("logistic's shape advantage over", other, advantage(each, "logistic", other))
        return
    from .report import build

    build(args.version)


if __name__ == "__main__":
    main()
