#!/usr/bin/env python3
"""initlatecmp.py <go folder> <old folder> <new folder> names...: each read `reader variable = value` in Go, the old and the new version."""
import collections, os, sys
g, o, n = sys.argv[1:4]; C = collections.Counter(); L = []; K = collections.Counter(); bad = collections.Counter()
def rd(p):
    if not os.path.exists(p): return None
    d = {}; c = collections.Counter()
    for l in open(p, errors='replace').read().split('\n'):
        k, e, v = l.partition(' = ')
        if e: d[(k, c[k])] = v; c[k] += 1
    return d, list(d)
for s in sys.argv[4:]:
    G, O, N = rd(f'{g}/{s}/go.out'), rd(f'{o}/{s}.out0'), rd(f'{n}/{s}.out0')
    if not O or not N: bad[('old ' if not O else '') + ('new' if not N else '') + ' missing'] += 1; continue
    for k, v in G[0].items():
        a, b = O[0].get(k), N[0].get(k); q = lambda x: 'right' if x == v else 'PANIC' if x == 'PANIC' else 'missing' if x is None else 'wrong'
        C[q(a) + ' -> ' + q(b)] += 1
        if a == v != b: L.append((s, ' '.join(k[0].split()), v, b)); K[k[0].split()[-1].rstrip('0123456789')] += 1
print(dict(bad)); [print(c, k) for k, c in C.most_common()]; print('LOST', len(L), 'in', len({l[0] for l in L}), 'programs; by kind', dict(K.most_common(20))); [print(*l, sep=' | ') for l in L[:int(os.environ.get('SHOW', 12))]]
