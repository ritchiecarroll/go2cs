# gen_hmatrix.py OUTDIR SEED TYPES FUNCS: generic types and functions under constraints with methods that embed or only contain one another; functions build and hand on each other's types; main checks identity (assertion, switch, typed variable, map, func value), for value, pointer and interface type arguments, over two packages
import io, os, random, re, subprocess, sys
out, seed, nt, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), int(sys.argv[4]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
M = {'A': 'A() int', 'B': 'B() int', 'C': 'C() string', 'D': 'D(int) int', 'E': 'E() []int'}
IF = {'Ia': ('A', ['A']), 'Ib': ('B', ['B']), 'Ic': ('C', ['C'])}; decl = {'Ia': 'A() int', 'Ib': 'B() int', 'Ic': 'C() string'}
for i in range(R.randint(5, 8)):
    n = R.choice(['J%d', 'J%d', 'j%d']) % i; emb = R.sample(sorted(IF), R.randint(0, 2)); own = R.sample(sorted(M), R.randint(0 if emb else 1, 2)); ms = set(own)
    keep = []
    for e in emb:
        if not any(set(IF[e][1]) & set(IF[x][1]) for x in keep): keep.append(e)     # J142
    emb = keep; own = own or [R.choice(sorted(M))]
    ms = set(own)
    for e in emb: ms |= set(IF[e][1])
    own = [m for m in own if not any(m in IF[e][1] for e in emb)]; IF[n] = (None, sorted(ms)); decl[n] = '; '.join(emb + [M[m] for m in own])
emb_of = {n: set(re.findall(r'\b(?:I[abc]|[Jj]\d+)\b', d)) for n, d in decl.items()}
def implies(a, b): return set(IF[b][1]) <= set(IF[a][1])
def embeds(a, b): return a == b or any(embeds(x, b) for x in emb_of[a])
use = {'A': '{v}.A()', 'B': '{v}.B()', 'C': 'len({v}.C())', 'D': '{v}.D(2)', 'E': 'len({v}.E())'}
def call(c, v): return ' + '.join(use[m].format(v=v) for m in IF[c][1])
T, lib = {}, []
for i in range(nt):
    c = R.choice(sorted(IF)); n = ('G%d' if R.random() < .8 else 'g%d') % i; f = ['V S', 'L []S']; subs = [k for k in T if implies(c, T[k])]
    if subs and R.random() < .6: k = R.choice(subs); f.append(R.choice(['N *%s[S]', 'N %s[S]', 'K map[string]*%s[S]', 'Q func() *%s[S]']) % k)
    inline = R.random() < .12; cs = c if not inline else 'interface{ %s }' % '; '.join(M[m] for m in IF[c][1])
    T[n] = c; ptr = R.random() < .5; lib.append('type %s[S %s] struct {\n%s\n}' % (n, cs, '\n'.join('\t' + x for x in f))); lib.append('func (x %s%s[S]) Sum() int { t := %s; for _, w := range x.L { t += %s }; return t }' % ('*' if ptr else '', n, call(c, 'x.V'), call(c, 'w')))
    for k in R.sample(subs, min(len(subs), R.randint(0, 2))): lib.append('func (x *%s[S]) To%s() *%s[S] { return &%s[S]{V: x.V, L: append([]S(nil), x.V)} }' % (n, k, k, k))
    if R.random() < .3: lib.append('func (x *%s[S]) Any() any { return *x }' % n)
F = {}
for i in range(nf):
    c = R.choice(sorted(IF)); ts = [k for k in T if implies(c, T[k])]
    if not ts: continue
    n = 'F%d' % i; g = R.choice(ts); form = R.choice(['*%s[S]', '*%s[S]', '%s[S]', 'map[string]*%s[S]', '[]%s[S]', 'func() *%s[S]', 'any', 'chan *%s[S]'])
    prev = [k for k, (c2, g2, f2) in F.items() if implies(c, c2) and g2 == g and f2 == '*%s[S]']; src = '%s(v)' % R.choice(prev) if prev and R.random() < .6 else '&%s[S]{V: v, L: []S{v}}' % g
    body = {'*%s[S]': 'return %s' % src, '%s[S]': 'return *(%s)' % src if src[0] == 'F' else 'return %s' % src[1:], 'map[string]*%s[S]': 'return map[string]*%s[S]{"k": %s}' % (g, src), '[]%s[S]': 'return []%s[S]{*(%s)}' % (g, src) if src[0] == 'F' else 'return []%s[S]{%s}' % (g, src[1:]), 'func() *%s[S]': 'return func() *%s[S] { return %s }' % (g, src), 'any': 'return %s' % src, 'chan *%s[S]': 'c := make(chan *%s[S], 1); c <- %s; return c' % (g, src)}[form]
    chk = 'if _, ok := any(%s).(*%s[S]); !ok { panic("inside %s") }; ' % (src, g, n) if R.random() < .3 else ''
    F[n] = (c, g, form); lib.append('func %s[S %s](v S) %s { %s%s }' % (n, c, form.replace('%s', g), chk, body))
LT = '''type Val struct{ n int }

func (v Val) A() int      { return v.n }
func (v Val) B() int      { return v.n * 2 }
func (v Val) C() string   { return "ccc"[:v.n%3] }
func (v Val) D(a int) int { return v.n + a }
func (v Val) E() []int    { return make([]int, v.n%4) }

type Ptr struct{ n int }

func (v *Ptr) A() int      { return v.n * 3 }
func (v *Ptr) B() int      { return v.n * 5 }
func (v *Ptr) C() string   { return "pp"[:v.n%2] }
func (v *Ptr) D(a int) int { return v.n * a }
func (v *Ptr) E() []int    { return make([]int, v.n%5) }
'''
libsrc = 'package lib\n\n' + '\n\n'.join('type %s interface{ %s }' % (n, d) for n, d in decl.items()) + '\n\n' + '\n\n'.join(lib) + '\n\n' + LT
args = {'mv': ('mv{3}', 'ABCDE'), 'mi': ('mi(4)', 'ABCDE'), '*mp': ('&mp{5}', 'ABCDE'), 'lib.Val': ('lib.NewVal(6)', 'ABCDE'), '*lib.Ptr': ('lib.NewPtr(7)', 'ABCDE')}
for n in IF:
    if n[0] in 'IJ' and R.random() < .5: args['lib.' + n] = ('lib.%s(mv{8})' % n, IF[n][1])
libsrc += '\nfunc NewVal(n int) Val { return Val{n} }\n\nfunc NewPtr(n int) *Ptr { return &Ptr{n} }\n'
b = []; k = 0
for n, (c, g, form) in F.items():
    for a, (e, has) in args.items():
        if not set(IF[c][1]) <= set(has) or R.random() < .45: continue
        k += 1; ty = form.replace('%s', 'lib.' + g).replace('[S]', '[%s]' % a); one = 'lib.%s(%s)' % (n, e) if R.random() < .6 else 'lib.%s[%s](%s)' % (n, a, e); b1 = []
        if g[0] == 'G':
            if form == 'any': ty = '*lib.%s[%s]' % (g, a); b1.append('{ var i any = %s; x, ok := i.(%s); fmt.Println(%d, ok, x.Sum()) }' % (one, ty, k))
            else:
                b1.append('{ var x %s = %s; fmt.Println(%d, is[%s](x)) }' % (ty, one, k, ty)); get = {'*%s[S]': 'x', '%s[S]': 'x', 'map[string]*%s[S]': 'x["k"]', '[]%s[S]': 'x[0]', 'func() *%s[S]': 'x()', 'chan *%s[S]': '(<-x)'}[form]
                b1.append('{ x := %s; y := %s; fmt.Println(%d, y.Sum(), is[*lib.%s[%s]](y), is[lib.%s[%s]](y), is[%s](x)) }' % (one, get, k, g, a, g, a, ty))
                if R.random() < .4: b1.append('{ var f func(%s) %s = lib.%s[%s]; fmt.Println(%d, is[%s](f(%s))) }' % (a, ty, n, a, k, ty, e))
                if R.random() < .4: o = R.choice(sorted(args)); o = o if set(IF[T[g]][1]) <= set(args[o][1]) and o != a else None; b1.append('switch v := any(%s).(type) { %scase %s: fmt.Println(%d, "own"); _ = v; default: fmt.Println(%d, "default") }' % (one, 'case %s: fmt.Println(%d, "other"); ' % (form.replace('%s', 'lib.' + g).replace('[S]', '[%s]' % o), k) if o else '', ty, k, k))
        else: b1.append('{ x := %s; fmt.Println(%d, fmt.Sprintf("%%T", x) != "") }' % (one, k))
        b += b1
MT = LT.replace('Val', 'mv').replace('Ptr', 'mp') + '''
type mi int

func (v mi) A() int      { return int(v) }
func (v mi) B() int      { return int(v) * 7 }
func (v mi) C() string   { return "xyz"[:int(v)%3] }
func (v mi) D(a int) int { return int(v) - a }
func (v mi) E() []int    { return nil }
'''
main = 'package main\n\nimport (\n\t"fmt"\n\n\t"example.com/%s/lib"\n)\n\n%s\nfunc is[T any](v any) bool { _, ok := v.(T); return ok }\n\n' % (mod, MT)
def write():
    os.makedirs(out + '/lib', exist_ok=True); io.open(out + '/go.mod', 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(out + '/lib/lib.go', 'w', newline='\n').write(libsrc)
    io.open(out + '/main.go', 'w', newline='\n').write(main + '\n\n'.join('func p%d() {\n\t%s\n}' % (i, '\n\t'.join(b[i:i + 40])) for i in range(0, len(b), 40)) + '\n\nfunc main() {\n' + ''.join('\tp%d()\n' % i for i in range(0, len(b), 40)) + '}\n')
for rnd in range(12):
    write(); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True).stderr
    if not e.strip(): break
    L = io.open(out + '/main.go').read().split('\n'); bad = {L[int(x) - 1].strip() for x in re.findall(r'main\.go:(\d+):', e)}; 
    if rnd == 0: print('\n'.join(e.split('\n')[:5]))
    n0 = len(b); b = [x for x in b if x not in bad]
    if len(b) == n0: print('stuck', e[:700]); break
print(len(T), 'types', len(F), 'functions', len(b), 'checks,', sum(1 for n, (c, g, f) in F.items() if c != T[g]), 'under another constraint, of them', sum(1 for n, (c, g, f) in F.items() if c != T[g] and not embeds(c, T[g])), 'without embedding')
