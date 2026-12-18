"""Nạp danh mục chỉ số từ data/indicators/catalog.yaml."""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
from typing import Any

import yaml

from edumetrics.domain.models import (
    Comparability,
    Direction,
    Indicator,
    IndicatorGroup,
    Measure,
)

DEFAULT_CATALOG = Path(__file__).resolve().parents[4] / "data" / "indicators" / "catalog.yaml"


@dataclass(frozen=True)
class Catalog:
    meta: dict[str, Any]
    groups: tuple[IndicatorGroup, ...]
    indicators: tuple[Indicator, ...]

    def get(self, code: str) -> Indicator:
        for ind in self.indicators:
            if ind.code == code:
                return ind
        raise KeyError(code)

    def by_group(self, group: str) -> list[Indicator]:
        return [i for i in self.indicators if i.group == group]


def _measure(raw: dict[str, Any] | None) -> Measure:
    raw = raw or {}
    values = {str(k): float(v) for k, v in (raw.get("values") or {}).items()}
    return Measure(text=raw.get("text", ""), values=values)


def _indicator(raw: dict[str, Any]) -> Indicator:
    return Indicator(
        code=raw["code"],
        group=raw["group"],
        name=raw["name"],
        formula=raw["formula"],
        direction=Direction(raw["direction"]),
        comparability=Comparability(int(raw["comparability"])),
        baseline=_measure(raw.get("baseline")),
        target_2027=_measure(raw.get("target_2027")),
        lead_units=tuple(raw.get("lead_units", [])),
        supplementary=bool(raw.get("supplementary", False)),
        breakdown=tuple(str(b) for b in raw.get("breakdown", [])),
        comparison_source=raw.get("comparison_source", ""),
        basis=raw.get("basis", ""),
        notes=tuple(raw.get("notes", [])),
    )


def load_catalog(path: str | Path | None = None) -> Catalog:
    """Đọc và kiểm tra danh mục chỉ số."""
    path = Path(path) if path else DEFAULT_CATALOG
    with path.open(encoding="utf-8") as fh:
        raw = yaml.safe_load(fh)

    groups = tuple(IndicatorGroup(**g) for g in raw["groups"])
    indicators = tuple(_indicator(i) for i in raw["indicators"])

    group_codes = {g.code for g in groups}
    codes = [i.code for i in indicators]
    if len(codes) != len(set(codes)):
        raise ValueError("Trùng mã chỉ số trong danh mục")
    unknown = {i.group for i in indicators} - group_codes
    if unknown:
        raise ValueError(f"Chỉ số tham chiếu nhóm không tồn tại: {sorted(unknown)}")
    units = set(raw.get("lead_unit_codes", {}))
    for ind in indicators:
        missing = set(ind.lead_units) - units
        if units and missing:
            raise ValueError(f"{ind.code}: đơn vị chủ trì không xác định {sorted(missing)}")

    return Catalog(meta=raw.get("meta", {}), groups=groups, indicators=indicators)
