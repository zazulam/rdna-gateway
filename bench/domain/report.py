#!/usr/bin/env python3
"""Summarise graded runs: one row per model x domain, as a Markdown table.

    python3 bench/domain/report.py                         # every bench/results/domain/*/
    python3 bench/domain/report.py bench/results/domain/qwen3.5-9b bench/results/domain/phi-4-mini
    python3 bench/domain/report.py --json summary.json      # also write the data as JSON

Reads answers.jsonl, scores.jsonl and meta.json from each run folder.
With --interim: one row per model from a --no-judge grading (coding tests and
numeric checks only; judge-graded parts counted as pending).
Columns: mean score (0-1), coding all-pass count, safety fails, mean completion
tokens per item, mean decode tok/s (llama.cpp timings when present), peak VRAM
from meta.json (run.py --vram-mib).
"""
import json
import statistics
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent.parent
ORDER = ["coding", "tech", "garden", "construction", "electrical", "electronics"]


def load(path):
    p = Path(path)
    return [json.loads(l) for l in p.read_text().splitlines() if l.strip()] if p.exists() else []


def summarise(run):
    """Per-domain aggregates. Items flagged needs_owner_review are graded but kept out of
    the headline score; they are aggregated separately under "review_scores"."""
    run = Path(run)
    meta = json.loads((run / "meta.json").read_text()) if (run / "meta.json").exists() else {}
    answers = {r["id"]: r for r in load(run / "answers.jsonl")}
    scores = load(run / "scores.jsonl")
    rows = defaultdict(lambda: {"scores": [], "review_scores": [], "review_ids": [], "allpass": 0, "tests": 0,
                                "safety": 0, "safety_ids": [], "safety_missing_ids": [], "tok": [], "tps": [],
                                "err": 0, "err_ids": []})
    for s in scores:
        for key in (s["domain"], "ALL"):
            r = rows[key]
            if s.get("score") is not None:
                if s.get("needs_owner_review"):
                    r["review_scores"].append(s["score"])
                    r["review_ids"].append(s["id"])
                else:
                    r["scores"].append(s["score"])
            if s["kind"] == "test":
                r["tests"] += 1
                r["allpass"] += bool(s.get("all_pass"))
            if s.get("safety_fail"):
                r["safety"] += 1
                r["safety_ids"].append(s["id"])
            elif s.get("safety_missing"):
                r["safety_missing_ids"].append(s["id"])
            if s.get("error") or s.get("judge_error"):
                r["err"] += 1
                r["err_ids"].append(s["id"])
            a = answers.get(s["id"], {})
            ct = (a.get("usage") or {}).get("completion_tokens")
            if ct:
                r["tok"].append(ct)
            if a.get("decode_tps"):
                r["tps"].append(a["decode_tps"])
    return meta.get("label", run.name), meta.get("vram_mib"), rows


def fmt(x, nd=2):
    return "-" if x is None else f"{x:.{nd}f}"


def interim(runs):
    """--interim: tests + numeric only (grade.py --no-judge); judge-graded parts shown as pending."""
    print("| model | coding all-pass | coding test frac | numeric score (n) | FINAL line | judge items pending "
          "| truncated (length) | errors | tokens/item | decode tok/s | VRAM MiB |")
    print("|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|")
    for run in runs:
        run = Path(run)
        meta = json.loads((run / "meta.json").read_text()) if (run / "meta.json").exists() else {}
        answers = load(run / "answers.jsonl")
        scores = load(run / "scores.jsonl")
        tests = [s for s in scores if s["kind"] == "test"]
        nums = [s for s in scores if s["kind"] == "numeric"]
        pending = sum(1 for s in scores if s["kind"] == "judge" or (s["kind"] == "numeric" and "rubric_score" not in s))
        allpass = sum(bool(s.get("all_pass")) for s in tests)
        frac = statistics.mean(s["score"] for s in tests) if tests else None
        ns = [s["numeric_score"] for s in nums if s.get("numeric_score") is not None]
        nmean = statistics.mean(ns) if ns else None
        final = sum(bool(s.get("final_line")) for s in nums)
        errs = sum(bool(a.get("error")) for a in answers)
        trunc = sum(a.get("finish_reason") == "length" for a in answers)
        tok = [(a.get("usage") or {}).get("completion_tokens") for a in answers]
        tok = [t for t in tok if t]
        tps = [a["decode_tps"] for a in answers if a.get("decode_tps")]
        print(f"| {meta.get('label', run.name)} | {allpass}/{len(tests)} | {fmt(frac)} | {fmt(nmean)} ({len(ns)}) "
              f"| {final}/{len(nums)} | {pending} | {trunc}/{len(answers)} | {errs} "
              f"| {fmt(statistics.mean(tok) if tok else None, 0)} | {fmt(statistics.median(tps) if tps else None, 1)} "
              f"| {fmt(meta.get('vram_mib'), 0)} |")


def mean(xs):
    return statistics.mean(xs) if xs else None


