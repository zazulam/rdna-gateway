from solution import parse_leases

NOW = 1_700_000_000

TEXT = """\
1700003600 AA:BB:CC:00:11:22 192.168.1.50 nas 01:aa:bb:cc:00:11:22
1699990000 aa:bb:cc:00:11:33 192.168.1.51 oldphone *
0 de:ad:be:ef:00:01 192.168.1.10 printer *
1700000500 de:ad:be:ef:00:02 192.168.1.60 * *

garbage line
1700000000 de:ad:be:ef:00:03 192.168.1.61 exactlynow *
1700001000 aa:bb:cc:00:11:22 192.168.1.70 nas-old *
1700009999 de:ad:be:ef:00:04 192.168.1.80 esp32
"""


def test_keys_lowercase_and_expired_dropped():
    got = parse_leases(TEXT, NOW)
    assert set(got) == {
        "aa:bb:cc:00:11:22",
        "de:ad:be:ef:00:01",
        "de:ad:be:ef:00:02",
        "de:ad:be:ef:00:04",
    }


def test_latest_expiry_wins():
    got = parse_leases(TEXT, NOW)
    assert got["aa:bb:cc:00:11:22"] == {"ip": "192.168.1.50", "hostname": "nas", "expires": 1700003600}


def test_infinite_lease():
    got = parse_leases(TEXT, NOW)
    assert got["de:ad:be:ef:00:01"] == {"ip": "192.168.1.10", "hostname": "printer", "expires": 0}


def test_unknown_hostname_is_none():
    got = parse_leases(TEXT, NOW)
    assert got["de:ad:be:ef:00:02"]["hostname"] is None


def test_four_field_line_ok():
    got = parse_leases(TEXT, NOW)
    assert got["de:ad:be:ef:00:04"]["ip"] == "192.168.1.80"


def test_infinite_beats_finite_for_same_mac():
    text = "1700005000 11:22:33:44:55:66 10.0.0.5 a *\n0 11:22:33:44:55:66 10.0.0.6 b *\n"
    got = parse_leases(text, NOW)
    assert got["11:22:33:44:55:66"]["ip"] == "10.0.0.6"
    text2 = "0 11:22:33:44:55:66 10.0.0.6 b *\n1700005000 11:22:33:44:55:66 10.0.0.5 a *\n"
    assert parse_leases(text2, NOW)["11:22:33:44:55:66"]["ip"] == "10.0.0.6"


def test_empty():
    assert parse_leases("", NOW) == {}
