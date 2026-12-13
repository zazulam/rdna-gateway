import re


def parse_duration(text):
    # Plausible but wrong: no validation of order/repeats, "d" missing.
    units = {"h": 3600, "m": 60, "s": 1}
    total = 0
    for num, unit in re.findall(r"(\d+)([hms])", text.lower()):
        total += int(num) * units[unit]
    return total
