# Experimental llama.cpp features: RX 6900 XT desktop, round 2

Run 2026-10-23, 09:45–12:15 EDT. Nothing here is committed.

## Setup

- **Box:** RX 6900 XT (gfx1030, 16 GB), Ryzen 9 5950X, 64 GB RAM, Windows 11. It's an everyday desktop, so other processes were running.
- **Build:** the same lemonade gfx103X ROCm build as round 1. `llama-server` reports **build 11712 (commit 10b8b755)**.
  - `--spec-type` accepts a comma list. The modes are `none, draft-simple, draft-eagle3, draft-mtp, draft-dflash, draft-dspark, ngram-*`.
  - The reasoning budget is also a **per-request field**: `thinking_budget_tokens` in the chat body. It worked (see 1).
- **Server setup:** each run used its own `llama-server` on :8091, started with `bench/future/lib.sh` `fsrv_start`, with flash attention, `-ngl 999`, q8_0 KV and `--cache-reuse 256`. The worker was stopped from 10:00 to 12:10.
- **Data:** `desktop2-budget.jsonl`, `desktop2-mtp.jsonl` and `desktop2-dflash.jsonl` in this folder. Speed comes from llama-server's own `timings`, and every prompt is fresh (`cache_prompt:false`).

### Downloads (kept in `C:\Users\zaz\models`)

| repo | file | size (bytes) | sha256 (HF LFS oid = local Get-FileHash) |
|---|---|---:|---|
| ggml-org/Qwen3.6-35B-A3B-MTP-GGUF | `Qwen3.6-35B-A3B-MTP-Q8_0.gguf` | 37,801,096,544 | `5f24078b0ec9186811834fe229edd71c6cd1e861d6586137d08510ef648126ce` ✔ |
| Anbeeld/gemma4-12B-it-DFlash-GGUF | `gemma4-12B-it-DFlash-Q8_0.gguf` | 788,890,592 | `746effb9a2325922762c389412d20d19b8f3a3d5d7e7541cd2ab90c4dcdad0c0` ✔ |

- **MTP repo:** it has only `Q8_0` (37.8 GB) and `BF16` (71 GB), so there's no Q4_K_M. Q8_0 was the closest to the existing 22 GB `Qwen3.6-35B-A3B-UD-Q4_K_M.gguf`.
  - The model card says it "requires the changes from llama.cpp PR #22673" (MTP support). That PR was merged on 2026-05-16, and this build loads the file and creates the MTP draft context.
  - **Consequence:** the fair MTP comparison is the same Q8_0 file with `--spec-type none`. The 37 tok/s figure is for the Q4_K_M file.
- **DFlash repo:** the card says to use the **BeeLlama.cpp fork** and recommends `--spec-draft-n-max 16`, with block size 16. The Q8_0 drafter was used.
- Both downloads ran on the desktop with `curl.exe` (download speed varied from ~15 to 110 MB/s). The last ~10 GB of the MTP file came down while experiment 1 was already running.

## 1. Reasoning budget on gemma4 12B (production shape: 4 slots × 32k)

**Setup:**
- **Server:** gemma-4-12b-it-qat-q4_0, `-c 131072 --parallel 4`, q8_0 KV. One server start per budget.
- **Questions:** 12 items, sent one at a time, greedy, `max_tokens` 2048.
  - 4 arithmetic word problems, 3 unit conversions, 4 facts from the README (the README text up to "What's here" was pasted into the prompt), and 1 Python output question.
- **Format:** each answer had to end with `ANSWER: …`.
- **Scoring:** "Reasoning tokens" is the `reasoning_content` length, re-tokenized with `/tokenize`, because the server doesn't report `usage.completion_tokens_details.reasoning_tokens`. Wall time is per request.

| `--reasoning-budget` | correct | empty / cut off | mean tokens | mean reasoning tokens | mean wall | total wall (12 q) |
|---|---:|---:|---:|---:|---:|---:|
| -1 (default) | **11/12** | **1** (`trainmin`: 2048 tokens of thinking, `content` empty, finish `length`) | 582 | 497 | 12.3 s | 147.8 s |
| 1024 | 12/12 | 0 | 518 | 412 | 11.0 s | 131.6 s |
| 256 | 11/12* | 0 | 409 | 246 | 8.8 s | 105.1 s |
| 256 + message "Thinking budget reached. Answer now." | **12/12** | 0 | 347 | 251 | 7.5 s | 90.4 s |
| 0 | **12/12** | 0 | **132** | 0 | **3.2 s** | **38.7 s** |

