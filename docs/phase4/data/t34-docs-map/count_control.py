"""Count control for citeparse: run the parser over one doc at BASE and compare it with a hand count.

Usage: python -I count_control.py <repo-dir> <doc> <hand-count>      (exit 0 only when the counts agree)
       python -I count_control.py <repo-dir> --sizes                   (parser count per doc, for picking one)
"""
import os
import subprocess
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import citeparse  # noqa: E402

REPO = sys.argv[1]
BASE = "d9b1b9f4d544966c630abe59274f03ca865381e6"


def git(*args):
    return subprocess.run(["git", "-C", REPO, *args], capture_output=True, check=True).stdout.decode("utf-8", "replace")


tracked = git("ls-tree", "-r", "--name-only", BASE).splitlines()
index = citeparse.Index(tracked)

if sys.argv[2] == "--sizes":
    for doc in tracked:
        if doc.endswith(".md") and not doc.startswith("docs/phase4/"):
            n = len(index.cites(doc, git("show", "%s:%s" % (BASE, doc))))
            if n:
                print(n, doc)
    sys.exit(0)

doc, hand = sys.argv[2], int(sys.argv[3])
rows = index.cites(doc, git("show", "%s:%s" % (BASE, doc)))
for r in rows:
    print("%d -> %s:%d-%d%s" % (r[1], r[2], r[3], r[4], " #" if r[5] else ""))
print("doc %s  hand %d  parser %d  %s" % (doc, hand, len(rows), "AGREE" if hand == len(rows) else "DISAGREE"))
sys.exit(0 if hand == len(rows) else 1)
