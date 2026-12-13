"""Cites that no longer resolve at the T34 union: a second derivation beside COORD's own pass.

Every cite in every tracked .md at the union U is judged against the tree its doc line was written on:
  - a doc line the union carries unchanged from master BASE -> reference tree BASE;
  - a doc line the union added or changed -> the commit `git blame` names for it at U.
The cite is parsed and resolved in that reference tree (citeparse, unchanged), and its cited lines are followed
from the reference tree into U with `git diff -U0`:
  OK          the cited lines are untouched and in place;
  MOVED k     the lines are intact, k lines lower (or higher) at U;
  EDITED      a change touches the cited lines; the cited text is then searched for at U, giving
              RELOCATED n-m (one exact match), AMBIGUOUS (several) or TEXT GONE (none);
  FILE GONE   the target is not tracked at U;
  PRE-BROKEN  the range already ran past the target's end in the reference tree (written broken, not moved).
Read-only: git objects only, no ref, no worktree.

Usage: python -I union_cites.py <repo> <union-sha> <base-sha> <out-dir>
Set CITEPARSE_UNICODE=1 to let a path segment hold any word character (the golib heap box files are named with a
non-ASCII letter); both result tables were made with it set.
"""
import collections
import json
import os
import re
import subprocess
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import citeparse  # noqa: E402

if os.environ.get("CITEPARSE_UNICODE") == "1":
    # Arm: let a path segment hold any word character (the golib heap box files are named ж.cs, ж.PointerExtensions.cs).
    ASCII_SEG, WORD_SEG = r"[A-Za-z0-9_.\-/]", r"[\w.\-/]"
    citeparse.CITE = re.compile(citeparse.CITE.pattern.replace(ASCII_SEG, WORD_SEG))
    citeparse.PATHTOK = re.compile(citeparse.PATHTOK.pattern.replace(ASCII_SEG, WORD_SEG))
    if not (citeparse.PATHTOK.pattern.startswith(WORD_SEG) and WORD_SEG in citeparse.CITE.pattern):
        raise SystemExit("the unicode arm did not apply: citeparse's path class changed")
    print("arm: unicode path segments", citeparse.PATHTOK.pattern[:20])

REPO, U, BASE, OUT = sys.argv[1:5]


def git(*args, ok=(0,)):
    # core.quotePath=false: ls-tree and diff --name-only otherwise octal-quote non-ASCII paths (the golib ж*.cs files),
    # and a quoted name never resolves.
    p = subprocess.run(["git", "-C", REPO, "-c", "core.quotePath=false", *args], capture_output=True)
    if p.returncode not in ok:
        raise SystemExit("git %s rc=%d: %s" % (" ".join(args[:4]), p.returncode, p.stderr.decode("utf-8", "replace")[:300]))
    return p.stdout.decode("utf-8", "replace")


U = git("rev-parse", "--verify", U + "^{commit}").strip()
BASE = git("rev-parse", "--verify", BASE + "^{commit}").strip()
RECORD = re.compile(r"^docs/(phase4|doctrine)/|^docs/validation/\d+(\.\d+)+/")
HUNK = re.compile(r"^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@")

_tracked = {}


def tracked(rev):
    if rev not in _tracked:
        _tracked[rev] = git("ls-tree", "-r", "--name-only", rev).splitlines()
    return _tracked[rev]


_index = {}


def index(rev):
    if rev not in _index:
        _index[rev] = citeparse.Index(tracked(rev))
    return _index[rev]


_blob = {}
_cat = subprocess.Popen(["git", "-C", REPO, "cat-file", "--batch"], stdin=subprocess.PIPE, stdout=subprocess.PIPE)


def lines_of(rev, path):
    k = (rev, path)
    if k not in _blob:
        _cat.stdin.write(("%s:%s\n" % (rev, path)).encode("utf-8"))
        _cat.stdin.flush()
        head = _cat.stdout.readline().decode("utf-8", "replace").split()
        if len(head) != 3 or head[1] != "blob":
            raise SystemExit("cat-file: no blob for %s:%s (%r)" % (rev[:10], path, head))
        data = _cat.stdout.read(int(head[2]))
        _cat.stdout.read(1)
        text = data.decode("utf-8", "replace").split("\n")
        if text and text[-1] == "":
            text.pop()
        _blob[k] = text
    return _blob[k]


def hunks(a, b, path):
    out = git("diff", "-U0", "--no-color", "--no-renames", a, b, "--", path)
    hs = []
    for line in out.splitlines():
        m = HUNK.match(line)
        if m:
            hs.append((int(m.group(1)), int(m.group(2) or 1), int(m.group(3)), int(m.group(4) or 1)))
    return hs


_hcache = {}


CHANGED_FROM_BASE = None


def target_hunks(ref, path):
    if ref == BASE and path not in CHANGED_FROM_BASE:
        return []
    k = (ref, path)
    if k not in _hcache:
        _hcache[k] = hunks(ref, U, path)
    return _hcache[k]


def effect(hs, a, b):
    """Same rule as t34map.effect: ('edited', None), ('shift', k) or (None, 0)."""
    off = 0
    for os_, ol, ns, nl in hs:
        if ol == 0:
            if os_ < a:
                off += nl
            elif a <= os_ < b:
                return ("edited", None)
        else:
            end = os_ + ol - 1
            if end < a:
                off += nl - ol
            elif os_ <= b:
                return ("edited", None)
    return ("shift", off) if off else (None, 0)


