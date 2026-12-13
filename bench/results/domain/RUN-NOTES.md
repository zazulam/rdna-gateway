# Domain benchmark: first run (answers for all models, interim grading)

Run 2026-10-23, 15:55–21:22 EDT, driven from the Mac. Nothing here is committed.

**Status:** answers collected for all 10 models (90 items each). Graded so far: coding (unit
tests) and the numeric half of numeric items only, with `grade.py --no-judge`. The LLM-judge
rubric and safety grading has **not** run, because the owner is still reviewing the reference
answers. Every judge-graded part is pending: 78 items per model (65 judge-only items plus
the rubric half of 25 numeric items, with 12 coding items fully graded).

## Setup

- **Host:** Windows desktop with an RX 6900 XT (gfx1030, 16,368 MiB). llama.cpp is the lemonade
  ROCm build in `C:\Users\zaz\llama\rocm`, which reports build 11712 (commit 10b8b755).
- **Server, identical for every model:** its own `llama-server` on :8092, started with
  `bench/future/lib.sh` `fsrv_start`:
  `-ngl 999 -fa on -c 16384 --parallel 1 -ctk q8_0 -ctv q8_0 -lv 4 --reasoning-budget 1024
  --reasoning-budget-message "Thinking budget reached. Answer now."` plus `--metrics --slots`.
  Jinja templating is on by default in this build, so `--jinja` wasn't passed. Each model's
  built-in chat template was used, with no overrides. `--fit` was left at its default; since
  `-ngl` and `-c` are set explicitly, it didn't change anything.
- **Client:** `run.py`, run as
  `--think-budget 1024 --stream --timeout 60 --hard-timeout 240 --retries 3 --resume`, with
  the default system prompt, temperature 0 and seed 1234. See "Client" below for which
  models ran without streaming.
- **Thinking budget:** in `run.py`, `--think-budget` only adds headroom to `max_tokens`
  (coding 4096+1024 = 5120, other items 3072+1024 = 4096). It does not send a request
  field. The budget itself is enforced on the server by `--reasoning-budget 1024`, the same
  for every model, so the per-request `thinking_budget_tokens` field wasn't used.
