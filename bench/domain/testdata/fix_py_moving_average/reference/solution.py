def moving_average(values, window):
    if window < 1 or window > len(values):
        raise ValueError("window must be between 1 and len(values)")
    out = []
    s = sum(values[:window])
    out.append(s / window)
    for i in range(window, len(values)):
        s += values[i] - values[i - window]
        out.append(s / window)
    return out