**Per question:**
- **Most questions needed fewer than 1024 reasoning tokens.** At 1024 they were byte-identical to -1, with the same token counts. The exception was `trainmin` ("9:40 → 13:15, how many minutes?"): unbounded, it thought for the whole 2048-token budget and never answered. Capped at 1024 it answered 215 correctly in 25.7 s.
- **\*The 256 failure (`code`):** the cut landed mid-sentence in the reasoning ("`3 % 2` is `"). The model then carried on reasoning in the visible `content` for 1340 tokens (26.9 s), re-deriving 35 several times, and never wrote a proper `ANSWER:` line. The "answer" the parser found was the echoed instruction.
  - It is scored as a failure because a user would see the reasoning leak into the reply.
  - A rerun of the same request gave a different, shorter leak (~1700 characters, ending "The output is 35."). That's non-deterministic at temperature 0 with 4 slots, so treat the length as indicative only.
  - **With `--reasoning-budget-message` the leak went away:** the injected sentence closes the thought, and the `code` answer came in 519 tokens / 10.5 s with a correct `ANSWER: 35`.
- **Per-request field:** `thinking_budget_tokens: 0` and `256` on a -1 server gave the same results as the server flag, with identical token counts on the 5 questions checked. So the budget can be set per request (or per gateway route) without a restart.

**Verdict 1: yes.**
- **Budget 0** (no thinking) answered all 12 correctly, 3.8× faster in total (38.7 s vs 147.8 s), with 4.4× fewer tokens. It also never hit the "all budget spent thinking, empty answer" failure.
- If some thinking is wanted, **256 with a budget message** kept 12/12 at 1.6× faster.
- **A bare 256 cap without a message is the one to avoid:** the cut-off thought can spill into the answer.
- **1024** is a safe backstop against runaway thinking (it fixed the empty answer) but saves little otherwise.
- **Caveat:** these 12 questions are easy. Budget 0 matching -1 says nothing about harder multi-step problems. Repeat with a harder set before turning thinking off for agent traffic. The per-request field makes it easy to set 0 for quick jobs and leave long tasks at 1024.

## 2. MTP on Qwen3.6 35B-A3B

**Setup:**
- **Server:** one slot × 32k, q8_0 KV, `--n-cpu-moe` as listed. Thinking was off (`chat_template_kwargs.enable_thinking=false`). Greedy, seed 42.
- **Tasks:** `spec.py` edit and control at ~4k and ~16k tokens, plus 3 free-form prompts (`mtp.py`: story, TCP explanation, LRU-cache code; 768 max tokens, fresh).
- **VRAM:** the Windows "Dedicated Usage" counter, all processes.
- **Fit:**
  - The 37.8 GB Q8_0 file doesn't fit at `--n-cpu-moe 16`.
  - With MTP at n-max 3, ncmoe 28 used 14.7 GB and **ncmoe 26 used 15.4 GB**, so 26 was used for every Q8 config.
  - Spec `none` on the same file and ncmoe used 15.1 GB at load. MTP added about 0.3–0.6 GB at load: 15.4–15.7 GB at start and 15.6–15.9 GB at the end.
- **Draft acceptance:** shown as `draft_n_accepted / draft_n`.

| config | VRAM | free-form decode tok/s (story / explain / code) | edit 4k | control 4k | edit 16k | control 16k | prefill 16k |
|---|---:|---|---:|---:|---:|---:|---:|
| **Q4_K_M, ncmoe 16, none** (old file) | 14.6 GB | 34.7 / 34.9 / 34.8 | 34.7 | 34.5 | 34.1 | 34.4 | 502 tok/s |
| Q8_0 MTP file, ncmoe 26, none | 15.1 GB | 19.4 / 19.9 / 19.9 | 20.0 | 20.0 | 19.8 | 19.7 | 234 |
| Q8_0, draft-mtp, n-max 2 | 15.7 GB | 23.2 / 24.2 / 28.4 (acc 58 / 66 / 89%) | 26.7 (99.7%) | 22.3 (63%) | 22.9† (99.8%) | 17.8 (57%) | **135** |
| Q8_0, draft-mtp, n-max 3 | 15.4 GB | 20.6 / 23.8 / 29.2 (44 / 58 / 82%) | **29.4** (99%) | 20.7 (50%) | 24.9 (99%) | 16.7 (46%) | 134 |
| Q8_0, draft-mtp,ngram-mod, n-max 3 | 15.4 GB | 20.7 / 23.8 / 29.3 (44 / 58 / 82%) | 26.6 (97%) | 20.7 (50%) | 26.2 (97%) | 15.8 (43%) | 134 |

All figures are decode tok/s unless marked. † From the server log, because the client never got the HTTP response (see Surprises).

**Baseline confirmed.** The old Q4_K_M file at `--n-cpu-moe 16` decodes at **34.5–34.9 tok/s** through llama-server. That is consistent with the 37 tok/s llama-bench tg128 figure in BENCHMARKS.md; llama-bench has no server overhead.