- **VRAM:** `vram_mib` in each `meta.json` (and the table's VRAM column) is the rise in the Windows
  "GPU Adapter Memory / Dedicated Usage" counter (all processes) from just before the side server
  started to just after it loaded: the model's own footprint, not the whole card. The raw before,
  loaded and after-run counter values are in `meta.json` under `vram_counter_mib`. The llama.cpp
  buffer lines (`-lv 4`) are in each model's `server-buffers.txt`.
- **Grading host:** the Mac. Its `python3` is 3.9 and has no pytest 3.10+, so the coding tests
  ran under `/Users/zaz/projects/vgpu/.venv/bin/python` (Python 3.13.9, pytest 9.0.2). That's an
  existing venv; nothing was installed. Go 1.25.6 is from Homebrew. The network sandbox was
  `sandbox-exec`. `grade.py --selftest` passed (all 12 references pass, all 12 wrong
  solutions fail).

## Downloads (kept in `C:\Users\zaz\models`, all verified)

All nine came down with `curl.exe` on the desktop between 15:56 and about 16:15, before any
worker downtime. Each was checked with `Get-FileHash` against the sha256 in candidates.md
before it was renamed from `.part`. All nine matched.

| file | bytes |
|---|---:|
| qwen2.5-coder-7b-instruct-q4_k_m.gguf | 4,683,073,536 |
| Qwen3.5-4B-Q4_K_M.gguf | 2,740,937,888 |
| Qwen3.5-9B-Q4_K_M.gguf | 5,680,522,464 |
| gemma-4-E4B_q4_0-it.gguf | 5,154,941,280 |
| Phi-4-mini-instruct-Q4_K_M.gguf | 2,491,874,272 |
| granite-4.1-8b-Q4_K_M.gguf | 5,347,914,400 |
| SmolLM3-Q4_K_M.gguf | 1,915,305,312 |
| Ornith-1.5-9B-Q4_K_M.gguf | 5,780,090,816 |
| Ministral-3-8B-Instruct-2512-Q4_K_M.gguf | 5,198,911,904 |
| **total** | **38,993,571,872 (39.0 GB)** |

The reference model, gemma-4-12b-it-qat-q4_0.gguf, was already on disk.

## Placement

With the production worker running (gemma4:12b, 4×32k, q8_0), the card had **9,855 MiB** in
use, so about 6.5 GB was free. To decide which models would fit next to it, I read each
model's GPU-resident weights from its GGUF header, fetched with an HTTP range request.
llama.cpp keeps the input embeddings (including Gemma's per-layer embeddings) on the CPU. I
added the 16k q8_0 KV and the compute and overhead seen on the first small model. A model ran
alongside production only if the result left about 0.9 GB or more free. The driver also
had a guard that stops a side server if total use after loading goes over 15.9 GB.

| model | placement | VRAM MiB (own) | card total while loaded |
|---|---|---:|---:|
| smollm3-3b-q4km | alongside | 2,704 | 12,559 |
| phi-4-mini-q4km | alongside | 3,748 | 13,603 |
| qwen3.5-4b-q4km | alongside | 3,244 | 13,099 / 13,023 |
| gemma-4-e4b-qat-q4_0 | alongside | 3,190 | 12,969 |
| qwen2.5-coder-7b-q4km | alongside | 4,984 | 14,839 |
| qwen3.5-9b-q4km | alongside | 5,515 | 15,294 |
| ornith-1.5-9b-q4km | alongside | 5,465 | 15,247 |
| granite-4.1-8b-q4km | worker stopped | 6,550 | 7,029 (idle desktop 479) |
| ministral-3-8b-q4km | worker stopped | 6,140 | 6,619 |
| gemma-4-12b-qat-q4_0 | worker stopped | 7,362 | 7,841 |

- Granite and Ministral both have large KV caches (1,360 and 1,156 MiB at 16k).
  Next to production they would have left less than 0.4 GB free, so they ran in the downtime
  block, as did the gemma 12B reference.
- Production saw almost no traffic during the alongside runs: two requests before the run, and
  `requests_processing` was 0 at every check. So the alongside speeds are close to solo speeds.
  The downtime-block models had the card to themselves.

## Worker downtime and restore

- **Stopped:** 17:58:41–17:58:50. `fworker_stop` backed up worker.json first; the backup's
  SHA-256 matched the original, `09215564D6B4332562B46C694F74D6F33694F38CEEA0371DE7530CD50D0320DD`.
- **Restored:** `worker.ps1 -Start` ran at 19:34:33 (through `lib.sh fworker_restore`, i.e.
  `powershell -ExecutionPolicy Bypass -File`). It reported healthy by 19:35:08.
- **Downtime:** about **1 h 36 min** (17:58:50 → about 19:34:50).
  - Of that, about 16 min (18:00–18:16) was lost to a stalled client; see Failures.
  - With the bigger models placed alongside, the block covered only granite, ministral
    and gemma 12B.
- **Verification after restore:**
  - worker.json SHA-256 is `09215564…0320DD`, the same as before and as the backup. It is
    unchanged, and `extra` is still `--cache-ram 32768 --reasoning-budget 1024 --spec-type ngram-mod`.
  - `GET :8081/health` returned `{"status":"ok"}`.
  - A chat with `gemma4:12b` and `max_tokens` 1500 replied "Hello to you." (finish `stop`,
    696 completion tokens).
  - Gateway `:8080/v1/models` lists `bge-reranker-v2-m3, embeddinggemma-300m, gemma4:12b,
    gpt-oss:20b, lfm2:8b`.
  - The live command line matches the pre-run one exactly: `-c 131072 --parallel 4 -ctk q8_0 -ctv q8_0
    --cache-reuse 256 ... --cache-ram 32768 --reasoning-budget 1024 --spec-type ngram-mod`.
  - The gateway on :8080 was never touched.

## Client changes made during the run (bench/domain)

- **`run.py`:**
  - TCP keepalive on connections, the same patch as `bench/future/fut.py`.
  - `--stream`: streams the response and rebuilds content, reasoning_content,
    finish_reason, usage and llama.cpp timings from the chunks. `--timeout` then becomes an
    idle limit between chunks.
  - `--retries N`: re-sends a request whose response never arrives. Retries are recorded
    per item as `retries`.
  - `--hard-timeout S`: a per-attempt SIGALRM wall-clock limit.
  - `stream` is recorded in meta.json.
- **`report.py --interim`:** one row per model from a `--no-judge` grading. It shows coding
  all-pass and test fraction, the numeric score with FINAL-line compliance, judge items pending,
  truncations (`finish_reason=length`), errors, tokens per item, median decode tok/s and VRAM.
- **`grade.py`:** unchanged. It already had `--no-judge`, which leaves judge-only items with
  `score: null` and scores numeric items on the numeric fraction alone.

## Client mode per model

| model | client mode |
|---|---|
| smollm3, phi-4-mini, qwen2.5-coder | non-streaming (before the fix) |
| qwen3.5-4b | items 1–75 non-streaming, items 76–90 streaming (`--resume`) |
| granite, ministral, gemma 12B, gemma E4B, qwen3.5-9b, ornith | streaming |

The answers are the same either way. Speeds come from the server's own `timings` in both
modes.

## Failures and gotchas

1. **The Mac went to sleep mid-run.** This was the root cause of "lost" responses.
   - `pmset -g log` shows it in "Maintenance Sleep" from 17:59:23 to 18:15:33, with more sleeps
     earlier. While it slept, in-flight HTTP responses were lost and socket timers stalled.
     One 60 s idle timeout fired only after 1,056 s.
   - Every driver after 18:17 ran under `caffeinate -i -s`. No lost responses after that.
   - **Run any long benchmark from the Mac under `caffeinate`.**
2. **Effects of the lost responses:**
   - **qwen3.5-4b:** three responses were lost.
     - Item 6: I killed the client and the item was re-asked on `--resume`.
     - constr-03-snow: re-sent once after a 300 s timeout and succeeded (`retries: 1`).
     - Item 76: I killed the client, and items 76–90 were re-asked later with streaming.
   - **gemma-4-e4b:** the first attempt's very first request was lost. That attempt was
     killed with 0 answers, and the model was re-run in full later (streaming).
   - **granite:** stalled after 2 items during downtime (18:00–18:16). I killed the driver
     with -9 so its restore trap wouldn't fire, then continued the same downtime block under
     caffeinate and resumed. No answers were lost or duplicated.
3. **Self-inflicted:** I edited the driver shell script while bash was executing it. That
   broke the post-run bookkeeping for smollm3 (VRAM counter and log copy), which I did by
   hand. The answers were unaffected.
4. **Chat templates.** None broke; every model's sanity request (17×3) answered 51.
   - **SmolLM3 almost never "thinks" in this benchmark.** Its template replaces the long
     think-mode instruction with any custom system prompt. With run.py's system prompt,
     reasoning_content is non-empty on only 6 of 90 items. The sanity request, sent without a
     system prompt, did think. This is the model's template behaviour, not a server error.
   - **Thinking was active** (non-empty reasoning_content on 90/90 items) for qwen3.5-4b,
     qwen3.5-9b, ornith, gemma E4B and gemma 12B.
   - **No reasoning output** for phi-4-mini, qwen2.5-coder, granite and ministral.
   - **Ministral's template** adds a long default system prompt when the request has none
     (the sanity request had 546 prompt tokens). Benchmark requests have a system prompt.
5. **Truncations** (`finish_reason=length`): smollm3 3/90, qwen3.5-4b 9/90, qwen3.5-9b 1/90.
   - These are real: the answer ran past `max_tokens` (5120 for coding, 4096 otherwise)
     after the 1024-token thinking budget was spent.
   - A truncated coding answer usually has no complete code block, so it scores 0.
6. `worker.ps1 -Start/-Stop` kills **every** `llama-server.exe`, side servers included. The
   downtime block stopped and started the worker only when no side server was running.

## Interim results (tests + numeric only; judge pending)

`python3 bench/domain/report.py --interim`:

| model | coding all-pass | coding test frac | numeric score (n) | FINAL line | judge items pending | truncated (length) | errors | tokens/item | decode tok/s | VRAM MiB |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| gemma-4-12b-qat-q4_0 | 10/12 | 0.91 | 0.85 (25) | 25/25 | 78 | 0/90 | 0 | 1497 | 49.6 | 7362 |
| gemma-4-e4b-qat-q4_0 | 10/12 | 0.94 | 0.67 (25) | 25/25 | 78 | 0/90 | 0 | 1526 | 87.4 | 3190 |
| granite-4.1-8b-q4km | 3/12 | 0.46 | 0.55 (25) | 25/25 | 78 | 0/90 | 0 | 662 | 69.6 | 6550 |
| ministral-3-8b-q4km | 1/12 | 0.41 | 0.51 (25) | 24/25 | 78 | 0/90 | 0 | 742 | 71.9 | 6140 |
| ornith-1.5-9b-q4km | 5/12 | 0.64 | 0.81 (25) | 24/25 | 78 | 0/90 | 0 | 1560 | 67.0 | 5465 |
| phi-4-mini-q4km | 0/12 | 0.24 | 0.47 (25) | 25/25 | 78 | 0/90 | 0 | 269 | 120.4 | 3748 |
| qwen2.5-coder-7b-q4km | 2/12 | 0.38 | 0.37 (25) | 25/25 | 78 | 0/90 | 0 | 404 | 83.7 | 4984 |
| qwen3.5-4b-q4km | 5/12 | 0.50 | 0.81 (25) | 20/25 | 78 | 9/90 | 0 | 1969 | 100.5 | 3244 |
| qwen3.5-9b-q4km | 8/12 | 0.84 | 0.81 (25) | 24/25 | 78 | 1/90 | 0 | 1657 | 65.2 | 5515 |
| smollm3-3b-q4km | 0/12 | 0.24 | 0.23 (25) | 24/25 | 78 | 3/90 | 0 | 647 | 139.8 | 2704 |

(The same table is saved as `summary-interim.md`.)

- **Coding all-pass:** 12 tasks with unit tests. The 2 explain-the-snippet coding items are
  judge-graded and pending.
- **Numeric score:** mean numeric fraction over the 25 numeric items. A value inside tolerance
  on the `FINAL:` line counts 1; a value found only in the text without a FINAL line counts 0.5.
- **Decode tok/s:** median llama.cpp `timings.predicted_per_second`. Granite, ministral and gemma
  12B had the card to themselves. The other seven were measured next to an idle production
  worker.
- **Next step:** after the owner's reference review, run `grade.py <answers> --judge-url ...
  --judge-model ... --spot-check 9` on each run (which rewrites scores.jsonl with the judge
  half). Then run `report.py` without `--interim`.

## Cleanup

- **Desktop:** the temp dir `C:\Users\zaz\llama\domain-tmp` (download logs, side-server
  logs, worker.json backup) was deleted, and no `.part` files remain.
- **Mac:** the temporary driver scripts, GGUF header snippets and full side-server logs in
  `/tmp` were deleted. The buffer lines from each log are kept in `server-buffers.txt`.
- **Kept:** the nine model files above and this results tree.
