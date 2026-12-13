import pytest

from solution import energy_kwh


def test_constant_one_hour():
    # 1000 W for one hour = 1 kWh (samples every 15 min, within the default gap)
    s = [(t, 1000) for t in range(0, 3601, 900)]
    assert energy_kwh(s) == pytest.approx(1.0)


def test_trapezoid_ramp():
    # 0 -> 2000 W linearly over 15 min = average 1000 W * 0.25 h = 0.25 kWh
    assert energy_kwh([(0, 0), (900, 2000)]) == pytest.approx(0.25)


def test_unsorted_input():
    s = [(1800, 1000), (0, 1000), (3600, 1000), (2700, 1000), (900, 1000)]
    assert energy_kwh(s) == pytest.approx(1.0)


def test_gap_skipped():
    # The 0..900 interval counts; the 900..5000 gap (> 900 s) is skipped.
    s = [(0, 400), (900, 400), (5000, 400), (5600, 400)]
    want = (400 * 900 + 400 * 600) / 3.6e6
    assert energy_kwh(s) == pytest.approx(want)


def test_gap_equal_to_max_counts():
    assert energy_kwh([(0, 3600), (900, 3600)], max_gap_s=900) == pytest.approx(0.9)


def test_custom_max_gap():
    s = [(0, 1000), (3600, 1000)]
    assert energy_kwh(s, max_gap_s=60) == pytest.approx(0.0)
    assert energy_kwh(s, max_gap_s=3600) == pytest.approx(1.0)


def test_negative_export():
    assert energy_kwh([(0, -1000), (600, -1000)]) == pytest.approx(-1000 * 600 / 3.6e6)


def test_duplicates_and_short_input():
    assert energy_kwh([]) == 0
    assert energy_kwh([(5, 100)]) == 0
    assert energy_kwh([(0, 100), (0, 100), (360, 100)]) == pytest.approx(0.01)


def test_does_not_mutate():
    s = [(10, 1.0), (0, 2.0)]
    energy_kwh(s)
    assert s == [(10, 1.0), (0, 2.0)]
