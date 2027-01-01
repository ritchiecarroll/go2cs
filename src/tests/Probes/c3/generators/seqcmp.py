#!/usr/bin/env python3
"""seqcmp.py <go folder> <old folder> <new folder or -> names...: each check in Go, the old and the new version; SHOW lost ones."""
import collections, os, re, sys
g, o, n = sys.argv[1:4]; C = collections.Counter(); L = []; W = []; bad = collections.Counter()
def rd(p):
    if not os.path.exists(p): return None
    return {m[1]: l for l in open(p, errors='replace').read().split('\n') if (m := re.match(r'(c\d+) ', l))}
for s in sys.argv[4:]:
    G, O, N = rd(f'{g}/{s}/go.out'), rd(f'{o}/{s}.out0'), rd(f'{n}/{s}.out0') if n != '-' else {}
    if O is None: bad['old missing'] += 1; O = {}
    if N is None: bad['new missing'] += 1; N = {}
    for k, v in G.items():
        q = lambda x: 'right' if x == v else 'missing' if x is None else 'wrong'; a, b = q(O.get(k)), q(N.get(k)) if n != '-' else '-'
        C[f'{a} -> {b}'] += 1
        if a == 'right' and b not in ('right', '-'): L.append((s, k, v, N.get(k) or 'missing'))
        elif a != 'right' or b not in ('right', '-'): W.append((s, k, v, (N if n != '-' else O).get(k) or 'missing'))
S = int(os.environ.get('SHOW', 15)); cut = lambda t, u: (lambda i: (t[max(0, i - 50):i + 90], u[max(0, i - 50):i + 90]))(next((i for i, (x, y) in enumerate(zip(t, u)) if x != y), min(len(t), len(u))))
print(dict(C), dict(bad)); print('LOST', len(L)); [print(s, k, '| Go', x, '| now', y) for s, k, v, w in L[:S] for x, y in [cut(v, w)]]
if os.environ.get('WRONG'): print('WRONG IN THE LAST'); [print(s, k, '| Go', x, '| C#', y) for s, k, v, w in W[:S] for x, y in [cut(v, w)]]
