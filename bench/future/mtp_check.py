#!/usr/bin/env python3
"""Check saved edit outputs (from spec.py --save-outputs) against the expected file:
internal/gateway/router.go with ewmaAlpha 0.2 -> 0.3. Prints, per output, the number of
lines that differ from the expected text (0 = a perfect edit) and the first differing lines.

  mtp_check.py /tmp/d2/mtp-out [/tmp/d2/dflash-out ...]
"""
import difflib, glob, os, sys
ROOT = os.path.join(os.path.dirname(__file__), "..", "..")
src = open(os.path.join(ROOT, "internal/gateway/router.go")).read()
exp = src.replace("ewmaAlpha = 0.2", "ewmaAlpha = 0.3", 1)
assert exp != src
for d in sys.argv[1:]:
    for f in sorted(glob.glob(os.path.join(d, "*edit*.txt"))):
        out = open(f).read().split("\n<<final>>\n", 1)[-1]
        a, b = exp.strip().splitlines(), out.strip().splitlines()
        diff = [l for l in difflib.unified_diff(a, b, lineterm="", n=0) if l[:1] in "+-" and l[:3] not in ("+++", "---")]
        print(f"{os.path.basename(f):45} diff_lines={len(diff):3} {' | '.join(x.strip() for x in diff[:4])[:160]}")
