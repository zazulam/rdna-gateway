# Router A/B: session-aware and length routing on both cards

Run 2026-10-22, 19:16–20:09 EDT. Raw data: `route-ab.jsonl` (one rdnabench summary per run).
Harness (uncommitted, in the `rdna-gateway-router` worktree):
`bench/future/route-ab.sh` (new `agents`/`lenmix` scenarios, `grid`, per-run seeds,
`srv_gemma`/`srv_stop`, and a fix to the gateway wait) and `bench/future/route-ab-summary.py`
for the tables.

## Setup

| | |
|---|---|
| gateway | `bin/rdnagw-exp` (worktree build) on this Mac at 127.0.0.1:8180, restarted for every run (empty session table and prefix index); production :8080 untouched |
| desktop | production worker as-is: gemma4:12b, 4×32k, q8_0, `--cache-reuse 256 --cache-ram 32768`, weight 1 |
| server | llama-worker (gpt-oss) stopped; temporary gemma4:12b (same GGUF, sha256 verified on both) on :8091 with `--cache-reuse 256 --cache-ram 32768`, q8_0, kv_unified false; **4×32k** for the session test, **1×64k** for the length test; weight 0.65 |
| client | `bin/rdnabench` on this Mac. 128-token replies with ignore_eos, temperature 0.7. Every (arm, rep) gets its own seed, so no run reuses another run's cached prompts. The desktop can't be flushed (32 GB host cache), and a shared seed would have handed the second arm the first arm's cache |
| order | arms interleaved within each rep and rotated between reps |
| production traffic | the production gateway's desktop request counter stayed at 911 from 19:40 to 20:22, so nothing went through :8080 during the length runs. It wasn't snapshotted before the session test. |

## 1. Session test: least-loaded vs session-aware (both cards 4×32k)

The workload is 8 agents × 6 turns, each with its **own** 24 KB system prompt (`-unique-system`,
~5.7k tokens) plus 2 KB tool results per turn. Prompts run 6–8.5k tokens, 48 requests per run.

| rep | arm | wall s | agg tok/s | follow-up TTFT p50 / p95 (ms) | first-turn p50 (ms) | prompt cache hit | requests desktop / server | route reasons |
|---|---|---:|---:|---|---:|---:|---|---|
| 1 | least-loaded | 113.7 | 54.0 | 3,708 / 10,893 | 20,000 | 75.9% | 28 / 20 | least-loaded 48 |
| 1 | session-aware | 97.0 | **63.4** | **2,661 / 3,509** | 22,885 | **80.5%** | 24 / 24 | session 40, session-new 8 |
| 2 | session-aware | 110.1 | 55.8 | 3,355 / 9,159 | 26,017 | **80.5%** | 24 / 24 | session 39, session-new 8, retry 1 |
| 2 | least-loaded | 99.3 | **61.9** | **3,208** / 8,934 | 24,741 | 78.2% | 31 / 17 | least-loaded 48 |
| 3 | least-loaded | 103.2 | 59.5 | 4,927 / 9,223 | 23,228 | 78.1% | 29 / 19 | least-loaded 48 |
| 3 | session-aware | 95.9 | **64.1** | **2,612 / 2,933** | 23,304 | **80.5%** | 24 / 24 | session 40, session-new 8 |
| **mean** | least-loaded | 105.4 | 58.5 | 3,948 / 9,684 | 22,656 | 77.4% | | |
| **mean** | session-aware | 101.0 | **61.1** (+4%) | **2,876 / 5,201** (−27% / −46%) | 24,069 | **80.5%** | | |

"Prompt cache hit" is rdnabench's cached ÷ prompt tokens over all turns, from the workers'
own usage. 80.5% is this workload's ceiling. The first turns (8 × ~5.7k) and each turn's
new tool text plus reply can't be cached, and session-aware reached exactly that in all 3
reps. In other words, no conversation was ever re-processed because it moved. Least-loaded
lost 2.3–4.6 points to turns that landed on the other card and re-prefilled the whole ~7k-token
conversation. Those are the long tail of its follow-up TTFT (p95 8.9–10.9 s).

