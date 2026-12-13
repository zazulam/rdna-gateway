# Future work on the server box (RX 6700 XT): findings

Run on 2026-10-22, 15:24–16:40 EDT. Raw data: `server-mixed.jsonl` (experiment A) and
`server-slots.jsonl` (experiment B), one JSON line per measurement. Scripts:
`bench/future/server-common.sh`, `server-mixed.sh`, `server-slots.sh`, `server-ctx.py`.

## Setup

| | |
|---|---|
| card | RX 6700 XT, gfx1031, 12 GB (12,272 MiB visible) |
| host | Ubuntu 24.04, Ryzen 5 7600X, 62 GB RAM, NVMe (2.7 GB/s write with fdatasync, 3.4 GB/s O_DIRECT read, 1 GiB) |
| build | llama.cpp `b11719-5aeac37a` (ROCm gfx103X, `version: 0.7.0-dev (build 11719, commit 5aeac37a)`) |
| models | gemma-4-12b-it-qat-q4_0.gguf (sha256 `93567e57…538b`, verified), gpt-oss-20b-MXFP4.gguf (sha256 `27cd6c43…5901`) |
| common flags | `--device ROCm0 -ngl 999 -fa on --cache-reuse 256 --metrics --slots`, q8_0 K and V |
| clients | `rdnabench` (cross-compiled) and `server-ctx.py` ran **on the server** against 127.0.0.1, so no network time is included |

The live worker (`llama-worker.service`, gpt-oss:20b) was stopped for the run and restored
afterwards (see the end).

## A. Mixed slot sizes and interference (gemma4 12B)

Short side: `rdnabench -agents 3 -turns 5 -system-chars 8000` (128-token replies, ignore_eos;
about 2.8k prompt tokens per request, 73% cached). Long side: one chat request with a
synthetic prompt of 30,034 or 56,034 tokens and 32 output tokens, sent 2 s before the short
agents start. Default `--cache-ram` (8 GB). Three repeats per cell (seeds 11–13 alone, 21–23
with the long request).

### Layouts

| layout | flags | VRAM idle / loaded | longest request it takes |
|---|---|---:|---|
| baseline 4×32k | `-c 131072 -np 4 -no-kvu` | 9,447 / 9,695 MiB | 32k: the 56k request is refused at once (`HTTP 400 … request (56034 tokens) exceeds the available context size (32768 tokens)`) |
| unified, 32k cap | `-c 131072 -np 4 -kvu --kv-unified-per-slot 32768` | 9,292 / 9,491 MiB | 32k |
| unified, 64k cap | `-c 131072 -np 4 -kvu --kv-unified-per-slot 65536` | 9,292 / 9,495 MiB | 64k (the 56k request ran) |
| split 3×32k q8_0 + 1×64k q4_0 | two llama-server processes | 8,858 MiB with only the short instance | **does not fit**: the second instance failed with `allocating 6637.69 MiB on device 0: cudaMalloc failed: out of memory`. Each process loads its own copy of the 6.6 GiB weights; 2 × 6.6 GiB > 12 GB before any KV. |

q4_0 KV was only planned for the split's long instance, which never started, so no q4_0
measurement was made.

### Short agents (mean of 3; per-rep values in the JSONL)

| layout | scenario | wall | aggregate tok/s | follow-up TTFT p50 | first-turn TTFT p50 | per-stream decode |
|---|---|---:|---:|---:|---:|---:|
| baseline 4×32k | alone | 58.1 s (46–72) | 34.1 (26.6–41.4) | 3.63 s | 14.2 s | 21.0 tok/s |
| baseline 4×32k | + 30k request | 117.6 s | 16.3 | 2.40 s | **65.7 s** | 13.1 tok/s |
| unified, 32k cap | alone | 71.1 s | 27.1 | **6.88 s** | 14.0 s | 19.0 tok/s |
| unified, 32k cap | + 30k request | 138.3 s | 13.9 | 6.65 s | **74.3 s** | 14.6 tok/s |
| unified, 64k cap | alone | 72.8 s | 26.4 | **7.17 s** | 14.0 s | 18.9 tok/s |
| unified, 64k cap | + 56k request | 221.1 s | 8.7 | 6.01 s | **109 s** (145, 32, 150) | 12.0 tok/s |

