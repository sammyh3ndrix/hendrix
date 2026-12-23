import io
import json
import zipfile
from pathlib import Path
from typing import ClassVar

import polars as pl
import pytest

from hendrix_data import clean, download
from hendrix_data.checks import BadData, require
from hendrix_data.sources import FILES, File

PRIORS = Path(__file__).parents[2] / "artifacts" / "priors"


@pytest.fixture
def raw(tmp_path, monkeypatch):
    """Points the cleaners at a temporary raw folder and returns a function that fills it."""
    monkeypatch.setattr(clean, "raw_path", lambda source, name: tmp_path / source / name)
    # The real tables have tens of thousands of rows; these have a handful.
    monkeypatch.setattr(
        clean, "require", lambda df, name, **rules: require(df, name, **{**rules, "min_rows": 1})
    )

    def write(source: str, name: str, rows: list[dict]) -> None:
        (tmp_path / source).mkdir(exist_ok=True)
        pl.DataFrame(rows).write_csv(tmp_path / source / name)

    return write


@pytest.mark.parametrize(
    ("rows", "problem"),
    [
        ([], "0 rows"),
        ([{"id": 1, "rate": 0.1}, {"id": 1, "rate": 0.2}], "repeated"),
        ([{"id": None, "rate": 0.1}], "no id"),
        ([{"id": 1, "rate": 3.0}], "outside"),
        ([{"id": 1, "rate": None}], "empty"),
    ],
)
def test_bad_tables_stop_the_pipeline(rows, problem):
    df = pl.DataFrame(rows, schema={"id": pl.Int64, "rate": pl.Float64})
    with pytest.raises(BadData, match=problem):
        require(df, "table", min_rows=1, keys=["id"], ranges={"rate": (0, 1)})


def loan(**changes) -> dict:
    return {
        "Program": " 7A",
        "BorrName": "Jane Example",
        "BorrStreet": "1 Main St",
        "GrossApproval": "50000.0",
        "ApprovalDate": "2015-01-01",
        "FirstDisbursementDate": "2015-02-01",
        "TermInMonths": "84",
        "NaicsCode": "722511",
        "NaicsDescription": "Full-Service Restaurants",
        "ProjectState": "TX",
        "BusinessAge": "Startup, Loan Funds will Open Business",
        "BusinessType": "CORPORATION",
        "FranchiseName": None,
        "JobsSupported": "3.0",
        "LoanStatus": "P I F",
        "PaidInFullDate": "2020-02-01",
        "ChargeOffDate": None,
        "GrossChargeOffAmount": "0.0",
        **changes,
    }


def test_loans_are_classified_and_lose_personal_details(raw):
    raw(
        "sba",
        "7a.csv",
        [
            loan(),
            loan(LoanStatus="CHGOFF", PaidInFullDate=None, ChargeOffDate="2017-02-01"),
            loan(LoanStatus="EXEMPT", PaidInFullDate=None, BusinessAge="Unanswered"),
            loan(LoanStatus="CANCLD", BusinessAge="Existing, 5 or more years"),
        ],
    )
    loans = clean.sba()["sba_loans"]

    assert loans["outcome"].to_list() == ["repaid", "charged_off", "open"]
    assert loans["program"].unique().to_list() == ["7a"]
    assert loans["years"].round(0).to_list()[:2] == [5, 2]
    assert str(loans["ended"][2]) == "2026-09-30"  # still open when the file was made
    assert loans["new_business"].to_list() == [True, True, None]
    assert "Jane" not in loans.write_csv()
    assert "Main St" not in loans.write_csv()


def test_unknown_loan_status_stops_the_pipeline(raw):
    raw("sba", "7a.csv", [loan(), loan(LoanStatus="PAUSED")])
    with pytest.raises(BadData, match="PAUSED"):
        clean.sba()


