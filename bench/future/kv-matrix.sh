#!/usr/bin/env bash
# Experiment A matrix as run on the desktop: speed (fresh prompts, server timings) and
# needle quality per model x KV type, one slot at the model's full/trained context.
#   bench/future/kv-matrix.sh gemma4 131072 "q8_0 q4_0"
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh
m="$1" ctx="$2" kvs="$3" skip_first_speed="${SKIP_FIRST_SPEED:-0}"
probe=160; [[ "$m" == gpt-oss ]] && probe=1024
file=gemma-4-12b-it-qat-q4_0.gguf; [[ "$m" == gpt-oss ]] && file=gpt-oss-20b-MXFP4.gguf
for kv in $kvs; do
  fsrv_start "$m" "$file" "$ctx" 1 "$kv" --cache-reuse 256
  t="model=$m,kv=$kv,ctx=$ctx,parallel=1"
  reps=2; [[ "$skip_first_speed" == 1 ]] && { reps=0; skip_first_speed=0; }
  python3 bench/future/fut.py speed --url "$FURL" --tokens 32000 --reps $reps --label "$m $kv ctx=$ctx speed" --tags "$t" --out "$FRES/desktop-kv.jsonl"
  python3 bench/future/fut.py speed --url "$FURL" --tokens $((ctx > 131072 ? 250000 : 120000)) --reps 1 --label "$m $kv ctx=$ctx speed" --tags "$t" --out "$FRES/desktop-kv.jsonl"
  for spec in "60000:0,25,50,75,100" "$((ctx > 131072 ? 250000 : 120000)):0,50,100"; do
    ./bin/rdnabench -url "$FURL" -model "$m" -json "$FRES/desktop-kv.jsonl" -label "$m $kv ctx=$ctx needle ${spec%%:*}" \
      -tags "$t,kind=needle,probe_tokens=$probe" -probe-tokens $probe -needle "${spec%%:*}" -needle-depths "${spec##*:}" -seed 602 -timeout 30m |
      grep -E '^needle|recall' || true
  done
done
