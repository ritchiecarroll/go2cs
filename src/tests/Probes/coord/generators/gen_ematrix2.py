# gen_ematrix2.py OUTDIR calls|decl: as gen_ematrix, 0..3 embeds, and EVERY hop generic or not; pointers at random
import io, itertools, os, subprocess, sys
out, mode = sys.argv[1], sys.argv[2]; mod = os.path.basename(out.rstrip('/\\'))
KIND = {'E': ('lib', True), 'u': ('lib', False), 'X': ('lib2', True), 'x': ('lib2', False)}
def may(owner, member):  # may a type of kind owner embed one of kind member?
    (op, _), (mp, me) = KIND[owner], KIND[member]
    return mp == op or (op == 'lib' and mp == 'lib2' and me)
src = {'lib': [], 'lib2': []}; names = {}; n = 0; decl = []; calls = []; shapes = []
def qual(frm, kind, name): p = KIND[kind][0]; return name if p == KIND[frm][0] else 'lib2.' + name
def up(kind, s): return s[0].upper() + s[1:] if KIND[kind][1] else s[0].lower() + s[1:]
import random; R = random.Random(5)
for L in range(4):
    for seq in itertools.product('EuXx', repeat=L + 1):
        ks = ('E',) + seq
        if not all(may(ks[i], ks[i + 1]) for i in range(L + 1)): continue
        if all(KIND[k][1] for k in seq): continue        # nothing hidden: the entry walks
        for ptr in [tuple(R.randint(0, 1) for _ in range(L + 1))]:
            for gens in itertools.product((0, 1), repeat=L + 1):
                n += 1; i = n; nm = ['B%d' % i] + [up(k, 'T%dx%d' % (i, j)) for j, k in enumerate(seq)]; inst = lambda j: nm[j] + ('[int]' if j and gens[j - 1] else ''); decln = lambda j: nm[j] + ('[X any]' if j and gens[j - 1] else '')
                for j in range(L + 1):
                    owner, k = ks[j], seq[j]
                    src[KIND[owner][0]].append('type %s struct {\n\t%s%s\n\tN%d int\n}\n' % (decln(j), '*' if ptr[j] else '', qual(owner, k, inst(j + 1)), j))
                k = seq[-1]; P = src[KIND[k][0]]; g = nm[-1]; rx = g + ('[X]' if gens[-1] else '')
                P.append('type %s struct{ V int }\n\nfunc (v %s) Pair() string { return fmt.Sprint("p", v.V) }\n\nfunc (v *%s) Put(n int) int { v.V += n; return v.V }\n' % (decln(L + 1), rx, rx))
                for j in range(L, -1, -1):
                    owner, k = ks[j], seq[j]; f = up('E', 'Mk%dx%d' % (i, j + 1)); me = KIND[k][0]
                    inner = '%s{V: %d}' % (inst(j + 1), i) if j == L else '%s{%s: %s, N%d: %d}' % (inst(j + 1), nm[j + 2], ('' if me == KIND[seq[j + 1]][0] else 'lib2.') + up('E', 'Mk%dx%d' % (i, j + 2)) + '()', j + 1, j)
                    src[me].append('func %s() %s%s { return %s%s }\n' % (f, '*' if ptr[j] else '', inst(j + 1), '&' if ptr[j] else '', inner))
                src['lib'].append('func NewB%d() B%d { return B%d{%s: %sMk%dx1(), N0: %d} }\n' % (i, i, i, nm[1], '' if KIND[seq[0]][0] == 'lib' else 'lib2.', i, i))
                decl.append('type D%d lib.B%d' % (i, i)); shapes.append((i, 'B' + ''.join(('*' if p else '') + k + ('g' if g1 else '') for p, k, g1 in zip(ptr, seq, gens))))
                calls.append('\t{ d := D%d(lib.NewB%d()); fmt.Println(%d, d.Pair(), d.Put(1), d.Pair(), d.N0) }' % (i, i, i) if mode == 'calls' else '\t{ d := D%d(lib.NewB%d()); fmt.Println(%d, d.N0) }' % (i, i, i))
os.makedirs(out + '/lib', exist_ok=True); os.makedirs(out + '/lib2', exist_ok=True)
w = lambda p, s: io.open(os.path.join(out, p), 'w', newline='\n').write(s)
w('go.mod', 'module example.com/%s\n\ngo 1.26\n' % mod); w('lib2/lib2.go', 'package lib2\n\nimport "fmt"\n\n' + '\n'.join(src['lib2'])); w('lib/lib.go', 'package lib\n\nimport (\n\t"fmt"\n\n\t"example.com/%s/lib2"\n)\n\n' % mod + '\n'.join(src['lib']))
w('main.go', 'package main\n\nimport (\n\t"fmt"\n\n\t"example.com/%s/lib"\n)\n\n' % mod + '\n\n'.join(decl) + '\n\nfunc main() {\n' + '\n'.join(calls) + '\n}\n'); w('shapes.txt', '\n'.join('%d %s' % s for s in shapes) + '\n')
e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True).stderr
print(n, 'shapes;', e[:600])
