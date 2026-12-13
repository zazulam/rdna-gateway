# Shared helpers for the server (RX 6700 XT) future-work runs. Sourced by
# server-mixed.sh and server-slots.sh; run from this Mac like bench/lab.sh.
#
# The box's live worker (llama-worker.service) is stopped while these run and
# must be restored afterwards: `bench/future/server-mixed.sh restore`.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
source bench/lab.env
mkdir -p bench/results/future
R=future-tmp # scratch dir on the server, under ~
UNIT=.config/systemd/user/llama-worker.service

log() { printf '\n### %s\n' "$*" >&2; }
on() { ssh -n -o BatchMode=yes "$SERVER_SSH" "$@"; }

# setup: copy the clients (linux rdnabench + server-ctx.py) and back up the unit.
setup() {
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/linux-rdnabench ./cmd/rdnabench
  on "mkdir -p ~/$R/logs ~/$R/slots && { [ -f ~/$R/llama-worker.service.bak ] || cp ~/$UNIT ~/$R/llama-worker.service.bak; }"
  scp -q bin/linux-rdnabench "$SERVER_SSH:$R/rdnabench"
  scp -q bench/future/server-ctx.py "$SERVER_SSH:$R/server-ctx.py"
  rm -f bin/linux-rdnabench
}

# free the GPU for our own instances
free_gpu() { on "systemctl --user stop llama-worker; sleep 2"; }

# restore: put the unit back byte-for-byte, restart it and check everything.
restore() {
  kill_all
  on "cmp -s ~/$R/llama-worker.service.bak ~/$UNIT || cp ~/$R/llama-worker.service.bak ~/$UNIT; systemctl --user daemon-reload; systemctl --user start llama-worker"
  local i
  for i in $(seq 120); do on "curl -fs localhost:8081/health" >/dev/null 2>&1 && break; sleep 2; done
  on 'echo "health: $(curl -s localhost:8081/health)"
      curl -s -m 120 localhost:8081/v1/chat/completions -H "Content-Type: application/json" \
        -d "{\"model\":\"gpt-oss:20b\",\"messages\":[{\"role\":\"user\",\"content\":\"Say hi\"}],\"max_tokens\":64}" |
        python3 -c "import json,sys; d=json.load(sys.stdin); print(\"chat:\", d[\"model\"], repr(d[\"choices\"][0][\"message\"].get(\"content\")), d[\"usage\"])"
      echo "llama-worker: $(systemctl --user is-active llama-worker)  hive-serve: $(systemctl --user is-active hive-serve)"
      cmp ~/'"$R"'/llama-worker.service.bak ~/'"$UNIT"' && echo "unit file: identical to backup"
      systemctl --user show llama-worker -p ExecStart | tr ";" "\n" | grep argv'
}

# srv NAME PORT MODEL ALIAS ARGS...: start a llama-server on loopback; fails if it dies.
srv() {
  local name="$1" port="$2" model="$3" alias="$4"; shift 4
  log "srv $name :$port $*"
  on "cd ~/$R && (LD_LIBRARY_PATH=\$HOME/llama/rocm setsid nohup \$HOME/llama/rocm/llama-server -m $model --alias $alias \
      --device $SERVER_DEVICE -ngl 999 -fa on --metrics --slots --host 127.0.0.1 --port $port $* >logs/$name.log 2>&1 </dev/null & echo \$! >logs/$name.pid)
    for i in \$(seq 180); do
      curl -fs localhost:$port/health >/dev/null 2>&1 && exit 0
      kill -0 \$(cat logs/$name.pid) 2>/dev/null || { tail -5 logs/$name.log; exit 1; }
      sleep 1
    done; exit 1"
}

kill_all() { on "pkill -f 'llama-server .*--port 809[0-9]' || true; sleep 3"; }

# vram: MiB in use on the discrete card (the one with > 4 GB)
vram() {
  on 'for c in /sys/class/drm/card*/device; do t=$(cat $c/mem_info_vram_total 2>/dev/null || echo 0); [ "$t" -gt 4000000000 ] && echo $(( $(cat $c/mem_info_vram_used) / 1048576 )); done'
}

# fetch REMOTE_FILE LOCAL_FILE: append the server-side JSONL to the local one.
fetch() { on "cat ~/$R/$1 2>/dev/null" >>"$2"; on "rm -f ~/$R/$1"; }

cmd_dispatch() {
  local cmd="${1:?usage: $0 <step>}"; shift
  "$cmd" "$@"
}
