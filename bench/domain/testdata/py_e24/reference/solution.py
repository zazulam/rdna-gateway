import math

E24 = [1.0, 1.1, 1.2, 1.3, 1.5, 1.6, 1.8, 2.0, 2.2, 2.4, 2.7, 3.0,
       3.3, 3.6, 3.9, 4.3, 4.7, 5.1, 5.6, 6.2, 6.8, 7.5, 8.2, 9.1]


def nearest_e24(ohms):
    if not (1.0 <= ohms <= 10e6):
        raise ValueError("out of range: %r" % ohms)
    best = None
    target = math.log(ohms)
    for exp in range(0, 8):
        for base in E24 + [10.0]:
            v = round(base * 10 ** exp, 6)
            if v < 1.0 or v > 10e6:
                continue
            d = abs(math.log(v) - target)
            # ties go to the larger value (candidates ascend, so use <=)
            if best is None or d <= best[0] + 1e-12:
                best = (d, v)
    return best[1]
