# Frees the GPU: stops the supervised worker's task, then its llama-server.
# The gateway runs this as a worker's "pause" command (README: admin) once
# in-flight requests have drained; "resume" is Start-ScheduledTask on the same
# task. Stopping the task first keeps the supervisor from restarting the server.
param([string]$Task = 'rdna-worker-supervised')
$ErrorActionPreference = 'Stop'
Stop-ScheduledTask -TaskName $Task
Start-Sleep -Seconds 2
Get-Process llama-server -ErrorAction SilentlyContinue | Stop-Process -Force
for ($i = 0; $i -lt 20 -and (Get-Process llama-server -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 500 }
if (Get-Process llama-server -ErrorAction SilentlyContinue) { throw 'llama-server is still running' }
'stopped'
