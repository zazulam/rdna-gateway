#!/usr/bin/env bash
# Future work A on the 6700 XT box: mixed slot sizes and interference
# ("length-aware routing"). gemma4 12B. Short agent traffic (rdnabench, 3 agents
# x 5 turns) alone and while one long request is being processed, per layout:
#
#   bench/future/server-mixed.sh setup        # copy clients, back up the unit
#   bench/future/server-mixed.sh free_gpu     # stop llama-worker
#   bench/future/server-mixed.sh all          # every layout below
#   bench/future/server-mixed.sh restore      # put llama-worker back and verify
#
# Clients run on the server itself (loopback), so timings exclude the network.
source "$(dirname "$0")/server-common.sh"
OUT=bench/results/future/server-mixed.jsonl
M='~/models/gemma-4-12b-it-qat-q4_0.gguf'
A=gemma4:12b
COMMON="--cache-reuse 256"
REPS="${REPS:-1 2 3}"

short() { # port label tags seed
  on "~/$R/rdnabench -url http://127.0.0.1:$1 -model $A -agents 3 -turns 5 -system-chars 8000 -seed $4 \
      -json ~/$R/mixed.jsonl -label '$2' -tags '$3'" | tail -4 >&2 || echo "!! $2 failed" >&2
}

long() { # port tokens seed label tags
  on "rm -f ~/$R/long.sent; python3 ~/$R/server-ctx.py long --url http://127.0.0.1:$1 --model $A --tokens $2 --seed $3 \
      --sent-file ~/$R/long.sent --json ~/$R/mixed.jsonl --label '$4' --tags '$5'" | cut -c1-400 >&2
}

# with_long SHORT_PORT LONG_PORT TOKENS CONFIG REP: the long request goes out,
# its prefill gets 2 s of head start, then the short agents run alongside it.
with_long() {
  local sp="$1" lp="$2" tok="$3" cfg="$4" rep="$5"
  log "$cfg: short agents + concurrent ${tok}-token request, rep $rep"
  long "$lp" "$tok" $((500 + rep)) "$cfg long ${tok} concurrent #$rep" "config=$cfg,role=long,scenario=with-long,long_tokens=$tok,rep=$rep" &
  local lpid=$!
  on "for i in \$(seq 600); do [ -f ~/$R/long.sent ] && exit 0; sleep 0.1; done; exit 1"
  sleep 2
  short "$sp" "$cfg short with-long${tok} #$rep" "config=$cfg,role=short,scenario=with-long,long_tokens=$tok,rep=$rep" $((20 + rep))
  wait "$lpid" || true
}

alone() { # port config
  local rep
  for rep in $REPS; do
    log "$2: short agents alone, rep $rep"
    short "$1" "$2 short alone #$rep" "config=$2,role=short,scenario=alone,rep=$rep" $((10 + rep))
  done
}

warm() { on "~/$R/rdnabench -url http://127.0.0.1:$1 -model $A -agents 1 -turns 1 -system-chars 2000 -seed 99" >/dev/null || true; }

mem() { # config phase
  python3 -c 'import json,sys; print(json.dumps({"label":sys.argv[1]+" vram","kind":"vram","tags":{"config":sys.argv[1],"phase":sys.argv[2]},"vram_mib":int(sys.argv[3])}))' \
    "$1" "$2" "$(vram)" >>"$OUT"
}

# One instance, 4 x 32k, separate per-slot KV (the deployed layout).
baseline() {
  local cfg=baseline-4x32k rep
  srv base 8091 "$M" "$A" -c 131072 --parallel 4 -no-kvu -ctk q8_0 -ctv q8_0 $COMMON
  mem $cfg idle; warm 8091
  alone 8091 $cfg
  long 8091 56000 401 "$cfg long 56000 alone" "config=$cfg,role=long,scenario=alone,long_tokens=56000"
  long 8091 30000 402 "$cfg long 30000 alone" "config=$cfg,role=long,scenario=alone,long_tokens=30000"
  for rep in $REPS; do with_long 8091 8091 30000 $cfg "$rep"; done
  mem $cfg loaded; kill_all; fetch mixed.jsonl "$OUT"
}

# One instance, unified KV pool of 128k, each slot capped at PER tokens.
unified() { # per-slot-limit long-tokens
  local per="$1" tok="$2" cfg="unified-4slot-per$(( $1 / 1024 ))k" rep
  srv uni 8092 "$M" "$A" -c 131072 --parallel 4 -kvu --kv-unified-per-slot "$per" -ctk q8_0 -ctv q8_0 $COMMON
  mem $cfg idle; warm 8092
  alone 8092 $cfg
  long 8092 "$tok" 403 "$cfg long $tok alone" "config=$cfg,role=long,scenario=alone,long_tokens=$tok"
  for rep in $REPS; do with_long 8092 8092 "$tok" $cfg "$rep"; done
  mem $cfg loaded; kill_all; fetch mixed.jsonl "$OUT"
}

# Two instances on the card: 3 x 32k short (q8_0) + 1 x 64k long (q4_0).
split() {
  local cfg=split-3x32k+1x64k-q4 rep
  srv short 8093 "$M" "$A" -c 98304 --parallel 3 -ctk q8_0 -ctv q8_0 $COMMON
  mem $cfg short-only
  if ! srv long 8094 "$M" "$A" -c 65536 --parallel 1 -ctk q4_0 -ctv q4_0 $COMMON; then
    mem $cfg long-failed
    python3 -c 'import json; print(json.dumps({"label":"split long instance","kind":"start","tags":{"config":"split-3x32k+1x64k-q4"},"ok":False,"error":"second gemma4 instance did not start (see findings)"}))' >>"$OUT"
    kill_all; return 0
  fi
  mem $cfg idle; warm 8093; warm 8094
  alone 8093 $cfg
  long 8094 56000 404 "$cfg long 56000 alone" "config=$cfg,role=long,scenario=alone,long_tokens=56000"
  for rep in $REPS; do with_long 8093 8094 56000 $cfg "$rep"; done
  mem $cfg loaded; kill_all; fetch mixed.jsonl "$OUT"
}

all() {
  baseline
  unified 32768 30000
  unified 65536 56000
  split
}

cmd_dispatch "$@"
