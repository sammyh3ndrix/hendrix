"""Stops the pipeline when data looks wrong, so bad numbers never reach the priors."""

import polars as pl


class BadData(Exception):
    pass


def require(
    df: pl.DataFrame,
    name: str,
    *,
    min_rows: int,
    keys: list[str],
    ranges: dict[str, tuple[float, float]] | None = None,
) -> pl.DataFrame:
    """Checks row count, that `keys` are filled in and unique, and that values are possible."""
    problems = []
    if df.height < min_rows:
        problems.append(f"{df.height} rows, expected at least {min_rows}")
    for key in keys:
        if missing := df[key].null_count():
            problems.append(f"{missing} rows have no {key}")
    if keys and (repeated := df.height - df.unique(keys).height):
        problems.append(f"{repeated} repeated rows for {', '.join(keys)}")
    for column, (low, high) in (ranges or {}).items():
        values = df[column]
        if values.null_count() == df.height:
            problems.append(f"{column} is empty")
            continue
        bad = values.drop_nulls().is_between(low, high).not_().sum()
        if bad:
            problems.append(
                f"{bad} values of {column} outside {low} to {high} "
                f"(found {values.min()} to {values.max()})"
            )
    if problems:
        raise BadData(f"{name}: " + "; ".join(problems))
    return df


def require_columns(df: pl.DataFrame, name: str, columns: list[str]) -> pl.DataFrame:
    if missing := [c for c in columns if c not in df.columns]:
        raise BadData(f"{name}: missing columns {', '.join(missing)}. Did the source change?")
    return df