**Verdict: session-aware beats least-loaded on cache reuse and tail latency, but not every
rep.** It won reps 1 and 3 on everything: +17% and +8% tok/s, follow-up p50 1.0 and 2.3 s
lower, p95 7.4 and 6.3 s lower. It lost rep 2 on everything (55.8 vs 61.9 tok/s, p50 3.36 vs
3.21 s, p95 9.2 vs 8.9 s). In rep 2 it ran first and saw the one connection retry (`server
closed idle connection`, retried on the same worker) and its worst first-turn p50 (26 s), so
something outside the routing was slow in that window. Even then its cache hit stayed at the
80.5% ceiling. On the arm-level means: +4% aggregate tok/s, follow-up TTFT p50 −27% and p95 −46%.
With 3 reps the throughput gain is within run-to-run noise (±5–10%); the cache and p95 gains aren't. Session-aware split sessions 4/4. 8 agents
exactly fill 8 slots, so weight 0.65 can't tilt placement, and that worked. Least-loaded
put 59–65% of requests on the desktop.

## 2. Length test: mixed traffic, server 1×64k (long card) + desktop 4×32k

The workload is 6 short agents (8 KB system prompt, ~2.8k-token prompts) plus 2 long agents
sharing a 170 KB system prompt (**41.6–41.7k tokens** on gemma; the gateway's 3 bytes/token
estimate puts it at ~57k, under 64k and over 32k). 5 turns each, so 40 requests per run.

| arm | n | ok / failed | long-agent turns ok | wall s | agg tok/s | short TTFT p50 (ms) | short follow-up p50 / p95 (ms) | short cache hit | long first+follow-up TTFT p50 (ms) | long follow-up p50 (ms) | long cache hit |
|---|---:|---|---:|---:|---:|---:|---|---:|---:|---:|---:|
| least-loaded | 3 | 30 / **2** | **0 of 10** | 44.4 | 86.5 | 2,885 (all turns) | 2,623 / 3,874 | 73.0% | – | – | – |
| least-loaded+length | 3 | 40 / 0 | **10 of 10** | 155.1 | 33.0 | 8,236 | 7,429 / 13,336 | 54.1% | 11,242 | 9,986 | 87.9% |
| session-aware+length | 3 | 40 / 0 | **10 of 10** | 154.8 | 33.1 | 8,268 | 7,575 / 13,398 | 54.1% | 11,231 | 10,007 | 87.9% |

(Means of 3 reps. Every rep is in `route-ab.jsonl` and in `route-ab-summary.py lenmix`; the
reps agree to within 1–2%. For least-loaded, "short" is every turn, since no long turn ran.
rdnabench doesn't report a short-agents-only tok/s; aggregate tok/s counts the long agents'
output too.)

- **Without length routing, every long agent fails at once.** In all 3 reps both long first
  turns were sent least-loaded to the desktop's 32k slots and rejected:
  `400 … request (41641 tokens) exceeds the available context size (32768 tokens)`. rdnabench
  then drops that agent, so long success is **0%** (0 of 10 long turns; 2 hard failures per
  run). The short agents then had both cards to themselves, which is why this arm *looks*
  fastest (2.6 s follow-ups, 86 tok/s, 44 s wall). It did a third less work.
- **With length routing, all long requests succeed (10/10 per run, 100%)** and all of them ran
  on the 64k server (`long_workers` = server 10). The filter estimated 57k tokens, dropped the
  32k desktop, and kept the 64k card. The routes show it working: `length` 14 per run for short
  requests steered to the desktop (smallest slot with a free one), and long requests on the server.
