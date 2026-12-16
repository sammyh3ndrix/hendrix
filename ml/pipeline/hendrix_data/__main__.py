"""python -m hendrix_data ingest|clean|all [source ...]"""

import argparse
import sys
from urllib.error import URLError

from .checks import BadData
from .clean import CLEANERS
from .download import DATA, MissingContact, fetch, raw_path, read_manifest, sha256
from .sources import FILES, SOURCES


def ingest(sources: list[str]) -> None:
    for file in FILES:
        if file.source not in sources:
            continue
        try:
            fetch(file)
        except MissingContact as error:
            print(f"skipped  {error}")
            continue
        print(f"fetched  {file.source}/{file.name}")


def clean(sources: list[str]) -> None:
    (DATA / "processed").mkdir(parents=True, exist_ok=True)
    manifest = read_manifest()
    for source in sources:
        if source not in CLEANERS:
            continue
        for file in (f for f in FILES if f.source == source):
            recorded = manifest.get(f"{file.source}/{file.name}", {}).get("sha256")
            if sha256(raw_path(file.source, file.name)) != recorded:
                raise BadData(
                    f"{file.source}/{file.name} isn't the file in the manifest; re-ingest"
                )
        for name, table in CLEANERS[source]().items():
            table.write_parquet(DATA / "processed" / f"{name}.parquet")
            print(f"cleaned  {name}: {table.height:,} rows")


def main() -> int:
    parser = argparse.ArgumentParser(prog="hendrix_data")
    parser.add_argument("step", choices=["ingest", "clean", "all"])
    parser.add_argument("sources", nargs="*", metavar="source", help=", ".join(SOURCES))
    args = parser.parse_args()
    if unknown := set(args.sources) - set(SOURCES):
        parser.error(f"unknown source: {', '.join(sorted(unknown))}")
    sources = args.sources or SOURCES
    try:
        if args.step in ("ingest", "all"):
            ingest(sources)
        if args.step in ("clean", "all"):
            clean(sources)
    except (BadData, OSError, URLError) as error:
        print(f"stopped  {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
