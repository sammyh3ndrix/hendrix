"""Downloads raw files and records exactly what was fetched.

Raw files stay in data/raw/ (never in git). The manifest, which is in git, holds each file's
address, terms, date and checksum, so any number can be traced back to the file it came from.
"""

import hashlib
import json
import os
import shutil
import urllib.request
from datetime import UTC, datetime
from pathlib import Path

from .sources import File

ROOT = Path(__file__).resolve().parents[3]
DATA = ROOT / "data"
MANIFEST = ROOT / "artifacts" / "priors" / "manifest.json"
USER_AGENT = "hendrix-data-pipeline/1.0"


class MissingContact(Exception):
    pass


def raw_path(source: str, name: str) -> Path:
    return DATA / "raw" / source / name


def read_manifest() -> dict[str, dict]:
    return json.loads(MANIFEST.read_text("utf-8")) if MANIFEST.exists() else {}


def sha256(path: Path) -> str:
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def fetch(file: File) -> None:
    """Downloads one file, replacing the old copy only once the new one is complete."""
    agent = USER_AGENT
    if file.needs_contact:
        contact = os.environ.get("DATA_CONTACT_EMAIL", "").strip()
        if not contact:
            raise MissingContact(f"{file.source}: set DATA_CONTACT_EMAIL in .env to download this")
        agent = f"{USER_AGENT} ({contact})"

    target = raw_path(file.source, file.name)
    target.parent.mkdir(parents=True, exist_ok=True)
    partial = target.with_name(target.name + ".partial")
    # Every address is a fixed https one from sources.py.
    request = urllib.request.Request(file.url, headers={"User-Agent": agent})
    with urllib.request.urlopen(request, timeout=300) as response, partial.open("wb") as out:
        shutil.copyfileobj(response, out, 1 << 20)
        expected = response.headers.get("Content-Length")
    size = partial.stat().st_size
    if size == 0 or (expected and size != int(expected)):
        partial.unlink()
        raise OSError(
            f"{file.source}/{file.name}: incomplete download ({size} of {expected} bytes)"
        )
    partial.replace(target)

    manifest = read_manifest()
    manifest[f"{file.source}/{file.name}"] = {
        "url": file.url,
        "terms": file.terms,
        "downloaded": datetime.now(UTC).date().isoformat(),
        "bytes": size,
        "sha256": sha256(target),
    }
    MANIFEST.parent.mkdir(parents=True, exist_ok=True)
    MANIFEST.write_text(json.dumps(dict(sorted(manifest.items())), indent=2) + "\n", "utf-8")
