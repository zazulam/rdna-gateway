import ipaddress


def free_ips(cidr, used, count):
    net = ipaddress.IPv4Network(cidr)  # strict: host bits set -> ValueError
    if net.prefixlen > 30:
        raise ValueError("prefix too long: %s" % cidr)
    taken = {ipaddress.IPv4Address(u) for u in used}
    out = []
    if count <= 0:
        return out
    for host in net.hosts():
        if host in taken:
            continue
        out.append(str(host))
        if len(out) == count:
            break
    return out