def test_renamed_column_stops_the_pipeline(raw):
    row = loan()
    row["Status"] = row.pop("LoanStatus")
    raw("sba", "7a.csv", [row])
    with pytest.raises(BadData, match="loanstatus"):
        clean.sba()


def census(industry: str, codes: list[str], closed: str) -> list[dict]:
    return [
        {"year": "2023", industry: c, "fage": age, "firms": "80", "firmdeath_firms": closed}
        for c in codes
        for age in ("b) 1", "c) 2", "l) Left Censored")
    ]


SECTORS = ["11", "21", "22", "23", "42", "51", "52", "53", "54", "55", "56", "61", "62", "71", "72"]


def test_withheld_census_counts_become_missing(raw):
    detailed = census("vcnaics4", [s + "11" for s in SECTORS], "20")
    detailed[0]["firmdeath_firms"] = "D"
    raw("census_bds", "naics4_age.csv", detailed)
    raw("census_bds", "sector_age.csv", census("sector", SECTORS, "20"))

    closures = clean.census_bds()["us_firm_closures"]
    assert closures["closed"].null_count() == 1
    assert closures["age"].unique().sort().to_list() == [1, 2]


def test_census_tables_that_disagree_stop_the_pipeline(raw):
    raw("census_bds", "naics4_age.csv", census("vcnaics4", [s + "11" for s in SECTORS], "20"))
    raw("census_bds", "sector_age.csv", census("sector", SECTORS, "40"))
    with pytest.raises(BadData, match="differ"):
        clean.census_bds()


def survival(values: list[tuple[str, str, str]]) -> list[dict]:
    return [
        {"geo": "FI", "nace_r2": i, "age": a, "TIME_PERIOD": "2023", "OBS_VALUE": v}
        for i, a, v in values
    ]


def test_series_with_impossible_survival_is_dropped_whole(raw):
    good = [(f"C{n}", "Y1", "80") for n in range(30)]
    raw("eurostat", "survival.csv", survival([*good, ("K64", "Y1", "3654"), ("K64", "Y2", "90")]))
    table = clean.eurostat()["survival_eurostat"]
    assert table.height == 30
    assert table["survived"].max() == 0.8


def test_changed_units_stop_the_pipeline(raw):
    raw("eurostat", "survival.csv", survival([("C", "Y1", "8000"), ("G", "Y1", "7000")]))
    with pytest.raises(BadData, match="units"):
        clean.eurostat()


def test_bls_table_is_read_by_opening_year(raw, tmp_path):
    (tmp_path / "bls").mkdir()
    (tmp_path / "bls" / "survival_by_opening_year.txt").write_text(
        "Table 7. Survival\n\nAnnual openings\nYear ended: March 2024\n\n"
        "            March 2024         988,310       3,506,370            100.0"
        "               _                  3.5\n"
        "            March 2025         767,600       3,409,746             77.7"
        "             77.7                 4.4\n"
    )
    table = clean.bls()["us_workplace_survival"]
    assert table.rows() == [(2024, 0, 988310, 1.0, None), (2024, 1, 767600, 0.777, 0.777)]


def test_sec_companies_use_whole_company_yearly_figures(raw, tmp_path):
    def figure(tag, date, value, filing="a", quarters="4", segment=""):
        return [filing, tag, "us-gaap/2025", date, quarters, "USD", segment, "", value, ""]

    tables = {
        "sub.txt": [
            ["adsh", "cik", "sic", "form"],
            ["a", "1", "5812", "10-K"],
            ["b", "2", "7372", "10-Q"],
        ],
        "num.txt": [
            [
                "adsh",
                "tag",
                "version",
                "ddate",
                "qtrs",
                "uom",
                "segments",
                "coreg",
                "value",
                "footnote",
            ],
            figure("Revenues", "20251231", "12000000"),
            figure("Revenues", "20241231", "10000000"),
            figure("Revenues", "20251231", "4000000", segment="Region=West"),
            figure("Revenues", "20251231", "3000000", quarters="1"),
            figure("CostOfRevenue", "20251231", "9000000"),
            figure("GrossProfit", "20251231", "5000000", filing="b"),
            *[figure(tag, "20251231", "5000000", filing="b") for tag in clean._SALES],
        ],
    }
    (tmp_path / "sec").mkdir()
    with zipfile.ZipFile(tmp_path / "sec" / "filings.zip", "w") as archive:
        for name, rows in tables.items():
            archive.writestr(name, "\n".join("\t".join(r) for r in rows) + "\n")

    (company,) = clean.sec()["sec_companies"].to_dicts()
    assert company["cik"] == "1"
    assert company["sales"] == 12_000_000
    assert company["gross_margin"] == pytest.approx(0.25)
    assert company["sales_growth"] == pytest.approx(0.2)