def new_to_old(hs, i):
    """Old line for new line i, or None when i is an added/changed line."""
    off = 0
    for os_, ol, ns, nl in hs:
        if nl and ns <= i <= ns + nl - 1:
            return None
        if (nl and ns + nl - 1 < i) or (nl == 0 and ns < i):
            off += ol - nl
    return i + off


def norm(s):
    return " ".join(s.split())


def judge(ref, target, a, b):
    if target not in set(tracked(U)):
        return ("FILE GONE", "")
    ref_lines = lines_of(ref, target)
    if b > len(ref_lines):
        return ("PRE-BROKEN", "%s has %d lines at the reference" % (target, len(ref_lines)))
    kind, k = effect(target_hunks(ref, target), a, b)
    if kind is None:
        return ("OK", "")
    if kind == "shift":
        return ("MOVED", "%+d -> %s" % (k, a + k if a == b else "%d-%d" % (a + k, b + k)))
    want = [norm(x) for x in ref_lines[a - 1:b]]
    have = [norm(x) for x in lines_of(U, target)]
    n = b - a + 1
    hits = [j + 1 for j in range(len(have) - n + 1) if have[j:j + n] == want]
    if len(hits) == 1:
        h = hits[0]
        return ("EDITED", "RELOCATED %s" % (h if n == 1 else "%d-%d" % (h, h + n - 1)) + (" (in place)" if h == a else ""))
    if hits:
        return ("EDITED", "AMBIGUOUS %d matches" % len(hits))
    return ("EDITED", "TEXT GONE")


docs = [p for p in tracked(U) if p.endswith(".md")]
base_set = set(tracked(BASE))
CHANGED_FROM_BASE = set(git("diff", "--name-only", "--no-renames", BASE, U).splitlines())
rows = []
blamed_lines = 0
_anc = {}
for doc in docs:
    text = lines_of(U, doc)
    if doc in base_set and doc not in CHANGED_FROM_BASE:
        dh = []
    elif doc in base_set:
        dh = hunks(BASE, U, doc)
    else:
        dh = None  # new file: every line is added
    added = []
    for i, line in enumerate(text, 1):
        if not citeparse.CITE.search(line):
            continue
        old = new_to_old(dh, i) if dh is not None else None
        if old is not None:
            for c in index(BASE).cites(doc, line):
                rows.append((doc, i, BASE, c[2], c[3], c[4], c[5]))
        else:
            added.append(i)
    # blame the added cite-bearing lines, one -L per line run
    runs, cur = [], None
    for i in added:
        if cur and i == cur[1] + 1:
            cur[1] = i
        else:
            cur = [i, i]
            runs.append(cur)
    if runs:
        largs = []
        for a, b in runs:
            largs += ["-L", "%d,%d" % (a, b)]
        out = git("blame", "--porcelain", *largs, U, "--", doc)
        for hl in out.splitlines():
            m = re.match(r"^([0-9a-f]{40}) \d+ (\d+)", hl)
            if not m:
                continue
            ref, i = m.group(1), int(m.group(2))
            blamed_lines += 1
            if ref not in _anc:
                _anc[ref] = subprocess.run(["git", "-C", REPO, "merge-base", "--is-ancestor", ref, BASE]).returncode == 0
            if _anc[ref]:
                ref = BASE  # blame aligned the line to master history: the line is master's, judge it from BASE
            for c in index(ref).cites(doc, text[i - 1]):
                rows.append((doc, i, ref, c[2], c[3], c[4], c[5]))

results = []
for doc, i, ref, target, a, b, hashed in rows:
    verdict, detail = judge(ref, target, a, b)
    results.append(dict(doc=doc, line=i, ref=ref, origin="master" if ref == BASE else "added", target=target, a=a, b=b,
                        hashed=hashed, live=not RECORD.match(doc), verdict=verdict, detail=detail))

# Content audit, a second derivation of every OK and MOVED verdict: the diff arithmetic says where the cited lines
# are at U; the text there must equal the text cited at the reference, whitespace collapsed.
audit_bad = []
for r in results:
    if r["verdict"] not in ("OK", "MOVED"):
        continue
    k = int(r["detail"].split()[0]) if r["verdict"] == "MOVED" else 0
    want = [norm(x) for x in lines_of(r["ref"], r["target"])[r["a"] - 1:r["b"]]]
    have = [norm(x) for x in lines_of(U, r["target"])[r["a"] - 1 + k:r["b"] + k]]
    if want != have:
        audit_bad.append(r)
print("content audit: %d OK/MOVED rows, %d disagree" % (sum(r["verdict"] in ("OK", "MOVED") for r in results), len(audit_bad)))
for r in audit_bad[:10]:
    print("  AUDIT", r["doc"], r["line"], r["target"], r["a"], r["b"], r["verdict"], r["detail"])

os.makedirs(OUT, exist_ok=True)
with open(os.path.join(OUT, "union_cites.json"), "w", encoding="utf-8") as f:
    json.dump(dict(union=U, base=BASE, rows=results), f, indent=1, ensure_ascii=False)

cnt = collections.Counter((r["live"], r["origin"], r["verdict"]) for r in results)
print("union", U[:10], "base", BASE[:10], "docs", len(docs), "cites", len(results), "blamed-lines", blamed_lines,
      "refs", len(_tracked) - 2)
for k in sorted(cnt):
    print("  %-6s %-6s %-10s %d" % ("live" if k[0] else "record", k[1], k[2], cnt[k]))
