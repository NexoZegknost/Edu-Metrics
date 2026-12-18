import pytest

from edumetrics.analytics.evaluation import (
    GapStatus,
    achievement,
    classify_gap,
    evaluate,
    gap,
    progress_pp,
    share_met,
    weighted_average,
)
from edumetrics.domain.models import Direction

INV = Direction.INVERSE


def test_achievement_positive_and_inverse():
    assert achievement(99.0, 99.2) == pytest.approx(99.798, rel=1e-3)
    # Bỏ học THPT: thực hiện 1,4% so với chỉ tiêu 1,4% -> đạt 100%
    assert achievement(1.4, 1.4, INV) == pytest.approx(100)
    assert achievement(1.57, 1.4, INV) < 100


def test_progress_sign_means_improvement():
    assert progress_pp(98.91, 98.84) == pytest.approx(0.07)
    assert progress_pp(1.40, 1.57, INV) == pytest.approx(0.17)


def test_gap_classification():
    assert classify_gap(gap(98.84, 99.25)) is GapStatus.EQUIVALENT
    assert classify_gap(gap(98.0, 99.25)) is GapStatus.WORSE
    assert classify_gap(gap(1.0, 2.0, INV)) is GapStatus.BETTER


def test_weighted_average():
    # tổng tử số / tổng mẫu số, không phải trung bình cộng các tỷ lệ
    assert weighted_average([(90, 100), (10, 100)]) == pytest.approx(50)
    assert weighted_average([(9, 10), (10, 100)]) == pytest.approx(19 / 110 * 100)


def test_evaluate_and_share_met():
    r1 = evaluate("B7", 98.95, target=98.91, previous=98.84, national_avg=99.0)
    r2 = evaluate("A2", 1.57, direction=INV, target=1.4)
    r3 = evaluate("A5", 80.0)  # chưa có chỉ tiêu -> không tính đạt/chưa đạt
    assert r1.met is True and r2.met is False and r3.met is None
    assert r1.gap_national_status is GapStatus.EQUIVALENT
    assert share_met([r1, r2, r3]) == pytest.approx(50)
