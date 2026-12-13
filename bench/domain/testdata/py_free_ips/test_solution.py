import pytest

from solution import free_ips


def test_basic():
    assert free_ips("192.168.1.0/24", ["192.168.1.1", "192.168.1.3"], 3) == [
        "192.168.1.2", "192.168.1.4", "192.168.1.5"]


def test_excludes_network_and_broadcast():
    got = free_ips("10.0.0.0/30", [], 10)
    assert got == ["10.0.0.1", "10.0.0.2"]


def test_used_outside_network_ignored_and_order():
    used = ["10.0.0.200", "10.1.0.1", "10.0.0.1"]
    assert free_ips("10.0.0.0/29", used, 2) == ["10.0.0.2", "10.0.0.3"]


def test_numeric_not_lexicographic_order():
    used = ["192.168.5.%d" % i for i in range(1, 10)]
    assert free_ips("192.168.5.0/24", used, 2) == ["192.168.5.10", "192.168.5.11"]


def test_full_network():
    used = ["172.16.0.1", "172.16.0.2"]
    assert free_ips("172.16.0.0/30", used, 1) == []


def test_count_zero():
    assert free_ips("192.168.1.0/24", [], 0) == []


@pytest.mark.parametrize("cidr", ["192.168.1.5/24", "10.0.0.0/31", "10.0.0.1/32", "not-a-net", "10.0.0.0/33"])
def test_bad_cidr(cidr):
    with pytest.raises(ValueError):
        free_ips(cidr, [], 1)


def test_bad_used_entry():
    with pytest.raises(ValueError):
        free_ips("10.0.0.0/24", ["10.0.0.300"], 1)


def test_used_may_be_generator():
    assert free_ips("10.0.0.0/29", (x for x in ["10.0.0.1"]), 1) == ["10.0.0.2"]
