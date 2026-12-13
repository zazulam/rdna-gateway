def parse_leases(text, now):
    # Wrong: keeps the last line per MAC, treats 0 as expired, keeps "*".
    out = {}
    for line in text.splitlines():
        f = line.split()
        if len(f) < 4:
            continue
        if int(f[0]) <= now:
            continue
        out[f[1].lower()] = {"ip": f[2], "hostname": f[3], "expires": int(f[0])}
    return out
