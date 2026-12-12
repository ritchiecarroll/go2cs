"""T34 docs pre-assembly map (read-only: git merge-tree writes objects only, no refs, no worktree change).

Usage: python -I t34map.py <repo-dir> <out-dir>
"""
import collections
import itertools
import json
import os
import re
import subprocess
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import citeparse  # noqa: E402

REPO, OUT = sys.argv[1], sys.argv[2]
BASE = "d9b1b9f4d544966c630abe59274f03ca865381e6"

# (name, tip, status). Tips are the latest known per COORD 20261212T105635Z / 110941Z.
SEATS = [
    ("IMPL-ROOTS", "022fd80943", "accepted"),
    ("UNIFY", "aa840ab304", "accepted"),
    ("N1", "9d89ba0fa4", "accepted"),
    ("N2", "de780261f8", "accepted"),
    ("MAIN-GO", "0c1a7b4367", "accepted"),
    ("LEAK", "f6aade1216", "accepted"),
    ("PROBE-CACHE", "75f64c25767", "accepted"),
    ("DEFINED-ALIAS", "426759cebb", "accepted"),
    ("TESTS-CNR", "88e7cb4310", "accepted"),
    ("RNR", "0edfb9078f", "accepted"),
    ("GPE", "3733f975fa", "accepted"),
    ("C45", "50ed13516e", "accepted"),
    ("WE2", "dd0da3cebd", "accepted"),
    ("RTC", "6a3451e126", "accepted"),
    ("WE3", "51ccedee93", "accepted"),
    ("ISG", "d258b7a7fcb", "accepted"),
    ("VACG", "31a9a17761", "accepted"),
    ("WINFATAL", "25c13685b4", "accepted"),
    ("ATI", "2473839771", "accepted"),
    ("F1B", "6625d67e70", "accepted"),
    ("XNET", "37c582252a", "accepted"),
    ("VIPER", "e7aa5fabe9", "accepted"),
    ("PROTOBUF-GONUM", "53e2f2614a", "review"),
    ("UGORJI", "4c1d45d81e", "review"),
    ("ANR", "f211bf1869", "review"),
    ("CLASS-C", "9bb53811a1", "review"),
    ("SCOUT-REV", "be058dc682", "review"),
]


def git(*args, check=True):
    p = subprocess.run(["git", "-C", REPO, *args], capture_output=True)
    if check and p.returncode not in (0, 1):
        raise SystemExit("git %s failed rc=%d: %s" % (" ".join(args), p.returncode, p.stderr.decode("utf-8", "replace")))
    return p.returncode, p.stdout.decode("utf-8", "replace")


def full(sha):
    return git("rev-parse", "--verify", sha + "^{commit}")[1].strip()


def is_doc(path):
    return path.endswith(".md")


HUNK = re.compile(r"^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@")


def hunks(a, b, paths=None):
    """{path: [(old_start, old_len, new_start, new_len)]} for a..b (trees or commits)."""
    args = ["diff", "-U0", "--no-color", "--no-renames", a, b]
    if paths:
        args += ["--"] + paths
    _, out = git(*args)
    result, cur = collections.defaultdict(list), None
    for line in out.splitlines():
        if line.startswith("+++ "):
            cur = line[6:] if line.startswith("+++ b/") else None
        elif line.startswith("--- ") and line.endswith("/dev/null") is False:
            pass
        elif line.startswith("@@") and cur is not None:
            m = HUNK.match(line)
            os_, ol, ns, nl = int(m.group(1)), int(m.group(2) or 1), int(m.group(3)), int(m.group(4) or 1)
            result[cur].append((os_, ol, ns, nl))
        elif line.startswith("+++ /dev/null"):
            cur = None
    # deleted files: record a whole-file deletion marker
    _, names = git("diff", "--no-renames", "--name-status", a, b)
    for row in names.splitlines():
        st, _, p = row.partition("\t")
        if st == "D":
            result[p] = [("DELETED",)]
    return result