**MTP vs `none` on the same Q8_0 file:**
- **Free-form text: +6 to +47%.**
  - Code generation gained most (19.9 → 29.2 tok/s, 82–89% acceptance).
  - Prose gained least (story 19.4 → 20.6 at n-max 3, 23.2 at n-max 2).
  - n-max 2 is better for prose and n-max 3 for code and copying.
- **Copying (edit): +34 to +47% at 4k** (20 → 26.7–29.4) **and +16 to +26% at 16k** (19.8 → 22.9–24.9), at about 99% acceptance.
- **Control at 16k got slower: 19.7 → 16.7–17.8 tok/s.** Acceptance is only 46–57%. With the experts on the CPU, verifying a 3–4-token batch reads more distinct experts from DDR4, so a rejected draft costs real time.
- **Prefill fell 43%** (234 → 134 tok/s at 16k; 198–212 → 123–126 at 4k). The MTP head runs over the whole prompt. On a 16k prompt that's +50 s to first token (119 s vs 68 s).
  - So in **wall time**, MTP lost on every 16k task: edit 202 s → 226 s at n-max 3; control 100 s → 155 s.
  - It won only on the 4k edit (153 s → 122 s).
- **Adding ngram-mod** to MTP raised the 16k edit (24.9 → 26.2) but lowered the 4k edit (29.4 → 26.6). Free-form was the same as MTP alone. That's nowhere near ngram-mod's 5–8× on fully-on-GPU models (round 1), because every long ngram draft has to be verified through CPU-resident experts. ngram-mod alone on this file was **not run** (time).

**Output identity:**
- MTP n-max 2 and n-max 3 produced byte-identical outputs to each other on every free-form, 4k and 16k-control task.
- Neither matched `none`. The outputs diverge within the first 58–231 characters, as round 1 saw for ngram drafts.
- **A correctness problem:** with MTP alone (n-max 2 and 3), the **4k edit output had a corrupted line.** `w := ws[(start+i)%len(ws)]` came out as `w := ws[(start+i)%ws]`, which doesn't compile.
  - spec.py's `edit_correct` check (ewmaAlpha changed, function present) passed, so this was only found by a full diff (`bench/future/mtp_check.py`).
  - `none` (both files), MTP at 16k, and MTP+ngram-mod at both sizes reproduced the file perfectly.
  - This is one occurrence in one task, but it is a real greedy-output divergence that changed meaning, not just wording.

**Verdict 2: not worth it on this card.**
- The comparison asked for (MTP vs the 37 tok/s baseline) **is a loss.** The only MTP GGUF published is Q8_0. It needs `--n-cpu-moe 26` instead of 16, which puts the base speed at 20 tok/s. MTP lifts that to only 21–29 tok/s on general text, still **below the 34.7 tok/s of the existing Q4_K_M file without MTP.**
- **Against the same file**, MTP is +6–47% decode on short-context free text and copying, but with a 43% prefill penalty. Long-context wall time gets worse, and one copied line came out wrong.
- **To revisit:** an MTP GGUF at Q4_K_M (ncmoe ~16–17), or a card where the experts fit in VRAM. That's where MTP's verify batches would be cheap.

## 3. DFlash drafter for gemma4 12B

**It loaded.** `--spec-type draft-dflash -md …\gemma4-12B-it-DFlash-Q8_0.gguf --spec-draft-n-max 16` started on this build. The log showed:
- `dflash requires ctx_other to be set (this warning is normal during memory fitting)`
- `block_size=16, mask_token_id=4, n_extract=6`
- `requested draft size (n_max=16) exceeds the trained block size 16 -- clamping to 15`, so the runs used `--spec-draft-n-max 15`.

VRAM was 10.4 GB at load (gemma 1 × 32k plus drafter).

**But the drafts are almost never accepted.** Gemma used its default reasoning, as in round 1. The `none` baseline is round 1's measurement (`desktop-spec.jsonl`): same build, flags, spec.py prompts and greedy settings.

| task | none (round 1) | draft-dflash | draft acceptance (accepted / drafted) |
|---|---:|---:|---|
| free-form story / explain / code (768 tok) | not measured | 24.6 / 24.6 / 21.0 | 1.3% / 1.3% / 0.09% (122 / 9555, 124 / 9525, 10 / 11235) |
| edit 4k | 48.5 | **19.6** | 0.13% (56 / 43,995) |
| control 4k | 48.6 | 21.4 | 0.71% (123 / 17,250) |
| edit 16k | 45.8 | **18.4** | 0.13% (66 / 51,180) |
| control 16k | 45.9 | 19.9† | 0.69% (198 / 28,800) |

