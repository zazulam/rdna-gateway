#!/usr/bin/env bash
# Helpers for the "future work" experiments on the Windows desktop (6900 XT).
# Source from bash:  source bench/future/lib.sh
#
# Runs throwaway llama-server instances on a side port (default 8091) next to the
# stopped worker, the same way workers/windows/worker.ps1 launches the real one
# (Win32_Process.Create, so the server outlives the SSH session).
#
#   fsrv_start <name> <model-file> <ctx> <parallel> <kv> [extra llama-server args...]
#   fsrv_stop                  # kill only the side-port server
#   fsrv_log <name>            # print that server's log
#   fsrv_kv <name>             # the KV buffer lines from its startup log
#   dps '<powershell>'         # run PowerShell on the desktop (-EncodedCommand, no quoting pain)
set -euo pipefail
_here="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
source "$_here/bench/lab.env"
FPORT="${FPORT:-8091}"
FHOST="${DESKTOP_URL#http://}"; FHOST="${FHOST%%:*}"
FURL="http://$FHOST:$FPORT"
FTMP_W="${FTMP_W:-$DESKTOP_ROOT\\future-tmp}"      # scratch on the desktop (deleted at the end)
FBIN_W="${FBIN_W:-$DESKTOP_ROOT\\rocm}"

dps() { # run a PowerShell snippet on the desktop
  local enc
  enc=$(printf '%s' "\$ProgressPreference='SilentlyContinue'; $1" | iconv -t UTF-16LE | base64 | tr -d '\n')
  ssh -n -o BatchMode=yes "$DESKTOP_SSH" "powershell -NoProfile -NonInteractive -EncodedCommand $enc" | LC_ALL=C tr -d '\r'
}

