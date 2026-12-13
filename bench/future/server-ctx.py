#!/usr/bin/env python3
"""Client side of the server (6700 XT) future-work experiments. Stdlib only; runs
on the server box next to llama-server so timings carry no network latency.

  server-ctx.py long  --url URL --tokens 56000 --seed 1 --json out.jsonl --label L --tags k=v,...
      One long chat request (synthetic filler calibrated to ~N prompt tokens with
      /tokenize), streamed: TTFT, prefill timings, or the error if it can't fit.
      Touches --sent-file the moment the request goes out.

  server-ctx.py slots --url URL --sizes 4000,16000,30000 --save-dir DIR --json out.jsonl
      Slot save/restore (docs/CONTEXT-MIGRATION.md phase 0, server half) on slot 0:
      cold prefill, save, never-erased follow-up, erase+restore (page cache evicted),
      restored follow-up, restore again (page cache warm), cold follow-up. Greedy
      decoding, fixed seed; compares the follow-up continuations for exactness.
"""
import argparse, hashlib, json, os, random, shutil, time, urllib.request, urllib.error

WORDS = ["func", "return", "error", "context", "worker", "buffer", "index", "cache",
         "request", "stream", "token", "slot", "prefix", "router", "health", "config", "model",
         "session", "agent", "tool", "result", "file", "path", "line", "value", "struct"]


def synth(rng, nbytes, kind="log"):
    out, n, line = [], 0, 0
    while n < nbytes:
        s = f"{kind} {line}: " + " ".join(rng.choice(WORDS) for _ in range(8)) + "\n"
        out.append(s); n += len(s); line += 1
    return out


def post(url, body, timeout=900):
    req = urllib.request.Request(url, data=json.dumps(body).encode(), headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return json.loads(r.read())


def get(url):
    with urllib.request.urlopen(url, timeout=30) as r:
        return json.loads(r.read())


def ntok(url, text):
    return len(post(url + "/tokenize", {"content": text})["tokens"])


def filler(url, tokens, seed, kind="log"):
    """Synthetic lines whose token count is close to `tokens` (calibrated)."""
    rng = random.Random(seed)
    lines = synth(rng, tokens * 4, kind)
    lo, hi = 1, len(lines)
    # tokens grow monotonically with lines: binary search on a coarse grid
    while hi - lo > 1:
        mid = (lo + hi) // 2
        if ntok(url, "".join(lines[:mid])) < tokens: lo = mid
        else: hi = mid
    text = "".join(lines[:lo])
    return text, ntok(url, text)


def chat(url, model, msgs, max_tokens, extra=None, timeout=900):
    """Streamed chat completion. Returns dict with ttft_ms, total_ms, text, reasoning, timings, error."""
    body = {"model": model, "messages": msgs, "max_tokens": max_tokens, "stream": True,
            "stream_options": {"include_usage": True}, "timings_per_token": False}
    body.update(extra or {})
    req = urllib.request.Request(url + "/v1/chat/completions", data=json.dumps(body).encode(),
                                 headers={"Content-Type": "application/json"})
    t0 = time.time()
    res = {"t_send": t0, "ttft_ms": None, "text": "", "reasoning": "", "timings": None, "usage": None, "error": None}
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            for raw in r:
                line = raw.decode().strip()
                if not line.startswith("data: {"):
                    continue
                c = json.loads(line[6:])
                for ch in c.get("choices", []):
                    d = ch.get("delta", {})
                    if (d.get("content") or d.get("reasoning_content")) and res["ttft_ms"] is None:
                        res["ttft_ms"] = (time.time() - t0) * 1000
                    res["text"] += d.get("content") or ""
                    res["reasoning"] += d.get("reasoning_content") or ""
                if c.get("timings"): res["timings"] = c["timings"]
                if c.get("usage"): res["usage"] = c["usage"]
    except urllib.error.HTTPError as e:
        res["error"] = f"HTTP {e.code}: {e.read().decode(errors='replace')[:400]}"
    except Exception as e:  # noqa: BLE001 - record whatever went wrong
        res["error"] = repr(e)[:400]
    res["t_end"] = time.time()
    res["total_ms"] = (res["t_end"] - t0) * 1000
    return res


def tags_of(s):
    return dict(kv.split("=", 1) for kv in s.split(",") if kv) if s else {}


def emit(path, rec):
    rec.setdefault("time", time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()))
    line = json.dumps(rec)
    print(line, flush=True)
    if path:
        with open(path, "a") as f:
            f.write(line + "\n")


