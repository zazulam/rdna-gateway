import pytest

from solution import nearest_e24


@pytest.mark.parametrize("x,want", [
    (4700, 4700), (300, 300), (290, 300), (1000, 1000), (1.0, 1.0),
    (10e6, 10e6), (5000, 5100), (95, 91), (96, 100), (12345, 12000),
    (0.0047e6, 4700), (220, 220), (2.5, 2.4), (8.6, 8.2), (8.7, 9.1),
    (6.5, 6.8), (3.4, 3.3), (976, 1000), (1.04, 1.0), (1.06, 1.1), (1.05, 1.1),
])
def test_values(x, want):
    assert nearest_e24(x) == pytest.approx(want, rel=1e-9)


@pytest.mark.parametrize("x", [0, -10, 0.5, 10.1e6])
def test_out_of_range(x):
    with pytest.raises(ValueError):
        nearest_e24(x)
