# Analysis (R, offline)

Turns cleaned public data into the ranges Hendrix suggests when someone doesn't know a number.

| File | What it is |
|---|---|
| `build_priors.R` | Fits the ranges, survival curves and loan risk; writes `artifacts/priors/priors-<version>.json` |
| `methodology.qmd` | The report explaining every number and its limits. Rendered to [methodology.md](methodology.md) |
| `business_types.csv` | Which industries make up each business type, in each source |
| `benchmarks.csv` | Published churn and conversion figures, entered by hand with links |

Run `task data:priors VERSION=2026-12` after `task data:ingest` and `task data:clean`. R runs in Docker, so nothing else needs installing.

`methodology.md` is generated. Edit `methodology.qmd` instead.
