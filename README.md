# rdna-gateway

**Fast local LLMs on AMD RX 6000 (RDNA2) cards.** An OpenAI-compatible gateway in front of
llama.cpp workers, plus the benchmarks, monitoring and agent tools from a two-GPU home lab.

vLLM and SGLang don't support RDNA2, and the usual defaults (Ollama, Vulkan) leave a lot
of speed on the table. This repo is what came out of measuring the alternatives on real
hardware: an RX 6900 XT, an RX 6700 XT, a Jetson Orin Nano and a MacBook Air.

You can use it three ways:

- **Read the findings.** No setup needed: [what we learned](#what-we-learned) below, the
  [full results](docs/BENCHMARKS.md), and two slide decks
  ([inference](docs/deck/rdna2-benchmarks.pdf), [agent tools](docs/deck/agent-tools.pdf)).
- **Run a faster worker on one card.** Scripts install a ROCm build of llama.cpp and run it
  as a service on Windows or Linux.
- **Pool several machines** behind one endpoint, with failover, routing, monitoring and
  optional agent tools (web search, document retrieval, memory) over MCP.

![Service architecture: clients call one gateway, which routes to llama.cpp workers on two GPUs, a CPU and a Jetson; Prometheus and Grafana watch everything](docs/img/homelab-services.svg)

How the repository fits together, and what the gateway does with one request:

![Repository map: per-OS worker scripts, the rdnagw gateway and its internal packages, the rdnamcp agent tools, the monitoring stack, exporters, benchmarks and docs, with the run-time links between them](docs/img/repo-map.svg)

![Request flow inside rdnagw: client, auth and limits, model resolution (for auto: affinity, rules, classifier, targets), router, worker, then the stream back with headers, metrics and traces](docs/img/rdnagw-request-flow.svg)

## What we learned

The numbers are from this repo's own harness ([docs/BENCHMARKS.md](docs/BENCHMARKS.md)).

### Running models on RDNA2

| Do this | Because |
|---|---|
| **Use llama.cpp's ROCm build, not Vulkan** | Vulkan prefill collapses on long prompts: a fresh 16k-token prompt took 238 s vs 14 s on ROCm. [More](docs/BENCHMARKS.md#kernels-llama-bench) |
| **Use the upstream GGUF, not Ollama's copy** | Ollama's file of the same model decoded at half the speed (28 vs 54 tok/s); ROCm + flash attention prefilled 5.8× faster than Ollama. |
| **Turn on flash attention; use q8_0 KV** | +19% prefill on ROCm. KV cache type costs no speed, so q8_0 is free VRAM. |
| **Run 4 slots × 32k context per card** | Best total throughput (62 vs 53 tok/s with 2 slots), under 10 GB of VRAM. [More](docs/BENCHMARKS.md#serving-one-card) |
| **Prefer small MoE models** | gpt-oss 20B ran 2.2× faster than dense gemma4 12B (2866 / 119 tok/s prefill / decode) with perfect needle recall. A 35B MoE fits a 16 GB card with `--n-cpu-moe 16` (37 tok/s). [More](docs/BENCHMARKS.md#dense-vs-moe) |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/dark/micro-prefill.svg">
  <img alt="Prefill throughput by prompt length: ROCm holds 1,100 to 1,400 tokens/s on the 6900 XT while Vulkan falls from about 900 to 69" src="docs/img/micro-prefill.svg">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/dark/moe-speed.svg">
  <img alt="Decode and prefill speed per model on each card: the MoE models (LFM2.5, gpt-oss) are several times faster than dense gemma4 12B" src="docs/img/moe-speed.svg">
</picture>

### Serving agents

| Do this | Because |
|---|---|
| **Keep prefix caching on** | Agent sessions ran 2.7× faster; a cached follow-up at 16k context starts in 0.8 s instead of 14 s. [More](docs/BENCHMARKS.md#caching) |
| **Give spare RAM to `--cache-ram`** | With 6 agents on 2 slots, a 32 GB host prompt cache cut wall time by 42%. |
| **Never rewrite the system prompt to compact history** | It throws away the whole cache (0% reuse, 5.6 s to first token vs 1.8 s). Put the summary after it. [More](docs/BENCHMARKS.md#compaction) |
| **Route by load, not round-robin** | With two different cards, round-robin was up to 2× slower; least-loaded won on long contexts. [More](docs/BENCHMARKS.md#routing-across-two-cards) |
| **Use a slow machine only as a fallback** | The MacBook added nothing to the pool, but served everything when both GPU boxes were down. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/dark/context-ttft.svg">
  <img alt="Time to first token as context grows: with the prefix cached it stays under a second up to 16k tokens; without it, it climbs to 14 seconds" src="docs/img/context-ttft.svg">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/dark/routing.svg">
  <img alt="Routing policies across two cards: round-robin has the lowest throughput, especially with long contexts; least-loaded is best" src="docs/img/routing.svg">
</picture>

### Agent tools and retrieval

| Finding | Detail |
|---|---|
| **5 retrieved passages ≈ the right file** | Same accuracy (82.5%) as handing the model the exact file, with a fifth of the tokens. Pasting all the docs was 8× slower and often overflowed. [More](docs/BENCHMARKS.md#retrieval-vs-long-context) |
| **The smallest embedder won** | EmbeddingGemma 300M beat Qwen3-Embedding 0.6B by 25 points of recall@5. |
| **Always rerank** | A cross-encoder over the top 20 hits added 15 points of first-place accuracy. |
| **A Jetson makes a good retrieval node** | At 16 W it runs the embedder and reranker, freeing the GPU for a bigger chat model. [More](docs/BENCHMARKS.md#jetson-orin-nano-super-as-the-retrieval-node) |
| **Tiny CPU models handle quick jobs** | LFM2 8B-A1B writes titles and routes requests in 0.2–0.4 s on a desktop CPU. |

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/dark/rag-e2e.svg">
  <img alt="Answer accuracy, prompt tokens and time: the top 5 retrieved passages match the right file's accuracy with far fewer tokens and much less time than pasting the docs" src="docs/img/rag-e2e.svg">
</picture>

## What's here

| Part | What it does | Where |
|---|---|---|
| **Workers** | Install a llama.cpp ROCm build for gfx103X and run `llama-server` as a service | `workers/windows`, `workers/linux`, `workers/jetson` |
| **Gateway** (`rdnagw`) | One OpenAI-compatible endpoint: routing, failover, retries, streaming, automatic model choice, `/metrics` | `cmd/rdnagw`, `internal/gateway` |
| **Agent tools** (`rdnamcp`) | MCP server: web search, page fetch, document search, memory, lab metrics | `cmd/rdnamcp`, `internal/{mcp,rag,tools}` |
| **Monitoring stack** | Docker Compose: Prometheus, Grafana dashboard, alerts to your phone, Qdrant, SearXNG | `deploy/sff` |
| **Hardware metrics** | GPU and host power, GPU load, VRAM and temperatures as the same `hw_*` series on every host | `cmd/hwmetrics`, `internal/hw` |
| **Energy exporter** | Reads an Enphase solar gateway for the power, cost and solar panels | `cmd/envoyexporter` |
| **Benchmarks** | Agent-shaped load generator, retrieval bench, scripts that run whole test matrices | `cmd/rdnabench`, `cmd/ragbench`, `bench/` |
| **Docs** | Results, architecture diagrams, slide decks (Marp sources included) | `docs/` |

## Requirements

- **GPU:** an RDNA2 card. gfx1030 is the RX 6800 / 6800 XT / 6900 XT / 6950 XT; gfx1031 the
  RX 6700 / 6700 XT / 6750 XT; gfx1032 the RX 6600 / 6600 XT / 6650 XT. The workers use the
  [lemonade-sdk llama.cpp ROCm builds](https://github.com/lemonade-sdk/llamacpp-rocm).
- **OS:** Windows 10/11 or Linux (tested on Ubuntu 24.04). The optional retrieval node is a
  Jetson Orin Nano on JetPack 6.2.
- **To build:** Go 1.25 or newer. **For the stack:** Docker with Compose.
- **Networking:** anything that lets the boxes reach each other. The lab uses
  [Tailscale](https://tailscale.com), and the examples use Tailscale-style `100.64.0.x`
  placeholder addresses: replace them with your own.

## Quick start

### 1 · One card: a faster worker

Windows (PowerShell):

```powershell
.\workers\windows\worker.ps1 -Install                        # download the ROCm gfx103X build
.\workers\windows\worker.ps1 -Model C:\models\gemma-4-12b-it-qat-q4_0.gguf -Alias gemma4:12b `
  -Extra '--cache-ram 32768' -Start                         # runs as a logon task
```

Linux:

```sh
./workers/linux/install.sh build
MODEL=~/models/gemma-4-12b-it-qat-q4_0.gguf ALIAS=gemma4:12b EXTRA="--cache-ram 32768" \
  ./workers/linux/install.sh service                         # systemd user unit
```

The worker is an OpenAI-compatible server on port 8081, set up as recommended above: flash
attention, 4 slots × 32k context, q8_0 KV and prefix cache reuse. Already have the model in
Ollama? `worker.ps1 -OllamaBlob <name>` or `install.sh ollama-blob <name>` prints its file
path, though the upstream GGUF is faster. For a model bigger than VRAM, add
`--n-cpu-moe N` (MoE models) and find the best `N` with `bench/micro.sh`.

To keep it running through crashes and hangs on Windows, run it under the supervisor
instead: `.\workers\windows\supervise.ps1 -Name <worker> -Worker -RegisterTask` restarts it
when it exits or fails three health checks, keeps a copy of its log from each crash, and
writes restart and model-load metrics ([details](docs/HARDWARE-METRICS.md#worker-restarts-and-model-loads)).
On Linux, systemd restarts it.

Check it:

```sh
curl http://localhost:8081/v1/chat/completions -H 'Content-Type: application/json' \
  -d '{"model":"gemma4:12b","messages":[{"role":"user","content":"Say hi"}]}'
```

### 2 · Several machines: the gateway

Run a worker on each box (use the **same alias** everywhere a model is served), then:

```sh
go build -o bin/ ./cmd/...
cp gateway.example.json gateway.json      # list your workers
./bin/rdnagw -config gateway.json
```

A minimal `gateway.json`:

```json
{
  "listen": ":8080",
  "policy": "least-loaded",
  "workers": [
    { "name": "big-card",   "url": "http://100.64.0.10:8081", "slots": 4 },
    { "name": "small-card", "url": "http://100.64.0.20:8081", "slots": 4, "weight": 0.65 },
    { "name": "laptop",     "url": "http://100.64.0.40:8082", "slots": 1, "fallback": true }
  ]
}
```

`weight` scales a slower card's share of the load; `fallback` workers get traffic only when
every other worker is down.

Point any OpenAI-compatible client at `http://<gateway>:8080/v1`. It serves chat
completions, completions, embeddings and rerank, passes tool calls through (streaming or
not), and `/v1/models` lists the models of every healthy worker. Set `api_key` (or
`RDNAGW_API_KEY`) to require a bearer token. On Windows it can run as a logon task:
`.\workers\windows\gateway.ps1 -Install -Exe .\rdnagw.exe -Config .\gateway.json`.

### 3 · The full lab: monitoring and agent tools

`deploy/sff` turns an always-on Linux box into the lab's service host. Details in
[Agent services](#agent-services) below.

```sh
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o deploy/sff/bin/rdnamcp ./cmd/rdnamcp
cd deploy/sff && cp .env.example .env && $EDITOR .env   # addresses, models, Grafana password
./up.sh                                                 # generates secrets, renders configs, starts
```

## Automatic model choice (`auto`)

Ask for the model `auto` and the gateway picks a real model for each request. Because it's
just a model name, it works with any OpenAI-compatible client with no changes: an SDK,
`curl`, or a Ligus agent pointed at the gateway.

Turn it on with an `auto` block in `gateway.json`. `"auto": {}` takes every default, which
are these:

```json
"auto": {
  "model": "auto",
  "classifier": "lfm2:8b",
  "classifier_timeout": "800ms",
  "default": "general",
  "affinity_ttl": "30m",
  "classes": [
    { "name": "code",    "models": ["gpt-oss:20b", "gemma4:12b"],
      "description": "programming, debugging, code review, shell commands, tool calling and agent steps",
      "hints": ["coding assistant", "coding agent", "software engineer", "code review", "unified diff"] },
    { "name": "general", "models": ["gemma4:12b", "gpt-oss:20b"],
      "description": "explanations, writing, analysis, advice, long-form answers and ordinary conversation" },
    { "name": "quick",   "models": ["lfm2:8b", "gemma4:12b"],
      "description": "very short jobs: a title, a label, a yes/no, a one-line answer, classification or extraction",
      "hints": ["generate a title", "short title", "one-liner", "one word", "classify"] }
  ],
  "rules": { "tools": "code", "short": "quick", "short_max_tokens": 64,
             "code_fence": "code", "long": "general", "long_chars": 24000 }
}
```

(The real default hint lists are a little longer; see `internal/gateway/auto.go`.)

The gateway decides with the cheapest signal that settles it, in this order:

| Step | Goes to | Reason |
|---|---|---|
| The conversation already has a model (same `X-Gateway-Session` header, or the same system prompt and first user message) | that model, while a worker serves it | `affinity` |
| The request offers `tools`, or its history has tool calls or tool results | `rules.tools` | `tools` |
| `max_tokens` is at most `short_max_tokens` | `rules.short` | `max_tokens` |
| The system prompt contains one of a class's `hints` | that class | `hint` |
| The latest user message has a ```` ``` ```` code block | `rules.code_fence` | `code_fence` |
| The prompt is at least `long_chars` bytes | `rules.long` | `long` |
| Otherwise: the classifier model answers with a class name | that class | `classifier` |

The classifier is a model the gateway already serves (by default lfm2 on the CPU, which does
this kind of job in 0.2–0.4 s, [benchmarks](docs/BENCHMARKS.md#quick-jobs-on-the-cpu)). It sees a
fixed instruction listing the classes, then the first 1,500 bytes of the latest user message,
and may write 8 tokens. The gateway sends a llama.cpp `grammar` that admits only the class
names, because small models otherwise often answer with a topic ("advice", "beekeeping")
instead of a class; set `"classifier_freeform": true` if the classifier's worker isn't
llama-server and rejects that field. If it takes longer than `classifier_timeout`, fails, has no healthy
worker or answers something that isn't a class, the request goes to the `default` class with
reason `classifier_timeout`, `classifier_error`, `classifier_unavailable` or
`classifier_unsure`. `"classifier": "off"` skips it (`classifier_off`). Set any rule to `"off"`
to disable it.

The request then goes to the first model in the class's list that has a healthy worker
(primary workers before `fallback` ones), then the default class's models. If every worker of
that model fails before answering, the next model takes the request, so an unavailable target
never blocks it. Only when no listed model has a healthy worker does the gateway answer 503.

A conversation keeps the model that first answered it for `affinity_ttl` after its last turn,
so a later turn that would classify differently (it grew long, or lost its code block) still
lands where its prefix is cached. Pass `X-Gateway-Session: <id>` to key conversations
explicitly; the same id is put on the request's trace span as `gen_ai.conversation.id`,
so a trace backend can group one agent run's calls. Affinity lives in the gateway's memory and resets when it restarts.

What changes in the response:

- The body keeps the OpenAI shape, streaming or not, with `model` set to the model that
  answered (in every streamed chunk too).
- `X-Gateway-Route` is `auto:<class>:<reason>`, e.g. `auto:code:tools`; the worker pick
  (`least-loaded`, `prefix`, …) moves to `X-Gateway-Worker-Route`.
- `X-Gateway-Model` names the model used (on every response, not only `auto`).
- `/v1/models` lists `auto` next to the real models. `auto` is for chat and text
  completions: embeddings and rerank requests for it get a 400.

In `/metrics`, the latency histograms' `route` label is the auto decision
(`route="auto:code:tools"`) and `model` is the model used, so you can compare classes and
reasons. `rdnagw_auto_decisions_total{class, reason}` counts decisions, and
`rdnagw_auto_classifier_duration_seconds{worker, model, outcome}` times the classifier
(`outcome` is `ok`, `timeout`, `error` or `unsure`). Spans keep `gen_ai.request.model=auto`,
report the real model as `gen_ai.response.model`, and add `rdnagw.auto.class` and
`rdnagw.auto.reason`.

## How routing works

Each response says where it went, in `X-Gateway-Worker`, `X-Gateway-Route`,
`X-Gateway-Model` and `X-Gateway-Matched-Blocks`. (For the `auto` model, `X-Gateway-Route`
carries its decision and the reasons below move to `X-Gateway-Worker-Route`.)

| Policy / reason | When |
|---|---|
| `least-loaded` (default) | lowest in-flight ÷ (slots × weight); ties rotate |
| `prefix` / `overflow` | `cache-aware`: the worker with the longest cached prefix, unless it's full and another isn't |
| `cost` | `cost-aware`: the lowest estimated time to first token, from speeds learned off each worker's timings |
| `round-robin` | in turn, ignoring load |
| `retry` | the worker dropped or refused the connection before responding |
| `fallback` | no primary worker is up, so a `fallback: true` worker serves |

The gateway also retries dropped keep-alive connections, aborts stalled streams, and
exposes Prometheus metrics at `/metrics`.

### Latency metrics

Besides per-worker counters, `/metrics` has latency histograms named after the OpenTelemetry
GenAI server metrics, labelled `worker`, `model`, `route` (the routing reason, or for `auto` its
decision, `auto:<class>:<reason>`) and `outcome`
(`ok`, `error`, `stalled`, `client_gone`):

| Metric | Meaning | Buckets |
|---|---|---|
| `gen_ai_server_time_to_first_token_seconds` | streams: request accepted → first chunk carrying text, reasoning or a tool call | 0.05–60 s |
| `gen_ai_server_time_per_output_token_seconds` | decode time ÷ output tokens, from llama-server's `timings.predicted_ms` | 1 ms–1 s |
| `gen_ai_server_request_duration_seconds` | the whole request at the gateway, retries included | 0.1–600 s |
| `rdnagw_queue_wait_seconds` | time not spent in the worker's prefill or decode: waiting for a slot, retries, network | 5 ms–60 s |

Queue wait subtracts `timings.prompt_ms` (and for unstreamed requests `predicted_ms`) from the
time the gateway saw, so it separates a busy worker from a slow one. A model a worker doesn't
list is labelled `other`, so client-chosen strings can't grow the label set.

```promql
histogram_quantile(0.95, sum by (le, worker) (rate(gen_ai_server_time_to_first_token_seconds_bucket[5m])))
```

Worker health changes are counted too, so a restart lines up against the failed request it
caused: `rdnagw_worker_state_changes_total{worker, to="up|down"}` and
`rdnagw_worker_last_change_timestamp_seconds{worker}` (0 until the first change). With
[tracing](#tracing) on, each change is also an OTLP log record, `event.name` =
`rdnagw.worker.state_change` with `worker`, `to` and `reason` (`health_ok`, `unreachable`,
`timeout`, `unhealthy_status` while a model loads, `health_failed`, or the request error that
marked it down).

### Tracing

Set an OTLP endpoint and the gateway sends one OpenTelemetry span per proxied request,
following the [GenAI semantic conventions](https://opentelemetry.io/docs/specs/semconv/gen-ai/),
so each inference call shows up inside the agent run that made it. It speaks OTLP/HTTP with
JSON bodies, which any OTLP/HTTP receiver accepts (port 4318 on a collector), and needs no
extra dependencies. With no endpoint it stays off.

```json
"otlp": { "endpoint": "http://100.64.0.20:4318", "service_name": "rdnagw" }
```

The standard variables override the file: `OTEL_EXPORTER_OTLP_ENDPOINT`,
`OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`, `OTEL_EXPORTER_OTLP_HEADERS`,
`OTEL_EXPORTER_OTLP_TIMEOUT`, `OTEL_SERVICE_NAME`, `OTEL_RESOURCE_ATTRIBUTES`, and
`OTEL_SDK_DISABLED=true` turns it off; `OTEL_TRACES_EXPORTER=none` or `OTEL_LOGS_EXPORTER=none`
turns off one signal. Only `http/json` is spoken.

| Span attribute | From |
|---|---|
| `gen_ai.operation.name`, `gen_ai.request.model`, `gen_ai.request.max_tokens` / `temperature` / `top_p` / `seed` | the request |
| `gen_ai.response.model`, `gen_ai.response.id`, `gen_ai.response.finish_reasons` | the worker's response |
| `gen_ai.usage.input_tokens`, `output_tokens`, `cache_read.input_tokens` | the usage block and llama-server's `timings` |
| `gen_ai.server.time_to_first_token` | streams: request accepted → first chunk carrying text, reasoning or a tool call |
| `server.address` | the worker's name from `gateway.json` |
| `rdnagw.route`, `rdnagw.matched_blocks`, `rdnagw.retries`, `rdnagw.outcome` | the routing decision; outcome is `ok`, `error`, `stalled` or `client_gone` |
| `rdnagw.auto.class`, `rdnagw.auto.reason` | the [`auto` model's](#automatic-model-choice-auto) decision, when it was asked for |
| `error.type` | the status code, `stalled`, `client_gone`, `no_worker`, `stream_error` or `auto_unsupported` |

Each retry is a `rdnagw.retry` span event (the failed worker and why) and a stalled stream
adds a `rdnagw.stall` event. Spans never carry prompts, completions, tool arguments or tool
results: only names, ids, counts and timings. They are batched in the background; if the
collector is slow or down, spans are dropped rather than slowing requests.

Trace context flows through: a caller's `traceparent` becomes the span's parent, `traceparent`
(now the gateway's span), `tracestate` and `baggage` go on to the worker, and the response
carries the span's `traceparent` next to `X-Gateway-Worker`. With tracing off, the caller's
headers pass to the worker unchanged.

## Pausing a worker to free its GPU (`admin`)

A worker shares its machine with whatever else you do on it. To get the GPU
back for a game or a render, pause the worker from the gateway's admin page at
`http://<gateway>:8080/admin` (it works from a phone on the tailnet too):

1. The gateway stops routing to the worker at once; its requests go to the
   other workers that serve the same model.
2. It waits for the worker's in-flight requests to finish, up to
   `drain_timeout` (default 3 minutes). **Pause now** skips the wait; any
   request still running is cut off.
3. It runs the worker's `pause` command on the gateway's host, e.g. one that
   stops the worker's supervisor and `llama-server`, which unloads the model.

**Resume** runs the `resume` command; the worker takes traffic again once it
passes a health check. A pause is not kept across a gateway restart: the
worker is routed to again as soon as it answers.

```json
"admin": { "token_file": "C:\\Users\\lab\\rdnagw\\admin-token" },
"workers": [
  { "name": "desktop-6900xt", "url": "http://127.0.0.1:8081",
    "pause":  ["powershell", "-NoProfile", "-File", "C:\\Users\\lab\\llama\\pause-worker.ps1"],
    "resume": ["powershell", "-NoProfile", "-Command", "Start-ScheduledTask -TaskName rdna-worker-supervised"] }
]
```

- The admin API needs the token in `token_file` (at least 24 characters, on
  one line), even when `api_key` is unset: it can stop a worker, so it never
  runs open. The page asks for the token once and keeps it in that browser.
  Create one with e.g. `openssl rand -hex 24 > admin-token` and keep the file
  readable only by the gateway's user.
- `pause` and `resume` are argv lists run on the gateway's host, without a
  shell; nothing in a request reaches them. Workers without them can still be
  paused: the gateway just stops routing to them, which is useful before
  maintenance on another machine.
- With `host_metrics` set, the page shows the host's GPU memory, so you can
  see it drop.
- Every pause and resume is logged and sent as an `rdnagw.worker.admin`
  OpenTelemetry log record; `rdnagw_worker_paused` (0 serving, 1 draining,
  2 paused) is on `/metrics`.

API, all with `Authorization: Bearer <token>`: `GET /admin/api/workers`,
`GET /admin/api/events` (`?after=<seq>` for newer ones only),
`POST /admin/api/workers/<name>/pause` (`?now=1` to skip the drain) and
`POST /admin/api/workers/<name>/resume`.

### What the page shows

The admin page is the lab's control center. It refreshes every 2 seconds:

- **Needs attention**: a model nothing can serve right now (its only worker
  is paused or down), with a button to bring it back; a worker down, or
  paused for over 30 minutes; failed requests in the last 5 minutes; the
  last error of a pause, resume or switch.
- **Traffic**: requests a minute, output tokens a second, busy slots and
  recent failures, each with a graph of the last 10 minutes. The page works
  these out from the workers' counters, so the graphs start when you open it.
- **Workers**: state, slots, live speed, the prompt speed the gateway has
  learned for routing, the share of prompt tokens served from cache, and the
  host's GPU memory on the card of the worker it belongs to (the inventory
  `workers` list says which device a worker is on).
- **Models**: which workers serve each model, and what each router worker
  can load.
- **Activity**: pauses, resumes, switches and workers going down or coming
  back, since the gateway started (the OpenTelemetry log records keep the
  full history).

Before unloading, pausing or switching away from the only worker that
serves a model, the page asks first.

### Models on each device

With `inventory` set, the admin page also lists the model files on each
device, with the ones its workers have loaded marked (from llama-server's
`/props`). A split model counts once. The gateway reads its own host's
folders directly; another host serves its list from `hwmetrics`:

```sh
hwmetrics ... -inventory-listen 100.64.0.20:9111 -models ~/models   # one IP, never 0.0.0.0
```

```json
"inventory": [
  { "device": "desktop", "dirs": ["C:\\Users\\lab\\models"], "workers": ["desktop-6900xt"] },
  { "device": "sff", "url": "http://100.64.0.20:9111/models", "workers": ["server-6700xt", "server-cpu"] }
]
```

`/models` is read-only and reports file names, sizes and dates, never
paths. It has no token, so bind it to the tailnet address only; `hwmetrics`
refuses an address on all interfaces. `GET /admin/api/inventory` returns the
same with the admin token.

### Switching a worker's model (router mode)

A worker can run llama-server in **router mode**: one process with a list of
preset models (`--models-preset`, see
[`workers/linux/presets.example.ini`](workers/linux/presets.example.ini))
that loads and unloads them on request. Mark it `"router": true` and the
admin page shows a model picker on its card:

1. Choosing a model drains the worker like a pause (its requests go to other
   workers serving the same model), unloads what is loaded and loads the
   choice, usually in seconds.
2. If the new model fails to load (most often: it doesn't fit), the previous
   one is loaded back and the page says why.
3. **Unload** frees the GPU on any host, with no pause commands; **Load
   again** brings the same model back.

The gateway routes only to the models a router has loaded, and never sends a
request that would make it load one: run it with `--no-models-autoload` and
`--models-max 1`, so nothing swaps behind the page's back. Mark one preset
`load-on-startup = true`, or the worker starts with nothing loaded.

```json
{ "name": "server-6700xt", "url": "http://100.64.0.20:8081", "router": true,
  "api_key_file": "C:\\Users\\lab\\rdnagw\\keys\\server-6700xt.key" }
```

- Give a router worker `--api-key-file` and the gateway the same key in
  `api_key_file`: otherwise anyone who can reach the worker can load and
  unload its models. The gateway sends the key on every call to it.
- A router answers `/metrics` and `/props` only per model. Scrape it through
  the gateway's `/metrics/workers/<name>` relay, which asks for the loaded
  model (`deploy/sff`: leave `LOCAL_WORKER_ADDR` empty and list the worker in
  `RELAYED_WORKERS`), and give `hwmetrics -worker` the key:
  `name=unit,url,keyfile`.
- Metrics carry the preset id (`gpt-oss-20b`) as the model, not its alias.

### Getting models from Hugging Face

The admin page can search Hugging Face for GGUF models, download one onto
any device that has model control, and add a router preset for it once the
download is done:

1. **Get a model**: search, pick a repository, then a variant (one file, or
   every file of a split model) and the device. The page shows each device's
   free space.
2. The device downloads it while the page shows progress; you can cancel.
   It appears under *Model files* when done.
3. **Set up preset**: a preset id, the model name clients ask for, the
   context size, and optionally expert layers in RAM (`n-cpu-moe`), batch
   sizes and the prompt cache. Everything else comes from the presets
   file's `[*]` section.
4. **Restart router**: the router reads its presets file only when it
   starts. The page pauses the worker (its model unloads), restarts the
   router, and loads the same model again; the new preset is then in its
   model picker.

What reaches the disk is decided on the device, not by the page:

- Downloads are anonymous: public repositories only, no Hugging Face token.
- The device asks Hugging Face itself for the file list, sizes and sha256
  at one commit, and keeps a file only if its bytes match. It writes
  `name.part` and renames it once the hash matches; on any failure, every
  file of that download is removed.
- Only `.gguf` files, only into the download folder, under their own name,
  never over an existing file. It refuses a download that would leave less
  than 2 GB free, and one that receives nothing for 2 minutes stops.
- Presets are appended to the file after a backup (`presets.ini.bak-<time>`),
  with a `; rdnagw:` comment line above them. The page can remove only
  presets it added; the model path written is always the download folder's.

The gateway's own host is set up in its config; another host runs the
control API from `hwmetrics`, next to `/models`, with a token:

```sh
hwmetrics ... -inventory-listen 100.64.0.20:9111 -models ~/models \
  -control-token-file ~/.config/hwmetrics/control-token \
  -presets-file ~/llama/router/presets.ini \
  -router-restart "systemctl --user restart llama-worker"
```

```json
"inventory": [
  { "device": "desktop", "dirs": ["C:\\Users\\lab\\models"], "workers": ["desktop-6900xt"],
    "download_dir": "C:\\Users\\lab\\models",
    "presets_file": "C:\\Users\\lab\\llama\\router\\presets.ini",
    "router_restart": ["schtasks", "/run", "/tn", "llama-router-restart"] },
  { "device": "sff", "url": "http://100.64.0.20:9111/models", "workers": ["server-6700xt", "server-cpu"],
    "control_token_file": "C:\\Users\\lab\\rdnagw\\keys\\sff-control.token" }
]
```

- Without `-control-token-file` (or `download_dir` on the gateway's host)
  none of this exists: `/models` stays the read-only list it was.
- Make the token with `openssl rand -hex 24 > control-token` (`umask 077`)
  and copy it to the gateway's `control_token_file`; it is at least 24
  characters. Anyone with it can fill the disk and add presets, so keep the
  listen address on the tailnet.
- `-router-restart` and `router_restart` are an argv, run without a shell;
  leave them out and the page tells you to restart the router yourself.
- `-download-dir` defaults to the first `-models` folder.
- The admin API: `GET /admin/api/hf/search?q=`, `GET /admin/api/hf/files?repo=`,
  `GET /admin/api/devices` (free space, downloads, presets per device),
  `POST /admin/api/devices/<device>/downloads` with
  `{"repo","revision","files":[...]}`, `.../downloads/<id>/cancel`,
  `.../presets` (add), `.../presets/<id>/remove`, and
  `POST /admin/api/workers/<name>/restart`.

## Agent services

The `deploy/sff` stack adds, on one Linux box:

- **Monitoring:** Prometheus and a Grafana dashboard covering workers, tokens/s, prompt
  cache hit rate, slots and queue, routing, agent tool calls, hardware health (GPU, CPU,
  VRM, RAM and NVMe temperatures, power, fans) and energy cost.

  ![The Grafana dashboard's pool row: workers up, tokens per second, prompt cache hit rate, gateway requests, slots and routing decisions](docs/img/grafana-pool.png)

- **Alerts** for heat, stalled fans, low disk and workers going down, pushed to your phone
  through a self-hosted [ntfy](https://ntfy.sh). On Windows, run LibreHardwareMonitor with its
  web server on and set `host_metrics` in `gateway.json`; the gateway relays those sensors
  at `/metrics/host` in a form Prometheus accepts.
- **Hardware metrics:** every host's GPU power, load, VRAM and temperatures (and board power
  on a Jetson) as the same OpenTelemetry-named `hw_*` series: translated by the gateway on
  Windows, written by `hwmetrics` for node_exporter on Linux. See
  [docs/HARDWARE-METRICS.md](docs/HARDWARE-METRICS.md), including the idle baselines.
- **Energy and solar (optional):** power per box (measured where the hardware reports it,
  estimated otherwise), cost at your electricity rate, and with an Enphase gateway, how much
  of the lab's energy your panels covered. Set the rates and `ENVOY_URL` in `.env`.
- **Agent tools over MCP** (`rdnamcp`, Streamable HTTP with a bearer token):

  | Tool | Backed by |
  |---|---|
  | `web_search`, `fetch_url` | SearXNG; fetches refuse LAN, tailnet and loopback addresses |
  | `search_docs`, `index_document`, `delete_document`, `list_collections` | an embedder → Qdrant → a reranker |
  | `remember`, `recall` | the same, in a shared `memory` collection |
  | `metrics_query`, `metrics_range`, `metrics_names`, `lab_dashboard` | read-only Prometheus, plus the dashboard's own queries |

  Index a folder from any machine:
  `rdnamcp index -url http://<box>:8090/mcp -collection docs <paths>`.

  `rdnamcp` exposes `mcp_server_tool_calls_total{tool,outcome}` and the histogram
  `mcp_server_operation_duration_seconds{tool}` at `/metrics`. Set
  `OTEL_EXPORTER_OTLP_ENDPOINT` (and the other standard `OTEL_*` variables) to also send
  OpenTelemetry traces to any OTLP/HTTP receiver: a span per MCP request following the
  [MCP semantic conventions](https://opentelemetry.io/docs/specs/semconv/gen-ai/mcp/),
  parented by the caller's `traceparent` (from `params._meta` or the HTTP header) so it nests
  under the agent's tool call, with child spans for embedding, reranking and Qdrant. Spans,
  metrics and logs hold tool names, ids, counts, timings and error classes, never tool
  arguments, results, queries, fetched pages or memories.

- **Docs from git, kept current:** `deploy/sff/docs-index/docs_index.py` pulls Markdown
  docs from git repos (a MkDocs site or a repo's README and `docs/`), splits each page at
  its headings and indexes every section through `index_document`, with the section's
  canonical URL and heading as metadata, so answers cite the page. Only changed pages are
  re-indexed (content hash); removed pages are deleted. `ligus.json` indexes the
  [Ligus and Langstroth](https://docs.langstroth.ai/) docs into a `ligus-docs` collection.
  Run it daily from cron:

  ```sh
  15 4 * * * cd $HOME/rdna-sff && python3 docs-index/docs_index.py --env-file .env docs-index/ligus.json >> $HOME/corpus/ligus-docs/index.log 2>&1
  python3 docs-index/docs_index.py --env-file .env docs-index/ligus.json --search "how do I admit a box"
  ```

The embedder and reranker are small llama.cpp servers. Run them next to the GPU worker:

```sh
NAME=embed MODEL=~/models/embeddinggemma-300M-Q8_0.gguf ALIAS=embeddinggemma-300m PORT=8083 HOST=<box-ip> \
  ARGS=--embedding ./workers/linux/install.sh aux
NAME=rerank MODEL=~/models/bge-reranker-v2-m3-Q8_0.gguf ALIAS=bge-reranker-v2-m3 PORT=8084 HOST=<box-ip> \
  ARGS=--reranking ./workers/linux/install.sh aux
```

or on a Jetson with `workers/jetson/setup.sh`, then set `EMBED_URL` and `RERANK_URL` in
`.env`. Grafana, ntfy, the model servers and the MCP endpoint listen only on `BIND_IP` (a
private address); Prometheus, node_exporter, Qdrant and SearXNG only on loopback.

How the pieces fit together: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Reproducing the benchmarks

```sh
cp bench/lab.env.example bench/lab.env; $EDITOR bench/lab.env   # your hosts and paths
bench/models.sh desktop gemma4-12b     # fetch and verify models per host
bench/lab.sh micro                     # kernels (stops workers)
bench/lab.sh capacity | serve | memory | compaction | route | models | quality | mac
bench/rag.sh up | corpus | retrieval-gpu | e2e | speed | web | contention   # agent tools
python3 bench/plot.py                  # docs/img/*.svg + bench/results/tables.md
PLOT_THEME=dark python3 bench/plot.py  # docs/img/dark/*.svg, used by the decks
npx @marp-team/marp-cli docs/deck/rdna2-benchmarks.md --pdf --allow-local-files
```

Raw results are in `bench/results/*.jsonl`; every table is in
[bench/results/tables.md](bench/results/tables.md).

## Future work

Ideas for **longer contexts without slowing everything else down**. None of these are
measured yet; each would get a benchmark before becoming a default.

| Idea | Why it could help |
|---|---|
| **Length-aware routing to mixed slot sizes** | Most requests are short. Run most slots at 32k and one long-context slot per card (a second llama-server instance, or `--kv-unified-per-slot` on newer builds), and have the gateway route by estimated prompt length, so only long requests pay long-context costs. `--kv-unified` measured 2.3× slower on older builds, so that needs re-testing. |
| **q4_0 KV for the long slots** | KV cache type cost no speed on ROCm, and q4_0 roughly halves the cache's VRAM compared with q8_0, so about twice the context fits. The needle and recall benchmarks would show whether quality holds. |
| **Count resident sessions per slot** | The routing benchmarks showed prefix affinity overloading a warm card. Routing by sessions held, not just requests in flight, keeps long conversations cached instead of evicted. |
| **Speculative decoding** | The build has n-gram modes that need no second model and suit agents that repeat code and file contents, plus draft-model modes. Either could raise decode speed, which is what drops as context grows. |
| **Favour sliding-window and hybrid-attention models** | gemma4 and gpt-oss keep most of their cache to a fixed window, which is why 4×32k fits under 10 GB. Their cache grows far more slowly than a fully dense model's. |
| **Move context between workers** | Instead of re-processing a long conversation when it moves to another card, copy its KV cache across. That allows draining, rebalancing, promoting a session to a bigger slot, and parking idle sessions on disk. [The plan](docs/CONTEXT-MIGRATION.md). |
| **Retrieve and compact rather than stretch the window** | Already measured: five retrieved passages matched handing over the right file at a fifth of the tokens, and compaction kept recall at 100% for the larger models. Often the best "long context" is a shorter one. |

## Caveats

This is one person's home lab, published in case it helps others with the same hardware.
It's tested on the machines listed in [docs/BENCHMARKS.md](docs/BENCHMARKS.md), the 6900 XT
box doubles as an everyday desktop (so runs vary), and nothing here is hardened for the
public internet: keep it on a private network. Issues and pull requests are welcome.

## License

MIT, see [LICENSE](LICENSE).
