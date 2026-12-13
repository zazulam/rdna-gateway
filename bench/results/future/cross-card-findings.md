# Cross-card KV restore (CONTEXT-MIGRATION phase 0, last open question)

Run 2026-10-22, 18:20–19:16 EDT. Raw data: `cross-card.jsonl` (one JSON line per
measurement). Scripts: `bench/future/cross-xfer.sh` (hashes, timed copies),
`cross-card.sh` (side servers, worker stop/restore), `cross-restore.py` (the restore driver).

## Setup

| | |
|---|---|
| model | gemma-4-12b-it-qat-q4_0.gguf, **same sha256 on both boxes** (`93567e57…538b`) |
| 6900 XT (desktop) | Windows, build `b11712-10b8b755` |
| 6700 XT (server) | Linux, build `b11719-5aeac37a` |
| server-made file | `gemma4-12b-16000.bin`, 677,695,644 B, 16,046 tokens, saved with `-c 32768 --parallel 1` |
| desktop-made file | `gemma4-np1-16000.bin`, 678,182,424 B, 16,002 tokens, saved with `-c 65536 --parallel 1` |

On each target, a side llama-server on :8091 ran with **the source's flags**: `-ngl 999 -fa on`,
the source's `-c`, `--parallel 1`, q8_0 K and V, `--cache-reuse 256`, `--cache-ram 0`, and
`--slot-save-path` set to the copy's directory. The steps were: erase slot 0, restore the
copy, then send `turn2_request` from the source's prompt JSON unchanged (temperature 0,
seed 42, `id_slot` 0). Then erase and send turn 2 cold. On the server, a third pass rebuilt
turn 1 locally and sent turn 2 warm, which gives that card's own reference output.

## Results

| direction | restore | restore time | turn-2 tokens processed (cache_n) | turn-2 prefill | cold turn 2 on the target | output vs source's expected |
|---|---|---:|---|---:|---:|---|
| server → desktop (b11719 file into b11712) | **ok**, `n_restored` 16,046, 3 context checkpoints restored | 0.545 s | **68** (16,003) | 0.38 s | 16,071 tokens, 13.96 s | **identical** (`"line, return, value, func, prefix"`, no reasoning) |
| desktop → server (b11712 file into b11719) | **ok**, `n_restored` 16,002, 3 context checkpoints restored | 0.280 / 0.276 s (2 runs) | **35** (15,934) | 0.50–0.51 s | 15,969 tokens, 24.2 s | **differs** after 195 chars (see below) |

- **Both builds accept each other's files with no error and no silent re-processing.** The
  restored turn 2 processed 68 and 35 tokens. These are exactly the counts each source box
  got from restoring its *own* file (68 on the server, 35 on the desktop), and they compare
  with 16k tokens cold. So the cross-card restore is as good as a local one at the
  cache level.
- **Restore is a 15× (desktop: 0.92 s vs 13.96 s) and 31× (server: 0.79 s vs 24.2 s) shortcut
  over re-prefilling** on the target. That counts restore plus turn-2 prefill against the
  cold turn-2 prefill, and leaves out the transfer.
- **Output, server → desktop:** byte-identical to the server's never-erased reply. The
  desktop's own cold run gave the same reply too. That reply is short (10 tokens, thinking off).
- **Output, desktop → server:** the desktop prompt has reasoning on, with 64 tokens of
  reasoning text. All runs were deterministic: two restores gave the same sha
  `0e79de09…`, and two cold runs gave `d105685f…`. The variants were:

  | output on the 6700 XT | matches the 6900 XT's warm output up to char |
  |---|---:|
  | restored from the desktop's file | 195 (`"…for a gateway"` then ` system.` vs `.`) |
  | the 6700 XT's own warm path (turn 1 built locally) | 114 (`"exactly two sentences"` vs `"two sentences"`) |
  | the 6700 XT cold | differs from both of the above |

  The 6700 XT doesn't reproduce its *own* greedy continuation across warm, cold and
  restored paths either. The earlier same-box runs on that card saw the same thing with
  gpt-oss at 14k and 27k. The restored output tracks the source card's text *longer* than
  the target's own computation does. That's the expected sign of a faithful restore
  followed by gfx1031 vs gfx1030 (and b11719 vs b11712) decode numerics. **Verdict: the
  move is valid, but bit-identical continuation across cards is not a usable pass test.**
  Phase 1 should check `n_restored` and the turn-2 `cache_n`/`prompt_n`, not text equality.
