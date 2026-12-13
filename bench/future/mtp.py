#!/usr/bin/env python3
"""Free-form decode probe for the MTP / DFlash experiments.

Three fresh free-form prompts (prose, technical explanation, new code), greedy,
cache off; records the server's decode tok/s, draft stats and an output hash so
runs with different --spec-type can be compared for identity.

  mtp.py --url U --model qwen36 --spec draft-mtp --tags k=v,.. --out F [--max-tokens 768]
         [--body-json '{"chat_template_kwargs":{"enable_thinking":false}}']
"""
import argparse, hashlib, json, os, sys
sys.path.insert(0, os.path.dirname(__file__))
from fut import post, emit

PROMPTS = {
    "story": "Write a short story (about 500 words) about a lighthouse keeper who finds a message in a bottle. Plain prose, no title.",
    "explain": "Explain how TCP congestion control works (slow start, congestion avoidance, fast retransmit, fast recovery) "
               "for a junior engineer, in about 500 words of plain prose.",
    "code": "Write a Python module implementing an LRU cache class with get, put and a capacity limit, using a dict and a "
            "doubly linked list (no OrderedDict), with docstrings and a short usage example at the bottom.",
}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", required=True)
    ap.add_argument("--model", required=True)
    ap.add_argument("--spec", required=True)
    ap.add_argument("--max-tokens", type=int, default=768)
    ap.add_argument("--body-json", default="")
    ap.add_argument("--tags", default="")
    ap.add_argument("--save-outputs", default="")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    for name, p in PROMPTS.items():
        body = {"model": a.model, "messages": [{"role": "user", "content": p}], "temperature": 0, "seed": 42,
                "max_tokens": a.max_tokens, "cache_prompt": False}
        if a.body_json:
            body.update(json.loads(a.body_json))
        out, wall = post(a.url + "/v1/chat/completions", body)
        msg = out["choices"][0]["message"]
        text = (msg.get("reasoning_content") or "") + "\n<<final>>\n" + (msg.get("content") or "")
        t = out.get("timings", {})
        dn, da = t.get("draft_n"), t.get("draft_n_accepted")
        if a.save_outputs:
            os.makedirs(a.save_outputs, exist_ok=True)
            open(os.path.join(a.save_outputs, f"{a.model}-{a.spec}-free-{name}.txt"), "w").write(text)
        tags = {"model": a.model, "spec": a.spec, "task": "free-" + name}
        for kv in filter(None, a.tags.split(",")):
            k, v = kv.split("=", 1); tags[k] = v
        emit(a.out, {"label": f"{a.model} {a.spec} free {name}", "tags": tags,
                     "params": {"temperature": 0, "seed": 42, "max_tokens": a.max_tokens, "cache_prompt": False,
                                "body_json": a.body_json or None},
                     "results": {"prompt_n": t.get("prompt_n"), "prefill_tps": t.get("prompt_per_second"),
                                 "predicted_n": t.get("predicted_n"), "decode_tps": t.get("predicted_per_second"),
                                 "draft_n": dn, "draft_accepted": da, "accept_rate": (da / dn) if dn else None,
                                 "finish": out["choices"][0].get("finish_reason"),
                                 "output_sha256": hashlib.sha256(text.encode()).hexdigest()[:16],
                                 "wall_s": round(wall, 2)}})


if __name__ == "__main__":
    main()
