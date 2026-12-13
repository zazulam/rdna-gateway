#!/usr/bin/env bash
# Experiment D1: gemma4 --reasoning-budget sweep (production shape: 4 slots x 32k, q8_0 KV).
#   bench/future/budget.sh "-1 1024 256 0"          # one server start per budget
#   BUDGET_MSG="..." bench/future/budget.sh "256"   # adds --reasoning-budget-message
# Results: bench/results/future/desktop2-budget.jsonl. The worker must be stopped first.
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh
for b in $1; do
  extra="--cache-reuse 256 --reasoning-budget $b"
  msg="${BUDGET_MSG:-}"
  if [[ -n "$msg" ]]; then extra="$extra --reasoning-budget-message \"$msg\""; fi
  fsrv_start gemma4 gemma-4-12b-it-qat-q4_0.gguf 131072 4 q8_0 $extra || { echo "!! budget $b did not start" >&2; continue; }
  python3 bench/future/budget.py --url "$FURL" --model gemma4 --budget "$b" --message "$msg" \
    --max-tokens "${MAXTOK:-2048}" --out "$FRES/desktop2-budget.jsonl" ${BUDGET_ARGS:-} 2>/dev/null
done