def think_off(model):
    # Gemma 4 / Qwen 3: enable_thinking; gpt-oss: reasoning_effort.
    return {"chat_template_kwargs": {"enable_thinking": False, "reasoning_effort": "low"}}


def cmd_long(a):
    text, n = filler(a.url, a.tokens, a.seed)
    msgs = [{"role": "system", "content": "You are a log analyst. Answer briefly."},
            {"role": "user", "content": text + "\nWhat is the first word on line 3? One word."}]
    if a.sent_file:
        open(a.sent_file, "w").close()
    r = chat(a.url, a.model, msgs, a.max_tokens, {"ignore_eos": True, "temperature": 0, **think_off(a.model)})
    t = r["timings"] or {}
    emit(a.json, {"label": a.label, "tags": tags_of(a.tags), "kind": "long-request",
                  "target_tokens": a.tokens, "filler_tokens": n, "ok": r["error"] is None, "error": r["error"],
                  "ttft_ms": r["ttft_ms"], "total_ms": r["total_ms"],
                  "prompt_n": t.get("prompt_n"), "prompt_ms": t.get("prompt_ms"),
                  "prompt_tps": t.get("prompt_per_second"), "cache_n": t.get("cache_n"),
                  "predicted_n": t.get("predicted_n"), "predicted_tps": t.get("predicted_per_second"),
                  "t_send": r["t_send"], "t_end": r["t_end"]})


def slot_action(url, slot, action, filename=None):
    t0 = time.time()
    body = {"filename": filename} if filename else {}
    try:
        res = post(f"{url}/slots/{slot}?action={action}", body)
    except urllib.error.HTTPError as e:
        res = {"error": f"HTTP {e.code}: {e.read().decode(errors='replace')[:400]}"}
    return (time.time() - t0) * 1000, res


def evict(path):
    """Drop a file from the page cache without root (clean pages only)."""
    fd = os.open(path, os.O_RDONLY)
    try:
        os.fsync(fd)
        os.posix_fadvise(fd, 0, 0, os.POSIX_FADV_DONTNEED)
    finally:
        os.close(fd)


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for b in iter(lambda: f.read(1 << 20), b""):
            h.update(b)
    return h.hexdigest()


def slot_tokens(url, slot=0):
    s = next(x for x in get(url + "/slots") if x["id"] == slot)
    return {k: s.get(k) for k in ("n_ctx", "n_prompt_tokens", "n_prompt_tokens_cache", "n_prompt_tokens_processed", "is_processing")}


def summ(r):
    t = r["timings"] or {}
    return {"ttft_ms": r["ttft_ms"], "total_ms": r["total_ms"], "prompt_n": t.get("prompt_n"),
            "prompt_ms": t.get("prompt_ms"), "cache_n": t.get("cache_n"), "predicted_n": t.get("predicted_n"),
            "error": r["error"]}