† From the server log; the client never got the HTTP response. Prefill was unchanged (~1020 tok/s at 16k).

- **DFlash cut decode by 2.4×.** It drafts 15 tokens per step and about 1 in 100–1000 is accepted (mean accepted length 1.01–1.19). Even the near-verbatim edit task, where ngram drafts reach 95%, got 0.13%.
  - So the drafter's predictions are effectively unrelated to the target. The likely cause is that mainline's `draft-dflash` doesn't match how BeeLlama.cpp feeds this checkpoint: hidden-state extraction, `n_extract` layer choice, mask token or anchor handling. **Not diagnosed.**
- **Output identity:**
  - The 16k edit was byte-identical to round 1's `none` (sha `8a6f079e…`).
  - The 4k edit differed (2990 vs 3084 tokens; the reasoning text differs). The final file was still a perfect edit (0 diff lines vs expected).
- **Not run** (time, and because DFlash alone was a 2.4× loss): a same-session `none` rerun, `ngram-mod`, and `draft-dflash,ngram-mod`. For ngram-mod on this exact setup, see round 1: edit 298–373 tok/s, control ±1% at 4k.

**Verdict 3: loads, doesn't help.** On build 11712 the DFlash drafter is a 2.4× slowdown with about 0.1–1% acceptance. Use the BeeLlama.cpp fork the card names if DFlash is to be evaluated properly. That means installing other software, so it was out of scope here.

## Surprises

1. **Responses lost after the server finished, twice.** Once on MTP n-max 2 edit 16k (234 s request) and once on DFlash control 16k (122 s request):
   - The server logged the timings and `release`.
   - The server side had no TCP connection left, but the Mac's socket stayed `ESTABLISHED` with no response.
   - Adding TCP keepalives (30 s) to `fut.py` didn't prevent the second case.
   - This looks like the same thing round 1 hit with gemma 32k. It isn't a timeout on a quiet connection, since it happened at 122 s while other requests of 200+ s worked. **Cause not diagnosed** (llama-server response write on Windows, or the Tailscale path).
   - The affected rows are taken from the server log and marked with `"source": "server log …"` in the jsonl.
2. **MTP slows prefill by 43%** on a partly CPU-offloaded MoE, and slows low-acceptance decode below baseline.
3. **The unbounded gemma reasoning failure happened on the easiest-looking question** (a time-difference word problem).
4. **The Q4_K_M and Q8_0 edit outputs were byte-identical** (sha `270c1e72…`) at both sizes, despite the different quantization.

## Scripts (bench/future/)

- `budget.sh "<budgets>"` (optionally with `BUDGET_MSG=`) and `budget.py`: experiment 1. `budget.py --req-budget N` sends the per-request `thinking_budget_tokens` field.
- `mtp.sh "<label>|<file>|<ncmoe>|<spec args>" …`: experiment 2. It runs `mtp.py` (free-form decode probe) and `spec.py` (now with `--body-json` for extra request fields) and records VRAM.
- `dflash.sh`: the same driver for experiment 3, without `--n-cpu-moe`.
- `mtp_check.py <dirs>`: full diff of saved edit outputs against the expected file.
- `lib.sh` gained `fworker_stop` / `fworker_restore`:
  - `fworker_stop` backs up `worker.json` and runs `worker.ps1 -Stop`.
  - `fworker_restore` runs `worker.ps1 -Start`, puts the backup back byte-for-byte if needed, and runs the checks.
- `fut.py` now sets TCP keepalive on its connections. `summarize.py budget|mtp|dflash` prints the new tables.

## Worker restore (12:10)

- **`worker.json`:** SHA-256 was `5EEA4211…D6433D` before, in the backup, and after the restore (unchanged).
- **Started with:** `worker.ps1 -Start`, which launched llama-server pid 10256 (`gemma4:12b, rocm, 4x32768 q8_0 --cache-ram 32768`).
- **Checks:**
  - `GET :8081/health` returned `{"status":"ok"}`.
  - A chat with `gemma4:12b` and `max_tokens` 1500 replied "Hello to you." (finish `stop`, 440 completion tokens).
  - Gateway `:8080/v1/models` lists `gemma4:12b`, plus gpt-oss:20b, lfm2:8b, embeddinggemma-300m and bge-reranker-v2-m3.
  - Live command line: `-c 131072 --parallel 4 -ctk q8_0 -ctv q8_0 --cache-reuse 256 … --cache-ram 32768`.
- **Downtime:** about 2 h 10 min (10:00–12:10).
- **Cleanup:** the desktop temp dir `C:\Users\zaz\llama\future-tmp` (logs, download logs, worker.json backup) was deleted. No `.part` files are left. Copies of the side-server logs are on the Mac in `/tmp/d2/`.