### The long request

| layout | prompt | alone: TTFT / prefill | with short agents: TTFT / prefill (3 reps) |
|---|---:|---|---|
| baseline 4×32k | 56k | refused (400) | – |
| baseline 4×32k | 30k | 56.2 s / 587 tok/s | 64.1–67.5 s / 502–503 tok/s |
| unified, 32k cap | 30k | 64.2 s / 524 tok/s | 69.4–76.5 s / 432–436 tok/s |
| unified, 64k cap | 56k | 134.4 s / 439 tok/s | 146.2–152.3 s / 385–392 tok/s |

### Verdicts

**(1) One card can't serve short agent traffic and an occasional long request without the
long one hurting the short ones. The damage is head-of-line blocking, not a gradual slowdown.**
Short requests that arrive while a long prompt is prefilling are admitted to free slots, but
their own prompts don't finish until the long prefill does. In the server log (baseline,
rep 3) three short first turns launched at 8:10–8:13 and reported prompt eval of 9.9 s,
11.7 s and **60.7 s for 1,855 tokens (31 tok/s)**. Each completed within seconds after the
long slot's 59.7 s prefill ended. So:

- short first-turn TTFT went from 14 s to 66 s (30k long) and to 109–150 s (56k long). Every
  short turn that lands during a long prefill waits roughly the remaining prefill time.
- the short side's wall time doubled (58 → 118 s) and aggregate throughput halved (34 → 16
  tok/s) for a single 30k request. With a 56k request (unified 64k) it was 3× the wall and
  a third of the throughput.
- the long request barely noticed the short traffic: prefill fell by 15% (587 → 502 tok/s)
  and TTFT rose 14–20%.
- once the long prompt is prefilled, it's just one more decoding slot. Follow-up TTFTs after
  that point were not worse (2.4 s vs 3.6 s alone in the baseline; the agents were in
  lock-step after being released together, so that number isn't a speed-up to rely on).

Separate processes can't fix this here: a second gemma4 12B instance doesn't fit next to
the first on 12 GB. So "length-aware routing" on this box means **sending long prompts to a
different card (or queueing them for idle time)**, not mixing slot sizes on the same card.
A 64k slot on the 6700 XT works (unified + `--kv-unified-per-slot 65536` took a 56k prompt
in 9.3 GB of VRAM), but a 56k prefill holds the card for 134–152 s. Not tested: whether a
smaller `-b/-ub` (prefill chunk) shortens the blocking. That's the obvious next run.

**(2) Yes: `--kv-unified` is still slower on this build, though by less than the 2.3× of the
old measurement.** With no long request at all, unified KV gave 1.9–2.0× the follow-up TTFT
(6.9–7.2 s vs 3.6 s), 20–23% lower aggregate throughput (26–27 vs 34 tok/s), and 22–25% more
wall time. Its prefill rates were lower too: 182 vs 276 tok/s on the short follow-ups, and
524 vs 587 tok/s on the 30k prompt alone. Its run-to-run spread was much tighter than the
baseline's. `--kv-unified-per-slot` behaves as documented: the 32k cap holds slots to 32k
and the 64k cap admitted the 56k request. Raising the cap from 32k to 64k didn't change
short-side speed. It saves ~150 MiB of VRAM versus separate per-slot buffers. Keep the
deployed layout (4×32k, `-no-kvu`) for agent traffic. Use unified + a per-slot cap only on a
card dedicated to long requests.

### Surprises and caveats

- **Baseline "alone" varied a lot.** Wall 46/56/72 s, and per-stream decode 24.3/23.9/14.9
  tok/s on rep 3, with nothing else on the GPU (the LFM2 container on :8082 is CPU-only). The
  unified runs were within ±5%. Treat the baseline mean as ±25%. The direction of every
  verdict holds for every rep.
- **TTFT exceeded the server's own `prompt_ms` by 5–9 s for the long requests in A** (e.g.
  56.2 s vs 51.2 s). In B, where `--cache-ram 0`, the gap at 30k was 0.03 s. The likely
  cause, not verified, is the host prompt cache (`--cache-ram`, default 8 GB) storing or
  looking up a multi-GB state before the slot starts.
