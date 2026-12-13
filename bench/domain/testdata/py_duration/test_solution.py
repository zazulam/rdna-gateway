import pytest

from solution import parse_duration


@pytest.mark.parametrize("text,want", [
    ("45s", 45),
    ("1h30m", 5400),
    ("2d", 172800),
    ("1d2h3m4s", 93784),
    ("1h 30m", 5400),
    ("  10M ", 600),
    ("0s", 0),
    ("90m", 5400),
    ("1H5S", 3605),
])
def test_valid(text, want):
    assert parse_duration(text) == want


@pytest.mark.parametrize("text", [
    "", "   ", "90", "h", "1x", "1h1h", "30m1h", "-5m", "1.5h", "1h30", "m30",
])
def test_invalid(text):
    with pytest.raises(ValueError):
        parse_duration(text)


def test_returns_int():
    assert isinstance(parse_duration("1m"), int)