class Response(io.BytesIO):
    headers: ClassVar = {"Content-Length": "4"}


@pytest.fixture
def requests(tmp_path, monkeypatch):
    sent = []
    monkeypatch.setattr(download, "DATA", tmp_path)
    monkeypatch.setattr(download, "MANIFEST", tmp_path / "manifest.json")

    def urlopen(request, timeout):
        sent.append(request)
        return Response(b"data")

    monkeypatch.setattr(download.urllib.request, "urlopen", urlopen)
    return sent


def test_contact_email_goes_only_to_sites_that_ask(requests, monkeypatch):
    monkeypatch.setenv("DATA_CONTACT_EMAIL", "someone@example.com")
    download.fetch(File("a", "a.csv", "https://example.com/a", "terms"))
    download.fetch(File("b", "b.csv", "https://example.com/b", "terms", needs_contact=True))
    assert ["someone@example.com" in r.get_header("User-agent") for r in requests] == [False, True]
    assert "someone@example.com" not in download.MANIFEST.read_text("utf-8")


def test_only_sec_and_bls_get_the_contact_email():
    assert {f.source for f in FILES if f.needs_contact} == {"bls", "sec"}


def test_nothing_is_sent_without_a_contact_email(requests, monkeypatch):
    monkeypatch.delenv("DATA_CONTACT_EMAIL", raising=False)
    with pytest.raises(download.MissingContact):
        download.fetch(File("b", "b.csv", "https://example.com/b", "terms", needs_contact=True))
    assert requests == []


def test_cut_off_download_keeps_the_old_file(requests, monkeypatch):
    file = File("a", "a.csv", "https://example.com/a", "terms")
    download.fetch(file)
    monkeypatch.setattr(Response, "headers", {"Content-Length": "999"})
    with pytest.raises(OSError, match="incomplete"):
        download.fetch(file)
    assert download.raw_path("a", "a.csv").read_bytes() == b"data"


@pytest.mark.parametrize("path", sorted(PRIORS.glob("priors-*.json")), ids=lambda p: p.stem)
def test_published_priors_are_usable(path):
    priors = json.loads(path.read_text("utf-8"))
    assert path.stem == f"priors-{priors['version']}"
    ranges = [r for metrics in priors["business_types"].values() for r in metrics.values()]
    assert len({r["id"] for r in ranges}) == len(ranges)
    for r in ranges:
        assert r["low"] < r["typical"] < r["high"] < r["p95"], r["id"]
        assert r["source"] and r["note"] and r["spread"] and r["distribution"], r["id"]
    assert all(len(f["sha256"]) == 64 for f in priors["inputs"].values())


def test_latest_priors_match_the_files_on_record():
    latest = max(PRIORS.glob("priors-*.json"))
    inputs = json.loads(latest.read_text("utf-8"))["inputs"]
    manifest = json.loads((PRIORS / "manifest.json").read_text("utf-8"))
    assert {k: v["sha256"] for k, v in inputs.items()} == {
        k: v["sha256"] for k, v in manifest.items()
    }
