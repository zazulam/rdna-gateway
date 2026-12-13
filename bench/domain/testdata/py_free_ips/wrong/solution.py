import ipaddress


def free_ips(cidr, used, count):
    # Wrong: includes the network address, sorts as strings, no /31 check.
    net = ipaddress.ip_network(cidr, strict=False)
    used = set(used)
    addrs = sorted(str(a) for a in net if str(a) not in used)
    return addrs[:count]
