"""Turns raw files into tidy Parquet tables in data/processed/.

Every table is checked before it's written. Shares and rates are fractions (0.25, not 25).
"""

import io
import json
import re
import zipfile
from collections.abc import Callable
from datetime import date, datetime
from pathlib import Path
from typing import IO

import polars as pl

from .checks import BadData, require, require_columns
from .download import raw_path
from .sources import SBA_AS_OF


def _read_csv(path: Path, **options) -> pl.DataFrame:
    """Reads everything as text; each cleaner converts what it needs."""
    return pl.read_csv(path, infer_schema_length=0, encoding="utf8-lossy", **options)


def _number(column: str) -> pl.Expr:
    """Text to number. Codes for withheld or missing values (D, S, X, NA) become null."""
    return pl.col(column).str.strip_chars().cast(pl.Float64, strict=False)


# --- Census: how many young US firms close each year ---

# "Left Censored" firms are as old as the data itself, so their age is unknown.
_FIRM_AGES = {"a) 0": 0, "b) 1": 1, "c) 2": 2, "d) 3": 3, "e) 4": 4, "f) 5": 5}


_SECTORS = {"31": "31-33", "32": "31-33", "33": "31-33", "44": "44-45", "45": "44-45",
            "48": "48-49", "49": "48-49"}  # fmt: skip


def census_bds() -> dict[str, pl.DataFrame]:
    df = _census_table("naics4_age.csv", "vcnaics4")
    require(
        df,
        "us_firm_closures",
        min_rows=50_000,
        keys=["year", "naics", "age"],
        ranges={"year": (1978, 2100), "firms": (0, 1e7), "closed": (0, 1e7)},
    )
    # Small counts are withheld in the detailed table. The sector table barely has any, so
    # closure rates that match show the gaps don't skew the detailed one.
    sector = pl.col("naics").str.slice(0, 2).replace(_SECTORS).alias("naics")
    detailed = _closure_rates(df.with_columns(sector))
    sectors = _closure_rates(_census_table("sector_age.csv", "sector"))
    both = detailed.join(sectors, on="naics", suffix="_sector")
    gap = (both["rate"] - both["rate_sector"]).abs().max()
    if both.height < 15 or gap is None or gap > 0.01:
        raise BadData(f"census_bds: detailed and sector closure rates differ by {gap}")
    return {"us_firm_closures": df}


def _census_table(file: str, industry: str) -> pl.DataFrame:
    raw = _read_csv(raw_path("census_bds", file))
    require_columns(raw, file, ["year", industry, "fage", "firms", "firmdeath_firms"])
    return raw.filter(pl.col("fage").is_in(list(_FIRM_AGES))).select(
        pl.col("year").cast(pl.Int32),
        pl.col(industry).alias("naics"),
        pl.col("fage").replace_strict(_FIRM_AGES, return_dtype=pl.Int32).alias("age"),
        _number("firms").alias("firms"),
        _number("firmdeath_firms").alias("closed"),
    )


def _closure_rates(df: pl.DataFrame) -> pl.DataFrame:
    recent = df.filter((pl.col("age") > 0) & (pl.col("year") > df["year"].max() - 10)).drop_nulls()
    closed, firms = pl.col("closed").sum(), pl.col("firms").sum()
    return recent.group_by("naics").agg((closed / (closed + firms)).alias("rate"))


# --- IRS: what small businesses earn and spend ---

_IRS_LINES = {
    "Number of returns": "businesses",
    "Business receipts, total [1]": "receipts",
    "Cost of sales and operations, total": "cost_of_sales",
    "Advertising expenses": "advertising",
    "Contract labor": "contract_labor",
    "Salaries and wages": "wages",
    "Rent paid on other business property": "rent",
    "Net income less deficit [1]": "net_income",
}


