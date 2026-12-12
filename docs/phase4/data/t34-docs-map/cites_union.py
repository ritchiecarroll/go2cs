"""Summarise cite movement for the union: group seats into families that share seat commits, so a stacked seat's
shift of its parent's lines is not counted twice, then list each cite moved by two or more families (the union must
re-cite it) and each cite one family moved without re-citing it.

Usage: python -I cites_union.py <repo-dir> <t34map.json> <out.md>
"""
import collections
import json
import subprocess
import sys

REPO, MAP, OUT = sys.argv[1], sys.argv[2], sys.argv[3]
BASE = "d9b1b9f4d544966c630abe59274f03ca865381e6"


def git(*args):
    p = subprocess.run(["git", "-C", REPO, *args], capture_output=True)
    return p.returncode, p.stdout.decode("utf-8", "replace").strip()


data = json.load(open(MAP, encoding="utf-8"))
seats = data["seats"]
names = [s["name"] for s in seats]
tip = {s["name"]: s["tip"] for s in seats}

# Two seats share a family when their merge base is a commit master does not contain (a shared seat commit).
parent = {n: n for n in names}


def find(n):
    while parent[n] != n:
        n = parent[n]
    return n


for i, x in enumerate(names):
    for y in names[i + 1:]:
        _, mbs = git("merge-base", "--all", tip[x], tip[y])
        if any(git("merge-base", "--is-ancestor", mb, BASE)[0] != 0 for mb in mbs.split()):
            parent[find(y)] = find(x)

families = collections.defaultdict(list)
for n in names:
    families[find(n)].append(n)
fam_of = {n: find(n) for n in names}

need_recite, stale_single, edited = [], [], []
for entry in data["union"]:
    doc, line, target, a, b = entry["key"]
    movers = entry["movers"]  # [name, kind, off, recited]
    by_fam = collections.defaultdict(list)
    for n, kind, off, rec in movers:
        by_fam[fam_of[n]].append((n, kind, off, rec))
    cite = "%s:%d -> %s:%s" % (doc, line, target.replace("src/go2cs/", ""), a if a == b else "%d-%d" % (a, b))
    fams = []
    for f, ms in by_fam.items():
        # the family's effect: its largest member's (a leaf carries its parents' changes too)
        n, kind, off, rec = max(ms, key=lambda m: abs(m[2] or 0))
        fams.append((n, kind, off, any(m[3] for m in ms)))
    if any(k == "edited" for _, k, _, _ in fams):
        edited.append((cite, fams))
    if len(fams) >= 2:
        need_recite.append((cite, fams))
    elif not fams[0][3]:
        stale_single.append((cite, fams))


def fmt(fams):
    return "; ".join("%s %s%s" % (n, k if k != "shift" else "%+d" % o, " re-cited" if r else "") for n, k, o, r in fams)


with open(OUT, "w", encoding="utf-8") as f:
    f.write("# T34 cites the union re-cites (base %s)\n\n" % BASE[:10])
    f.write("## Families (seats sharing seat commits)\n")
    for root, ms in families.items():
        if len(ms) > 1:
            f.write("- %s\n" % ", ".join(ms))
    f.write("\n## A. Cites moved by 2+ families: the union re-cites these (%d)\n" % len(need_recite))
    for c, fams in sorted(need_recite):
        f.write("- %s: %s\n" % (c, fmt(fams)))
    f.write("\n## B. Cites one family moved and did not re-cite (%d)\n" % len(stale_single))
    for c, fams in sorted(stale_single):
        f.write("- %s: %s\n" % (c, fmt(fams)))
    f.write("\n## C. Cites whose cited lines a seat edited (re-read, not just re-number) (%d)\n" % len(edited))
    for c, fams in sorted(edited):
        f.write("- %s: %s\n" % (c, fmt(fams)))
print("families", sum(1 for ms in families.values() if len(ms) > 1), "A", len(need_recite), "B", len(stale_single), "C", len(edited))