def cmd_slots(a):
    props = get(a.url + "/props")
    build = props.get("build_info")
    base = {"tags": tags_of(a.tags), "build": build, "model": a.model}
    gen = {"temperature": 0, "seed": 42, "id_slot": 0, **think_off(a.model)}
    for size in [int(s) for s in a.sizes.split(",")]:
        text, n = filler(a.url, size, 1000 + size)
        system = "You are a careful log analyst. Keep answers short."
        m1 = [{"role": "system", "content": system},
              {"role": "user", "content": text + "\nSummarise what lines 0 to 4 have in common, in two sentences."}]
        fname = f"{a.prefix}-{size}.bin"
        fpath = os.path.join(a.save_dir, fname)
        rec = dict(base, label=f"{a.label} {size}", kind="slot-save-restore", target_tokens=size, filler_tokens=n, file=fname)

        slot_action(a.url, 0, "erase")
        c1 = chat(a.url, a.model, m1, a.max_tokens, gen)
        rec["cold_turn1"] = summ(c1)
        rec["slot_after_turn1"] = slot_tokens(a.url)
        if c1["error"]:
            emit(a.json, rec); continue

        ms, res = slot_action(a.url, 0, "save", fname)
        rec["save_wall_ms"], rec["save_resp"] = ms, res
        rec["file_bytes"] = os.path.getsize(fpath) if os.path.exists(fpath) else None

        m2 = m1 + [{"role": "assistant", "content": c1["text"]},
                   {"role": "user", "content": "Now name five words that appear on line 7, comma-separated."}]
        warm = chat(a.url, a.model, m2, a.max_tokens, gen)  # never erased
        rec["warm_turn2"] = summ(warm)

        slot_action(a.url, 0, "erase")
        evict(fpath)
        ms, res = slot_action(a.url, 0, "restore", fname)
        rec["restore_disk_wall_ms"], rec["restore_disk_resp"] = ms, res
        rec["slot_after_restore"] = slot_tokens(a.url)
        rest = chat(a.url, a.model, m2, a.max_tokens, gen)
        rec["restored_turn2"] = summ(rest)

        slot_action(a.url, 0, "erase")
        ms, res = slot_action(a.url, 0, "restore", fname)  # file now in page cache
        rec["restore_cached_wall_ms"], rec["restore_cached_resp"] = ms, res

        slot_action(a.url, 0, "erase")
        cold2 = chat(a.url, a.model, m2, a.max_tokens, gen)
        rec["cold_turn2"] = summ(cold2)

        ref = (warm["reasoning"], warm["text"])
        rec["exact_restored_vs_warm"] = (rest["reasoning"], rest["text"]) == ref
        rec["exact_cold_vs_warm"] = (cold2["reasoning"], cold2["text"]) == ref
        rec["turn2_text_warm"] = warm["text"][:300]
        if not rec["exact_restored_vs_warm"]:
            rec["turn2_text_restored"] = rest["text"][:300]
        if not rec["exact_cold_vs_warm"]:
            rec["turn2_text_cold"] = cold2["text"][:300]
        if rec["file_bytes"]:
            rec["file_sha256"] = sha256(fpath)
        if a.keep and size == a.keep and a.keep_dir:
            os.makedirs(a.keep_dir, exist_ok=True)
            kept = os.path.join(a.keep_dir, fname)
            shutil.move(fpath, kept)
            pj = os.path.join(a.keep_dir, f"{a.prefix}-{size}-prompt.json")
            with open(pj, "w") as f:
                json.dump({"model": a.model, "build": build, "slot_file": fname, "file_sha256": rec.get("file_sha256"),
                           "turn1_request": {"model": a.model, "messages": m1, "max_tokens": a.max_tokens, **gen},
                           "turn1_reply": {"content": c1["text"], "reasoning_content": c1["reasoning"]},
                           "turn2_request": {"model": a.model, "messages": m2, "max_tokens": a.max_tokens, **gen},
                           "turn2_reply_never_erased": {"content": warm["text"], "reasoning_content": warm["reasoning"]},
                           "server_flags": a.server_flags}, f, indent=1)
            rec["kept"] = [kept, pj]
        elif os.path.exists(fpath):
            os.remove(fpath)
        emit(a.json, rec)


def main():
    p = argparse.ArgumentParser()
    p.add_argument("cmd", choices=["long", "slots"])
    p.add_argument("--url", required=True)
    p.add_argument("--model", default="gemma4:12b")
    p.add_argument("--tokens", type=int, default=56000)
    p.add_argument("--seed", type=int, default=1)
    p.add_argument("--max-tokens", type=int, default=32)
    p.add_argument("--sent-file")
    p.add_argument("--sizes", default="4000,16000,30000")
    p.add_argument("--save-dir")
    p.add_argument("--prefix", default="slot")
    p.add_argument("--keep", type=int, default=0)
    p.add_argument("--keep-dir")
    p.add_argument("--server-flags", default="")
    p.add_argument("--json")
    p.add_argument("--label", default="")
    p.add_argument("--tags", default="")
    a = p.parse_args()
    {"long": cmd_long, "slots": cmd_slots}[a.cmd](a)


if __name__ == "__main__":
    main()