- **The short agents paid for it:** follow-up TTFT p50 2.6 → 7.4 s, p95 3.9 → 13.3 s, and
  their cache hit 73 → 54%. They weren't stuck behind the long prefill. Only 1 short request
  per run reached the server, and short first turns got no worse. The cause is capacity. The
  server's only slot is busy with long work for the whole run (~80 s first prefill, then
  ~10 s per long turn as the two long agents alternate on one slot), so 6 short agents share
  the desktop's 4 slots. They queue and evict each other's prefixes (54% cache). With
  length routing **off**, the server's slot was free for short traffic only because the long
  agents had already failed.
- **session-aware+length = least-loaded+length**, to within 1% on every metric. With 8 sessions
  and 5 slots, session-aware falls back to `session-full` (least-loaded) for most requests
  (33–34 of 40 per run). Its session stickiness has nothing to work with when there are more
  conversations than slots.
- The long agents themselves did well: 87.9% of their prompt tokens came from cache, follow-up
  TTFT about 10 s, and their first turn shared the 41.6k system prompt between the two agents.

**Verdict:** length routing does what it's for. It turns a 100% failure rate for >32k prompts
into 100% success, with no change to the router's choice for short requests beyond steering
them to small slots. It does **not** keep long prompts from hurting short agents on this pool,
because a 1×64k card serving two long agents is a slot taken away from short traffic. Short
follow-up TTFT roughly tripled (2.6 → 7.4 s) against an arm where the long requests simply died.
What would help: a long card with a second slot (unified KV + `--kv-unified-per-slot`, which
the server findings measured as ~2× slower per request), or letting short requests use the
long card while it's idle between long turns (it isn't idle much here). Session-aware adds
nothing once sessions outnumber slots.

## Surprises

- **Gateway race: `worker_up` turns 1 before `slot_ctx` is learned.** The first length batch
  (5 runs, flagged `invalid: slot_ctx-race` in the JSONL) failed every long request in every
  arm. route-ab.sh started rdnabench as soon as both workers were up, while
  `rdnagw_worker_slot_ctx` still read 0. With unknown slot sizes the length filter is a
  documented no-op, so the long first turns went least-loaded to the desktop. Reproduced
  directly: starting the bench at "both up" failed both long agents, and starting 6 s later
  succeeded. A unit probe of `PickQuery` with the same state picked the server. **Fix applied in
  the harness** (wait for both `slot_ctx` > 0). The gateway itself should probably not report a
  worker up, or should hold length-routed requests, until `/props` has been read. Production
  would hit this after every gateway restart. The least-loaded runs from that batch are
  unaffected and kept as `batch: pre-fix`.
- **Session-aware's placement held 4/4 even with weight 0.65.** That's correct under its "never
  past a worker's slots while another has room" rule. With fewer sessions than slots, the weight
  would tilt it.
- **One `retry`** (session-aware rep 2): the server closed an idle keep-alive connection, and the
  gateway retried the same worker. Harmless.

## Not measured

- Short-agent-only tok/s (rdnabench doesn't split output tokens by agent class).
- Worker-side `/metrics` cache counters. The hit rates above come from the per-request usage
  (`cached_tokens`/`cache_n`) that rdnabench sums.
- Whether production agents used the desktop's :8081 directly during the session test (the
  production gateway's counter wasn't snapshotted before it).

## Workers restored

- **Server** (20:10): unit file byte-identical to the backup (`cmp`, sha256 `815cb75c…30d7`).
  `/health` ok on loopback and at http://100.111.47.44:8081. A `gpt-oss:20b` chat returned
  "Hi! 🌟". llama-worker active, hive-serve active, ExecStart unchanged. Server downtime was
  19:14–20:10.
- **Desktop:** the production worker was down only for the cross-card test (about 6 min, 18:29–18:35),
  and was running as-is for the A/B. At 20:12: `/health` ok, a `gemma4:12b` chat with
  max_tokens 1500 returned "Hello, my friend." (finish `stop`), and gateway :8080 `/v1/models` lists
  gemma4:12b. The live command line is unchanged (`-c 131072 --parallel 4 … --cache-ram 32768`), and
  worker.json sha256 `5EEA4211…433D` is the same as before.
