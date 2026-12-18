"""Phương pháp đánh giá hằng năm (Mục IV, V của bộ chỉ số).

Mỗi chỉ số, mỗi năm xác định bốn nội dung:
  1. giá trị năm báo cáo;
  2. mức hoàn thành chỉ tiêu năm = thực hiện / chỉ tiêu x 100 (chỉ số nghịch tính ngược lại);
  3. mức tiến bộ so với năm trước, tính bằng điểm phần trăm;
  4. khoảng cách G so với bình quân ĐBSCL và cả nước; |G| <= 0,5 điểm % là tương đương.
Kết quả chung = tỷ lệ chỉ số đạt chỉ tiêu năm; không quy đổi thành điểm tổng hợp.
"""

from __future__ import annotations

from collections.abc import Iterable
from dataclasses import dataclass
from enum import Enum

from edumetrics.domain.models import Direction

EQUIVALENCE_THRESHOLD_PP = 0.5


class GapStatus(str, Enum):
    EQUIVALENT = "tương đương"
    BETTER = "cao hơn"
    WORSE = "thấp hơn"


def rate(numerator: float, denominator: float) -> float:
    """Tỷ lệ phần trăm tử số / mẫu số."""
    if denominator <= 0:
        raise ValueError("Mẫu số phải lớn hơn 0")
    return numerator / denominator * 100


def weighted_average(pairs: Iterable[tuple[float, float]]) -> float:
    """Bình quân gia quyền (vùng, cả nước): tổng tử số / tổng mẫu số x 100."""
    pairs = list(pairs)
    num = sum(p[0] for p in pairs)
    den = sum(p[1] for p in pairs)
    return rate(num, den)


def achievement(actual: float, target: float, direction: Direction = Direction.POSITIVE) -> float:
    """Mức hoàn thành chỉ tiêu (%). Chỉ số nghịch: chỉ tiêu / thực hiện x 100."""
    if direction is Direction.INVERSE:
        if actual == 0:
            return float("inf") if target >= 0 else 0.0
        return target / actual * 100
    if target == 0:
        raise ValueError("Chỉ tiêu bằng 0 với chỉ số thuận")
    return actual / target * 100


def target_met(actual: float, target: float, direction: Direction = Direction.POSITIVE) -> bool:
    return achievement(actual, target, direction) >= 100


def progress_pp(current: float, previous: float, direction: Direction = Direction.POSITIVE) -> float:
    """Mức tiến bộ (điểm %). Giá trị dương luôn có nghĩa là tiến bộ."""
    delta = current - previous
    return -delta if direction is Direction.INVERSE else delta


def gap(
    local: float, reference: float, direction: Direction = Direction.POSITIVE
) -> float:
    """Chỉ số khoảng cách G = X_tỉnh - X_tham chiếu (điểm %); đổi dấu với chỉ số nghịch."""
    g = local - reference
    return -g if direction is Direction.INVERSE else g


def classify_gap(g: float, threshold: float = EQUIVALENCE_THRESHOLD_PP) -> GapStatus:
    if abs(g) <= threshold:
        return GapStatus.EQUIVALENT
    return GapStatus.BETTER if g > 0 else GapStatus.WORSE


@dataclass(frozen=True)
class AnnualResult:
    code: str
    value: float
    achievement: float | None
    met: bool | None
    progress_pp: float | None
    gap_region: float | None
    gap_region_status: GapStatus | None
    gap_national: float | None
    gap_national_status: GapStatus | None


def evaluate(
    code: str,
    value: float,
    *,
    direction: Direction = Direction.POSITIVE,
    target: float | None = None,
    previous: float | None = None,
    region_avg: float | None = None,
    national_avg: float | None = None,
) -> AnnualResult:
    """Đánh giá một chỉ số trong năm báo cáo theo bốn nội dung."""
    ach = achievement(value, target, direction) if target is not None else None
    g_r = gap(value, region_avg, direction) if region_avg is not None else None
    g_n = gap(value, national_avg, direction) if national_avg is not None else None
    return AnnualResult(
        code=code,
        value=value,
        achievement=ach,
        met=(ach >= 100) if ach is not None else None,
        progress_pp=progress_pp(value, previous, direction) if previous is not None else None,
        gap_region=g_r,
        gap_region_status=classify_gap(g_r) if g_r is not None else None,
        gap_national=g_n,
        gap_national_status=classify_gap(g_n) if g_n is not None else None,
    )


def share_met(results: Iterable[AnnualResult]) -> float | None:
    """Kết quả chung của tỉnh: tỷ lệ chỉ số đạt chỉ tiêu (chỉ tính chỉ số có chỉ tiêu)."""
    judged = [r for r in results if r.met is not None]
    if not judged:
        return None
    return sum(r.met for r in judged) / len(judged) * 100