def irs_sole_prop() -> dict[str, pl.DataFrame]:
    """One row per industry, combining the IRS's two tables.

    The income statement table spreads industry names over merged header cells, so names come
    from the other table. Both list industries in the same order; matching totals prove it.
    """
    names = pl.read_excel(raw_path("irs_sole_prop", "industries.xls"), has_header=False)
    by_name = [
        (row[0], float(row[1]), float(row[2]), float(row[9]))
        for row in names.rows()
        if row[0] and _is_number(row[1]) and _is_number(row[9]) and row[0].strip() != "None"
    ]

    sheet = pl.read_excel(raw_path("irs_sole_prop", "income_statements.xls"), has_header=False)
    lines: dict[str, list[float]] = {}
    for label, *cells in sheet.rows():
        key = _IRS_LINES.get((label or "").strip())
        # The table repeats for profitable businesses only; keep the first, which covers everyone.
        if key and key not in lines:
            lines[key] = [float(c) if _is_number(c) else None for c in cells[: len(by_name)]]
    if missing := set(_IRS_LINES.values()) - set(lines):
        raise BadData(f"irs_sole_prop: missing lines {sorted(missing)}. Did the source change?")

    df = pl.DataFrame(
        {
            "position": range(len(by_name)),
            "industry": [n[0].strip() for n in by_name],
            "level": [(len(n[0]) - len(n[0].lstrip())) // 2 for n in by_name],
            "profitable_businesses": [n[3] for n in by_name],
            **lines,
        }
    )
    expected = pl.DataFrame({"b": [n[1] for n in by_name], "r": [n[2] for n in by_name]})
    if not (df["businesses"].equals(expected["b"]) and df["receipts"].equals(expected["r"])):
        raise BadData("irs_sole_prop: the two tables no longer list industries in the same order")

    # A few small industries are withheld for privacy and published as zero.
    df = df.filter(pl.col("receipts") > 0).with_columns(
        (1 - pl.col("cost_of_sales") / pl.col("receipts")).alias("gross_margin"),
        (pl.col("net_income") / pl.col("receipts")).alias("net_margin"),
        (pl.col("advertising") / pl.col("receipts")).alias("advertising_share"),
        (pl.col("rent") / pl.col("receipts")).alias("rent_share"),
        (pl.col("profitable_businesses") / pl.col("businesses")).alias("profitable_share"),
    )
    require(
        df,
        "sole_proprietors",
        min_rows=130,
        keys=["position"],
        ranges={
            "gross_margin": (0, 1),
            "net_margin": (-3, 1),
            "advertising_share": (0, 0.5),
            "rent_share": (0, 0.5),
            "profitable_share": (0, 1),
        },
    )
    return {"sole_proprietors": df}


def _is_number(value: object) -> bool:
    try:
        float(str(value))
    except ValueError:
        return False
    return True


# --- SBA: whether small business loans get repaid ---

_SBA_COLUMNS = [
    "program",
    "grossapproval",
    "approvaldate",
    "firstdisbursementdate",
    "terminmonths",
    "naicscode",
    "naicsdescription",
    "projectstate",
    "businessage",
    "businesstype",
    "franchisename",
    "jobssupported",
    "loanstatus",
    "paidinfulldate",
    "chargeoffdate",
    "grosschargeoffamount",
]
# EXEMPT means the SBA won't publish the status because the loan is still open.
_SBA_OUTCOMES = {"PIF": "repaid", "CHGOFF": "charged_off", "EXEMPT": "open"}
# Never paid out, or closed without saying how.
_SBA_IGNORED = {"CANCLD", "COMMIT", "NOT FUNDED", "CLOSED"}
_SBA_NEW = [
    "Startup, Loan Funds will Open Business",
    "New, Less than 1 Year old",
    "New Business or 2 years or less",
]
_SBA_AGE_UNKNOWN = ["Unanswered", "Change of Ownership"]


def sba() -> dict[str, pl.DataFrame]:
    files = sorted(raw_path("sba", "x").parent.glob("*.csv"))
    if not files:
        raise FileNotFoundError("sba: no raw files; run ingest first")
    df = pl.concat([_sba_file(f) for f in files]).with_row_index("loan")
    require(
        df,
        "sba_loans",
        min_rows=1_000_000,
        keys=["loan", "program", "outcome", "disbursed", "ended"],
        ranges={"amount": (0, 2e7), "years": (0, 45), "term_months": (0, 600)},
    )
    return {"sba_loans": df}


def _sba_file(path: Path) -> pl.DataFrame:
    """Keeps only what's needed. Borrower names and addresses never leave the raw file."""
    as_of = datetime.strptime(SBA_AS_OF, "%y%m%d").date()
    header = _read_csv(path, n_rows=0).columns
    wanted = [c for c in header if c.lower() in _SBA_COLUMNS]
    raw = _read_csv(path, columns=wanted).rename(str.lower)
    require_columns(raw, path.name, _SBA_COLUMNS)

    status = pl.col("loanstatus").str.replace_all(" ", "").replace("NOTFUNDED", "NOT FUNDED")
    raw = raw.with_columns(status.alias("status"))
    unknown = set(raw["status"].drop_nulls()) - set(_SBA_OUTCOMES) - _SBA_IGNORED
    if unknown:
        raise BadData(f"{path.name}: unknown loan statuses {sorted(unknown)}")

    day = {c: pl.col(c).str.to_date("%Y-%m-%d", strict=False) for c in _SBA_COLUMNS if "date" in c}
    age = pl.col("businessage")
    df = raw.filter(pl.col("status").is_in(list(_SBA_OUTCOMES))).select(
        pl.col("program").str.strip_chars().str.to_lowercase(),
        _number("grossapproval").alias("amount"),
        day["approvaldate"].alias("approved"),
        day["firstdisbursementdate"].alias("disbursed"),
        pl.col("status").replace_strict(_SBA_OUTCOMES).alias("outcome"),
        pl.when(pl.col("status") == "PIF")
        .then(day["paidinfulldate"])
        .when(pl.col("status") == "CHGOFF")
        .then(day["chargeoffdate"])
        .otherwise(pl.lit(as_of))
        .alias("ended"),
        _number("terminmonths").alias("term_months"),
        pl.col("naicscode").alias("naics"),
        pl.col("naicsdescription").str.strip_chars(' "').alias("industry"),
        pl.col("projectstate").alias("state"),
        pl.when(age.is_null() | age.is_in(_SBA_AGE_UNKNOWN))
        .then(None)
        .otherwise(age.is_in(_SBA_NEW))
        .alias("new_business"),
        pl.col("businesstype").str.strip_chars().str.to_lowercase().alias("legal_form"),
        pl.col("franchisename").is_not_null().alias("franchise"),
        # Zero is far too common to be a real count, so treat it as not answered.
        pl.when(_number("jobssupported") > 0).then(_number("jobssupported")).alias("jobs"),
        _number("grosschargeoffamount").alias("charged_off_amount"),
    )
    usable = df.filter(
        (pl.col("amount") > 0)
        & pl.col("disbursed").is_not_null()
        & pl.col("ended").is_not_null()
        & (pl.col("disbursed") >= date(1990, 1, 1))
        & (pl.col("ended") >= pl.col("disbursed"))
    )
    lost = 1 - usable.height / df.height
    if lost > 0.02:
        raise BadData(f"{path.name}: {lost:.1%} of paid-out loans have impossible dates or amounts")
    return usable.with_columns(
        ((pl.col("ended") - pl.col("disbursed")).dt.total_days() / 365.25).alias("years")
    )


# --- Damodaran: what public companies tie up in stock and unpaid invoices ---


def damodaran() -> dict[str, pl.DataFrame]:
    margins = _damodaran_sheet("margins.xls", {"Gross Margin": "gross_margin"})
    capital = _damodaran_sheet(
        "working_capital.xls",
        {
            "Acc Rec/ Sales": "receivables_share",
            "Inventory/Sales": "inventory_share",
            "Acc Pay/ Sales": "payables_share",
        },
    )
    df = margins.join(capital.drop("companies"), on="industry", how="inner", validate="1:1")
    require(
        df,
        "public_companies",
        min_rows=85,
        keys=["industry"],
        # Lenders' "receivables" are their loans, many times their sales.
        ranges={"gross_margin": (-1, 1), "inventory_share": (0, 3), "receivables_share": (0, 20)},
    )
    return {"public_companies": df}


def _damodaran_sheet(file: str, columns: dict[str, str]) -> pl.DataFrame:
    """Finds the table by its header row, since the notes above it change length."""
    path = raw_path("damodaran", file)
    rows = pl.read_excel(path, sheet_name="Industry Averages", has_header=False).rows()
    start = next((i for i, r in enumerate(rows) if (r[0] or "").strip() == "Industry Name"), None)
    if start is None:
        raise BadData(f"{file}: no 'Industry Name' header row")
    header = [(c or "").strip() for c in rows[start]]
    wanted = {"Number of firms": "companies", **columns}
    if missing := set(wanted) - set(header):
        raise BadData(f"{file}: missing columns {sorted(missing)}. Did the source change?")
    data = {"industry": [r[0].strip() for r in rows[start + 1 :] if r[0]]}
    for label, name in wanted.items():
        at = header.index(label)
        data[name] = [
            float(r[at]) if _is_number(r[at]) else None for r in rows[start + 1 :] if r[0]
        ]
    # "Total Market" rows are averages of the others.
    return pl.DataFrame(data).filter(~pl.col("industry").str.starts_with("Total Market"))


# --- Eurostat and OECD: how long new businesses last, by country ---

_EU_TO_ISO3 = {
    "AL": "ALB", "AT": "AUT", "BE": "BEL", "BG": "BGR", "CY": "CYP", "CZ": "CZE", "DE": "DEU",
    "DK": "DNK", "EE": "EST", "EL": "GRC", "ES": "ESP", "FI": "FIN", "FR": "FRA", "HR": "HRV",
    "HU": "HUN", "IE": "IRL", "IS": "ISL", "IT": "ITA", "LT": "LTU", "LU": "LUX", "LV": "LVA",
    "MK": "MKD", "MT": "MLT", "NL": "NLD", "NO": "NOR", "PL": "POL", "PT": "PRT", "RO": "ROU",
    "SE": "SWE", "SI": "SVN", "SK": "SVK", "TR": "TUR", "EU27_2020": "EU27",
}  # fmt: skip
_SURVIVAL_CHECKS = {
    "keys": ["country", "industry", "year", "age"],
    "ranges": {"survived": (0, 1), "age": (1, 5), "year": (2015, 2100)},
}


def _drop_impossible_series(df: pl.DataFrame, name: str) -> pl.DataFrame:
    """Drops a country's whole series for an industry if any year has over 100% surviving.

    A few small industries undercount new businesses, which makes every year in them unreliable.
    """
    series = ["country", "industry"]
    bad = df.filter(pl.col("survived") > 1).select(series).unique()
    kept = df.join(bad, on=series, how="anti")
    if kept.height < 0.9 * df.height:
        raise BadData(f"{name}: {bad.height} series have survival over 100%. Did the units change?")
    return kept


def eurostat() -> dict[str, pl.DataFrame]:
    raw = _read_csv(raw_path("eurostat", "survival.csv"))
    require_columns(raw, "eurostat", ["age", "nace_r2", "geo", "TIME_PERIOD", "OBS_VALUE"])
    if unknown := set(raw["geo"]) - set(_EU_TO_ISO3):
        raise BadData(f"eurostat: unknown countries {sorted(unknown)}")
    df = raw.select(
        pl.col("geo").replace_strict(_EU_TO_ISO3).alias("country"),
        pl.col("nace_r2").replace("B-S_X_O_S94", "total").alias("industry"),
        pl.col("TIME_PERIOD").cast(pl.Int32).alias("year"),
        pl.col("age").str.strip_prefix("Y").cast(pl.Int32),
        (_number("OBS_VALUE") / 100).alias("survived"),
    ).drop_nulls("survived")
    df = _drop_impossible_series(df, "survival_eurostat")
    require(df, "survival_eurostat", min_rows=20_000, **_SURVIVAL_CHECKS)
    return {"survival_eurostat": df}


def oecd() -> dict[str, pl.DataFrame]:
    raw = _read_csv(raw_path("oecd", "survival.csv"))
    columns = ["REF_AREA", "ACTIVITY", "AGE", "BUSINESS_STAGE", "TIME_PERIOD", "OBS_VALUE"]
    require_columns(raw, "oecd", columns)
    # ACTIVE_C repeats some rows on an older definition; ACTIVE is the current one.
    df = (
        raw.filter(pl.col("BUSINESS_STAGE") == "ACTIVE")
        .select(
            pl.col("REF_AREA").alias("country"),
            pl.col("ACTIVITY").alias("industry"),
            pl.col("TIME_PERIOD").cast(pl.Int32).alias("year"),
            pl.col("AGE").str.strip_prefix("Y").cast(pl.Int32).alias("age"),
            (_number("OBS_VALUE") / 100).alias("survived"),
        )
        .drop_nulls("survived")
    )
    df = _drop_impossible_series(df, "survival_oecd")
    require(df, "survival_oecd", min_rows=20_000, **_SURVIVAL_CHECKS)
    return {"survival_oecd": df}


# --- World Bank: how many companies start in each country ---


def world_bank() -> dict[str, pl.DataFrame]:
    _, rows = json.loads(raw_path("world_bank", "new_business_density.json").read_text("utf-8"))
    df = pl.DataFrame(
        [
            {
                "country": r["countryiso3code"],
                "name": r["country"]["value"],
                "year": int(r["date"]),
                "new_per_1000": float(r["value"]),
            }
            for r in rows
            # Some regional averages have no country code.
            if r["value"] is not None and r["countryiso3code"]
        ]
    )
    require(
        df,
        "new_business_density",
        min_rows=2_000,
        keys=["country", "year"],
        ranges={"new_per_1000": (0, 1000), "year": (2000, 2100)},
    )
    return {"new_business_density": df}


# --- BLS: how long US workplaces stay open, for up to 30 years ---

_BLS_ROW = re.compile(r"^\s+March (\d{4})\s+([\d,]+)\s+[\d,]+\s+([\d.]+)\s+([\d.]+|_)\s")


def bls() -> dict[str, pl.DataFrame]:
    text = raw_path("bls", "survival_by_opening_year.txt").read_text("utf-8", errors="replace")
    rows, opened = [], None
    for line in text.splitlines():
        if line.startswith("Year ended: March "):
            opened = int(line.split()[-1])
        elif opened and (row := _BLS_ROW.match(line)):
            year, open_now, survived, kept = row.groups()
            rows.append(
                {
                    "opened": opened,
                    "age": int(year) - opened,
                    "open": int(open_now.replace(",", "")),
                    "survived": float(survived) / 100,
                    "kept_from_last_year": None if kept == "_" else float(kept) / 100,
                }
            )
    df = pl.DataFrame(rows)
    require(
        df,
        "us_workplace_survival",
        min_rows=500,
        keys=["opened", "age"],
        ranges={"survived": (0, 1), "kept_from_last_year": (0.5, 1), "age": (0, 60)},
    )
    return {"us_workplace_survival": df}


# --- SEC: how much individual companies differ ---

# Companies label sales in different ways. The first label found, in this order, is used.
_SALES = [
    "Revenues",
    "RevenueFromContractWithCustomerExcludingAssessedTax",
    "RevenueFromContractWithCustomerIncludingAssessedTax",
]


def sec() -> dict[str, pl.DataFrame]:
    with zipfile.ZipFile(raw_path("sec", "filings.zip")) as archive:
        with archive.open("sub.txt") as file:
            filings = _sec_rows(file, ["adsh", "cik", "sic", "form"], lambda r: r["form"] == "10-K")
        tags = {*_SALES, "GrossProfit", "CostOfRevenue"}
        with archive.open("num.txt") as file:
            figures = _sec_rows(
                file,
                ["adsh", "tag", "ddate", "qtrs", "uom", "segments", "coreg", "value"],
                # Whole-company figures covering a full year, in dollars.
                lambda r: (
                    r["tag"] in tags
                    and r["qtrs"] == "4"
                    and r["uom"] == "USD"
                    and not r["segments"]
                    and not r["coreg"]
                ),
            )
    if missing := tags - set(figures["tag"]):
        raise BadData(f"sec: no figures labeled {sorted(missing)}. Did the source change?")
    by_year = (
        figures.with_columns(_number("value"), pl.col("ddate").str.to_date("%Y%m%d"))
        .pivot("tag", index=["adsh", "ddate"], values="value", aggregate_function="first")
        .with_columns(pl.coalesce(_SALES).alias("sales"))
        .filter(pl.col("sales") >= 1e6)
        .with_columns(
            pl.coalesce("GrossProfit", pl.col("sales") - pl.col("CostOfRevenue")).alias("gross")
        )
        .sort("adsh", "ddate")
        .with_columns(
            pl.col("sales").shift().over("adsh").alias("sales_before"),
            pl.col("ddate").diff().dt.total_days().over("adsh").alias("days"),
        )
    )
    latest = by_year.group_by("adsh", maintain_order=True).last()
    df = (
        latest.join(filings, on="adsh")
        .filter(pl.col("sic").str.len_chars() == 4)
        .select(
            "cik",
            "sic",
            "sales",
            (pl.col("gross") / pl.col("sales")).alias("gross_margin"),
            pl.when(pl.col("days").is_between(350, 380))
            .then(pl.col("sales") / pl.col("sales_before") - 1)
            .alias("sales_growth"),
        )
        .unique("cik", keep="first", maintain_order=True)
    )
    # A gross profit above sales means the two labels don't describe the same thing.
    usable = df.filter(pl.col("gross_margin").is_null() | pl.col("gross_margin").is_between(-5, 1))
    if usable.height < 0.95 * df.height:
        raise BadData("sec: too many companies with impossible gross margins")
    require(
        usable,
        "sec_companies",
        min_rows=2_000,
        keys=["cik"],
        ranges={"gross_margin": (-5, 1), "sales_growth": (-1, 1e4)},
    )
    return {"sec_companies": usable}


def _sec_rows(
    file: IO[bytes], columns: list[str], keep: Callable[[dict[str, str]], bool]
) -> pl.DataFrame:
    """Reads a tab-separated table line by line; the largest is over 500 MB."""
    lines = io.TextIOWrapper(file, "utf-8", errors="replace", newline="\n")
    header = lines.readline().rstrip("\r\n").split("\t")
    if missing := set(columns) - set(header):
        raise BadData(f"sec: missing columns {sorted(missing)}. Did the source change?")
    at = {c: header.index(c) for c in columns}
    rows = []
    for line in lines:
        cells = line.rstrip("\r\n").split("\t")
        row = {c: cells[i] for c, i in at.items()}
        if keep(row):
            rows.append(row)
    return pl.DataFrame(rows, schema=dict.fromkeys(columns, pl.String))


CLEANERS: dict[str, Callable[[], dict[str, pl.DataFrame]]] = {
    "bls": bls,
    "census_bds": census_bds,
    "damodaran": damodaran,
    "eurostat": eurostat,
    "irs_sole_prop": irs_sole_prop,
    "oecd": oecd,
    "sba": sba,
    "sec": sec,
    "world_bank": world_bank,
}