- In unified-64k rep 2 some short first turns got in before the long prefill took hold
  (first-turn p50 32 s vs 145/150 s in the other reps). The 2 s head start is a race, and
  that rep is reported as measured.

## B. Slot save/restore (CONTEXT-MIGRATION phase 0, server half)

One slot (`-c 32768 --parallel 1`), q8_0 KV, `--cache-reuse 256`, **`--cache-ram 0`** (so
erase really empties the slot), `--slot-save-path` on the NVMe. Each size runs in this
order:

1. Turn 1 cold, pinned to `id_slot 0`.
2. Save the slot.
3. Turn 2 (same messages plus the reply plus one more user turn), never erased.
4. Erase, drop the file from the page cache (`fsync` + `POSIX_FADV_DONTNEED`), restore ("disk").
5. Turn 2 again.
6. Erase, restore again from the page cache ("cached").
7. Erase, then turn 2 cold.

Greedy decoding (temperature 0, seed 42), thinking off (gemma) or reasoning_effort low
(gpt-oss). Times are the server's `save_ms` and `restore_ms`; wall time over HTTP adds under
1 ms.

| model | tokens in slot | file | save | restore (disk / cached) | cold prefill (turn 1) | turn-2 TTFT: never erased / restored / cold | turn-2 tokens processed: never erased / restored / cold | (save + restore) ÷ cold prefill |
|---|---:|---:|---:|---:|---:|---|---|---:|
| gemma4 12B | 4,009 | 573 MB | 0.17 s | 0.44 / 0.22 s | 5.48 s | 0.47 / 0.52 / 5.70 s | 67 / 68 / 4,034 | **11%** |
| gemma4 12B | 16,046 | 678 MB | 0.21 s | 0.53 / 0.26 s | 24.2 s | 0.52 / 0.56 / 24.5 s | 67 / 68 / 16,071 | **3.1%** |
| gemma4 12B | 30,084 | 800 MB | 0.27 s | 0.63 / 0.30 s | 51.1 s | 0.56 / 0.61 / 51.4 s | 73 / 74 / 30,109 | **1.8%** |
| gpt-oss 20B | 3,702 | 54 MB | 0.03 s | 0.04 / 0.02 s | 2.42 s | 0.27 / 0.26 / 2.44 s | 94 / 100 / 3,695 | **2.8%** |
| gpt-oss 20B | 14,200 | 192 MB | 0.09 s | 0.14 / 0.07 s | 10.3 s | 0.18 / 0.21 / 10.4 s | 23 / 29 / 14,065 | **2.3%** |
| gpt-oss 20B | 27,052 | 360 MB | 0.16 s | 0.27 / 0.12 s | 23.9 s | 0.21 / 0.25 / 24.1 s | 23 / 29 / 26,917 | **1.8%** |

(The gpt-oss tokenizer packs the synthetic filler tighter, so its "30k" target came out at
27k tokens.)

### Verdict

**On one box, save + restore is 30–55× cheaper than re-prefilling** from 14k tokens up (1.8–3.1% of the cold
prefill time; 9–36× at 4k). A restored slot's next turn starts at cached speed: 0.25
s vs 24 s for gpt-oss at 27k, and 0.61 s vs 51 s for gemma at 30k. Parking idle sessions on
the NVMe (phase 4) clearly pays on this card.

**Exactness: the restored continuation was byte-identical to the never-erased one in all 6
cases** (content and reasoning text). A fully cold re-prefill matched for gemma at every
size and for gpt-oss at 4k. At 14k and 27k gpt-oss gave the same answer text with different
`reasoning_content`, so batch-shape numerics show through on long cold prefills. Restoring
is *more* faithful than recomputing.

**Moving between machines comes down to bandwidth.** The break-even link speed is
file ÷ (cold prefill − save − restore):

| | 4k | 16k | 30k |
|---|---:|---:|---:|
| gemma4 12B | 117 MB/s | 29 MB/s | 16 MB/s |
| gpt-oss 20B | 23 MB/s | 19 MB/s | 15 MB/s |

