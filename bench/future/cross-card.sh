#!/usr/bin/env bash
# Cross-card KV restore, step 2: on the target box, start a side llama-server with the
# SOURCE's flags, restore the copied slot file into slot 0 and send turn 2
# (bench/future/cross-restore.py). Copy the files first with cross-xfer.sh.
#
#   bench/future/cross-card.sh desktop     # server-made file on the 6900 XT (worker stopped, then restarted);
#     first scp the server's ~/slot-files/gemma4-12b-16000-prompt.json to /tmp/xc/
#   bench/future/cross-card.sh server      # desktop-made file on the 6700 XT (llama-worker must already be stopped)
#   bench/future/cross-card.sh desktop_restore   # worker.ps1 -Start + checks
set -euo pipefail
cd "$(dirname "$0")/../.."
source bench/future/lib.sh
OUT="$FRES/cross-card.jsonl"
MODEL_W='C:\Users\zaz\models\gemma-4-12b-it-qat-q4_0.gguf'
wps() { ssh -n -o BatchMode=yes "$DESKTOP_SSH" "powershell -NoProfile -ExecutionPolicy Bypass -File $DESKTOP_ROOT\\worker.ps1 $*" | LC_ALL=C tr -d '\r'; }
srv() { ssh -n -o BatchMode=yes "$SERVER_SSH" "$@"; }

desktop_restore() {
  wps -Start 2>&1 | tail -3 || true
  desktop_verify
}

desktop_verify() {
  echo "health: $(curl -s -m 10 "$DESKTOP_URL/health")"
  curl -s -m 300 "$DESKTOP_URL/v1/chat/completions" -H 'Content-Type: application/json' \
    -d '{"model":"gemma4:12b","messages":[{"role":"user","content":"Say hello in three words."}],"max_tokens":1500}' |
    python3 -c 'import json,sys; d=json.load(sys.stdin); c=d["choices"][0]; print("chat:", d.get("model"), repr(c["message"].get("content")), c.get("finish_reason"), d["usage"])'
  curl -s -m 10 "$GW/v1/models" | python3 -c 'import json,sys; print("gateway :8080 models:", [m["id"] for m in json.load(sys.stdin)["data"]])'
  dps "(Get-CimInstance Win32_Process | Where-Object Name -eq 'llama-server.exe').CommandLine"
}

desktop() {
  # worker.ps1 -Stop stops every llama-server on the box (only the worker runs there).
  wps -Stop || true
  local t0=$SECONDS
  if fsrv_start gemma4:12b "$MODEL_W" 32768 1 q8_0 --cache-reuse 256 --cache-ram 0 --slot-save-path "$DESKTOP_ROOT\\xcard"; then
    python3 bench/future/cross-restore.py --url "$FURL" --file gemma4-12b-16000.bin \
      --prompt /tmp/xc/gemma4-12b-16000-prompt.json --direction server-to-desktop --out "$OUT" \
      --tags "source_build=b11719,target_host=desktop-6900xt,flags=-c 32768 --parallel 1 q8_0 fa cache-reuse 256 cache-ram 0" || echo "!! restore driver failed" >&2
    fsrv_log gemma4:12b | LC_ALL=C grep -aiE 'restor|checkpoint|slot_save|error|fail|invalid|mismatch' | tail -25 || true
  fi
  fsrv_stop
  echo "side server time: $((SECONDS - t0)) s" >&2
  desktop_restore
}

server() {
  local log='~/xcard/srv.log'
  srv "cd ~/xcard && (LD_LIBRARY_PATH=\$HOME/llama/rocm setsid nohup \$HOME/llama/rocm/llama-server -m ~/models/gemma-4-12b-it-qat-q4_0.gguf --alias gemma4 \
      --device $SERVER_DEVICE -ngl 999 -fa on -c 65536 --parallel 1 -ctk q8_0 -ctv q8_0 --cache-reuse 256 --cache-ram 0 \
      --slot-save-path \$HOME/xcard --metrics --slots --host $SERVER_IP --port 8091 >srv.log 2>&1 </dev/null & echo \$! > srv.pid)
    for i in \$(seq 180); do curl -fs $SERVER_IP:8091/health >/dev/null 2>&1 && exit 0; kill -0 \$(cat srv.pid) 2>/dev/null || { tail -5 srv.log; exit 1; }; sleep 1; done; exit 1"
  python3 bench/future/cross-restore.py --url "http://$SERVER_IP:8091" --file gemma4-np1-16000.bin \
    --prompt bench/results/future/gemma4-np1-16000-prompt.json --direction desktop-to-server --out "$OUT" \
    --with-local-warm --tags "rerun=1,source_build=b11712,target_host=server-6700xt,flags=-c 65536 --parallel 1 q8_0 fa cache-reuse 256 cache-ram 0" || echo "!! restore driver failed" >&2
  srv "LC_ALL=C grep -aiE 'restor|checkpoint|slot_save|error|fail|invalid|mismatch' $log | tail -25; kill \$(cat ~/xcard/srv.pid); sleep 3" || true
}

# The server's live worker: back up the unit, stop it; restore byte-identical + checks.
UNIT=.config/systemd/user/llama-worker.service
server_stop_worker() {
  srv "mkdir -p ~/xcard && { [ -f ~/xcard/llama-worker.service.bak ] || cp -p ~/$UNIT ~/xcard/llama-worker.service.bak; } &&
       sha256sum ~/$UNIT ~/xcard/llama-worker.service.bak && systemctl --user stop llama-worker && sleep 2 && systemctl --user is-active llama-worker || true"
}
server_restore() {
  srv "pkill -f 'llama-serve[r] .*--port 809[0-9]' || true; sleep 3
       cmp -s ~/xcard/llama-worker.service.bak ~/$UNIT || cp -p ~/xcard/llama-worker.service.bak ~/$UNIT
       systemctl --user daemon-reload; systemctl --user start llama-worker"
  local i
  for i in $(seq 120); do srv "curl -fs localhost:8081/health" >/dev/null 2>&1 && break; sleep 2; done
  srv 'echo "health: $(curl -s localhost:8081/health) / tailnet: $(curl -s '"$SERVER_URL"'/health)"
      curl -s -m 180 localhost:8081/v1/chat/completions -H "Content-Type: application/json" \
        -d "{\"model\":\"gpt-oss:20b\",\"messages\":[{\"role\":\"user\",\"content\":\"Say hi\"}],\"max_tokens\":256}" |
        python3 -c "import json,sys; d=json.load(sys.stdin); print(\"chat:\", d[\"model\"], repr(d[\"choices\"][0][\"message\"].get(\"content\")), d[\"usage\"])"
      echo "llama-worker: $(systemctl --user is-active llama-worker)  hive-serve: $(systemctl --user is-active hive-serve)"
      cmp ~/xcard/llama-worker.service.bak ~/'"$UNIT"' && echo "unit file: byte-identical to backup"
      systemctl --user show llama-worker -p ExecStart | tr ";" "\n" | grep argv'
}

"${1:?usage: $0 desktop|server|desktop_restore|desktop_verify|server_stop_worker|server_restore}"
