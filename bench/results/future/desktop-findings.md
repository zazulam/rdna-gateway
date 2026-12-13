# Future-work experiments: RX 6900 XT desktop

Run 2026-10-22, 15:15–18:20 EDT. Nothing here is committed.

## Setup

- **Box:** RX 6900 XT (gfx1030, 16 GB) with a Ryzen 9 5950X and 64 GB RAM, on Windows 11. It's also an everyday desktop, so other processes were running; idle VRAM use by other processes was about 390 MiB.
- **Build:** `llama-server --version` reports **`version: 0.7.0-dev (build 11712, commit 10b8b755)`**. This is the lemonade gfx103X ROCm build in `C:\Users\zaz\llama\rocm`. The docs call this build "b11719 / lemonade b1348"; the binary itself reports 11712.
- **Models:** gemma-4-12b-it-qat-q4_0.gguf (dense; 48 layers, 8 of them full attention; SWA window 1024; trained context **262144**), and gpt-oss-20b-MXFP4.gguf (MoE; 12 full-attention + 12 SWA layers, window 128; trained context **131072**).
- **Server setup:** each experiment ran its own `llama-server` on :8091 with the worker stopped, using flash attention, `-ngl 999`, `--cache-reuse 256` and one slot unless noted.
- **Drivers:** `bench/future/` (see [Scripts](#scripts)). Speed comes from llama-server's own `timings` with fresh prompts (`cache_prompt:false`). Needle tests used `bin/rdnabench -needle` (cache off, temperature 0, `-probe-tokens` 160 for gemma and 1024 for gpt-oss).
- **Data:** `desktop-kv.jsonl`, `desktop-spec.jsonl` and `desktop-slots.jsonl` in this folder.

## A. KV cache type at long context

### Fit and memory (from the `-lv 4` startup log: `llama_kv_cache ... KV buffer size`; one slot)

| model | ctx | KV f16 | KV q8_0 | KV q4_0 | compute buf (q8/q4) | fits? |
|---|---:|---:|---:|---:|---:|---|
| gemma4 12B | 32k | 992 MiB | 527 | 279 | 161 | all |
| gemma4 12B | 64k | 1504 | 799 | 423 | 257 | all |
| gemma4 12B | 128k | 2528 | 1343 | 711 | 449 | all |
| gemma4 12B | 256k (= trained) | 4576 | 2431 | 1287 | 833 | all |
| gpt-oss 20B | 32k | 786 | 418 | 221 | 135 | all |
| gpt-oss 20B | 64k | 1554 | 826 | 437 | 231 | all |
| gpt-oss 20B | 128k (= trained) | 3090 | 1642 | 869 | 423 | all |

- **Nothing was skipped for VRAM.** With one slot, even f16 at the trained maximum fits: about 12.3 GB in use for gemma at 256k and 15.0 GB for gpt-oss at 128k (whole-GPU counter, all processes).
- **gpt-oss stops at 128k** because that is its trained context. Gemma4's trained context is 256k, not 128k.
- **q4_0 is 0.53× q8_0 KV everywhere.** Full-attention cells are 8.7 KB/token at q8_0 for gemma and 13.1 KB/token for gpt-oss. The SWA part is fixed: 255 / 9.6 MiB at q8_0.
- Gemma's 256k slot at **q4_0 (1287 MiB) is smaller than its 128k slot at q8_0 (1343 MiB)**. That is the "double the context" trade, measured.
- The compute buffer grows with context and doesn't depend on KV type, so at 256k it is bigger than the q4_0 KV.

### Speed (fresh prompt, then 128 forced decode tokens; ctx 131072, one slot)

| model | KV | prefill 32k (tok/s) | decode @32k | prefill 120k | decode @120k |
|---|---|---:|---:|---:|---:|
| gemma4 | f16 | 1009 | 43.9 | – | – |
| gemma4 | q8_0 | 1005 | 43.4 | 593 | 27.3 |
| gemma4 | q4_0 | 1007 | 44.2 | 591 | 28.3 |
| gpt-oss | f16 | 1792 | 96.3 | – | – |
| gpt-oss | q8_0 | 1761 | 87.2 | 816 | 49.6 |
| gpt-oss | q4_0 | 1780 | 90.1 | 818 | 54.1 |

- 32k figures are the mean of 2 reps, with a spread under 5%. 120k is one rep. Prefill is averaged over the whole prompt (the server's `prompt_per_second`), so it falls as the prompt grows.
- **q4_0 costs no speed.** Prefill is identical. Decode deep in context is 4% faster for gemma and 9% faster for gpt-oss at 120k, because there are fewer bytes to read.
- **Surprise: gpt-oss decodes about 10% faster at f16 than at q8_0** at 32k (96 vs 87 tok/s). Dequantising the KV isn't free for this model. Gemma shows no difference.
- **Long context is expensive regardless of KV type.** A cold 120k-token prompt takes 203 s on gemma and 148 s on gpt-oss.

### Needle in a haystack (cache off; depths 0/25/50/75/100 at ~60k, and 0/50/100 at ~120k)

| model | KV | ~60k (62k / 54k tokens) | ~120k (125k / 109k tokens) |
|---|---|---|---|
| gemma4 | q8_0 | 5/5 | 3/3 |
| gemma4 | q4_0 | 5/5 | 3/3 |
| gpt-oss | q8_0 | 5/5 | 3/3 |
| gpt-oss | q4_0 | 5/5 | 3/3 |

- rdnabench's filler assumes 4 bytes per token, so gpt-oss's tokenizer gives smaller prompts than the nominal size.
- **Trimmed from the plan:** 120k used 3 depths instead of 5, and 30k was dropped. Each 120k probe costs about 3.5 min on gemma, so the full plan would not have fit the time budget.
- **Not run:** a gemma needle or speed test at 256k, for the same reason (about 7–8 min per probe). Only its fit was measured.
- **Not run:** gpt-oss f16 needle. It was stopped to save time; f16 has only the 32k speed baseline.

**Verdict A: helps.** q4_0 halves KV memory (0.53×) at the same speed (slightly faster decode at depth), with 8/8 needle recall per model up to 109–125k tokens.

Caveats:
- A needle test is a coarse quality check, and it was 8 probes per config. Subtler degradation (multi-fact reasoning, code) isn't ruled out.
- On these two SWA models the KV is already small (1.3–1.6 GB at 128k at q8_0), so q4_0 saves 0.6–0.8 GB per 128k slot. That matters for more or longer slots, not for whether one long slot fits.
- For gemma the slow part of a long context is prefill, not memory.

## B. Speculative decoding without a draft model

**Modes in this build:** `--spec-type none, draft-simple, draft-eagle3, draft-mtp, draft-dflash, draft-dspark, ngram-simple, ngram-map-k, ngram-map-k4v, ngram-mod, ngram-cache`. The draft stats come back in `timings.draft_n` / `timings.draft_n_accepted`.

**Changed flags:** `--draft-max`/`--draft-min` and `--spec-ngram-size-n/m` have been removed. Use `--spec-draft-n-max` and the per-mode `--spec-ngram-{simple,map-k,map-k4v}-size-n/m` and `--spec-ngram-mod-n-{min,max,match}` instead. Defaults were used here: ngram-mod match 24, draft 48–64; ngram-simple and map-k n=12, m=48.

**Not run:**
- `ngram-cache` (it needs lookup-cache files) and `ngram-map-k4v`.
- A draft-model setup: no small same-family GGUF is on disk.

**Tasks** (`bench/future/spec.py`; greedy, temperature 0, seed 42, one slot × 32k, q8_0):
- **edit:** return all of `internal/gateway/router.go` (8.6 KB) with `ewmaAlpha` changed from 0.2 to 0.3.
- **control:** a ~400-word prose explanation of the same file, with no code.
- Other repo files are prepended as prior turns to pad the prompt to ~4k or ~16k tokens.
- gpt-oss used `reasoning_effort: low`.
- One rep per cell. Prefill was unchanged by every mode, within 1%.

| model | task | size | none | ngram-mod | ngram-simple | ngram-map-k |
|---|---|---:|---:|---:|---:|---:|
| gpt-oss | edit (2403–2418 tok out) | 4k | 106.7 tok/s | **521.9** (98% acc) | 488.0 (96%) | 488.3 (96%) |
| gpt-oss | edit | 16k | 97.2 | **510.3** (99%) | 424.2 (96%) | 96.4 (96 drafts, 8%) |
| gpt-oss | control | 4k | 107.6 | 107.6 (no drafts) | 106.7 | 107.2 |
| gpt-oss | control | 16k | 97.7 | 97.2 (9%) | 95.9 (0%) | 96.4 (0%) |
| gemma4 | edit (3084–3479 tok out) | 4k | 48.5 | 298.3 (95%) | 317.1 (91%) | **328.2** (97%) |
| gemma4 | edit | 16k | 45.8 | **373.1** (95%) | 306.5 (96%) | 45.6 (98 drafts, 4%) |
| gemma4 | control | 4k | 48.6 | 48.6 | 48.7 (6%) | 48.6 (6%) |
| gemma4 | control | 16k | 45.9 | 58.2* (58%) | 57.4* (71%) | 57.3* (71%) |

Decode tok/s, with draft acceptance in parentheses.

**Output identity:**
- Every **edit** run produced byte-identical output, including reasoning, to the `none` run of the same model and size, and every one made the edit correctly.
- Any **control** run where drafts were actually tried (`draft_n` > 0) produced a different greedy output.
- Control runs with no drafts reproduced the `none` output exactly. That shows `none` is deterministic, and that batched verification changes floating-point results, so greedy output isn't guaranteed identical.
- \*Gemma's 16k control runs that used speculation wrote a different, shorter answer (1821–1959 vs 2413 tokens), so those tok/s aren't directly comparable.

**Verdict B: helps a lot for repeat-the-input work, and is neutral elsewhere.**
- **ngram-mod** is the one to use. It gave **4.9–5.3× decode** on gpt-oss and **6.2–8.1×** on gemma for "return the file with one change". It held up at 16k, and it doesn't slow down output that has nothing to copy: the control was ±1%.
- **ngram-map-k collapsed at 16k** on both models (only about 100 drafts in 2.4–3.5k tokens). Hypothesis, not verified: the padded context repeats the same 12-grams across files, which defeats its key lookup. It was the best mode at 4k for gemma, so it's fragile.
- **ngram-simple** is a reasonable second choice.
- **Not tested:** behaviour with 4 parallel slots under load, and whether the greedy-output drift matters for quality.

## C. Slot save / restore (CONTEXT-MIGRATION phase 0, desktop half)

**Server:** q8_0 KV, `--cache-ram 0` (so the host prompt cache can't hide a cold start), `--slot-save-path` set to a temp dir, and every request pinned with `id_slot: 0`.

**Prompt:** repo source and docs to ~N tokens plus a question (turn 1, 64-token reply), then one more user turn (turn 2).

**Timings:** "TTFT" is the server's `prompt_ms` for turn 2. "Processed" is `timings.prompt_n` and "cached" is `cache_n`. Save and restore times are the server's `save_ms` / `restore_ms`.

| model | slots | tokens | file size | save | restore | warm TTFT (processed / cached) | restored TTFT (processed / cached) | cold TTFT | restored = warm? |
|---|---:|---:|---:|---:|---:|---|---|---:|---|
| gemma4 | 1 | 4,118 | 574.6 MB | 367 ms | 414 ms | 236 ms (30 / 4055) | 273 ms (35 / 4050) | 3374 ms | yes (cold too) |
| gemma4 | 1 | 16,002 | 678.2 MB | 521 ms | 502 ms | 252 ms (30 / 15939) | 299 ms (35 / 15934) | 14123 ms | yes (cold too) |
| gemma4 | 4 | 16,002 | 678.2 MB | 514 ms | 501 ms | 256 ms | 301 ms | 14090 ms | yes (cold too) |
| gemma4 | 1 | 32k | – | – | – | – | – | – | **not measured** (see below) |
| gpt-oss | 1 | 4,195 | 60.9 MB | 62 ms | 47 ms | 114 ms (45 / 4156) | 121 ms (51 / 4150) | 1681 ms | yes (cold too) |
| gpt-oss | 1 | 16,116 | 216.8 MB | 209 ms | 151 ms | 127 ms (45 / 16078) | 133 ms (51 / 16072) | 7432 ms | yes; **cold differs** |
| gpt-oss | 1 | 32,067 | 425.3 MB | 430 ms | 294 ms | 143 ms (45 / 32014) | 151 ms (51 / 32008) | 18405 ms | **no**; restored = cold |

**Findings:**
- **Restore works and is fast.** Restoring into an erased slot brings the next turn back to cached speed: 0.12–0.30 s TTFT against 1.7–18.4 s cold. Save plus restore costs 0.1–1.0 s.
- **After a restore, the server reuses 5–6 fewer tokens than the warm slot** (cache_n 15934 vs 15939). It reprocesses the tail, which costs only ~40 ms.
- **Exactness:**
  - Gemma: restored, warm and cold continuations were byte-identical at 4k and 16k, with both 1 and 4 slots.
  - gpt-oss at 4k: all three were identical.
  - gpt-oss at 16k: restored equalled warm, but cold differed.
  - gpt-oss at 32k: restored equalled *cold* but not warm.
  - Taken together, the restore itself looks lossless. gpt-oss's greedy output simply shifts with batch boundaries: warm processes 45 new tokens, restored 51, cold everything. A bit-identical-continuation test therefore can't be the pass criterion for gpt-oss. Compare KV-equivalent paths, or use top-k logits.
- **File size:**
  - gpt-oss is linear, at about 13.2 KB/token. That matches the 12 full-attention layers × 8 KV heads × 64 dims × K+V at q8_0.
  - Gemma is **~539 MB fixed plus 8.7 KB/token**. The per-token part matches the 8 global layers. The fixed part is about twice the 255 MiB SWA buffer, which may include SWA context checkpoints.
  - So at 4k a gemma file is 9× the size of gpt-oss's. That matters for migration over the network: about 5 s on gigabit Ethernet for gemma at any length up to 16k.
- **Slots don't change the file.** With 4 slots (4×32k) the gemma 16k file was the same size (+60 bytes) and took the same time as with 1 slot.
- **SWA behaviour (gemma):**
  - Restore followed by cache reuse worked with no full reprocess: 35 tokens processed.
  - Neither the 4k nor the 16k fill reached `--checkpoint-min-step` (8192 by default, measured from slot start), and only one turn followed, so checkpoint interplay after restore wasn't stressed.
- **Gemma 32k never completed, twice.** The server logged turn 1 as finished (32,011 prompt tokens, 64 generated, `release`), but the client's HTTP response never arrived. It was killed after about 18 min the first time and about 5 min the second. The server stayed healthy and served other requests. gpt-oss at 32k on the same code path was fine.
  - **Cause not diagnosed.** It needs a repro with `curl` and streaming before it's blamed on llama-server.
  - Also, gemma4 spent its whole 64-token turn-1 budget on reasoning (`content: ""`), so its turn 2 follows an empty assistant message. That's harmless for the cache test.

**Verdict C: helps, so move to phase 1.**
- Locally, restore beats recompute by 27–60× at 16–32k.
- Rough move-versus-recompute on gigabit Ethernet (125 MB/s):
  - gemma 16k: 0.5 + 5.4 + 0.5 s ≈ 6.4 s against a 14 s recompute here, and about 28 s on the 6700 XT.
  - gpt-oss 32k: 0.4 + 3.4 + 0.3 s ≈ 4.1 s against 18.4 s.
- Short gemma sessions don't pay off, because of the 540 MB fixed size. The planner should use the measured size formula, not the dense-layer formula in CONTEXT-MIGRATION.md.
- Cross-card (gfx1031, Linux) restore is untested; see below.

### Slot file kept for the cross-card test

- **File:** `C:\Users\zaz\llama\slot-files\gemma4-np1-16000.bin`
- **Size:** 678,182,424 bytes. **SHA-256:** `99e64e2bccac4de9b27bf27cdea2e1b73f36adb1e2d1881c3e48f35b4737e69b`
- **Holds:** gemma4 12B QAT Q4_0, slot 0 of a 1-slot server, ctx 65536, q8_0 K/V, flash attention, `--cache-reuse 256`, `--cache-ram 0`, build 11712 (10b8b755), 16,002 tokens.
- **Prompt:** `C:\Users\zaz\llama\slot-files\gemma4-np1-16000-prompt.json`, also at `bench/results/future/gemma4-np1-16000-prompt.json` (SHA-256 `43362fd0…a6f3`).
  - It holds the exact turn-1 request body that built the slot, the turn-1 reply, the turn-2 request, and the warm turn-2 output from this box (expected out_sha `f4ef783eda5238cf` over `reasoning + "\n<<final>>\n" + content`).
  - To check: restore it on the other card, POST `turn2_request` with `id_slot: 0`, and compare with `turn2_warm_output`. Expect `cache_n` ≈ 15934 and about 35 tokens processed.

## Scripts

All in `bench/future/`, sourcing `bench/lab.env`.
- `lib.sh`:
  - `fsrv_start` / `fsrv_stop` / `fsrv_log` run side-port llama-servers through Win32_Process, with logs captured via `cmd /c` redirection. `--log-file` doesn't carry the buffer lines, and `-lv 4` is needed for them.
  - `dps` runs PowerShell over SSH using `-EncodedCommand`.
- `kv.sh fit` and `kv-matrix.sh <model> <ctx> "<kvs>"` run experiment A.
- `fut.py speed` is the fresh-prompt speed probe.
- `spec.sh <model> "<modes>"` with `spec.py` runs experiment B.
- `slots.sh <model> <np> "<sizes>" [keep-size]` with `slots.py` runs experiment C.
- `summarize.py [kv|spec|slots]` prints tables from the jsonl files.

## Gotchas

- An alias containing `:` used as a Windows log filename silently creates an NTFS alternate data stream.
- Gemma4 and gpt-oss logs contain non-UTF-8 bytes, which break macOS `tr`/`sed` unless run with `LC_ALL=C`.
- `pkill -f <script>` also kills any waiter whose command line mentions that script. That cost one restart of B/C.

## Worker restore

The original `worker.json` was put back byte-for-byte (SHA-256 `5eea4211…433d` both before and after), then started with `worker.ps1 -Start`.

Verification at 18:20:
- `GET :8081/health` returned `{"status":"ok"}`.
- A chat completion with model `gemma4:12b` returned "Hello there, friend." (finish `stop`).
- Gateway `:8080/v1/models` lists `gemma4:12b`, along with gpt-oss:20b, lfm2:8b, embeddinggemma-300m and bge-reranker-v2-m3.
- Live command line: `-c 131072 --parallel 4 -ctk q8_0 -ctv q8_0 --cache-reuse 256 ... --cache-ram 32768`.

Desktop temp dir `C:\Users\zaz\llama\future-tmp` (logs and 5 tmp slot files) was deleted. Only `C:\Users\zaz\llama\slot-files\` remains.
