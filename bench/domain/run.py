#!/usr/bin/env python3
"""Ask one model every domain-benchmark item and save the raw answers.

    python3 bench/domain/run.py --base-url http://desktop:8080/v1 --model qwen3.5-9b
    python3 bench/domain/run.py --base-url ... --model ... --domains coding,electronics
    python3 bench/domain/run.py --base-url ... --model ... --skip-domains garden --resume

Talks to any OpenAI-compatible /chat/completions endpoint (llama-server, the
gateway, vLLM ...). Temperature 0, one request at a time, no streaming. When the
server is llama.cpp it also records its `timings` block (prefill/decode tok/s).

Writes bench/results/domain/<model>/answers.jsonl (one line per item) and
meta.json (args, server model list, start/end time). Grade with grade.py.
Standard library only.
"""
import argparse
import http.client
import json
import os
import re
import signal
import socket
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
DOMAINS = ["coding", "tech", "garden", "construction", "electrical", "electronics"]

# A long non-streaming request leaves the connection silent while the server thinks. Over the
# lab's Tailscale path such connections were dropped: the server finished and released the slot,
# but the client stayed ESTABLISHED until its timeout (seen 2026-10-23 with a 51 s request, and
# earlier in bench/future/fut.py). TCP keepalives every 30 s keep the path alive.
_connect = http.client.HTTPConnection.connect


def _ka_connect(self):
    _connect(self)
    self.sock.setsockopt(socket.SOL_SOCKET, socket.SO_KEEPALIVE, 1)
    for name, val in (("TCP_KEEPALIVE", 30), ("TCP_KEEPIDLE", 30), ("TCP_KEEPINTVL", 15)):
        if hasattr(socket, name):
            self.sock.setsockopt(socket.IPPROTO_TCP, getattr(socket, name), val)


http.client.HTTPConnection.connect = _ka_connect

SYSTEM = (
    "You are a careful, practical expert helping a hands-on homeowner and maker in "
    "central New Jersey (USDA zone 6b/7a) who runs a home lab, gardens, does carpentry, "
    "wiring and electronics projects. Answer accurately and concisely. Show the key "
    "calculation steps for numeric questions. Mention safety requirements where they matter."
)


def load_items(domains, ids=None):
    items = []
    for d in domains:
        path = HERE / "items" / f"{d}.json"
        for it in json.loads(path.read_text()):
            if ids and it["id"] not in ids:
                continue
            items.append(it)
    return items


def final_instruction(item):
    keys = ", ".join(f"{n['key']} ({n['unit']})" for n in item["numeric"])
    example = "; ".join(f"{n['key']}=<value>" for n in item["numeric"])
    return (
        "\n\nAfter your answer, add one last line in exactly this form, with plain numbers "
        f"(no units) in the units shown:\nFINAL: {example}\nKeys and units: {keys}."
    )


def build_messages(item, system):
    q = item["question"]
    if item.get("numeric"):
        q += final_instruction(item)
    msgs = []
    if system:
        msgs.append({"role": "system", "content": system})
    msgs.append({"role": "user", "content": q})
    return msgs


def chat(base_url, api_key, payload, timeout):
    url = base_url.rstrip("/") + "/chat/completions"
    req = urllib.request.Request(url, data=json.dumps(payload).encode(), method="POST")
    req.add_header("Content-Type", "application/json")
    if api_key:
        req.add_header("Authorization", f"Bearer {api_key}")
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return json.load(r)


