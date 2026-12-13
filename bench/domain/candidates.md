# Candidate models

Small (3–12B) instruction models to run through the domain benchmark, at about 4 bits
per weight. Everything below was checked against the Hugging Face API on 2026-10-23
(`/api/models/<repo>` for licence, gating and downloads, `/api/models/<repo>/tree/main` for
file names, byte sizes and the LFS sha256). All repos are ungated. Nothing was downloaded.

Sizes are file sizes in bytes; GB = 10^9 bytes. The sha256 is the LFS oid, which is the
sha256 of the file itself, so `bench/models.sh` can verify downloads against it.

## Primary list (one file per model)

| Model | Repo | File | Size | sha256 | Licence |
|---|---|---|---:|---|---|
| Qwen2.5-Coder 7B Instruct | `Qwen/Qwen2.5-Coder-7B-Instruct-GGUF` (official) | `qwen2.5-coder-7b-instruct-q4_k_m.gguf` | 4,683,073,536 (4.68 GB) | `509287f78cb4d4cf6b3843734733b914b2c158e43e22a7f4bf5e963800894d3c` | Apache-2.0 |
| Qwen3.5 4B | `unsloth/Qwen3.5-4B-GGUF` | `Qwen3.5-4B-Q4_K_M.gguf` | 2,740,937,888 (2.74 GB) | `00fe7986ff5f6b463e62455821146049db6f9313603938a70800d1fb69ef11a4` | Apache-2.0 |
| Qwen3.5 9B | `unsloth/Qwen3.5-9B-GGUF` | `Qwen3.5-9B-Q4_K_M.gguf` | 5,680,522,464 (5.68 GB) | `03b74727a860a56338e042c4420bb3f04b2fec5734175f4cb9fa853daf52b7e8` | Apache-2.0 |
| Gemma 4 E4B (official QAT) | `google/gemma-4-E4B-it-qat-q4_0-gguf` (official) | `gemma-4-E4B_q4_0-it.gguf` | 5,154,941,280 (5.15 GB) | `676c35070db6dbe52f93e9c864ee0fba4eddea94b9c875d9cb10daff453fbaee` | Apache-2.0 |
| Phi-4-mini-instruct (3.8B) | `unsloth/Phi-4-mini-instruct-GGUF` | `Phi-4-mini-instruct-Q4_K_M.gguf` | 2,491,874,272 (2.49 GB) | `88c00229914083cd112853aab84ed51b87bdf6b9ce42f532d8c85c7c63b1730a` | MIT |
| IBM Granite 4.1 8B | `ibm-granite/granite-4.1-8b-GGUF` (official) | `granite-4.1-8b-Q4_K_M.gguf` | 5,347,914,400 (5.35 GB) | `ed902ac9eb6adce5a90c6a08c8ea201b50e23fdc5976d1cd0362006afac5309e` | Apache-2.0 |
| SmolLM3 3B | `ggml-org/SmolLM3-3B-GGUF` | `SmolLM3-Q4_K_M.gguf` | 1,915,305,312 (1.92 GB) | `8334b850b7bd46238c16b0c550df2138f0889bf433809008cc17a8b05761863e` | Apache-2.0 |

## Additions worth running

These were not on the original list but are current, popular, and in the size range.

| Model | Repo | File | Size | sha256 | Licence | Why |
|---|---|---|---:|---|---|---|
| Ornith 1.5 9B | `ornith-ai/Ornith-1.5-9B-GGUF` (official) | `Ornith-1.5-9B-Q4_K_M.gguf` | 5,780,090,816 (5.78 GB) | `70c112196e0b7023803c9762752e46d29e612a92c83f995bc3ba1ceb07e8fab6` | MIT | Most-downloaded small GGUF on HF right now (~5.0M). Built on Qwen3.5/Gemma 4 with RL post-training; its model card claims large coding gains over Qwen3.5-9B (vendor numbers, unverified). |
| Gemma 4 12B (official QAT) | `google/gemma-4-12B-it-qat-q4_0-gguf` (official) | `gemma-4-12b-it-qat-q4_0.gguf` | 6,975,879,296 (6.98 GB) | `93567e57a8fe10b23569b9d9ec38cd005deedf71e29477c421a4b83f418a538b` | Apache-2.0 | At the top of the size range, and already in `bench/models.sh` (same sha256). Use it as the "largest dense" reference point. |
| Ministral 3 8B Instruct 2512 | `mistralai/Ministral-3-8B-Instruct-2512-GGUF` (official) | `Ministral-3-8B-Instruct-2512-Q4_K_M.gguf` | 5,198,911,904 (5.20 GB) | `33e7a72cf5e6e2cfc2f2847075acc013d68bba023e35310cef86b5cf8fdca761` | Apache-2.0 | Official GGUF from a different model family (not Qwen-derived) gives the comparison more variety. |

LFM2.5-8B-A1B (`LiquidAI/LFM2.5-8B-A1B-GGUF`, `LFM2.5-8B-A1B-Q4_K_M.gguf`, 5,155,564,768 bytes,
sha256 `4923ec14f06b968b74d663e5949867d2d9c3bf13a20b8be1a9f9af39989b2bb0`, LFM Open License
v1.0 rather than OSI) is already in the lab's model list. It's a 1B-active MoE, so it's much faster
than the dense models. Add it if you want a speed/quality point.

## Alternates (same weights, other quantizers)

