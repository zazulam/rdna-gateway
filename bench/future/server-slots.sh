#!/usr/bin/env bash
# Future work B on the 6700 XT box: slot save/restore, phase 0 of
# docs/CONTEXT-MIGRATION.md (server half). One slot (--parallel 1), the host
# prompt cache off (--cache-ram 0) so "erase" really empties the slot.
#
#   bench/future/server-slots.sh setup | free_gpu     # see server-mixed.sh
#   bench/future/server-slots.sh gemma                # 4k / 16k / 30k; keeps the 16k file
#   bench/future/server-slots.sh gptoss
#   bench/future/server-slots.sh disk                 # NVMe write/read of 1 GiB
#   bench/future/server-slots.sh net                  # timed scp of 1 GB Mac <-> server
#   bench/future/server-slots.sh restore
source "$(dirname "$0")/server-common.sh"
OUT=bench/results/future/server-slots.jsonl
KEEP_DIR='~/slot-files'
SIZES="${SIZES:-4000,16000,30000}"

run() { # name model alias max_tokens keep extra-flags
  local name="$1" model="$2" alias="$3" maxt="$4" keep="$5"; shift 5
  local flags="-c 32768 --parallel 1 -ctk q8_0 -ctv q8_0 --cache-reuse 256 --cache-ram 0 $*"
  srv "slots-$name" 8091 "$model" "$alias" $flags --slot-save-path "~/$R/slots"
  on "python3 ~/$R/server-ctx.py slots --url http://127.0.0.1:8091 --model $alias --sizes $SIZES --max-tokens $maxt \
      --save-dir ~/$R/slots --prefix $name --keep $keep --keep-dir $KEEP_DIR \
      --server-flags '-m $model -ngl 999 -fa on $flags --slot-save-path DIR' \
      --json ~/$R/slots.jsonl --label '$name' --tags 'model=$name,kv=q8_0,ctx=32768'" | cut -c1-300 >&2
  on "grep -iE 'checkpoint|swa|re-process|restor|saved|erase' ~/$R/logs/slots-$name.log | tail -40" >&2 || true
  kill_all
  fetch slots.jsonl "$OUT"
}

gemma() { run gemma4-12b '~/models/gemma-4-12b-it-qat-q4_0.gguf' gemma4:12b 64 16000; }
gptoss() { run gpt-oss-20b '~/models/gpt-oss-20b-MXFP4.gguf' gpt-oss:20b 160 0; }

disk() {
  log "NVMe: 1 GiB write (fdatasync) and O_DIRECT read"
  on "cd ~/$R && dd if=/dev/urandom of=io.tmp bs=1M count=1024 status=none &&
      w=\$(dd if=io.tmp of=io2.tmp bs=1M conv=fdatasync 2>&1 | tail -1) &&
      r=\$(dd if=io2.tmp of=/dev/null bs=1M iflag=direct 2>&1 | tail -1) &&
      rm -f io.tmp io2.tmp && echo \"\$w|\$r\"" | python3 -c '
import json, re, sys
w, r = sys.stdin.read().strip().split("|")
def secs(s): return float(re.search(r"([\d.]+) s,", s).group(1))
for kind, s in (("write-fdatasync", w), ("read-direct", r)):
    t = secs(s)
    print(json.dumps({"label": "server nvme " + kind, "kind": "disk", "tags": {"host": "server", "op": kind},
                      "bytes": 1 << 30, "seconds": t, "mb_per_s": (1 << 30) / t / 1e6, "raw": s}))' >>"$OUT"
  tail -2 "$OUT" >&2
}

net() {
  log "network: scp 1 GB this Mac <-> server over Tailscale"
  local f=/tmp/srvfuture-1g.bin t0 t1 t2
  dd if=/dev/urandom of=$f bs=1m count=1000 2>/dev/null
  t0=$(python3 -c 'import time; print(time.time())')
  scp -q $f "$SERVER_SSH:$R/net.tmp"
  t1=$(python3 -c 'import time; print(time.time())')
  scp -q "$SERVER_SSH:$R/net.tmp" $f.back
  t2=$(python3 -c 'import time; print(time.time())')
  on "rm -f ~/$R/net.tmp"; rm -f $f $f.back
  python3 -c '
import json, sys
t0, t1, t2 = map(float, sys.argv[1:4]); b = 1000 * 1024 * 1024
for kind, t in (("mac-to-server", t1 - t0), ("server-to-mac", t2 - t1)):
    print(json.dumps({"label": "scp " + kind, "kind": "network", "tags": {"path": kind, "via": "tailscale-ssh"},
                      "bytes": b, "seconds": t, "mb_per_s": b / t / 1e6}))' "$t0" "$t1" "$t2" >>"$OUT"
  tail -2 "$OUT" >&2
}

cmd_dispatch "$@"
