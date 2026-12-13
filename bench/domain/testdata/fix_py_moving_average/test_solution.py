import pytest

from solution import moving_average


def test_basic():
    assert moving_average([1, 2, 3, 4, 5], 2) == pytest.approx([1.5, 2.5, 3.5, 4.5])


def test_window_equals_length():
    assert moving_average([2, 4, 6], 3) == pytest.approx([4.0])


def test_window_one():
    assert moving_average([3, 1, 2], 1) == pytest.approx([3.0, 1.0, 2.0])


def test_no_state_between_calls():
    a = moving_average([1, 1, 1], 2)
    b = moving_average([5, 5, 5], 2)
    assert a == pytest.approx([1.0, 1.0])
    assert b == pytest.approx([5.0, 5.0])


def test_returns_new_list_each_time():
    a = moving_average([1, 2], 1)
    b = moving_average([1, 2], 1)
    assert a is not b


@pytest.mark.parametrize("window", [0, -1, 4])
def test_bad_window(window):
    with pytest.raises(ValueError):
        moving_average([1, 2, 3], window)


def test_float_result_from_ints():
    assert moving_average([1, 2], 2) == [1.5]


def test_long_input_fast():
    vals = list(range(200000))
    out = moving_average(vals, 1000)
    assert len(out) == 199001
    assert out[0] == pytest.approx(499.5)
    assert out[-1] == pytest.approx(199499.5)