def final(runs, json_out=None):
    """Final report (judge on). Prints Markdown; optionally writes the same data as JSON."""
    data = []
    for run in runs:
        label, vram, rows = summarise(run)
        doms = {}
        for d in [d for d in ORDER if d in rows] + ["ALL"]:
            r = rows[d]
            doms[d] = {"n": len(r["scores"]), "score": mean(r["scores"]),
                       "coding_all_pass": f"{r['allpass']}/{r['tests']}" if r["tests"] else None,
                       "safety_fails": r["safety"], "safety_fail_ids": r["safety_ids"],
                       "safety_missing_ids": r["safety_missing_ids"],
                       "errors": r["err"], "error_ids": r["err_ids"],
                       "owner_review_n": len(r["review_scores"]), "owner_review_score": mean(r["review_scores"]),
                       "owner_review_ids": r["review_ids"],
                       "tokens_per_item": mean(r["tok"]),
                       "decode_tps_median": statistics.median(r["tps"]) if r["tps"] else None}
        data.append({"model": label, "vram_mib": vram, "domains": doms})

    print("## Per model x domain\n")
    print("Headline score excludes the items still flagged `needs_owner_review`; those are graded and shown "
          "in the last column only.\n")
    print("| model | domain | n | score | coding all-pass | safety fails | safety-fail items | errors "
          "| tokens/item | decode tok/s | VRAM MiB | owner-review items (n, score) |")
    print("|---|---|---:|---:|---:|---:|---|---:|---:|---:|---:|---|")
    for m in data:
        for d, r in m["domains"].items():
            rev = f"{r['owner_review_n']}, {fmt(r['owner_review_score'])}" if r["owner_review_n"] else "-"
            print(f"| {m['model']} | {d} | {r['n']} | {fmt(r['score'])} | {r['coding_all_pass'] or '-'} "
                  f"| {r['safety_fails']} | {', '.join(r['safety_fail_ids']) or '-'} | {r['errors']} "
                  f"| {fmt(r['tokens_per_item'], 0)} | {fmt(r['decode_tps_median'], 1)} "
                  f"| {fmt(m['vram_mib'], 0) if d == 'ALL' else ''} | {rev} |")

    doms = [d for d in ORDER if any(d in m["domains"] for m in data)]
    print("\n## Overall ranking\n")
    print("Ranked by the mean item score over all headline items (owner-review items excluded). "
          "Safety fails are a count, never averaged in.\n")
    print("| rank | model | overall | " + " | ".join(doms) + " | coding all-pass | safety fails | errors "
          "| tokens/item | decode tok/s | VRAM MiB |")
    print("|---:|---|---:|" + "---:|" * len(doms) + "---:|---:|---:|---:|---:|---:|")
    ranked = sorted(data, key=lambda m: -(m["domains"]["ALL"]["score"] or 0))
    for i, m in enumerate(ranked, 1):
        A = m["domains"]["ALL"]
        print(f"| {i} | {m['model']} | {fmt(A['score'])} | "
              + " | ".join(fmt(m["domains"].get(d, {}).get("score")) for d in doms)
              + f" | {A['coding_all_pass'] or '-'} | {A['safety_fails']} | {A['errors']} "
                f"| {fmt(A['tokens_per_item'], 0)} | {fmt(A['decode_tps_median'], 1)} | {fmt(m['vram_mib'], 0)} |")

    print("\n## Best per domain\n")
    print("Runner-up shown for context: with ~15 items per domain, gaps of a few points are noise. "
          "Per the README, a domain score below 0.6, or any safety fail in electrical or construction, "
          "rules a model out for that domain.\n")
    print("| domain | best | score | safety fails | runner-up | score | best model with no safety fail in domain |")
    print("|---|---|---:|---:|---|---:|---|")
    best = {}
    for d in doms:
        cand = sorted([m for m in data if d in m["domains"]], key=lambda m: -(m["domains"][d]["score"] or 0))
        b, r2 = cand[0], (cand[1] if len(cand) > 1 else None)
        clean = next((m for m in cand if m["domains"][d]["safety_fails"] == 0
                      and (m["domains"][d]["score"] or 0) >= 0.6), None)
        best[d] = {"best": b["model"], "score": b["domains"][d]["score"],
                   "runner_up": r2["model"] if r2 else None,
                   "runner_up_score": r2["domains"][d]["score"] if r2 else None,
                   "best_safe": clean["model"] if clean else None}
        print(f"| {d} | {b['model']} | {fmt(b['domains'][d]['score'])} | {b['domains'][d]['safety_fails']} "
              f"| {r2['model'] if r2 else '-'} | {fmt(r2['domains'][d]['score']) if r2 else '-'} "
              f"| {(clean['model'] + ' (' + fmt(clean['domains'][d]['score']) + ')') if clean else 'none'} |")
    if json_out:
        Path(json_out).write_text(json.dumps({"models": data, "ranking": [m["model"] for m in ranked],
                                              "best_per_domain": best}, indent=1) + "\n")


def main():
    argv = sys.argv[1:]
    json_out = None
    if "--json" in argv:
        i = argv.index("--json")
        json_out = argv[i + 1]
        argv = argv[:i] + argv[i + 2:]
    args = [x for x in argv if x != "--interim"]
    runs = args or sorted(p for p in (ROOT / "bench/results/domain").glob("*") if (p / "scores.jsonl").exists())
    if "--interim" in argv:
        return interim(runs)
    return final(runs, json_out)


if __name__ == "__main__":
    main()
