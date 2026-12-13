#!/usr/bin/env bash
# Experiment D3: DFlash block-diffusion drafter for gemma4 12B.
#   bench/future/dflash.sh "<label>|<file>|0|<spec args>" ...
#   e.g. bench/future/dflash.sh "g-dflash|gemma-4-12b-it-qat-q4_0.gguf|0|--spec-type draft-dflash -md C:\\...\\gemma4-12B-it-DFlash-Q8_0.gguf"
# One slot x 32k, q8_0 KV, flash attention, gemma's default reasoning (same as experiment B).
# Runs spec.py edit/control at $SIZES (default 4000,16000) plus mtp.py free-form; records VRAM.
# Results: bench/results/future/desktop2-dflash.jsonl; outputs in $SPEC_OUT (default /tmp/d2/dflash-out).
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh
BODY=''
OUT="$FRES/desktop2-dflash.jsonl"
for cfg in "$@"; do
  IFS='|' read -r label file ncmoe sargs <<<"$cfg"
  jargs="${sargs//\\/\\\\}"  # JSON-escape backslashes (Windows paths)
  if ! fsrv_start "$label" "$file" 32768 1 q8_0 --cache-reuse 256 $sargs; then
    err=$(fsrv_log "$label" | grep -a -iE 'error|failed|out of memory|unknown|invalid' | tail -5 | tr '\n' ' ' | tr -d '"\\' || true)
    jl desktop2-dflash.jsonl "{\"label\":\"$label start\",\"tags\":{\"label\":\"$label\",\"file\":\"$file\",\"ncmoe\":$ncmoe,\"spec_args\":\"$jargs\",\"kind\":\"start\"},\"results\":{\"started\":false,\"error\":\"$err\"}}"
    continue
  fi
  vram=$(fvram)
  mem=$(fsrv_log "$label" | grep -a -E 'ROCm0 model buffer size|ROCm0 KV buffer size|ROCm0 compute buffer size|CPU_Mapped model buffer size|mtp|MTP|nextn' | sed 's/^[^a-zA-Z_]*//' | head -12 | tr '\n' ';' | tr -d '"\\' || true)
  jl desktop2-dflash.jsonl "{\"label\":\"$label start\",\"tags\":{\"label\":\"$label\",\"file\":\"$file\",\"ncmoe\":$ncmoe,\"spec_args\":\"$jargs\",\"kind\":\"start\"},\"results\":{\"started\":true,\"vram_used_mib_all_procs\":$vram,\"log\":\"$mem\"}}"
  echo ">> $label vram=$vram MiB" >&2
  tags="label=$label,ncmoe=$ncmoe,file=$file"
  python3 bench/future/mtp.py --url "$FURL" --model "$label" --spec "$label" --tags "$tags" --body-json "$BODY" \
    --out "$OUT" --save-outputs "${SPEC_OUT:-/tmp/d2/dflash-out}" 2>/dev/null
  [[ "${SIZES:-4000,16000}" == none ]] || \
  python3 bench/future/spec.py --url "$FURL" --spec "$label" --model "$label" --sizes "${SIZES:-4000,16000}" \
    --body-json "$BODY" --extra-tags "$tags" --out "$OUT" --save-outputs "${SPEC_OUT:-/tmp/d2/dflash-out}" 2>/dev/null
  jl desktop2-dflash.jsonl "{\"label\":\"$label end\",\"tags\":{\"label\":\"$label\",\"kind\":\"end\"},\"results\":{\"vram_used_mib_all_procs\":$(fvram)}}"
done
