"""The cite parser t34map.py uses, factored out so a count control can run the SAME code on one file.

A cite is `path:N`, `path:N-M` or either with `#hhhhhh`, where path ends in a known extension and resolves to a
tracked file (relative to the citing doc, from the repo root, or by a unique path suffix). A bare `:N` preceded by one of
` (,;[` or a backtick cites the nearest file name before it on the same line (named with or without its own :N).
A comma list (`path:N,M`, `path:N, M-K`) is one cite per item. A bare name ambiguous repo-wide resolves to
src/go2cs/<name> when that exists (main.go). A cite of the citing doc itself, an unresolved path (a basename
ambiguous across flavours, such as verify.cs), or a range wider than 400 lines is not counted.
"""
import collections
import os
import re

EXT = r"(?:go|cs|md|ps1|psm1|props|targets|yml|yaml|sh|json|txt|csproj|slnx|py|target|editorconfig|xml)"
CITE = re.compile(r"(?P<path>[A-Za-z0-9_.\-/]+\." + EXT + r")?:(?P<a>\d+)(?:-(?P<b>\d+))?(?:#(?P<h>[0-9a-f]{6}))?"
                  r"(?P<more>(?:, ?\d+(?:-\d+)?)*)")
MORE = re.compile(r", ?(\d+)(?:-(\d+))?")
PATHTOK = re.compile(r"[A-Za-z0-9_.\-/]+\." + EXT + r"\b")


class Index:
    def __init__(self, tracked):
        self.tracked_set = set(tracked)
        self.by_base = collections.defaultdict(list)
        for t in tracked:
            self.by_base[os.path.basename(t)].append(t)

    def resolve(self, doc, p):
        cand = os.path.normpath(os.path.join(os.path.dirname(doc), p)).replace("\\", "/")
        if cand in self.tracked_set:
            return cand
        if p in self.tracked_set:
            return p
        hits = [t for t in self.by_base.get(os.path.basename(p), []) if t.endswith("/" + p) or t == p]
        if len(hits) == 1:
            return hits[0]
        # A bare name that is ambiguous repo-wide (main.go) means the converter's own file when one exists.
        if "/" not in p and "src/go2cs/" + p in self.tracked_set:
            return "src/go2cs/" + p
        return None

    def cites(self, doc, text):
        """[(doc, docline, target, a, b, hashed)] for one doc's text."""
        out = []
        for i, line in enumerate(text.splitlines(), 1):
            for m in CITE.finditer(line):
                p = m.group("path")
                if p:
                    target = self.resolve(doc, p)
                else:
                    start = m.start()
                    if start == 0 or line[start - 1] not in " (,;[`":
                        continue
                    names = PATHTOK.findall(line[:start])
                    if not names:
                        continue
                    target = self.resolve(doc, names[-1])
                if target is None or target == doc:
                    continue
                spans = [(int(m.group("a")), int(m.group("b") or m.group("a")))]
                spans += [(int(x), int(y or x)) for x, y in MORE.findall(m.group("more") or "")]
                for a, b in spans:
                    if b < a or b - a > 400:
                        continue
                    out.append((doc, i, target, a, b, bool(m.group("h"))))
        return out
