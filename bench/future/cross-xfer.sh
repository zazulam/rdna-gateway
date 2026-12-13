#!/usr/bin/env bash
# Cross-card KV restore, step 1: move the kept slot files between the boxes and
# time it. No file servers: `scp -3` streams source -> this Mac -> target over SSH
# (a direct desktop <-> server scp needs keys neither box has; see findings).
#
#   bench/future/cross-xfer.sh hashes          # gemma GGUF sha256 on both boxes
#   bench/future/cross-xfer.sh s2d             # server file -> desktop, timed, sha256 checked
#   bench/future/cross-xfer.sh d2s             # desktop file -> server
#   bench/future/cross-xfer.sh clean           # delete the copies (originals stay)
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh
OUT="$FRES/cross-card.jsonl"
SRV_FILE=gemma4-12b-16000.bin; SRV_SHA=224f25cf638b5d341103351d98ccce7b1140307c8422ef926875a3083788eff5
DSK_FILE=gemma4-np1-16000.bin; DSK_SHA=99e64e2bccac4de9b27bf27cdea2e1b73f36adb1e2d1881c3e48f35b4737e69b
XDIR_W='C:\Users\zaz\llama\xcard'   # copies on the desktop
XDIR_S='xcard'                       # copies on the server, under ~
srv() { ssh -n -o BatchMode=yes "$SERVER_SSH" "$@"; }
now() { python3 -c 'import time; print(time.time())'; }

hashes() {
  local d s
  d=$(dps "(Get-FileHash -Algorithm SHA256 '$DESKTOP_MODEL').Hash.ToLower()")
  s=$(srv "sha256sum ~/models/gemma-4-12b-it-qat-q4_0.gguf | cut -d' ' -f1")
  echo "desktop $d"; echo "server  $s"
  jl cross-card.jsonl "{\"label\":\"gguf sha256\",\"kind\":\"model-hash\",\"desktop\":\"$d\",\"server\":\"$s\",\"match\":$([[ "$d" == "$s" ]] && echo true || echo false)}"
}

# xfer DIR SRC_SPEC DST_SPEC NAME BYTES WANT_SHA HASHCMD
record() { # dir seconds bytes sha_ok got_sha
  local mbps
  mbps=$(python3 -c "print(round($3/$2/1e6,2))")
  echo "$1: $3 bytes in $2 s = $mbps MB/s, sha256 ok=$4"
  jl cross-card.jsonl "{\"label\":\"scp -3 $1\",\"kind\":\"transfer\",\"tags\":{\"dir\":\"$1\",\"via\":\"scp -3 relayed through the Mac (Wi-Fi) over Tailscale\"},\"bytes\":$3,\"seconds\":$2,\"mb_per_s\":$mbps,\"sha256_ok\":$4,\"sha256\":\"$5\",\"time\":\"$(date -u +%FT%TZ)\"}"
}

s2d() {
  dps "New-Item -ItemType Directory -Force '$XDIR_W' | Out-Null"
  local t0 t1 got
  t0=$(now)
  scp -q -3 -o BatchMode=yes "$SERVER_SSH:slot-files/$SRV_FILE" "$DESKTOP_SSH:C:/Users/zaz/llama/xcard/$SRV_FILE"
  t1=$(now)
  got=$(dps "(Get-FileHash -Algorithm SHA256 '$XDIR_W\\$SRV_FILE').Hash.ToLower()")
  record server-to-desktop "$(python3 -c "print(round($t1-$t0,2))")" 677695644 "$([[ $got == "$SRV_SHA" ]] && echo true || echo false)" "$got"
}

d2s() {
  srv "mkdir -p ~/$XDIR_S"
  local t0 t1 got
  t0=$(now)
  scp -q -3 -o BatchMode=yes "$DESKTOP_SSH:C:/Users/zaz/llama/slot-files/$DSK_FILE" "$SERVER_SSH:$XDIR_S/$DSK_FILE"
  t1=$(now)
  got=$(srv "sha256sum ~/$XDIR_S/$DSK_FILE | cut -d' ' -f1")
  record desktop-to-server "$(python3 -c "print(round($t1-$t0,2))")" 678182424 "$([[ $got == "$DSK_SHA" ]] && echo true || echo false)" "$got"
}

clean() {
  dps "Remove-Item -Recurse -Force -ErrorAction SilentlyContinue '$XDIR_W'; Test-Path '$XDIR_W'"
  srv "rm -rf ~/$XDIR_S; ls ~/slot-files"
}

"${1:?usage: $0 hashes|s2d|d2s|clean}"
