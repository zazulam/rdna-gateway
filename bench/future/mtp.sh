#!/usr/bin/env bash
# Experiment D2: Qwen3.6 35B-A3B multi-token prediction (MTP) vs no speculation.
#   bench/future/mtp.sh "<label>|<file>|<n-cpu-moe>|<spec args>" ...
#   e.g. bench/future/mtp.sh "q8-mtp2|Qwen3.6-35B-A3B-MTP-Q8_0.gguf|30|--spec-type draft-mtp --spec-draft-n-max 2"
# One slot x 32k, q8_0 KV, flash attention, thinking off (chat_template_kwargs.enable_thinking=false).
# Runs spec.py edit/control at $SIZES (default 4000,16000) plus mtp.py free-form; records VRAM.
# Results: bench/results/future/desktop2-mtp.jsonl; outputs in $SPEC_OUT (default /tmp/d2/mtp-out).
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh
BODY='{"chat_template_kwargs":{"enable_thinking":false}}'
OUT="$FRES/desktop2-mtp.jsonl"
for cfg in "$@"; do
  IFS='|' read -r label file ncmoe sargs <<<"$cfg"
  jargs="${sargs//\\/\\\\}"  # JSON-escape backslashes (Windows paths)
  if ! fsrv_start "$label" "$file" 32768 1 q8_0 --cache-reuse 256 --n-cpu-moe "$ncmoe" $sargs; then
    err=$(fsrv_log "$label" | grep -a -iE 'error|failed|out of memory|unknown|invalid' | tail -5 | tr '\n' ' ' | tr -d '"\\' || true)
    jl desktop2-mtp.jsonl "{\"label\":\"$label start\",\"tags\":{\"label\":\"$label\",\"file\":\"$file\",\"ncmoe\":$ncmoe,\"spec_args\":\"$jargs\",\"kind\":\"start\"},\"results\":{\"started\":false,\"error\":\"$err\"}}"
    continue
  fi
  vram=$(fvram)
  mem=$(fsrv_log "$label" | grep -a -E 'ROCm0 model buffer size|ROCm0 KV buffer size|ROCm0 compute buffer size|CPU_Mapped model buffer size|mtp|MTP|nextn' | sed 's/^[^a-zA-Z_]*//' | head -12 | tr '\n' ';' | tr -d '"\\' || true)
  jl desktop2-mtp.jsonl "{\"label\":\"$label start\",\"tags\":{\"label\":\"$label\",\"file\":\"$file\",\"ncmoe\":$ncmoe,\"spec_args\":\"$jargs\",\"kind\":\"start\"},\"results\":{\"started\":true,\"vram_used_mib_all_procs\":$vram,\"log\":\"$mem\"}}"
  echo ">> $label vram=$vram MiB" >&2
  tags="label=$label,ncmoe=$ncmoe,file=$file"
  python3 bench/future/mtp.py --url "$FURL" --model "$label" --spec "$label" --tags "$tags" --body-json "$BODY" \
    --out "$OUT" --save-outputs "${SPEC_OUT:-/tmp/d2/mtp-out}" 2>/dev/null
  [[ "${SIZES:-4000,16000}" == none ]] || \
  python3 bench/future/spec.py --url "$FURL" --spec "$label" --model "$label" --sizes "${SIZES:-4000,16000}" \
    --body-json "$BODY" --extra-tags "$tags" --out "$OUT" --save-outputs "${SPEC_OUT:-/tmp/d2/mtp-out}" 2>/dev/null
  jl desktop2-mtp.jsonl "{\"label\":\"$label end\",\"tags\":{\"label\":\"$label\",\"kind\":\"end\"},\"results\":{\"vram_used_mib_all_procs\":$(fvram)}}"
done
