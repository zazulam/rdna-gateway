#!/usr/bin/env bash
# Experiment A: KV cache type at long context, one slot, flash attention, ROCm.
#
#   bench/future/kv.sh fit                 # does it fit? KV / compute / total device memory per config
#   bench/future/kv.sh run gemma4 q8_0 131072 "32000,64000,120000" "30000,60000,120000"
#                                          # model kv ctx speed-sizes needle-sizes [needle-depths]
#
# Results: bench/results/future/desktop-kv.jsonl. The worker must be stopped first.
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh

model_file() { case "$1" in gemma4) echo gemma-4-12b-it-qat-q4_0.gguf ;; gpt-oss) echo gpt-oss-20b-MXFP4.gguf ;; *) echo "$1" ;; esac; }

# fit_one model ctx kv: start with -lv 4, parse the startup memory lines, stop.
fit_one() {
  local m="$1" ctx="$2" kv="$3" ok=1 vram log
  fsrv_start "fit-$m" "$(model_file "$m")" "$ctx" 1 "$kv" -lv 4 || ok=0
  vram=$( ((ok)) && fvram || echo 0)
  log=$(fsrv_log "fit-$m" | grep -E 'memory breakdown|ROCm0 \(|KV buffer size|llama_kv_cache: size|compute buffer size|model buffer size|n_ctx_train|out of memory|failed|error' || true)
  fsrv_stop
  FITLOG="$log" python3 - "$m" "$ctx" "$kv" "$ok" "$vram" "$FRES/desktop-kv.jsonl" <<'EOF'
import json, re, sys, time
m, ctx, kv, ok, vram, out = sys.argv[1:7]
import os
log = os.environ['FITLOG']
kvb = [float(x) for x in re.findall(r'ROCm0 KV buffer size =\s*([\d.]+) MiB', log)]
cmp = re.findall(r'ROCm0 compute buffer size =\s*([\d.]+) MiB', log)
mdl = re.findall(r'ROCm0 model buffer size =\s*([\d.]+) MiB', log)
sizes = re.findall(r'llama_kv_cache: size =\s*([\d.]+) MiB \(\s*(\d+) cells,\s*(\d+) layers', log)
train = re.findall(r'n_ctx_train\s*=\s*(\d+)', log)
r = {"fits": ok == "1", "kv_mib": round(sum(kvb), 1),
     "kv_parts": [{"mib": float(s), "cells": int(c), "layers": int(l)} for s, c, l in sizes],
     "compute_mib": float(cmp[0]) if cmp else None, "model_mib": float(mdl[0]) if mdl else None,
     "vram_used_mib_all_procs": int(vram), "n_ctx_train": int(train[0]) if train else None}
if not r["fits"]:
    r["log_tail"] = log[-1500:]
rec = {"label": f"{m} fit {kv} {ctx}", "tags": {"model": m, "kind": "fit", "kv": kv, "ctx": int(ctx), "parallel": 1},
       "params": {"ctx": int(ctx), "kv": kv, "parallel": 1, "fa": "on", "backend": "rocm"},
       "time": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "results": r}
open(out, "a").write(json.dumps(rec) + "\n")
print(json.dumps(r), file=sys.stderr)
EOF
}

fit() {
  local ctx kv
  for ctx in 32768 65536 131072 262144; do for kv in f16 q8_0 q4_0; do fit_one gemma4 "$ctx" "$kv"; done; done
  for ctx in 32768 65536 131072; do for kv in f16 q8_0 q4_0; do fit_one gpt-oss "$ctx" "$kv"; done; done
}

# run model kv ctx speed-sizes needle-sizes [depths]
run() {
  local m="$1" kv="$2" ctx="$3" speeds="$4" needles="$5" depths="${6:-0,25,50,75,100}" probe=160
  [[ "$m" == gpt-oss ]] && probe=1024
  fsrv_start "$m" "$(model_file "$m")" "$ctx" 1 "$kv" --cache-reuse 256 || return 1
  local t="model=$m,kv=$kv,ctx=$ctx,parallel=1"
  if [[ -n "$speeds" ]]; then
    python3 bench/future/fut.py speed --url "$FURL" --tokens "$speeds" --reps "${REPS:-2}" \
      --label "$m $kv ctx=$ctx speed" --tags "$t" --out "$FRES/desktop-kv.jsonl"
  fi
  if [[ -n "$needles" ]]; then
    ./bin/rdnabench -url "$FURL" -model "$m" -json "$FRES/desktop-kv.jsonl" -label "$m $kv ctx=$ctx needle" \
      -tags "$t,kind=needle,probe_tokens=$probe" -probe-tokens "$probe" -needle "$needles" -needle-depths "$depths" -seed 602 \
      -timeout 30m | grep -E '^needle|recall' || true
  fi
}

"$@"
