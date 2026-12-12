"""Pairwise conflicts between the REAL seat tips (their own history, as the union merges them), plus a control.

Usage: python -I pairs_real.py <repo-dir> <t34map.json> <out.md>
"""
import itertools
import json
import re
import subprocess
import sys

REPO, MAP, OUT = sys.argv[1], sys.argv[2], sys.argv[3]
BASE = "d9b1b9f4d544966c630abe59274f03ca865381e6"


def git(*args):
    p = subprocess.run(["git", "-C", REPO, *args], capture_output=True)
    return p.returncode, p.stdout.decode("utf-8", "replace"), p.stderr.decode("utf-8", "replace")


def merge(a, b):
    rc, out, err = git("merge-tree", "--write-tree", "--name-only", "--no-messages", a, b)
    lines = out.splitlines()
    if rc not in (0, 1) or not lines or not re.fullmatch(r"[0-9a-f]{40}", lines[0]):
        raise SystemExit("merge-tree failed %s x %s rc=%d: %s %s" % (a[:10], b[:10], rc, out[:200], err[:200]))
    return [l for l in lines[1:] if l]


seats = json.load(open(MAP, encoding="utf-8"))["seats"]

# Control 1: a merge known to conflict (RTC's pre-merge tip against master) must report it.
if "docs/ConversionStrategies-Reference/deterministic-output.md" not in merge("18b89fb03adbd1b8f9ee81cc839354955e4dd67c", BASE):
    raise SystemExit("CONTROL 1 FAILED")
# Control 2: a stacked pair with real history (DEFINED-ALIAS on MAIN-GO) must merge clean.
tips = {s["name"]: s["tip"] for s in seats}
if merge(tips["MAIN-GO"], tips["DEFINED-ALIAS"]):
    raise SystemExit("CONTROL 2 FAILED: a seat and its stack-on parent conflict")
print("controls ok")

pairs = []
for x, y in itertools.combinations(seats, 2):
    files = merge(x["tip"], y["tip"])
    if files:
        pairs.append((x["name"], y["name"], files))

with open(OUT, "w", encoding="utf-8") as f:
    f.write("# T34 pairwise conflicts between real seat tips (base %s)\n\n" % BASE[:10])
    for x, y, files in pairs:
        f.write("- %s x %s: %s\n" % (x, y, ", ".join(files)))
print("pairs", len(list(itertools.combinations(seats, 2))), "conflicting", len(pairs))
