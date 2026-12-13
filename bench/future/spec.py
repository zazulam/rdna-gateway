#!/usr/bin/env python3
"""Experiment B driver: speculative decoding without a draft model.

Run against one llama-server (started with some --spec-type); sends, for each prompt
size, an agent-style "edit" task (return a whole source file with one small change:
output mostly repeats input) and a "control" task (free-form explanation, little
repetition). Greedy (temperature 0, fixed seed). Records decode tok/s, draft stats
and a hash of the output so runs with different --spec-type can be compared.

  spec.py --url U --spec ngram-mod --model gemma4 --sizes 4000,16000 --out F [--reps 1]
"""
import argparse, hashlib, json, os, sys, time
sys.path.insert(0, os.path.dirname(__file__))
from fut import post, ntok, emit

ROOT = os.path.join(os.path.dirname(__file__), "..", "..")
TARGET = "internal/gateway/router.go"
PAD = ["internal/gateway/server.go", "internal/gateway/gateway_test.go", "internal/gateway/config.go",
       "internal/prefix/index.go", "internal/gateway/router_test.go", "cmd/rdnabench/main.go"]
SYSTEM = "You are a coding agent working in a Go repository. Follow the user's instructions exactly."


def read(p):
    return open(os.path.join(ROOT, p)).read()


def messages(url, size, task):
    target = read(TARGET)
    base = ntok(url, SYSTEM + target) + 120
    budget = max(0, size - base)
    pad, used = [], 0
    for p in PAD:
        if used >= budget:
            break
        body = f"// file: {p}\n{read(p)}\n"
        n = ntok(url, body)
        if used + n > budget:  # trim the last file to fit
            body = body[: int(len(body) * (budget - used) / n)]
            n = budget - used
        pad.append(body)
        used += n
    ctx = "For context, here are other files from the repository:\n\n" + "".join(pad) if pad else ""
    if task == "edit":
        ask = (f"Here is {TARGET}:\n\n{target}\n\nReturn the complete file {TARGET} with exactly one change: "
               "set ewmaAlpha to 0.3 instead of 0.2. Output only the full Go source, no explanation, no code fences.")
    else:
        ask = (f"Here is {TARGET}:\n\n{target}\n\nIn plain prose, without quoting or reproducing any code, explain "
               "how the router chooses a worker for a request under each policy, and what the trade-offs are. "
               "About 400 words.")
    msgs = [{"role": "system", "content": SYSTEM}]
    if ctx:
        msgs += [{"role": "user", "content": ctx}, {"role": "assistant", "content": "Understood. What should I do?"}]
    msgs.append({"role": "user", "content": ask})
    return msgs


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", required=True)
    ap.add_argument("--spec", required=True)
    ap.add_argument("--model", required=True)
    ap.add_argument("--sizes", default="4000,16000")
    ap.add_argument("--tasks", default="edit,control")
    ap.add_argument("--reps", type=int, default=1)
    ap.add_argument("--max-tokens", type=int, default=4096)
    ap.add_argument("--extra-tags", default="")
    ap.add_argument("--out", required=True)
    ap.add_argument("--save-outputs", default="")  # dir to keep each output text
    ap.add_argument("--body-json", default="")  # extra request fields, e.g. '{"chat_template_kwargs":{"enable_thinking":false}}'
    a = ap.parse_args()
    for size in [int(x) for x in a.sizes.split(",")]:
        for task in a.tasks.split(","):
            msgs = messages(a.url, size, task)
            for rep in range(a.reps):
                body = {"model": a.model, "messages": msgs, "temperature": 0, "seed": 42,
                        "max_tokens": a.max_tokens, "cache_prompt": False}
                if a.model.startswith("gpt-oss"):
                    body["chat_template_kwargs"] = {"reasoning_effort": "low"}
                if a.body_json:
                    body.update(json.loads(a.body_json))
                out, wall = post(a.url + "/v1/chat/completions", body)
                msg = out["choices"][0]["message"]
                text = (msg.get("reasoning_content") or "") + "\n<<final>>\n" + (msg.get("content") or "")
                t = out.get("timings", {})
                dn, da = t.get("draft_n"), t.get("draft_n_accepted")
                correct = None
                if task == "edit":
                    c = msg.get("content") or ""
                    correct = ("ewmaAlpha = 0.3" in c) and ("func (r *Router) leastLoaded" in c)
                if a.save_outputs:
                    os.makedirs(a.save_outputs, exist_ok=True)
                    open(os.path.join(a.save_outputs, f"{a.model}-{a.spec}-{size}-{task}-{rep}.txt"), "w").write(text)
                tags = {"model": a.model, "spec": a.spec, "size": size, "task": task, "rep": rep}
                for kv in filter(None, a.extra_tags.split(",")):
                    k, v = kv.split("=", 1); tags[k] = v
                emit(a.out, {"label": f"{a.model} {a.spec} {task} {size}", "tags": tags,
                             "params": {"temperature": 0, "seed": 42, "max_tokens": a.max_tokens, "cache_prompt": False,
                                        "target": TARGET, "body_json": a.body_json or None},
                             "results": {"prompt_n": t.get("prompt_n"), "prefill_tps": t.get("prompt_per_second"),
                                         "predicted_n": t.get("predicted_n"), "decode_tps": t.get("predicted_per_second"),
                                         "predicted_ms": t.get("predicted_ms"),
                                         "draft_n": dn, "draft_accepted": da,
                                         "accept_rate": (da / dn) if dn else None,
                                         "finish": out["choices"][0].get("finish_reason"),
                                         "edit_correct": correct,
                                         "output_sha256": hashlib.sha256(text.encode()).hexdigest()[:16],
                                         "wall_s": round(wall, 2)}})


if __name__ == "__main__":
    main()