| Model | Repo | File | Size | sha256 |
|---|---|---|---:|---|
| Qwen2.5-Coder 7B | `bartowski/Qwen2.5-Coder-7B-Instruct-GGUF` | `Qwen2.5-Coder-7B-Instruct-Q4_K_M.gguf` | 4,683,074,336 | `1664fccab734674a50763490a8c6931b70e3f2f8ec10031b54806d30e5f956b6` |
| Qwen3.5 4B | `bartowski/Qwen_Qwen3.5-4B-GGUF` | `Qwen_Qwen3.5-4B-Q4_K_M.gguf` | 3,013,027,808 | `13c16f426047e2de38cd075bdade4a7bcbc8c774384876f677740cda65f8a983` |
| Qwen3.5 9B | `bartowski/Qwen_Qwen3.5-9B-GGUF` | `Qwen_Qwen3.5-9B-Q4_K_M.gguf` | 6,169,341,984 | `d784ce9eda1a5a7b51e8f705a9e6310844bf4f173654d115823c775fdea56d43` |
| Gemma 4 E4B (non-QAT) | `unsloth/gemma-4-E4B-it-GGUF` | `gemma-4-E4B-it-Q4_K_M.gguf` | 4,977,171,584 | `85a896a047553e842f25297ee5b031d64ff30147d9c4af17b1e4b394cd1fab87` |
| Gemma 4 E4B (non-QAT) | `ggml-org/gemma-4-E4B-it-GGUF` | `gemma-4-E4B-it-Q4_0.gguf` | 4,590,807,392 | `a555b900214b477d8880e7832e0b8925e139b0159640036b09fe472b6f2097f2` |
| Phi-4-mini | `bartowski/microsoft_Phi-4-mini-instruct-GGUF` | `microsoft_Phi-4-mini-instruct-Q4_K_M.gguf` | 2,491,874,688 | `01999f17c39cc3074afae5e9c539bc82d45f2dd7faa3917c66cbef76fce8c0c2` |
| Granite 4.1 8B | `unsloth/granite-4.1-8b-GGUF` | `granite-4.1-8b-Q4_K_M.gguf` | 5,347,915,136 | `0f45c1af986e9900bb3b6ba46a25937e1bb80426935bc242d88c9ca90e9f5c88` |

The official Qwen2.5-Coder repo also ships the Q4_K_M split into two parts
(`...-q4_k_m-00001-of-00002.gguf` and `...-00002-of-00002.gguf`). Use the single file above.

## Names that do not exist

The Hugging Face API returns 401 for a repo that doesn't exist (or is private). Each of these
names was queried and none exists. They are the obvious guesses, and the kind of name
that roundups and model-generated lists tend to cite:

- `Qwen/Qwen3.5-4B-GGUF`, `Qwen/Qwen3.5-9B-GGUF`: Qwen published no first-party GGUF for
  the small Qwen3.5 models. `ggml-org/Qwen3.5-4B-GGUF` and `ggml-org/Qwen3.5-9B-GGUF` don't
  exist either. Use unsloth or bartowski.
- `Qwen/Qwen3.5-7B`, `Qwen/Qwen3.5-8B`, `Qwen/Qwen3.5-7B-Instruct`: Qwen3.5 comes in 0.8B, 2B,
  4B, 9B, 27B, 35B-A3B, 122B-A10B and 397B-A17B, so there is no 7B or 8B. The instruct repos
  are just `Qwen/Qwen3.5-4B` and `Qwen/Qwen3.5-9B`, with no "-Instruct" suffix.
- `Qwen/Qwen3.5-Coder-7B-Instruct`: there is no Qwen3.5 Coder. The current Qwen coders are
  `Qwen3-Coder-30B-A3B` and `Qwen3-Coder-Next`, both too big for this range. No first-party Qwen3.6 or
  Qwen3.8 text model exists below 27B either: Qwen3.8 is 27B, Flash-Next (about 180B) and 2.4T-A95B.
- `google/gemma-4-E4B-it-GGUF`, `google/gemma-4-4b-it`: Google's only GGUF for E4B is the
  QAT one (`google/gemma-4-E4B-it-qat-q4_0-gguf`). The model is named "E4B", not "4b".
- `ibm-granite/granite-4.1-8b-instruct` and `ibm-granite/granite-4.1-8b-instruct-GGUF`: the
  instruct model is just `ibm-granite/granite-4.1-8b` (the base is `-base`).
  `ibm-granite/granite-4.0-8b-instruct` doesn't exist either.
- `microsoft/Phi-4-mini-instruct-gguf` / `-GGUF`: Microsoft published no first-party GGUF for
  Phi-4-mini, unlike Phi-3-mini.
- `HuggingFaceTB/SmolLM3-3B-Instruct`, `HuggingFaceTB/SmolLM3-3B-GGUF`: the instruct model
  is `HuggingFaceTB/SmolLM3-3B`, and its GGUF lives at `ggml-org/SmolLM3-3B-GGUF`.

## Notes for running them

- **Thinking modes.** Qwen3.5, SmolLM3 and probably Ornith (Qwen3.5-derived) reason before
  answering by default. Either give them room with `run.py --think-budget 8192`, or compare
  everyone without thinking using `--no-think` (sends `chat_template_kwargs.enable_thinking=false`).
  Run both if there's time, and say in the report which one you used. llama-server needs `--jinja`.
- **Quant mismatch.** The Gemma rows are Google's QAT Q4_0. The rest are post-training
  Q4_K_M. QAT Q4_0 is the better build for Gemma, which is why it's listed, but its file is
  larger than a Q4_K_M of the same model.
- **Gemma 4 E4B file size.** The file is 5.15 GB even though only about 4B parameters are
  "effective": the per-layer embedding tables are counted in the file. Expect VRAM close to that
  of an 8B model.
- **Downloads.** Downloads were counted on 2026-10-23. The Ornith claims come from its own model card.