fsrv_stop() {
  dps "
    \$p = Get-CimInstance Win32_Process -Filter \"Name='llama-server.exe'\" | Where-Object { \$_.CommandLine -like '*--port $FPORT*' }
    foreach (\$x in \$p) { Stop-Process -Id \$x.ProcessId -Force -ErrorAction SilentlyContinue }
    for (\$i = 0; \$i -lt 120; \$i++) {
      \$alive = @(Get-CimInstance Win32_Process -Filter \"Name='llama-server.exe'\" | Where-Object { \$_.CommandLine -like '*--port $FPORT*' })
      \$l = Get-NetTCPConnection -LocalPort $FPORT -State Listen -ErrorAction SilentlyContinue
      if (\$alive.Count -eq 0 -and -not \$l) { break }
      Start-Sleep 1
    }
    Start-Sleep 2"
}

# fsrv_start name model ctx parallel kv [extra...]; returns 1 if it never became healthy
fsrv_start() {
  local name="$1" model="$2" ctx="$3" par="$4" kv="$5"; shift 5
  local extra="$*" lname="${name//:/-}"
  fsrv_stop
  local mpath="$model"
  [[ "$mpath" == *\\* ]] || mpath="$DESKTOP_MODELS\\$model"
  echo ">> fsrv $name: ctx=$ctx np=$par kv=$kv $extra" >&2
  dps "
    New-Item -ItemType Directory -Force '$FTMP_W' | Out-Null
    Remove-Item -Force -ErrorAction SilentlyContinue '$FTMP_W\\$lname.log'
    \$cmd = 'cmd /c \"\"$FBIN_W\\llama-server.exe\" -m \"$mpath\" --alias $name -ngl 999 -fa on -c $ctx --parallel $par -ctk $kv -ctv $kv --metrics --slots --host 0.0.0.0 --port $FPORT $extra > \"$FTMP_W\\$lname.log\" 2>&1\"'
    \$r = Invoke-CimMethod -ClassName Win32_Process -MethodName Create -Arguments @{ CommandLine = \$cmd; CurrentDirectory = '$FTMP_W' }
    if (\$r.ReturnValue -ne 0) { throw \"launch failed: \$(\$r.ReturnValue)\" }
    Write-Output \"pid \$(\$r.ProcessId)\"" >&2
  local i
  for i in $(seq 200); do
    if curl -fs -m 3 "$FURL/health" >/dev/null 2>&1; then return 0; fi
    # died? (out of memory etc.)
    if ((i % 5 == 0)) && [[ -z "$(dps "Get-CimInstance Win32_Process -Filter \"Name='llama-server.exe'\" | Where-Object { \$_.CommandLine -like '*--port $FPORT*' } | Select-Object -ExpandProperty ProcessId")" ]]; then
      echo "!! $name exited during startup" >&2; return 1
    fi
    sleep 3
  done
  echo "!! $name never became healthy" >&2; return 1
}

fsrv_log() { dps "Get-Content -Raw '$FTMP_W\\${1//:/-}.log'" | LC_ALL=C sed $'s/\x1b\\[[0-9;]*m//g'; }
fsrv_kv() { fsrv_log "$1" | grep -E 'KV buffer size|llama_kv_cache.*size|compute buffer size|model buffer size|n_ctx_train|n_ctx_seq|n_swa|SWA|out of memory|failed to' | sed 's/^[^a-z_]*//' ; }

# Desktop GPU memory in use (MiB), all processes, from the Windows perf counter.
fvram() { dps "[int](((Get-Counter '\\GPU Adapter Memory(*)\\Dedicated Usage').CounterSamples | Measure-Object CookedValue -Sum).Sum/1MB)"; }

# jl <file> <python-dict-expr-json>: append one JSON line to bench/results/future/<file>
FRES="$_here/bench/results/future"
mkdir -p "$FRES"
jl() { printf '%s\n' "$2" >>"$FRES/$1"; }

# The live worker (:8081). Back up worker.json (sha256 printed), stop it; restore = worker.ps1 -Start,
# put the backup back byte-for-byte if -Start rewrote it differently, then verify.
fwps() { ssh -n -o BatchMode=yes "$DESKTOP_SSH" "powershell -NoProfile -ExecutionPolicy Bypass -File $DESKTOP_ROOT\\worker.ps1 $*" | LC_ALL=C tr -d '\r'; }
fworker_stop() {
  dps "New-Item -ItemType Directory -Force '$FTMP_W' | Out-Null
    if (-not (Test-Path '$FTMP_W\\worker.json.bak')) { Copy-Item '$DESKTOP_ROOT\\worker.json' '$FTMP_W\\worker.json.bak' }
    (Get-FileHash '$DESKTOP_ROOT\\worker.json').Hash; (Get-FileHash '$FTMP_W\\worker.json.bak').Hash"
  fwps -Stop
}
fworker_restore() {
  dps "if ((Get-FileHash '$DESKTOP_ROOT\\worker.json').Hash -ne (Get-FileHash '$FTMP_W\\worker.json.bak').Hash) { Copy-Item -Force '$FTMP_W\\worker.json.bak' '$DESKTOP_ROOT\\worker.json'; 'worker.json restored from backup' }"
  fwps -Start 2>&1 | tail -3 || true
  dps "'worker.json sha256 ' + (Get-FileHash '$DESKTOP_ROOT\\worker.json').Hash + ' backup ' + (Get-FileHash '$FTMP_W\\worker.json.bak').Hash"
  echo "health: $(curl -s -m 10 "$DESKTOP_URL/health")"
  curl -s -m 300 "$DESKTOP_URL/v1/chat/completions" -H 'Content-Type: application/json' \
    -d '{"model":"gemma4:12b","messages":[{"role":"user","content":"Say hello in three words."}],"max_tokens":1500}' |
    python3 -c 'import json,sys; d=json.load(sys.stdin); c=d["choices"][0]; print("chat:", d.get("model"), repr(c["message"].get("content")), c.get("finish_reason"), d["usage"])'
  curl -s -m 10 "$GW/v1/models" | python3 -c 'import json,sys; print("gateway :8080 models:", [m["id"] for m in json.load(sys.stdin)["data"]])'
  dps "(Get-CimInstance Win32_Process | Where-Object Name -eq 'llama-server.exe').CommandLine"
}
