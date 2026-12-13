#!/usr/bin/env python3
"""Cross-card KV restore: restore a slot file saved on the OTHER box, then send turn 2.

The target llama-server must run with the source's flags plus --slot-save-path pointing
at the directory holding the copied file. Steps, all on slot 0:
  1. erase slot 0
  2. restore FILE                       -> restore_ms, n_restored (or the error text)
  3. turn 2 exactly as in the prompt JSON (temperature 0, seed, id_slot 0)
       -> prompt_n (tokens processed), cache_n, prompt_ms, output vs expected
  4. erase, turn 2 again cold           -> what a full re-process costs here, and
                                           whether a cold run matches the expectation

Expected output: server-made prompt JSON has turn2_reply_never_erased (content +
reasoning); desktop-made has turn2_warm_output = reasoning + "\\n<<final>>\\n" + content
(out_sha = first 16 hex of its sha256).

  cross-restore.py --url U --file NAME --prompt P --direction server-to-desktop --out F
"""
import argparse, hashlib, json, os, sys, time, urllib.error
sys.path.insert(0, os.path.dirname(__file__))
from fut import post, get


def slot(url, action, filename=None):
    try:
        out, wall = post(f"{url}/slots/0?action={action}", {"filename": filename} if filename else {}, timeout=600)
        return out, wall, None
    except urllib.error.HTTPError as e:
        return None, None, f"HTTP {e.code}: {e.read().decode(errors='replace')[:2000]}"


def turn(url, body):
    out, wall = post(url + "/v1/chat/completions", body, timeout=900)
    m = out["choices"][0]["message"]
    text = (m.get("reasoning_content") or "") + "\n<<final>>\n" + (m.get("content") or "")
    t = out["timings"]
    return {"prompt_n": t.get("prompt_n"), "cache_n": t.get("cache_n"), "prompt_ms": t.get("prompt_ms"),
            "predicted_n": t.get("predicted_n"), "wall_s": round(wall, 3),
            "content": m.get("content"), "reasoning_head": (m.get("reasoning_content") or "")[:200],
            "out_sha": hashlib.sha256(text.encode()).hexdigest()[:16]}, text, m


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", required=True)
    ap.add_argument("--file", required=True)
    ap.add_argument("--prompt", required=True)
    ap.add_argument("--direction", required=True)
    ap.add_argument("--tags", default="")
    ap.add_argument("--out", required=True)
    ap.add_argument("--with-local-warm", action="store_true",
                    help="also build turn 1 on THIS card and send turn 2 warm: the target card's own reference")
    a = ap.parse_args()
    p = json.load(open(a.prompt))
    body = p["turn2_request"]
    if "turn2_warm_output" in p:
        exp_text = p["turn2_warm_output"]
        exp = {"out_sha": hashlib.sha256(exp_text.encode()).hexdigest()[:16]}
        match = lambda text, m: text == exp_text
    else:
        want = p["turn2_reply_never_erased"]
        exp = {"content": want.get("content"), "reasoning": want.get("reasoning_content") or ""}
        match = lambda text, m: (m.get("content") == want.get("content") and
                                 (m.get("reasoning_content") or "") == (want.get("reasoning_content") or ""))
    props = get(a.url + "/props")
    tags = {"direction": a.direction, "file": a.file,
            "target_build": props.get("build_info"), "n_ctx": props.get("default_generation_settings", {}).get("n_ctx"),
            "total_slots": props.get("total_slots")}
    for kv in filter(None, a.tags.split(",")):
        k, v = kv.split("=", 1); tags[k] = v
    rec = {"label": f"cross-card restore {a.direction}", "kind": "cross-restore", "tags": tags, "expected": exp,
           "time": time.strftime("%Y-%m-%dT%H:%M:%S%z")}

    slot(a.url, "erase")
    r, wall, err = slot(a.url, "restore", a.file)
    if err:
        rec["restore"] = {"ok": False, "error": err}
    else:
        rec["restore"] = {"ok": True, "restore_ms": r.get("timings", {}).get("restore_ms"),
                          "n_restored": r.get("n_restored"), "n_read": r.get("n_read"), "wall_s": round(wall, 3)}
    print("restore:", json.dumps(rec["restore"]), file=sys.stderr)

    res, text, m = turn(a.url, body)
    res["matches_expected"] = match(text, m)
    if "turn2_warm_output" in p:
        e = p["turn2_warm_output"]
        res["first_diff_char_vs_expected"] = next((i for i, (x, y) in enumerate(zip(text, e)) if x != y), min(len(text), len(e)))
        res["text"] = text
    rec["restored_turn2"] = res
    print("restored turn2:", json.dumps(res), file=sys.stderr)

    restored_text = text
    slot(a.url, "erase")
    res, text, m = turn(a.url, body)
    res["matches_expected"] = match(text, m)
    res["identical_to_restored"] = text == restored_text
    rec["cold_turn2"] = res
    if a.with_local_warm:
        slot(a.url, "erase")
        turn(a.url, p["turn1_request"])
        res, text, m = turn(a.url, body)
        res["matches_expected"] = match(text, m)
        res["identical_to_restored"] = text == restored_text
        exp_text = p.get("turn2_warm_output")
        if exp_text:
            res["first_diff_char_vs_expected"] = next((i for i, (x, y) in enumerate(zip(text, exp_text)) if x != y), min(len(text), len(exp_text)))
        rec["local_warm_turn2"] = res
        print("local warm turn2:", json.dumps(res), file=sys.stderr)
    print("cold turn2:", json.dumps(res), file=sys.stderr)
    with open(a.out, "a") as f:
        f.write(json.dumps(rec) + "\n")


if __name__ == "__main__":
    main()
