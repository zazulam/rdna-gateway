#!/usr/bin/env bash
# Experiment C: slot save / restore (CONTEXT-MIGRATION phase 0, one box).
#   bench/future/slots.sh gemma4 1 "4000 16000 32000" [keep-size]
#   bench/future/slots.sh gemma4 4 "16000"
# model, --parallel, fill sizes. q8_0 KV, flash attention, --cache-ram 0 (so the host
# prompt cache can't mask a cold start), slot files under $FTMP_W\slots.
# With keep-size, that size's slot file and request JSON are kept (see keep() below).
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh
m="$1" np="$2" sizes="$3" keepsize="${4:-}"
file=gemma-4-12b-it-qat-q4_0.gguf; [[ "$m" == gpt-oss ]] && file=gpt-oss-20b-MXFP4.gguf
ctx=$((np == 1 ? 65536 : np * 32768))
SLOTDIR_W="$FTMP_W\\slots"
dps "New-Item -ItemType Directory -Force '$SLOTDIR_W' | Out-Null"
fsrv_start "$m" "$file" "$ctx" "$np" q8_0 --cache-reuse 256 --cache-ram 0 --slot-save-path "$SLOTDIR_W"
for n in $sizes; do
  keep=()
  if [[ "$n" == "$keepsize" ]]; then
    keep=(--keep "$m-np$np-$n.bin" --prompt-out "$FRES/$m-np$np-$n-prompt.json")
  fi
  python3 bench/future/slots.py --url "$FURL" --model "$m" --tokens "$n" --tag "parallel=$np,ctx=$ctx,kv=q8_0" \
    --out "$FRES/desktop-slots.jsonl" ${keep[@]+"${keep[@]}"}
done
dps "Get-ChildItem '$SLOTDIR_W' | Select-Object Name,Length | Format-Table -AutoSize"
