#!/usr/bin/env bash
# Experiment B: draft-free speculative decoding (n-gram modes) on the desktop.
#   bench/future/spec.sh gemma4 "none ngram-simple ngram-mod ngram-map-k" [sizes]
# One slot x 32k, q8_0 KV, flash attention; restarts llama-server per --spec-type.
# Results: bench/results/future/desktop-spec.jsonl; output texts go to $SPEC_OUT (default /tmp/spec-out) for diffing.
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh
m="$1" modes="$2" sizes="${3:-4000,16000}"
file=gemma-4-12b-it-qat-q4_0.gguf; [[ "$m" == gpt-oss ]] && file=gpt-oss-20b-MXFP4.gguf
for mode in $modes; do
  extra="--cache-reuse 256"
  [[ "$mode" != none ]] && extra="$extra --spec-type $mode"
  fsrv_start "$m" "$file" 32768 1 q8_0 $extra || { echo "!! $m $mode did not start" >&2; continue; }
  python3 bench/future/spec.py --url "$FURL" --spec "$mode" --model "$m" --sizes "$sizes" --reps "${REPS:-1}" \
    --out "$FRES/desktop-spec.jsonl" --save-outputs "${SPEC_OUT:-/tmp/spec-out}"
done
