#!/usr/bin/env python3
"""Experiment C driver: slot save / erase / restore on one llama-server.

The server must run with --slot-save-path DIR (and --cache-ram 0, so the host-RAM
prompt cache can't stand in for the slot and hide a cold start).

For one prompt size, on slot 0 (pinned with id_slot):
  1. cold turn 1         fills the slot with a real prompt (repo source + docs) + reply
  2. save                POST /slots/0?action=save   -> save_ms, bytes, n_saved
  3. warm turn 2         same conversation + one more user turn, slot never erased
  4. erase, restore      POST /slots/0?action=erase, ?action=restore -> restore_ms, n_restored
  5. restored turn 2     same request; continuation must equal the warm one
  6. erase, cold turn 2  same request with nothing cached
Greedy (temperature 0, seed 42). "ttft" is the server's prompt_ms (prefill time) for the
turn; prompt_n is tokens actually processed, cache_n tokens taken from the cache.

  slots.py --url U --model gemma4 --tokens 16000 --tag np=1 --out F [--keep NAME] [--prompt-out P]
"""
import argparse, glob, hashlib, json, os, sys, time
sys.path.insert(0, os.path.dirname(__file__))
from fut import post, get, ntok, emit

ROOT = os.path.join(os.path.dirname(__file__), "..", "..")
SYSTEM = "You are a senior engineer reviewing this repository. Answer precisely and briefly."


def corpus():
    files = sorted(glob.glob(os.path.join(ROOT, "internal/**/*.go"), recursive=True)) + \
        sorted(glob.glob(os.path.join(ROOT, "cmd/**/*.go"), recursive=True)) + \
        sorted(glob.glob(os.path.join(ROOT, "docs/*.md"))) + [os.path.join(ROOT, "README.md")]
    for f in files:
        yield os.path.relpath(f, ROOT), open(f).read()


def build_context(url, target):
    parts, used = [], 0
    while used < target:  # repeat the corpus if one pass is not enough (32k)
        for name, text in corpus():
            body = f"=== {name} ===\n{text}\n"
            n = ntok(url, body)
            if used + n > target:
                body = body[: int(len(body) * (target - used) / n)]
                parts.append(body)
                return "".join(parts)
            parts.append(body)
            used += n
    return "".join(parts)


def chat(a, msgs, n=64):
    body = {"model": a.model, "messages": msgs, "temperature": 0, "seed": 42, "max_tokens": n,
            "id_slot": 0, "cache_prompt": True}
    if a.model.startswith("gpt-oss"):
        body["chat_template_kwargs"] = {"reasoning_effort": "low"}
    out, wall = post(a.url + "/v1/chat/completions", body, timeout=600)
    m = out["choices"][0]["message"]
    text = (m.get("reasoning_content") or "") + "\n<<final>>\n" + (m.get("content") or "")
    t = out["timings"]
    return body, m, text, {"prompt_n": t.get("prompt_n"), "cache_n": t.get("cache_n"), "ttft_ms": t.get("prompt_ms"),
                           "decode_tps": t.get("predicted_per_second"), "wall_s": round(wall, 3),
                           "out_sha": hashlib.sha256(text.encode()).hexdigest()[:16]}


def slot_action(a, action, filename=None):
    body = {"filename": filename} if filename else {}
    out, wall = post(f"{a.url}/slots/0?action={action}", body, timeout=300)
    return out, wall


def slot_tokens(a):
    for s in get(a.url + "/slots"):
        if s.get("id") == 0:
            return s.get("n_ctx"), s.get("is_processing"), (s.get("next_token") or [{}])
    return None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", required=True)
    ap.add_argument("--model", required=True)
    ap.add_argument("--tokens", type=int, required=True)
    ap.add_argument("--tag", default="")
    ap.add_argument("--out", required=True)
    ap.add_argument("--keep", default="")         # keep the save file under this name
    ap.add_argument("--prompt-out", default="")   # write the exact turn-1/turn-2 request bodies here
    a = ap.parse_args()
    tags = {"model": a.model, "tokens": a.tokens}
    for kv in filter(None, a.tag.split(",")):
        k, v = kv.split("=", 1); tags[k] = v
    fname = a.keep or f"tmp-{a.model}-{a.tokens}-{int(time.time())}.bin"

    def rec(step, results):
        emit(a.out, {"label": f"{a.model} slots {a.tokens} {step}", "tags": {**tags, "step": step},
                     "params": {"url": a.url, "id_slot": 0, "temperature": 0, "seed": 42, "file": fname}, "results": results})

    ctx = build_context(a.url, a.tokens)
    turn1 = [{"role": "system", "content": SYSTEM},
             {"role": "user", "content": ctx + "\n\nWhich file implements the routing policies? One sentence."}]
    slot_action(a, "erase")
    b1, m1, text1, r1 = chat(a, turn1)
    rec("cold-turn1", r1)

    s, wall = slot_action(a, "save", fname)
    rec("save", {"save_ms": s.get("timings", {}).get("save_ms"), "bytes": s.get("n_written"),
                 "n_saved": s.get("n_saved"), "wall_s": round(wall, 3)})

    turn2 = turn1 + [{"role": "assistant", "content": m1.get("content") or ""},
                     {"role": "user", "content": "Now name the function that estimates time to first token, and say in two sentences how it works."}]
    b2, _, warm_text, rw = chat(a, turn2)
    rec("warm-turn2", rw)

    e, _ = slot_action(a, "erase")
    r, wall = slot_action(a, "restore", fname)
    rec("restore", {"restore_ms": r.get("timings", {}).get("restore_ms"), "n_restored": r.get("n_restored"),
                    "bytes_read": r.get("n_read"), "n_erased_before": e.get("n_erased"), "wall_s": round(wall, 3)})
    _, _, rest_text, rr = chat(a, turn2)
    rr["identical_to_warm"] = rest_text == warm_text
    rec("restored-turn2", rr)

    slot_action(a, "erase")
    _, _, cold_text, rc = chat(a, turn2)
    rc["identical_to_warm"] = cold_text == warm_text
    rec("cold-turn2", rc)

    if a.prompt_out:
        json.dump({"note": "POST /v1/chat/completions with these bodies; turn1 builds the slot that was saved",
                   "turn1_request": b1, "turn1_reply": m1, "turn2_request": b2, "turn2_warm_output": warm_text,
                   "save_file": fname}, open(a.prompt_out, "w"), indent=1)
    if not a.keep:
        print("delete:", fname, file=sys.stderr)


if __name__ == "__main__":
    main()
