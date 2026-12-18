"""API tối thiểu (FastAPI). Chạy: uvicorn edumetrics.api.main:app --reload

Cần cài phần mở rộng: pip install -e ".[api]"
"""

from __future__ import annotations

from dataclasses import asdict

from fastapi import FastAPI, HTTPException

from edumetrics import __version__
from edumetrics.catalog.loader import load_catalog

app = FastAPI(title="EduMetrics API", version=__version__)
_catalog = load_catalog()


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok", "version": __version__}


@app.get("/groups")
def groups() -> list[dict]:
    return [asdict(g) for g in _catalog.groups]


@app.get("/indicators")
def indicators(group: str | None = None) -> list[dict]:
    items = _catalog.by_group(group) if group else _catalog.indicators
    return [asdict(i) for i in items]


@app.get("/indicators/{code}")
def indicator(code: str) -> dict:
    try:
        return asdict(_catalog.get(code.upper()))
    except KeyError as exc:
        raise HTTPException(status_code=404, detail=f"Không có chỉ số {code}") from exc
