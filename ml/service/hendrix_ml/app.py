"""FastAPI app. Models load once at start-up; for now only the health route exists."""

import os

from fastapi import FastAPI

app = FastAPI(title="Hendrix ML service", docs_url=None, redoc_url=None)


@app.get("/health")
def health() -> dict[str, str]:
    return {
        "status": "ok",
        "service": "ml",
        "version": os.environ.get("HENDRIX_VERSION", "dev"),
    }