- **The builds differ (b11712 vs b11719) and the format was still compatible.** That's one data
  point for this pair, not a guarantee across llama.cpp releases. The manifest should still pin
  build pairs.

## Transfers (the migration plan's network number)

| path | bytes | time | MB/s | sha256 |
|---|---:|---:|---:|---|
| server → desktop, `scp -3` relayed through this Mac | 677,695,644 | 236.7 s | **2.86** | ok |
| desktop → server, `scp -3` relayed | – | – | – | **failed twice**: `Read from remote host 100.125.83.89: Operation timed out` after 190 MB, then after 40 MB |
| desktop → Mac, plain scp | 678,182,424 | 19.4 s | **34.9** | ok |
| Mac → server, plain scp | 678,182,424 | 485.1 s | **1.40** | ok |

- **No direct desktop ↔ server copy was possible non-interactively.** The desktop has no key
  for the server. Its `ssh -o BatchMode=yes zaz@100.111.47.44` hung silently (Tailscale SSH,
  presumably a pending check) and was killed. The server has no private key at all. Every
  copy was relayed through this MacBook Air on Wi-Fi, so these numbers are a floor on the
  link, not the gigabit Ethernet the plan assumes.
- **The server's Tailscale path is the bottleneck.** The desktop delivered 35 MB/s to the Mac,
  but the server received at 1.4–2.9 MB/s. The earlier agent measured 6.2 MB/s up and 3.6
  down on the same Mac ↔ server path. The desktop's SSH also dropped twice during the
  relayed read and once during this run's control session. The Wi-Fi/Tailscale link was
  flaky this evening.
- **Break-even** (file ÷ (cold prefill − save − restore)) for this 16k gemma file: about **52 MB/s**
  into the 6900 XT (14.0 s cold) and about **29 MB/s** into the 6700 XT (24.2 s cold). Only
  the desktop → Mac leg cleared it. At the measured 1.4–2.9 MB/s, moving this session
  takes 4–8 minutes against 14–24 s to re-prefill. **On today's links, migration loses
  by 10–20×.** The plan needs a wired box-to-box path (gigabit, about 110 MB/s, would make
  it ~6 s + 0.3–0.5 s restore) and a sidecar that streams directly between boxes. A relay
  through a laptop won't do.

## Verdict

**Cross-card, cross-OS and cross-build restore works for gemma4.** Both directions restored
cleanly, and the next turn started at cached speed (35–68 tokens processed instead of 16k;
0.4–0.5 s instead of 14–24 s). The output was identical where the continuation is short. Where
reasoning is on, it drifted the way the target card's own outputs drift from each other.
Phase 0's open question is closed on the GPU side. The deciding factor is the network: over
the paths that exist today (Tailscale through a Wi-Fi Mac), moving a 678 MB file is far
slower than recomputing.

## Not measured

- gpt-oss cross-card (no gpt-oss slot file was kept by the earlier agents).
- A direct wired desktop ↔ server copy (no keys; the rules forbid ad-hoc file servers).
- The saving box's save time on this run (the files were saved by the earlier agents).

## Cleanup

The copies (`C:\Users\zaz\llama\xcard\gemma4-12b-16000.bin` and
`~/xcard/gemma4-np1-16000.bin`), the Mac's relay copy in /tmp, and the side-server logs were
deleted, along with the server's `~/xcard` (temp logs and the unit-file backup, removed after the
restore was verified byte-identical). The originals in `C:\Users\zaz\llama\slot-files\` and `~/slot-files/` are untouched.
