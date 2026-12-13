#!/usr/bin/env python3
"""Print compact tables from bench/results/future/desktop-*.jsonl."""
import json, os, sys
D = os.path.join(os.path.dirname(__file__), "..", "results", "future")
def rows(f):
    p = os.path.join(D, f)
    return [json.loads(l) for l in open(p)] if os.path.exists(p) else []
which = sys.argv[1] if len(sys.argv) > 1 else "all"
if which in ("kv", "all"):
    for d in rows("desktop-kv.jsonl"):
        t, r = d["tags"], d.get("results", {})
        k = t.get("kind")
        if k == "fit":
            print("FIT", t["model"], t["kv"], t["ctx"], r["fits"], r["kv_mib"], r["compute_mib"], r["vram_used_mib_all_procs"])
        elif k == "speed":
            print("SPEED", t["model"], t["kv"], r["prompt_n"], round(r["prefill_tps"]), round(r["decode_tps"], 1))
        elif k == "needle":
            print("NEEDLE", d["label"], d.get("recall_pct"), [(n["prompt_tokens"], n["depth_pct"], n["correct"], round(n["ttft_ms"] / 1000, 1)) for n in d.get("needle", [])])
if which in ("spec", "all"):
    for d in rows("desktop-spec.jsonl"):
        t, r = d["tags"], d["results"]
        print("SPEC", t["model"], t["spec"], t["task"], t["size"], r["prompt_n"], r["predicted_n"], round(r["decode_tps"] or 0, 1),
              r["draft_n"], r["draft_accepted"], r["accept_rate"] and round(r["accept_rate"], 2), r["edit_correct"], r["output_sha256"], r["finish"])
if which in ("slots", "all"):
    for d in rows("desktop-slots.jsonl"):
        print("SLOT", d["tags"]["model"], d["tags"].get("parallel"), d["tags"]["tokens"], d["tags"]["step"], json.dumps(d["results"]))
if which in ("budget", "all2"):
    from collections import defaultdict
    agg = defaultdict(list)
    for d in rows("desktop2-budget.jsonl"):
        t, r = d["tags"], d["results"]
        key = (t["budget"], t.get("message") or "", t.get("req_budget"))
        agg[key].append(r)
        print("BUDGET", key, t["qid"], r["completion_tokens"], r["reasoning_tokens"], r["wall_s"], r["finish"],
              "EMPTY" if r["content_empty"] else "", r["correct"], repr(r["answer"][:50]))
    for k, rs in agg.items():
        n = len(rs)
        print("BUDGET-SUM", k, "n", n, "correct", sum(r["correct"] for r in rs),
              "empty", sum(r["content_empty"] for r in rs), "len-cut", sum(r["finish"] == "length" for r in rs),
              "mean_tok", round(sum(r["completion_tokens"] for r in rs) / n), "mean_rtok", round(sum(r["reasoning_tokens"] for r in rs) / n),
              "total_wall", round(sum(r["wall_s"] for r in rs), 1), "mean_wall", round(sum(r["wall_s"] for r in rs) / n, 1))
for f in (["desktop2-mtp.jsonl"] if which in ("mtp", "all2") else []) + (["desktop2-dflash.jsonl"] if which in ("dflash", "all2") else []):
    for d in rows(f):
        t, r = d["tags"], d["results"]
        if t.get("kind") in ("start", "end"):
            print("CFG", t["label"], t.get("kind"), t.get("ncmoe", ""), r.get("started", ""), r.get("vram_used_mib_all_procs"), r.get("error", "")[:200])
            continue
        print("RUN", t.get("label", t["model"]), t["task"], t.get("size", ""), r["prompt_n"], r["predicted_n"], round(r["decode_tps"] or 0, 1),
              r["draft_n"], r["draft_accepted"], r["accept_rate"] and round(r["accept_rate"], 2), r.get("edit_correct", ""), r["output_sha256"], r["finish"])
