"""Writes union_cites.md from union_cites.json. Usage: python -I union_report.py <json> <out.md>"""
import collections
import json
import sys

d = json.load(open(sys.argv[1], encoding="utf-8"))
rows = d["rows"]


def rng(a, b):
    return str(a) if a == b else "%d-%d" % (a, b)


def line(r):
    t = r["target"].replace("src/go2cs/", "")
    ref = "" if r["origin"] == "master" else " (written at %s)" % r["ref"][:10]
    return "- %s:%d -> %s:%s%s: %s %s" % (r["doc"], r["line"], t, rng(r["a"], r["b"]), " #" if r["hashed"] else "", r["verdict"],
                                         (r["detail"] + ref).strip())


bad = [r for r in rows if r["verdict"] in ("MOVED", "EDITED", "FILE GONE")]
live = [r for r in bad if r["live"]]
rec = [r for r in bad if not r["live"]]
pre = [r for r in rows if r["verdict"] == "PRE-BROKEN"]
with open(sys.argv[2], "w", encoding="utf-8") as f:
    w = f.write
    w("# T34 union: cites that no longer resolve (union %s, base %s)\n\n" % (d["union"][:10], d["base"][:10]))
    c = collections.Counter((r["live"], r["origin"], r["verdict"]) for r in rows)
    w("Cites judged: %d. By page class, origin and verdict:\n\n" % len(rows))
    w("| class | origin | verdict | cites |\n|---|---|---|---|\n")
    for k in sorted(c):
        w("| %s | %s | %s | %d |\n" % ("live" if k[0] else "record", k[1], k[2], c[k]))
    w("\nmaster = the union carries the doc line unchanged from the base, judged from the base. added = a line T34 added or\n"
      "changed, judged from the commit blame names for it. Records (docs/phase4, docs/doctrine, docs/validation/<ver>) are\n"
      "point-in-time and not re-cited; they are listed for completeness.\n\n")
    for title, sel in (("1. Live pages, lines T34 added: stale at the union", [r for r in live if r["origin"] == "added"]),
                       ("2. Live pages, lines master had: T34 moved what they cite", [r for r in live if r["origin"] == "master"]),
                       ("3. Records, lines T34 added: stale at the union", [r for r in rec if r["origin"] == "added"]),
                       ("4. Records, lines master had: T34 moved what they cite", [r for r in rec if r["origin"] == "master"]),
                       ("5. PRE-BROKEN: already past the target's end in the tree they were written on (not T34's)", pre)):
        w("## %s (%d)\n\n" % (title, len(sel)))
        for r in sorted(sel, key=lambda r: (r["doc"], r["line"], r["a"])):
            w(line(r) + "\n")
        w("\n")
print("live", len(live), "record", len(rec), "pre", len(pre))