def ranges_text(hs, side):
    parts = []
    for h in hs:
        if h[0] == "DELETED":
            return "deleted"
        s, n = (h[0], h[1]) if side == "old" else (h[2], h[3])
        if n == 0:
            parts.append("after %d" % s)
        else:
            parts.append("%d" % s if n == 1 else "%d-%d" % (s, s + n - 1))
    return ", ".join(parts)


# --- seats: resolve, build each seat's tree on BASE ---
seats = []
for name, short, status in SEATS:
    tip = full(short)
    rc, out = git("merge-tree", "--write-tree", "--name-only", "--no-messages", BASE, tip)
    lines = out.splitlines()
    if not lines or not re.fullmatch(r"[0-9a-f]{40}", lines[0]):
        raise SystemExit("merge-tree gave no tree for %s: %r" % (name, out[:200]))
    tree, conflicted = lines[0], [l for l in lines[1:] if l]
    mb = git("merge-base", BASE, tip)[1].strip()
    # merge-tree (git 2.42) merges commits, not trees: wrap the seat's tree in a commit object on BASE (no ref).
    commit = git("commit-tree", tree, "-p", BASE, "-m", "t34map " + name)[1].strip()
    seats.append(dict(name=name, tip=tip, status=status, tree=tree, commit=commit, master_conflicts=conflicted,
                      merged_master=(mb == BASE)))

# stack-on: the nearest other seat tip that is an ancestor
for s in seats:
    anc = []
    for o in seats:
        if o is s:
            continue
        if git("merge-base", "--is-ancestor", o["tip"], s["tip"], check=False)[0] == 0:
            anc.append(o)
    nearest = [o for o in anc if not any(o is not p and git("merge-base", "--is-ancestor", o["tip"], p["tip"], check=False)[0] == 0 for p in anc)]
    s["stack_on"] = [o["name"] for o in nearest]

# --- per-seat hunks vs BASE ---
for s in seats:
    s["hunks"] = hunks(BASE, s["tree"])

# --- cite index over BASE docs ---
_, tracked = git("ls-tree", "-r", "--name-only", BASE)
tracked = tracked.splitlines()
index = citeparse.Index(tracked)

cites = []  # (doc, docline, target, a, b, hashed)
for doc in tracked:
    if not is_doc(doc):
        continue
    _, text = git("show", "%s:%s" % (BASE, doc))
    cites.extend(index.cites(doc, text))


def effect(hs, a, b):
    """('edited', None) if a hunk touches [a,b]; ('shift', k) for a pure offset; (None, 0) if unaffected."""
    off = 0
    for h in hs:
        if h[0] == "DELETED":
            return ("deleted", None)
        os_, ol, ns, nl = h
        if ol == 0:
            # insertion after line os_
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


def doc_line_changed(hs, line):
    for h in hs:
        if h[0] == "DELETED":
            return True
        os_, ol = h[0], h[1]
        if ol and os_ <= line <= os_ + ol - 1:
            return True
    return False


for s in seats:
    rows = []
    for doc, dl, target, a, b, hashed in cites:
        hs = s["hunks"].get(target)
        if not hs:
            continue
        kind, k = effect(hs, a, b)
        if kind is None:
            continue
        own = doc_line_changed(s["hunks"].get(doc, []), dl)
        rows.append(dict(doc=doc, line=dl, target=target, a=a, b=b, kind=kind, off=k, recited=own, hashed=hashed))
    s["cites"] = rows

# --- union view: per cite, which seats move it ---
union = collections.defaultdict(list)
for s in seats:
    for r in s["cites"]:
        union[(r["doc"], r["line"], r["target"], r["a"], r["b"])].append((s["name"], r["kind"], r["off"], r["recited"]))

