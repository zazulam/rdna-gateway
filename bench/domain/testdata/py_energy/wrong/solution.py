def energy_kwh(samples, max_gap_s=900):
    # Wrong: left-rectangle rule, no sort, ignores gaps.
    total = 0.0
    for (t0, w0), (t1, _w1) in zip(samples, samples[1:]):
        total += w0 * (t1 - t0)
    return total / 3.6e6