def chat_stream(base_url, api_key, payload, timeout):
    """Streaming request; `timeout` is the idle limit between chunks, so a dropped connection
    is noticed within seconds instead of after the whole generation time. Rebuilds the same
    fields a non-streaming response has (content, reasoning_content, finish_reason, usage,
    llama.cpp timings)."""
    payload = dict(payload, stream=True, stream_options={"include_usage": True})
    url = base_url.rstrip("/") + "/chat/completions"
    req = urllib.request.Request(url, data=json.dumps(payload).encode(), method="POST")
    req.add_header("Content-Type", "application/json")
    if api_key:
        req.add_header("Authorization", f"Bearer {api_key}")
    content, reasoning = [], []
    out = {"finish_reason": None, "usage": {}, "timings": None}
    done = False
    with urllib.request.urlopen(req, timeout=timeout) as r:
        for raw in r:
            line = raw.decode("utf-8", errors="replace").strip()
            if not line.startswith("data:"):
                continue
            data = line[5:].strip()
            if data == "[DONE]":
                done = True
                break
            ev = json.loads(data)
            if ev.get("usage"):
                out["usage"] = ev["usage"]
            if ev.get("timings"):
                out["timings"] = ev["timings"]
            for ch in ev.get("choices") or []:
                d = ch.get("delta") or {}
                if d.get("content"):
                    content.append(d["content"])
                if d.get("reasoning_content"):
                    reasoning.append(d["reasoning_content"])
                if ch.get("finish_reason"):
                    out["finish_reason"] = ch["finish_reason"]
    if not done and out["finish_reason"] is None:
        raise TimeoutError("stream ended without [DONE]")
    return {"choices": [{"message": {"content": "".join(content), "reasoning_content": "".join(reasoning)},
                         "finish_reason": out["finish_reason"]}],
            "usage": out["usage"], "timings": out["timings"]}


def server_models(base_url, api_key):
    try:
        req = urllib.request.Request(base_url.rstrip("/") + "/models")
        if api_key:
            req.add_header("Authorization", f"Bearer {api_key}")
        with urllib.request.urlopen(req, timeout=10) as r:
            return json.load(r)
    except Exception as e:  # informational only
        return {"error": str(e)}


