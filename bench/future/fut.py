#!/usr/bin/env python3
"""Request drivers for the "future work" experiments (stdlib only).

  fut.py speed  --url U --tokens 32000,64000 --reps 2 --label L --tags k=v,.. --out F
      fresh prompt of ~N tokens (cache off), 128 forced decode tokens; records the
      server's own timings: prefill tok/s over the whole prompt and decode tok/s at depth.

  fut.py spec   (see spec.py)        fut.py slots (see slots.py)

All writers append one JSON line per measurement: {label, tags, params, time, results}.
"""
import argparse, http.client, json, random, socket, sys, time, urllib.request

# Long silent requests (a 16k prefill + minutes of decode with no bytes on the wire) were dropped
# somewhere on the path after ~4 min: the server finished and released the slot, the Mac side stayed
# ESTABLISHED forever. TCP keepalives every 30 s keep the path alive.
_connect = http.client.HTTPConnection.connect
def _ka_connect(self):
    _connect(self)
    self.sock.setsockopt(socket.SOL_SOCKET, socket.SO_KEEPALIVE, 1)
    for name, val in (("TCP_KEEPALIVE", 30), ("TCP_KEEPIDLE", 30), ("TCP_KEEPINTVL", 15)):
        if hasattr(socket, name):
            self.sock.setsockopt(socket.IPPROTO_TCP, getattr(socket, name), val)
http.client.HTTPConnection.connect = _ka_connect

WORDS = None


def words():
    global WORDS
    if WORDS is None:
        try:
            WORDS = [w.strip() for w in open("/usr/share/dict/words") if 3 <= len(w.strip()) <= 9 and w.strip().isalpha()]
        except OSError:
            WORDS = ["alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel", "india", "juliet"]
    return WORDS


def post(url, body, timeout=3600):
    req = urllib.request.Request(url, data=json.dumps(body).encode(), headers={"Content-Type": "application/json"})
    t0 = time.time()
    with urllib.request.urlopen(req, timeout=timeout) as r:
        out = json.loads(r.read())
    return out, time.time() - t0


def get(url, timeout=60):
    with urllib.request.urlopen(url, timeout=timeout) as r:
        return json.loads(r.read())


def ntok(url, text):
    return len(post(url + "/tokenize", {"content": text})[0]["tokens"])


def filler(rng, nchars):
    ws, out, n = words(), [], 0
    while n < nchars:
        line = " ".join(rng.choice(ws) for _ in range(12)) + ".\n"
        out.append(line)
        n += len(line)
    return "".join(out)[:nchars]


def make_prompt(url, target, seed):
    """A fresh (unique-prefix) prompt of about `target` tokens."""
    rng = random.Random(seed)
    sample = filler(rng, 20000)
    cpt = len(sample) / ntok(url, sample)  # chars per token for this tokenizer
    text = f"[run {seed} {time.time_ns()}]\n" + filler(rng, int(target * cpt))
    return text


def tags(s):
    return dict(kv.split("=", 1) for kv in s.split(",") if kv) if s else {}


def emit(path, rec):
    rec.setdefault("time", time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()))
    with open(path, "a") as f:
        f.write(json.dumps(rec) + "\n")
    print(json.dumps(rec["results"]), file=sys.stderr)


def cmd_speed(a):
    for target in [int(x) for x in a.tokens.split(",")]:
        for rep in range(a.reps):
            prompt = make_prompt(a.url, target, 1000 * rep + target)
            body = {"prompt": prompt, "n_predict": a.n_predict, "ignore_eos": True, "temperature": 0,
                    "seed": 42, "cache_prompt": False}
            out, wall = post(a.url + "/completion", body)
            t = out["timings"]
            emit(a.out, {"label": f"{a.label} {target}", "tags": {**tags(a.tags), "kind": "speed", "rep": rep},
                         "params": {"url": a.url, "target_tokens": target, "n_predict": a.n_predict, "cache_prompt": False},
                         "results": {"prompt_n": t["prompt_n"], "prompt_ms": t["prompt_ms"],
                                     "prefill_tps": t["prompt_per_second"], "predicted_n": t["predicted_n"],
                                     "decode_tps": t["predicted_per_second"], "wall_s": round(wall, 2)}})


def main():
    ap = argparse.ArgumentParser()
    sp = ap.add_subparsers(dest="cmd", required=True)
    s = sp.add_parser("speed")
    s.add_argument("--url", required=True)
    s.add_argument("--tokens", required=True)
    s.add_argument("--reps", type=int, default=1)
    s.add_argument("--n-predict", type=int, default=128)
    s.add_argument("--label", default="")
    s.add_argument("--tags", default="")
    s.add_argument("--out", required=True)
    a = ap.parse_args()
    {"speed": cmd_speed}[a.cmd](a)


if __name__ == "__main__":
    main()
