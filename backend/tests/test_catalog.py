from collections import Counter

from edumetrics.catalog.loader import load_catalog
from edumetrics.domain.models import Direction

catalog = load_catalog()


def test_has_41_indicators_in_7_groups():
    assert len(catalog.groups) == 7
    assert len(catalog.indicators) == 41


def test_group_sizes_match_source_document():
    sizes = Counter(i.group for i in catalog.indicators)
    assert sizes == {"A": 8, "B": 8, "C": 4, "D": 6, "E": 5, "F": 5, "G": 5}


def test_comparability_distribution_matches_section_iv2():
    dist = Counter(int(i.comparability) for i in catalog.indicators)
    assert dist == {1: 4, 2: 20, 3: 11, 4: 6}


def test_inverse_indicators():
    inverse = {i.code for i in catalog.indicators if i.direction is Direction.INVERSE}
    assert inverse == {"A2", "G1"}


def test_lookup():
    assert catalog.get("B7").name == "Tỷ lệ tốt nghiệp THPT"
    assert catalog.get("B7").baseline.values["total"] == 98.84