def slug(s):
    return re.sub(r"[^A-Za-z0-9._-]+", "_", s).strip("_")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--base-url", required=True, help="OpenAI-compatible base, e.g. http://host:8080/v1")
    ap.add_argument("--model", required=True, help="model id sent in the request")
    ap.add_argument("--label", help="results folder name (default: model id)")
    ap.add_argument("--api-key", default=os.environ.get("OPENAI_API_KEY", ""))
    ap.add_argument("--domains", default=",".join(DOMAINS), help="comma list (default: all)")
    ap.add_argument("--skip-domains", default="", help="comma list of domains to skip")
    ap.add_argument("--ids", default="", help="comma list of item ids to run (default: all)")
    ap.add_argument("--out", help="answers.jsonl path (default bench/results/domain/<label>/answers.jsonl)")
    ap.add_argument("--max-tokens", type=int, default=3072, help="for knowledge items")
    ap.add_argument("--coding-max-tokens", type=int, default=4096)
    ap.add_argument("--think-budget", type=int, default=0,
                    help="extra max_tokens added for reasoning models (e.g. 8192)")
    ap.add_argument("--no-think", action="store_true",
                    help="send chat_template_kwargs.enable_thinking=false (Qwen3.x, SmolLM3, Granite...)")
    ap.add_argument("--system", default=SYSTEM, help="system prompt ('' for none)")
    ap.add_argument("--timeout", type=float, default=900)
    ap.add_argument("--stream", action="store_true",
                    help="stream the response; --timeout then limits the gap between chunks")
    ap.add_argument("--hard-timeout", type=float, default=0,
                    help="wall-clock limit per attempt in seconds (SIGALRM); 0 = off. Catches a request "
                         "that hangs even though the socket timeout never fires")
    ap.add_argument("--retries", type=int, default=0,
                    help="re-send a request whose response never arrives within --timeout")
    ap.add_argument("--seed", type=int, default=1234)
    ap.add_argument("--resume", action="store_true", help="skip ids already in the output file")
    ap.add_argument("--vram-mib", type=float, help="peak VRAM measured on the host (recorded in meta.json)")
    ap.add_argument("--note", default="", help="free text recorded in meta.json (quant, host, flags)")
    a = ap.parse_args()

    skip = {d for d in a.skip_domains.split(",") if d}
    domains = [d for d in a.domains.split(",") if d and d not in skip]
    for d in domains:
        if d not in DOMAINS:
            sys.exit(f"unknown domain {d!r}; choose from {DOMAINS}")
    ids = {i for i in a.ids.split(",") if i} or None
    items = load_items(domains, ids)

    label = slug(a.label or a.model)
    out = Path(a.out) if a.out else ROOT / "bench" / "results" / "domain" / label / "answers.jsonl"
    out.parent.mkdir(parents=True, exist_ok=True)
    done = set()
    if a.resume and out.exists():
        for line in out.read_text().splitlines():
            if line.strip():
                done.add(json.loads(line)["id"])

    meta_path = out.parent / "meta.json"
    meta = json.loads(meta_path.read_text()) if (a.resume and meta_path.exists()) else {}
    meta.update({
        "label": label, "model": a.model, "base_url": a.base_url, "domains": domains,
        "max_tokens": a.max_tokens, "coding_max_tokens": a.coding_max_tokens,
        "think_budget": a.think_budget, "no_think": a.no_think, "seed": a.seed, "stream": a.stream,
        "system": a.system, "started": meta.get("started") or time.strftime("%Y-%m-%dT%H:%M:%S%z"),
        "server_models": server_models(a.base_url, a.api_key), "note": a.note or meta.get("note", ""),
    })
    if a.vram_mib is not None:
        meta["vram_mib"] = a.vram_mib
    meta_path.write_text(json.dumps(meta, indent=2))

    def _alarm(signum, frame):
        raise TimeoutError(f"no complete response within --hard-timeout {a.hard_timeout:.0f}s")
    signal.signal(signal.SIGALRM, _alarm)

    todo = [it for it in items if it["id"] not in done]
    print(f"{label}: {len(todo)} items ({len(done)} already done) -> {out}", file=sys.stderr)
    with out.open("a") as f:
        for n, it in enumerate(todo, 1):
            mt = (a.coding_max_tokens if it["domain"] == "coding" else a.max_tokens) + a.think_budget
            payload = {
                "model": a.model, "messages": build_messages(it, a.system),
                "temperature": 0, "max_tokens": mt, "seed": a.seed, "stream": False,
            }
            if a.no_think:
                payload["chat_template_kwargs"] = {"enable_thinking": False}
            rec = {"id": it["id"], "domain": it["domain"], "kind": it["kind"], "model": a.model, "label": label}
            t0 = time.time()
            try:
                for attempt in range(a.retries + 1):
                    t0 = time.time()
                    try:
                        if a.hard_timeout:
                            signal.alarm(int(a.hard_timeout))
                        try:
                            resp = (chat_stream if a.stream else chat)(a.base_url, a.api_key, payload, a.timeout)
                        finally:
                            signal.alarm(0)
                        break
                    except (socket.timeout, TimeoutError, ConnectionError) as e:  # lost response: ask again
                        if attempt == a.retries:
                            raise
                        rec["retries"] = attempt + 1
                        print(f"   {it['id']}: {type(e).__name__} after {time.time() - t0:.0f}s, retrying",
                              file=sys.stderr)
                msg = resp["choices"][0]["message"]
                rec.update({
                    "content": msg.get("content") or "",
                    "reasoning_content": msg.get("reasoning_content") or "",
                    "finish_reason": resp["choices"][0].get("finish_reason"),
                    "usage": resp.get("usage", {}),
                    "timings": resp.get("timings"),
                })
            except (OSError, KeyError, IndexError, ValueError) as e:  # URLError, timeouts, bad JSON
                body = ""
                if isinstance(e, urllib.error.HTTPError):
                    body = e.read().decode(errors="replace")[:500]
                rec.update({"error": f"{type(e).__name__}: {e} {body}".strip(), "content": ""})
            rec["wall_s"] = round(time.time() - t0, 3)
            t = rec.get("timings") or {}
            ct = (rec.get("usage") or {}).get("completion_tokens")
            rec["decode_tps"] = t.get("predicted_per_second") or (ct / rec["wall_s"] if ct and rec["wall_s"] else None)
            rec["prefill_tps"] = t.get("prompt_per_second")
            f.write(json.dumps(rec, ensure_ascii=False) + "\n")
            f.flush()
            status = rec.get("error") or f"{ct} tok, {rec['wall_s']}s, {rec.get('finish_reason')}"
            print(f"[{n}/{len(todo)}] {it['id']}: {status}", file=sys.stderr)

    meta["finished"] = time.strftime("%Y-%m-%dT%H:%M:%S%z")
    meta_path.write_text(json.dumps(meta, indent=2))


if __name__ == "__main__":
    main()
