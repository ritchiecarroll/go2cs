"""Pair each cite 7f30d0ce1c changed with R's a3ee63d387 prediction for it. Usage: python -I compare_7f30.py <repo> <json>"""
import json, os, re, subprocess, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import citeparse
sys.stdout.reconfigure(encoding="utf-8")
ASCII_SEG, WORD_SEG = r"[A-Za-z0-9_.\-/]", r"[\w.\-/]"
citeparse.CITE = re.compile(citeparse.CITE.pattern.replace(ASCII_SEG, WORD_SEG))
citeparse.PATHTOK = re.compile(citeparse.PATHTOK.pattern.replace(ASCII_SEG, WORD_SEG))
if not (citeparse.PATHTOK.pattern.startswith(WORD_SEG) and WORD_SEG in citeparse.CITE.pattern):
    raise SystemExit("the unicode arm did not apply: citeparse's path class changed")
REPO, J = sys.argv[1:3]
A, B = "a3ee63d3876e80b1d553343ea862f63477769a80", "7f30d0ce1cfbc5b9257f3dfa76a22448854ec37a"
def git(*a):
    return subprocess.run(["git", "-C", REPO, "-c", "core.quotePath=false", *a], capture_output=True).stdout.decode("utf-8", "replace")
idx = citeparse.Index(git("ls-tree", "-r", "--name-only", A).splitlines())
pred = {}
for r in json.load(open(J, encoding="utf-8"))["rows"]:
    pred[(r["doc"], r["line"], r["target"], r["a"], r["b"])] = r
H = re.compile(r"^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@")
diff = git("diff", "-U0", "--no-renames", A, B, "--", "*.md")
doc = None; olds = []; news = []; out = []
def flush():
    for (ol, ot), (nl, nt) in zip(olds, news):
        oc = idx.cites(doc, ot); nc = idx.cites(doc, nt)
        changed = [(o, n) for o, n in zip(oc, nc) if (o[2], o[3], o[4]) != (n[2], n[3], n[4])]
        if len(oc) != len(nc):
            out.append(("SHAPE", doc, ol, len(oc), len(nc)))
        for o, n in changed:
            p = pred.get((doc, ol, o[2], o[3], o[4]))
            mine = (p["verdict"] + " " + p["detail"]) if p else "NOT IN R's LIST"
            out.append(("PAIR", doc, ol, "%s:%d-%d" % (o[2].split("/")[-1], o[3], o[4]), "%d-%d" % (n[3], n[4]), mine))
for line in diff.splitlines():
    if line.startswith("+++ b/"):
        if olds: flush()
        olds, news = [], []
        doc = line[6:]
        continue
    m = H.match(line)
    if m:
        if olds: flush()
        olds, news = [], []
        o0, n0 = int(m.group(1)), int(m.group(3))
        continue
    if line.startswith("-") and not line.startswith("---"):
        olds.append((o0 + len(olds), line[1:]))
    elif line.startswith("+") and not line.startswith("+++"):
        news.append((n0 + len(news), line[1:]))
if olds: flush()
agree = 0
for row in out:
    if row[0] == "PAIR":
        exp = row[4]
        mine = row[5]
        ok = ("-> " + exp) in mine or ("-> " + exp.split("-")[0]) in mine and exp.split("-")[0] == exp.split("-")[1] or ("RELOCATED " + exp) in mine
        agree += bool(ok)
        print(("AGREE " if ok else "DIFFER") + " %s:%d %s -> %s | R: %s" % row[1:])
    else:
        print("SHAPE %s:%d old %d cites new %d" % row[1:])
print("pairs", sum(r[0] == "PAIR" for r in out), "agree", agree)
