def _rank(expires):
    # 0 means "never expires", which outranks any finite expiry.
    return float("inf") if expires == 0 else expires


def parse_leases(text, now):
    out = {}
    for line in text.splitlines():
        fields = line.split()
        if len(fields) < 4:
            continue
        try:
            expires = int(fields[0])
        except ValueError:
            continue
        if expires != 0 and expires <= now:
            continue
        mac = fields[1].lower()
        host = None if fields[3] == "*" else fields[3]
        rec = {"ip": fields[2], "hostname": host, "expires": expires}
        old = out.get(mac)
        if old is None or _rank(expires) > _rank(old["expires"]):
            out[mac] = rec
    return out