Gigabit Ethernet (~110 MB/s) wins at every size except gemma at 4k, which roughly breaks
even. The only link measured here, this MacBook ↔ the server over Tailscale SSH (scp of 1 GB,
Mac on Wi-Fi), managed **6.2 MB/s up and 3.6 MB/s down**. That's far below break-even: a
16k gemma file would take ~110 s against 24 s to recompute. Server ↔ desktop wasn't measured
(the desktop belongs to another agent). The planner's `bytes / link_bandwidth` term really
does decide it, so it must be learned per link.

### Gemma's SWA checkpoints and file size

- **Every gemma slot file carries 342.8 MiB of context checkpoints**: the log says `appended
  3 context checkpoint(s) (342.849 MiB)`, and restore reports `restored 3 context
  checkpoint(s)`. gpt-oss files carry 3 checkpoints of 4.2 MiB. That's why gemma's file is
  573 MB even at 4k tokens. The marginal cost is ~8.7 kB/token for gemma
  ((800.1 − 572.7) MB / 26k tokens) and ~13.1 kB/token for gpt-oss, which is *more* per token.
  So gpt-oss files are smaller only because of the fixed checkpoint overhead. For gemma, the
  checkpoints are more than half the file below ~20k tokens. A "drop checkpoints when moving"
  option, or fewer `--ctx-checkpoints`, would shrink short gemma moves a lot. Untested here.
- Restore worked with SWA: turn 2 after a restore reused all but one token for gemma and all
  but six for gpt-oss (68 vs 67 and 29 vs 23 tokens processed). It never fell back to full
  re-processing.
- `/slots` after a restore shows `n_prompt_tokens` equal to the saved count, but
  `n_prompt_tokens_cache` reads 0. Use the save/restore responses (`n_saved`, `n_restored`)
  to confirm a move, not that field.
- Restore from disk is about 2× restore from the page cache, and both are far from NVMe
  speed (800 MB in 0.63 s = 1.3 GB/s, against a 3.4 GB/s raw read). The cost is mostly the
  host→VRAM upload and checkpoint handling, not the disk.

### Kept for the cross-card test

| | |
|---|---|
| slot file | `~/slot-files/gemma4-12b-16000.bin` on zaz-home-server (100.111.47.44): 677,695,644 bytes, sha256 `224f25cf638b5d341103351d98ccce7b1140307c8422ef926875a3083788eff5` |
| prompt | `~/slot-files/gemma4-12b-16000-prompt.json` (sha256 `fa6eb4163e20f94313f539ea3f85069a0ad90641514022a2edb71aa45116a648`). It holds the exact turn-1 and turn-2 request bodies (messages, `max_tokens` 64, temperature 0, seed 42, `id_slot` 0, `chat_template_kwargs`), the turn-1 reply, the never-erased turn-2 reply (`"line, return, value, func, prefix"`), and the server flags |
| saved from | build `b11719-5aeac37a`, gemma-4-12b-it-qat-q4_0.gguf (sha256 `93567e57a8fe10b23569b9d9ec38cd005deedf71e29477c421a4b83f418a538b`), `-ngl 999 -fa on -c 32768 --parallel 1 -ctk q8_0 -ctv q8_0 --cache-reuse 256 --cache-ram 0`; 16,046 tokens (`n_saved`), turn 1 included |

To test: restore it into slot 0 of a server with the same flags, send `turn2_request`, and
compare with `turn2_reply_never_erased`. Turn 2 should process about 68 tokens.

## Worker restored

After the runs, the unit file was byte-identical to the backup (`cmp`). Then
`systemctl --user start llama-worker`:

- `/health` on :8081 → `{"status":"ok"}`, both on loopback and at http://100.111.47.44:8081
- chat completion with model `gpt-oss:20b` → `"Hi! 😊"` (69 prompt, 38 completion tokens)
- `llama-worker`: active; `hive-serve`: active
- ExecStart matches the original command line exactly

The server's temp dir (`~/future-tmp`) was removed. Only `~/slot-files/` remains.
