"""Every fingerprinted cite (path:N[-M]#hhhhhh) in every tracked .md at a tree, checked the way repoguard's
provenanceNoteFingerprintOf computes it, inside an HTML comment or not. Usage: python -I fp_check.py <repo> <rev>"""
import hashlib, os, re, subprocess, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import citeparse
sys.stdout.reconfigure(encoding="utf-8")
ASCII_SEG, WORD_SEG = r"[A-Za-z0-9_.\-/]", r"[\w.\-/]"
citeparse.CITE = re.compile(citeparse.CITE.pattern.replace(ASCII_SEG, WORD_SEG))
citeparse.PATHTOK = re.compile(citeparse.PATHTOK.pattern.replace(ASCII_SEG, WORD_SEG))
if not (citeparse.PATHTOK.pattern.startswith(WORD_SEG) and WORD_SEG in citeparse.CITE.pattern):
    raise SystemExit("the unicode arm did not apply: citeparse's path class changed")
REPO, REV = sys.argv[1:3]
REC = re.compile(r"^docs/(phase4|doctrine)/|^docs/validation/\d+(\.\d+)+/")
def git(*a):
    return subprocess.run(["git", "-C", REPO, "-c", "core.quotePath=false", *a], capture_output=True).stdout.decode("utf-8", "replace")
tracked = git("ls-tree", "-r", "--name-only", REV).splitlines()
idx = citeparse.Index(tracked)
cache = {}
cat = subprocess.Popen(["git", "-C", REPO, "cat-file", "--batch"], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
def lines(p):
    if p not in cache:
        cat.stdin.write(("%s:%s\n" % (REV, p)).encode("utf-8")); cat.stdin.flush()
        head = cat.stdout.readline().decode("utf-8", "replace").split()
        if len(head) != 3 or head[1] != "blob":
            raise SystemExit("cat-file: no blob %s (%r)" % (p, head))
        data = cat.stdout.read(int(head[2])); cat.stdout.read(1)
        t = data.decode("utf-8", "replace").split("\n")
        if t and t[-1] == "": t.pop()
        cache[p] = t
    return cache[p]
def fp(span):
    s = "".join(" ".join(x.split()) + "\n" for x in span if x.split())
    return hashlib.sha256(s.encode("utf-8")).hexdigest()[:6]
if len(sys.argv) > 3:  # control: print one fingerprint
    p, a, b = sys.argv[3], int(sys.argv[4]), int(sys.argv[5]); print("fp", p, a, b, fp(lines(p)[a - 1:b])); sys.exit(0)
n = bad = 0
for doc in tracked:
    if not doc.endswith(".md"): continue
    for i, line in enumerate(lines(doc), 1):
        if "#" not in line: continue
        for m in citeparse.CITE.finditer(line):
            h = m.group("h")
            if not h: continue
            p = m.group("path")
            if p: t = idx.resolve(doc, p)
            else:
                names = citeparse.PATHTOK.findall(line[:m.start()])
                t = idx.resolve(doc, names[-1]) if names and m.start() and line[m.start() - 1] in " (,;[`" else None
            if not t or t == doc: continue
            a = int(m.group("a")); b = int(m.group("b") or a); n += 1
            L = lines(t)
            got = fp(L[a - 1:b]) if b <= len(L) else "PAST-END"
            if got != h:
                bad += 1
                k = b - a + 1
                hits = [j + 1 for j in range(len(L) - k + 1) if fp(L[j:j + k]) == h]
                inc = "<!--" in line or "-->" in line
                print("STALE %s %s:%d %s:%s#%s now #%s %s %s" % ("live" if not REC.match(doc) else "record", doc, i, t.split("/")[-1],
                      a if a == b else "%d-%d" % (a, b), h, got, ("relocates to %s" % (hits[0] if k == 1 else "%d-%d" % (hits[0], hits[0] + k - 1))) if len(hits) == 1 else "(%d matches)" % len(hits),
                      "in-comment" if inc else "OUTSIDE-COMMENT"))
print("fingerprinted cites", n, "stale", bad)
