#!/usr/bin/env python3
"""Experiment D1: gemma4 reasoning budget.

Sends a fixed set of 12 short-answer questions (arithmetic word problems, unit
conversions, README facts, one code question) to one llama-server, one at a time,
and records per question: completion tokens, reasoning tokens (tokenized from
reasoning_content), wall time, finish reason, whether the final content is empty,
and whether the answer is correct.

  budget.py --url U --model gemma4 --budget -1 --out F [--max-tokens 2048]
            [--req-budget N]   # also send the per-request field thinking_budget_tokens=N
"""
import argparse, json, os, re, sys, time
sys.path.insert(0, os.path.dirname(__file__))
from fut import post, ntok, emit

ROOT = os.path.join(os.path.dirname(__file__), "..", "..")
README = open(os.path.join(ROOT, "README.md")).read().split("## What's here")[0]
TAIL = "\n\nAnswer briefly. End your reply with a final line of the form 'ANSWER: <answer>'."


def num(s):
    s = s.replace(",", "").replace("$", "")
    m = re.findall(r"-?\d+(?:\.\d+)?", s)
    return [float(x) for x in m]


def near(v):
    return lambda a: any(abs(x - v) < 1e-6 + abs(v) * 0.002 for x in num(a))


def has_all(*words):
    return lambda a: all(w.lower() in a.lower() for w in words)


def both(f, g):
    return lambda a: f(a) and g(a)


# (id, kind, question, checker, uses_readme)
QS = [
    ("trainmin", "arith", "A train leaves at 9:40 and arrives at 13:15 the same day. How many minutes is the trip?", near(215), False),
    ("pens", "arith", "Pens are sold at 3 for $2. How many dollars do 27 pens cost?", near(18), False),
    ("wall", "arith", "7 workers build a wall in 12 days. At the same rate per worker, how many days do 4 workers need?", near(21), False),
    ("pct", "arith", "What is 17% of 2,340?", near(397.8), False),
    ("kmh", "unit", "Convert 72 km/h to metres per second.", near(20), False),
    ("gib", "unit", "How many MiB are in 3.5 GiB?", near(3584), False),
    ("fahr", "unit", "Convert 65 degrees Fahrenheit to Celsius, rounded to one decimal place.", near(18.3), False),
    ("slots", "readme", "According to the README, how many slots and how much context per slot does it recommend per card? Give it as '<slots> x <context>'.",
     lambda a: bool(re.search(r"\b4\b", a)) and bool(re.search(r"32\s*k|32,?768|32000", a, re.I)), True),
    ("ncpumoe", "readme", "According to the README, what --n-cpu-moe value lets a 35B MoE fit a 16 GB card, and what decode speed in tok/s does it get? Give both numbers.",
     both(near(16), near(37)), True),
    ("embed", "readme", "According to the README, which embedding model won, and by how many points of recall@5?",
     both(has_all("embeddinggemma"), near(25)), True),
    ("vulkan", "readme", "According to the README, how many seconds did a fresh 16k-token prompt take on Vulkan, and on ROCm? Give both numbers.",
     both(near(238), near(14)), True),
    ("code", "code", "What does this Python print?\n\ndef f(xs):\n    return sum(x * x for x in xs if x % 2)\n\nprint(f([1, 2, 3, 4, 5]))", near(35), False),
]


def answer_part(content):
    m = re.findall(r"ANSWER:\s*(.+)", content or "", re.I)
    return m[-1].strip() if m else (content or "").strip()[-200:]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", required=True)
    ap.add_argument("--model", default="gemma4")
    ap.add_argument("--budget", required=True, help="label: the server's --reasoning-budget")
    ap.add_argument("--message", default="", help="label: the server's --reasoning-budget-message")
    ap.add_argument("--req-budget", type=int, default=None)
    ap.add_argument("--max-tokens", type=int, default=2048)
    ap.add_argument("--only", default="")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    for qid, kind, q, check, use_readme in QS:
        if a.only and qid not in a.only.split(","):
            continue
        user = (f"Here is the README of a repository:\n\n{README}\n\n{q}" if use_readme else q) + TAIL
        body = {"model": a.model, "messages": [{"role": "user", "content": user}], "temperature": 0, "seed": 42,
                "max_tokens": a.max_tokens, "cache_prompt": False}
        if a.req_budget is not None:
            body["thinking_budget_tokens"] = a.req_budget
        out, wall = post(a.url + "/v1/chat/completions", body)
        ch = out["choices"][0]
        msg = ch["message"]
        rc, content = msg.get("reasoning_content") or "", msg.get("content") or ""
        rtok = ntok(a.url, rc) if rc else 0
        t, u = out.get("timings", {}), out.get("usage", {})
        ans = answer_part(content)
        ok = bool(content.strip()) and check(ans)
        emit(a.out, {"label": f"budget {a.budget} {qid}",
                     "tags": {"model": a.model, "budget": a.budget, "message": a.message,
                              "req_budget": a.req_budget, "qid": qid, "kind": kind},
                     "params": {"temperature": 0, "seed": 42, "max_tokens": a.max_tokens, "cache_prompt": False},
                     "results": {"completion_tokens": u.get("completion_tokens"), "prompt_tokens": u.get("prompt_tokens"),
                                 "reasoning_tokens": rtok,
                                 "usage_reasoning_tokens": (u.get("completion_tokens_details") or {}).get("reasoning_tokens"),
                                 "content_tokens": ntok(a.url, content) if content else 0,
                                 "decode_tps": t.get("predicted_per_second"), "wall_s": round(wall, 2),
                                 "finish": ch.get("finish_reason"), "content_empty": not content.strip(),
                                 "has_answer_line": bool(re.search(r"ANSWER:", content, re.I)),
                                 "answer": ans[:200], "correct": ok,
                                 "reasoning_tail": rc[-160:]}})
        print(f"{a.budget:>5} {qid:9} tok={u.get('completion_tokens'):5} rtok={rtok:5} {wall:6.1f}s "
              f"{ch.get('finish_reason'):6} ok={ok} ans={ans[:60]!r}", flush=True)


if __name__ == "__main__":
    main()
