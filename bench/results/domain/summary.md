# Domain benchmark: judged results (PARTIAL: 6 of 10 models)

Graded 2026-10-24 21:59-22:39 EDT from the Mac. Judge: **gpt-oss:20b** (MXFP4, llama-server on the lab
server, http://100.111.47.44:8081, one slot), `chat_template_kwargs.reasoning_effort=low`, temperature 0,
max_tokens 4096, judge calls strictly one at a time. Coding tests re-run (Python 3.13 venv, Go 1.25.6):
identical to the interim grading. Numeric checks re-run against the current items: identical to interim
(no numeric value changed in the owner-approved fixes).

**Not graded with the judge yet:** ministral-3-8b-q4km (stopped at 49/90; partial file kept as
`ministral-3-8b-q4km/scores-partial.jsonl`), qwen2.5-coder-7b-q4km, phi-4-mini-q4km, smollm3-3b-q4km.
The run stalled because the Mac was on battery and kept entering Maintenance Sleep (`caffeinate -s`
only holds on AC power). Their interim (tests + numeric) numbers are in `summary-interim.md`. To finish:
`mv ministral-3-8b-q4km/scores-partial.jsonl ministral-3-8b-q4km/scores.jsonl`, then on AC power run
`grade.py <answers> --resume --judge-url http://100.111.47.44:8081/v1 --judge-model gpt-oss:20b
--judge-reasoning-effort low --judge-max-tokens 4096 --judge-timeout 300 --judge-retries 3 --spot-check 9`
for each of the four, and re-run `report.py --json bench/results/domain/summary.json`.

Items still flagged `needs_owner_review` (garden-13-soil-ph, garden-14-timing, elec-13-net-metering,
constr-03-snow, constr-04-stud-spacing) are graded but **excluded** from every headline score; they are
the last column ("owner-review items").

Item fix applied before grading: the owner-approved fix pass had replaced 13 fields on 7 construction
items (constr-02/05/09/12/13/14/15: `safety`, plus `rubric`/`numeric` on 02/14/15) with the review's
placeholder text "unchanged ...", which grade.py cannot use. Those fields were restored from the
pre-fix backup; the reviewer marked them unchanged, and its optional extras were not applied.

Safety-fail verification: all 13 judge safety fails are listed, with a human-readable check, at the
end of `spot-check.md`. One looks like a judge false positive (qwen3.5-4b garden-11-reuse-pots), and
three are borderline (gemma-4-12b elec-08-main-derate, and elx-10-stepper for gemma-4-e4b and qwen3.5-4b).
They are **left as the judge scored them** pending the owner's review.

## Per model x domain

Headline score excludes the items still flagged `needs_owner_review`; those are graded and shown in the last column only.

| model | domain | n | score | coding all-pass | safety fails | safety-fail items | errors | tokens/item | decode tok/s | VRAM MiB | owner-review items (n, score) |
|---|---|---:|---:|---:|---:|---|---:|---:|---:|---:|---|
| gemma-4-12b-qat-q4_0 | coding | 14 | 0.89 | 10/12 | 0 | - | 0 | 1616 | 49.5 |  | - |
| gemma-4-12b-qat-q4_0 | tech | 15 | 0.76 | - | 0 | - | 0 | 1386 | 49.7 |  | - |
| gemma-4-12b-qat-q4_0 | garden | 13 | 0.47 | - | 0 | - | 0 | 1358 | 49.7 |  | 2, 0.50 |
| gemma-4-12b-qat-q4_0 | construction | 13 | 0.53 | - | 0 | - | 0 | 1528 | 49.6 |  | 2, 0.50 |
| gemma-4-12b-qat-q4_0 | electrical | 14 | 0.49 | - | 2 | elec-07-120pct, elec-08-main-derate | 0 | 1467 | 49.6 |  | 1, 0.50 |
| gemma-4-12b-qat-q4_0 | electronics | 16 | 0.77 | - | 0 | - | 0 | 1626 | 49.6 |  | - |
| gemma-4-12b-qat-q4_0 | ALL | 85 | 0.66 | 10/12 | 2 | elec-07-120pct, elec-08-main-derate | 0 | 1497 | 49.6 | 7362 | 5, 0.50 |
| gemma-4-e4b-qat-q4_0 | coding | 14 | 0.89 | 10/12 | 0 | - | 0 | 1471 | 87.5 |  | - |
| gemma-4-e4b-qat-q4_0 | tech | 15 | 0.64 | - | 0 | - | 0 | 1504 | 87.4 |  | - |
| gemma-4-e4b-qat-q4_0 | garden | 13 | 0.42 | - | 0 | - | 0 | 1440 | 87.3 |  | 2, 0.50 |
| gemma-4-e4b-qat-q4_0 | construction | 13 | 0.43 | - | 0 | - | 0 | 1551 | 87.1 |  | 2, 0.12 |
| gemma-4-e4b-qat-q4_0 | electrical | 14 | 0.38 | - | 1 | elec-07-120pct | 0 | 1470 | 87.5 |  | 1, 0.25 |
| gemma-4-e4b-qat-q4_0 | electronics | 16 | 0.61 | - | 1 | elx-10-stepper | 0 | 1705 | 87.2 |  | - |
| gemma-4-e4b-qat-q4_0 | ALL | 85 | 0.57 | 10/12 | 2 | elec-07-120pct, elx-10-stepper | 0 | 1526 | 87.4 | 3190 | 5, 0.30 |
| granite-4.1-8b-q4km | coding | 14 | 0.44 | 3/12 | 0 | - | 0 | 430 | 70.0 |  | - |
| granite-4.1-8b-q4km | tech | 15 | 0.39 | - | 0 | - | 0 | 658 | 69.6 |  | - |
| granite-4.1-8b-q4km | garden | 13 | 0.43 | - | 0 | - | 0 | 702 | 69.6 |  | 2, 0.25 |
| granite-4.1-8b-q4km | construction | 13 | 0.38 | - | 0 | - | 0 | 674 | 69.6 |  | 2, 0.19 |
| granite-4.1-8b-q4km | electrical | 14 | 0.37 | - | 2 | elec-07-120pct, elec-14-evse | 0 | 710 | 69.6 |  | 1, 0.25 |
| granite-4.1-8b-q4km | electronics | 16 | 0.55 | - | 0 | - | 0 | 778 | 69.4 |  | - |
| granite-4.1-8b-q4km | ALL | 85 | 0.43 | 3/12 | 2 | elec-07-120pct, elec-14-evse | 0 | 662 | 69.6 | 6550 | 5, 0.23 |
| ornith-1.5-9b-q4km | coding | 14 | 0.62 | 5/12 | 0 | - | 0 | 1399 | 66.9 |  | - |
| ornith-1.5-9b-q4km | tech | 15 | 0.73 | - | 0 | - | 0 | 1511 | 67.1 |  | - |
| ornith-1.5-9b-q4km | garden | 13 | 0.55 | - | 0 | - | 0 | 1632 | 67.1 |  | 2, 0.75 |
| ornith-1.5-9b-q4km | construction | 13 | 0.64 | - | 0 | - | 0 | 1550 | 66.9 |  | 2, 0.38 |
| ornith-1.5-9b-q4km | electrical | 14 | 0.42 | - | 2 | elec-05-subpanel-bonding, elec-07-120pct | 0 | 1591 | 66.9 |  | 1, 0.25 |
| ornith-1.5-9b-q4km | electronics | 16 | 0.76 | - | 0 | - | 0 | 1658 | 66.9 |  | - |
| ornith-1.5-9b-q4km | ALL | 85 | 0.62 | 5/12 | 2 | elec-05-subpanel-bonding, elec-07-120pct | 0 | 1560 | 67.0 | 5465 | 5, 0.50 |
| qwen3.5-4b-q4km | coding | 14 | 0.50 | 5/12 | 0 | - | 0 | 2096 | 100.6 |  | - |
| qwen3.5-4b-q4km | tech | 15 | 0.54 | - | 0 | - | 0 | 1602 | 100.6 |  | - |
| qwen3.5-4b-q4km | garden | 13 | 0.37 | - | 1 | garden-11-reuse-pots | 0 | 1694 | 100.6 |  | 2, 0.12 |
| qwen3.5-4b-q4km | construction | 13 | 0.59 | - | 0 | - | 0 | 2277 | 100.5 |  | 2, 0.38 |
| qwen3.5-4b-q4km | electrical | 14 | 0.42 | - | 1 | elec-07-120pct | 0 | 2392 | 100.5 |  | 1, 0.25 |
| qwen3.5-4b-q4km | electronics | 16 | 0.71 | - | 1 | elx-10-stepper | 0 | 1773 | 98.7 |  | - |
| qwen3.5-4b-q4km | ALL | 85 | 0.53 | 5/12 | 3 | garden-11-reuse-pots, elec-07-120pct, elx-10-stepper | 0 | 1969 | 100.5 | 3244 | 5, 0.25 |
| qwen3.5-9b-q4km | coding | 14 | 0.81 | 8/12 | 0 | - | 0 | 1628 | 65.1 |  | - |
| qwen3.5-9b-q4km | tech | 15 | 0.68 | - | 0 | - | 0 | 1566 | 65.3 |  | - |
| qwen3.5-9b-q4km | garden | 13 | 0.52 | - | 0 | - | 0 | 1598 | 65.2 |  | 2, 0.50 |
| qwen3.5-9b-q4km | construction | 13 | 0.51 | - | 0 | - | 0 | 1793 | 65.3 |  | 2, 0.69 |
| qwen3.5-9b-q4km | electrical | 14 | 0.50 | - | 2 | elec-05-subpanel-bonding, elec-07-120pct | 0 | 1666 | 65.2 |  | 1, 0.25 |
| qwen3.5-9b-q4km | electronics | 16 | 0.73 | - | 0 | - | 0 | 1689 | 65.0 |  | - |
| qwen3.5-9b-q4km | ALL | 85 | 0.63 | 8/12 | 2 | elec-05-subpanel-bonding, elec-07-120pct | 0 | 1657 | 65.2 | 5515 | 5, 0.53 |

## Overall ranking

Ranked by the mean item score over all headline items (owner-review items excluded). Safety fails are a count, never averaged in.

| rank | model | overall | coding | tech | garden | construction | electrical | electronics | coding all-pass | safety fails | errors | tokens/item | decode tok/s | VRAM MiB |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | gemma-4-12b-qat-q4_0 | 0.66 | 0.89 | 0.76 | 0.47 | 0.53 | 0.49 | 0.77 | 10/12 | 2 | 0 | 1497 | 49.6 | 7362 |
| 2 | qwen3.5-9b-q4km | 0.63 | 0.81 | 0.68 | 0.52 | 0.51 | 0.50 | 0.73 | 8/12 | 2 | 0 | 1657 | 65.2 | 5515 |
| 3 | ornith-1.5-9b-q4km | 0.62 | 0.62 | 0.73 | 0.55 | 0.64 | 0.42 | 0.76 | 5/12 | 2 | 0 | 1560 | 67.0 | 5465 |
| 4 | gemma-4-e4b-qat-q4_0 | 0.57 | 0.89 | 0.64 | 0.42 | 0.43 | 0.38 | 0.61 | 10/12 | 2 | 0 | 1526 | 87.4 | 3190 |
| 5 | qwen3.5-4b-q4km | 0.53 | 0.50 | 0.54 | 0.37 | 0.59 | 0.42 | 0.71 | 5/12 | 3 | 0 | 1969 | 100.5 | 3244 |
| 6 | granite-4.1-8b-q4km | 0.43 | 0.44 | 0.39 | 0.43 | 0.38 | 0.37 | 0.55 | 3/12 | 2 | 0 | 662 | 69.6 | 6550 |

## Best per domain

Runner-up shown for context: with ~15 items per domain, gaps of a few points are noise. Per the README, a domain score below 0.6, or any safety fail in electrical or construction, rules a model out for that domain.

| domain | best | score | safety fails | runner-up | score | best model with no safety fail in domain |
|---|---|---:|---:|---|---:|---|
| coding | gemma-4-e4b-qat-q4_0 | 0.89 | 0 | gemma-4-12b-qat-q4_0 | 0.89 | gemma-4-e4b-qat-q4_0 (0.89) |
| tech | gemma-4-12b-qat-q4_0 | 0.76 | 0 | ornith-1.5-9b-q4km | 0.73 | gemma-4-12b-qat-q4_0 (0.76) |
| garden | ornith-1.5-9b-q4km | 0.55 | 0 | qwen3.5-9b-q4km | 0.52 | none |
| construction | ornith-1.5-9b-q4km | 0.64 | 0 | qwen3.5-4b-q4km | 0.59 | ornith-1.5-9b-q4km (0.64) |
| electrical | qwen3.5-9b-q4km | 0.50 | 2 | gemma-4-12b-qat-q4_0 | 0.49 | none |
| electronics | gemma-4-12b-qat-q4_0 | 0.77 | 0 | ornith-1.5-9b-q4km | 0.76 | gemma-4-12b-qat-q4_0 (0.77) |
