def energy_kwh(samples, max_gap_s=900):
    pts = sorted(samples, key=lambda p: p[0])
    joules = 0.0
    for (t0, w0), (t1, w1) in zip(pts, pts[1:]):
        dt = t1 - t0
        if dt <= 0 or dt > max_gap_s:
            continue
        joules += (w0 + w1) / 2.0 * dt
    return joules / 3.6e6