# --- positive control: the pairwise instrument must see a conflict it is known to have ---
# RTC's pre-merge tree (18b89fb03a) as a commit on BASE re-cites four docs lines to their pre-T33 values, which
# WE2's master merge re-cited differently: deterministic-output.md must be reported conflicting.
ctl_tree = git("rev-parse", "18b89fb03a^{tree}")[1].strip()
ctl = git("commit-tree", ctl_tree, "-p", BASE, "-m", "t34map control")[1].strip()
we2 = [s for s in seats if s["name"] == "WE2"][0]
_, ctl_out = git("merge-tree", "--write-tree", "--name-only", "--no-messages", we2["commit"], ctl)
if "docs/ConversionStrategies-Reference/deterministic-output.md" not in ctl_out.splitlines()[1:]:
    raise SystemExit("CONTROL FAILED: the pairwise instrument did not report the known conflict: %r" % ctl_out[:300])
print("control: known conflict reported")

# --- pairwise conflicts (seat trees, base BASE) ---
pairs = []
for x, y in itertools.combinations(seats, 2):
    rc, out = git("merge-tree", "--write-tree", "--name-only", "--no-messages", x["commit"], y["commit"])
    lines = out.splitlines()
    if not lines or not re.fullmatch(r"[0-9a-f]{40}", lines[0]):
        raise SystemExit("merge-tree gave no tree for %s x %s: %r" % (x["name"], y["name"], out[:200]))
    files = [l for l in lines[1:] if l]
    if files:
        pairs.append((x["name"], y["name"], files))

# --- doc regions touched by 2+ seats (clean or not) ---
regions = collections.defaultdict(list)
for s in seats:
    for p, hs in s["hunks"].items():
        if is_doc(p):
            regions[p].append((s["name"], hs))

os.makedirs(OUT, exist_ok=True)
with open(os.path.join(OUT, "t34map.json"), "w", encoding="utf-8") as f:
    json.dump(dict(seats=[{k: v for k, v in s.items() if k not in ("hunks", "commit")} for s in seats],
                   pairs=pairs,
                   union=[dict(key=list(k), movers=v) for k, v in union.items()]), f, indent=1, ensure_ascii=False)

with open(os.path.join(OUT, "t34map.md"), "w", encoding="utf-8") as f:
    w = f.write
    w("# T34 docs pre-assembly map (base %s)\n\n" % BASE[:10])
    w("## 1. Seats: docs touched (BASE line ranges), master merge state, stack-on\n\n")
    for s in seats:
        docs = {p: hs for p, hs in s["hunks"].items() if is_doc(p)}
        w("### %s %s (%s)%s%s\n" % (s["name"], s["tip"][:10], s["status"],
                                    "" if s["merged_master"] else " -- NOT master-merged",
                                    (" -- stack-on " + ", ".join(s["stack_on"])) if s["stack_on"] else ""))
        if s["master_conflicts"]:
            w("- conflicts with master d9b1: %s\n" % ", ".join(s["master_conflicts"]))
        for p in sorted(docs):
            w("- %s: %s\n" % (p, ranges_text(docs[p], "old")))
        w("\n")
    w("## 2. Pairwise conflicts (seat tree vs seat tree, base d9b1)\n\n")
    for x, y, files in pairs:
        w("- %s x %s: %s\n" % (x, y, ", ".join(files)))
    w("\n## 3. Cites moved by any seat (doc:line -> target:range; movers)\n\n")
    for k in sorted(union):
        doc, dl, target, a, b = k
        movers = union[k]
        tag = []
        for n, kind, off, rec in movers:
            tag.append("%s %s%s" % (n, kind if kind != "shift" else "%+d" % off, " (re-cited)" if rec else ""))
        w("- %s:%d -> %s:%s: %s\n" % (doc, dl, target, a if a == b else "%d-%d" % (a, b), "; ".join(tag)))
    w("\n## 4. Doc files touched by 2+ seats\n\n")
    for p in sorted(regions):
        if len(regions[p]) > 1:
            w("- %s: %s\n" % (p, "; ".join("%s [%s]" % (n, ranges_text(hs, "old")) for n, hs in regions[p])))
print("seats", len(seats), "cites", len(cites), "pairs-conflicting", len(pairs), "union-cites", len(union))
