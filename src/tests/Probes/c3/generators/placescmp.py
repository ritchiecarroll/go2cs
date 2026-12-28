#!/usr/bin/env python3
"""placescmp.py GO OLD NEW [-v]: compares the outputs of the programs of places.py, line by line.

GO, OLD and NEW are directories of <program>.out: Go's, and those of two versions of go2cs. An answer is right (Go's), wrong (another one,
with nothing said) or a panic. The counts from OLD to NEW decide; -v prints a line for each check that was right in OLD and is not in NEW.
"""
import collections
import os
import re
import sys


def read(path):
    try:
        with open(path, errors='replace') as f:
            return dict(l.rstrip('\n').split(' = ', 1) for l in f if ' = ' in l)
    except OSError:
        return None


def verdict(go, got):
    return 'right' if got == go else 'missing' if got is None else 'panic' if got.startswith('PANIC') else 'WRONG'


def main():
    go, old, new = sys.argv[1:4]
    verbose, by, moved, lost, unbuilt = '-v' in sys.argv, collections.Counter(), collections.Counter(), [], [0, 0]
    names = sorted(n for n in os.listdir(go) if n.endswith('.out'))
    for n in names:
        g, a, b = (read(os.path.join(d, n)) for d in (go, old, new))
        unbuilt[0] += a is None
        unbuilt[1] += b is None
        if a is None or b is None:
            continue
        for k, v in g.items():
            _, ref, root, kind = k.split('.')[:4]
            x, y = verdict(v, a.get(k)), verdict(v, b.get(k))
            by[(ref, kind, x, y)] += 1
            if x != y:
                moved[(x, y)] += 1
            if x == 'right' and y != 'right':
                lost.append((n[:-4], k, v, b.get(k)))
    print(f'{len(names)} programs; without output: {unbuilt[0]} of OLD, {unbuilt[1]} of NEW')
    states = ('right', 'WRONG', 'panic', 'missing')
    print(f'{"":14}' + ''.join(f'{"OLD " + s:>13}' for s in states) + '  |' + ''.join(f'{"NEW " + s:>13}' for s in states))
    for ref, kind in sorted({k[:2] for k in by}):
        row = lambda at: ''.join(f'{sum(c for k, c in by.items() if k[:2] == (ref, kind) and k[at] == s):13}' for s in states)
        print(f'{ref} {kind:10}' + row(2) + '  |' + row(3))
    print('from OLD to NEW:')
    for (x, y), c in moved.most_common():
        print(f'{c:8}  {x} -> {y}')
    for n, k, v, w in lost if verbose else lost[:20]:
        print(f'  lost {n} {k}: Go {v}, NEW {(w or "nothing")[:110]}')


if __name__ == '__main__':
    main()
