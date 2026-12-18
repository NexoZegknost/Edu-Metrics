"""Mô hình miền cho bộ chỉ số chất lượng giáo dục."""

from __future__ import annotations

from dataclasses import dataclass, field
from enum import Enum, IntEnum


class Direction(str, Enum):
    """Chiều của chỉ số."""

    POSITIVE = "positive"  # càng cao càng tốt
    INVERSE = "inverse"  # chỉ số nghịch: càng thấp càng tốt (bỏ học, kỷ luật)


class Comparability(IntEnum):
    """Loại chỉ số theo khả năng so sánh với ĐBSCL và cả nước."""

    PUBLISHED = 1  # Bộ GDĐT đã công bố theo tỉnh
    SECTOR_STATS = 2  # có trong thống kê ngành
    NEEDS_HARMONIZATION = 3  # cần thống nhất cách tính với các tỉnh vùng
    SELF_MEASURED = 4  # tỉnh tự đo, theo dõi nội tỉnh


class MonitoringLevel(str, Enum):
    """Ba cấp độ theo dõi."""

    PROVINCE = "province"
    COMMUNE = "commune"
    SCHOOL = "school"


@dataclass(frozen=True)
class Measure:
    """Giá trị ghi nguyên văn từ văn bản, kèm giá trị số (nếu đã lượng hóa được)."""

    text: str = ""
    values: dict[str, float] = field(default_factory=dict)

    @property
    def is_quantified(self) -> bool:
        return bool(self.values)


@dataclass(frozen=True)
class IndicatorGroup:
    code: str
    name: str
    note: str = ""


@dataclass(frozen=True)
class Indicator:
    code: str
    group: str
    name: str
    formula: str
    direction: Direction
    comparability: Comparability
    baseline: Measure
    target_2027: Measure
    lead_units: tuple[str, ...]
    supplementary: bool = False
    breakdown: tuple[str, ...] = ()
    comparison_source: str = ""
    basis: str = ""
    notes: tuple[str, ...] = ()

    @property
    def has_target(self) -> bool:
        """Chỉ chỉ số đã có chỉ tiêu (lượng hóa) mới tính đạt / chưa đạt."""
        return self.target_2027.is_quantified

    @property
    def is_inverse(self) -> bool:
        return self.direction is Direction.INVERSE
