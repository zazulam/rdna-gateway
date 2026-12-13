import re

_UNITS = {"d": 86400, "h": 3600, "m": 60, "s": 1}
_ORDER = "dhms"
_PART = re.compile(r"(\d+)([a-z])")


def parse_duration(text: str) -> int:
    s = text.strip().lower()
    if not s:
        raise ValueError("empty duration")
    total = 0
    last = -1
    pos = 0
    while pos < len(s):
        if s[pos] == " ":
            pos += 1
            continue
        m = _PART.match(s, pos)
        if not m or m.group(2) not in _UNITS:
            raise ValueError("bad duration: %r" % text)
        idx = _ORDER.index(m.group(2))
        if idx <= last:
            raise ValueError("units repeated or out of order: %r" % text)
        last = idx
        total += int(m.group(1)) * _UNITS[m.group(2)]
        pos = m.end()
    return total
