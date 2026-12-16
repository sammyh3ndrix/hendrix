"""Every file the pipeline downloads: where it comes from, and on what terms.

To refresh a source, update its address here and run `python -m hendrix_data ingest <source>`.
"""

from dataclasses import dataclass

PUBLIC_DOMAIN = "US government work, public domain"
CENSUS = "https://www2.census.gov/programs-surveys/bds/tables/time-series/2023"
IRS = "https://www.irs.gov/pub/irs-soi"
SBA = "https://data.sba.gov/sites/default/files/uploaded_resources"
NYU = "https://pages.stern.nyu.edu/~adamodar/pc/datasets"
EUROSTAT = "https://ec.europa.eu/eurostat/api/dissemination/sdmx/2.1/data"
OECD = "https://sdmx.oecd.org/public/rest/data"
SBA_AS_OF = "260930"


@dataclass(frozen=True)
class File:
    source: str
    name: str
    url: str
    terms: str
    # SEC and BLS ask automated clients to say who they are. The address comes from
    # DATA_CONTACT_EMAIL and is sent only to the sites marked here.
    needs_contact: bool = False


def _sba(name: str) -> File:
    return File(
        "sba", f"{name.lower()}.csv", f"{SBA}/FOIA_{name}_asof_{SBA_AS_OF}.csv", PUBLIC_DOMAIN
    )


FILES = [
    # By firm age, not establishment age: a chain's new branch isn't a new business.
    File("census_bds", "sector_age.csv", f"{CENSUS}/bds2023_sec_fa.csv", PUBLIC_DOMAIN),
    File("census_bds", "naics4_age.csv", f"{CENSUS}/bds2023_vcn4_fa.csv", PUBLIC_DOMAIN),
    File("irs_sole_prop", "industries.xls", f"{IRS}/23sp01br.xls", PUBLIC_DOMAIN),
    File("irs_sole_prop", "income_statements.xls", f"{IRS}/23sp02is.xls", PUBLIC_DOMAIN),
    _sba("504_FY1991_FY2009"),
    _sba("504_FY2010_Present"),
    _sba("7a_FY1991_FY1999"),
    _sba("7a_FY2000_FY2009"),
    _sba("7a_FY2010_FY2019"),
    _sba("7a_FY2020_Present"),
    File(
        "damodaran", "margins.xls", f"{NYU}/margin.xls", "Free to use with credit to A. Damodaran"
    ),
    File(
        "damodaran",
        "working_capital.xls",
        f"{NYU}/wcdata.xls",
        "Free to use with credit to A. Damodaran",
    ),
    File(
        "eurostat",
        "survival.csv",
        # Survival 1 to 5 years after birth, every country and industry, all sizes.
        f"{EUROSTAT}/BD_SIZE/A.Y1+Y2+Y3+Y4+Y5.TOTAL.ENT_SRVLR_BRTH_PC../"
        "?format=SDMX-CSV&startPeriod=2015",
        "Eurostat: free reuse with credit (CC BY 4.0)",
    ),
    File(
        "oecd",
        "survival.csv",
        f"{OECD}/OECD.SDD.TPS,DSD_SDBSBD_ISIC4@DF_BD,1.0/"
        "A..ENT.._T.Y1+Y2+Y3+Y4+Y5.ENT_ALL..PT_ENT_B"
        "?startPeriod=2015&format=csvfile&dimensionAtObservation=AllDimensions",
        "OECD: free reuse with credit (CC BY 4.0)",
    ),
    File(
        "world_bank",
        "new_business_density.json",
        "https://api.worldbank.org/v2/country/all/indicator/IC.BUS.NDNS.ZS"
        "?format=json&per_page=20000",
        "World Bank: CC BY 4.0",
    ),
    File(
        "bls",
        "survival_by_opening_year.txt",
        "https://www.bls.gov/bdm/us_age_naics_00_table7.txt",
        PUBLIC_DOMAIN,
        needs_contact=True,
    ),
    File(
        "sec",
        "filings.zip",
        # Filings from January to March, when companies report the calendar year just ended.
        "https://www.sec.gov/files/dera/data/financial-statement-data-sets/2026q1.zip",
        PUBLIC_DOMAIN,
        needs_contact=True,
    ),
]

SOURCES = sorted({f.source for f in FILES})
