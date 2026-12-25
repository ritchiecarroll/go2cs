# gen_pmatrix.py OUTDIR SEED FUNCS: random paths into nested values, written to in every form; what changed in the root and in a copy taken before
import io, os, random, re, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
F = {  # type: fields (name, type)
 'B': [('C', 'C'), ('CA', '[2]C'), ('CS', '[]C'), ('CP', '*C'), ('CM', 'map[int]*C'), ('CT', 'TC')],
 'C': [('D', 'D'), ('DA', '[2]D'), ('DS', '[]D'), ('DM', 'map[string]*D'), ('DP', '*D'), ('AP', '*[2]D'), ('E', 'E'), ('EN', 'int'), ('EA', '[2]D'), ('TA', 'TA'), ('TS', 'TS'), ('G', 'G[D]')],
 'D': [('N', 'int'), ('A', '[2]int'), ('S', '[]int'), ('M', 'map[string]int'), ('P', '*int'), ('X', 'IA'), ('W', 'My')],
 'E': [('EN', 'int'), ('EA', '[2]D')], 'G[D]': [('V', 'D'), ('L', '[]D')],
}
UN = {'TA': '[2]D', 'TS': '[]D', 'IA': '[2]int', 'TC': '[2]C', 'My': 'int'}
def step(t):  # one step from a value of type t: (suffix, type, needs address of a map element)
    u = UN.get(t, t)
    if u in F: n, ft = R.choice(F[u]); return '.' + n, ft
    if u.startswith('*[2]'): return R.choice(['[%d]' % R.randint(0, 1), '[i]']), u[4:]
    if u.startswith('*'):
        b = u[1:]
        if b in F: n, ft = R.choice(F[b]); return '.' + n, ft
        return None
    if u.startswith('[2]'): return R.choice(['[%d]' % R.randint(0, 1), '[i]']), u[3:]
    if u.startswith('[]'): return R.choice(['[%d]' % R.randint(0, 1), '[i]', '[len(%s)-1]']), u[2:]
    if u.startswith('map[int]'): return '[%d]' % R.randint(0, 1), u[8:]
    if u.startswith('map[string]'): return '["%s"]' % R.choice('ab'), u[11:]
    return None
ROOT = {  # root kind: (setup, path root, pointer to the root for the check)
 'val': ('r := mk()', 'r', '&r'), 'ptr': ('v := mk(); r := &v', 'r', 'r'), 'pkg': ('pk = mk()', 'pk', '&pk'), 'sl': ('rs := []B{mk(), mk()}', 'rs[1]', '&rs[1]'), 'arr': ('ra := [2]B{mk(), mk()}', 'ra[i]', '&ra[1]'),
 'mp': ('v := mk(); mr := map[string]*B{"k": &v}', 'mr["k"]', '&v'), 'box': ('bx := Box[B]{V: mk()}', 'bx.V', '&bx.V'), 'pbox': ('bx := &Box[B]{V: mk()}', 'bx.V', '&bx.V'), 'if': ('v := mk(); var a any = &v', 'a.(*B)', '&v'),
 'call': ('v := mk(); get := func() *B { return &v }', 'get()', '&v'), 'wrap': ('w := Wrap{B: mk()}', 'w', '&w.B'), 'wrapp': ('v := mk(); w := WrapP{&v, 1}', 'w', '&v'), 'cap': ('r := mk(); fr := func() *B { r.EN = r.EN; return &r }; _ = fr', 'r', '&r'),
 'gen': ('gr := []Box[[2]B]{{V: [2]B{mk(), mk()}}}', 'gr[0].V[1]', '&gr[0].V[1]'), 'anon': ('sr := struct{ B; n int }{mk(), 1}', 'sr.B', '&sr.B'),
}
fn = []; n = 0
while n < nf:
    rk = R.choice(list(ROOT)); setup, p, chk = ROOT[rk]; t = 'B'; bad = False
    for d in range(R.randint(2, 7)):
        s = step(t)
        if s is None: break
        suf, t2 = s; suf = suf % p if '%s' in suf else suf; p += suf; t = t2
        if UN.get(t, t) in ('int', '[2]int', 'D', '[2]D') and R.random() < .55: break
    u = UN.get(t, t); k = R.randint(2, 90); O = []; mapint = bool(re.search(r'\.M\["[ab]"\]$', p))
    if u == 'int':
        c = '%d' % k
        O = ['%s = %s' % (p, c), '%s += %s' % (p, c), '%s++' % p, '%s, %s = %s, 77' % (p, 'z', p) if t != 'My' else '%s -= 3' % p, '%s <<= 2' % p, 'func() { %s = %s }()' % (p, c), 'func() { defer func() { %s++ }(); %s = 5 }()' % (p, p), 'for %s = 0; %s < 4; %s++ {\n\t}' % (p, p, p)]
        if not mapint: O += ['q := &%s; *q = %s' % (p, c), 'q := &%s; (*q)++; %s *= 2' % (p, p), 'inc(&%s)' % p if t == 'int' else '%s.Up()' % p, 'q := &%s; func() { *q += 6 }()' % p]
        if t == 'My' and not mapint: O += ['f := %s.Up; f(); f()' % p, 'defer func() {}(); (&%s).Up()' % p]
    elif u == '[2]int':
        O = ['%s = %s{%d, 8}' % (p, t, k), '%s[1]++' % p, 'c := %s; c[0] = 99; z += c[0]' % p, 'for j := range %s { %s[j] += j + 1 }' % (p, p), 's := %s[:]; s[0] = 66' % p, 's := %s[0:1:2]; s = append(s, 55)' % p, 's := %s[0:1:1]; s = append(s, 55); s[0] = 3' % p, 'q := &%s; q[1] = 44' % p, 'for _, e := range %s { z += e; %s[1] = 9 }' % (p, p), '%s[0], %s[1] = %s[1], %s[0]' % (p, p, p, p), 'c := &%s[1]; *c = 33' % p, 'x := any(%s); %s[0] = 71; z += x.(%s)[0]' % (p, p, t)]
    elif u == 'D':
        ptr = t.startswith('*')
        O = ['%s = mkD(%d)' % (p, k), '%s.Set(%d)' % (p, k), 'c := %s; c.A[0] = 99; c.N = 5; z += c.A[0]' % p, 'q := &%s; q.A[1] = 5; q.X[0] = 6' % p, 'z += %s.Get()' % p, 'f := %s.Set; f(%d)' % (p, k), 'g := %s.Get; %s.N = %d; z += g()' % (p, p, k), 'defer func() {}(); %s.A, %s.X = [2]int{1, 2}, IA{3, 4}' % (p, p), 'x := any(%s); %s.A[0] = 70; z += x.(D).A[0]' % (p, p), 'c := []D{%s}; c[0].A[1] = 12; %s.A[1] = 13; z += c[0].A[1]' % (p, p), 'm := map[int]D{1: %s}; %s.X[1] = 14; z += m[1].X[1]' % (p, p), 'take(%s)' % p, 'c := struct{ D }{%s}; c.X[0] = 15; z += c.X[0]' % p]
    elif u == '[2]D':
        O = ['%s[1] = mkD(%d)' % (p, k), 'c := %s; c[0].A[1] = 21; z += c[0].A[1]' % p, 'for j := range %s { %s[j].X[j] = 22 }' % (p, p), 'for _, e := range %s { e.A[0] = 23; z += e.A[0] }' % p, '%s[0], %s[1] = %s[1], %s[0]' % (p, p, p, p), 's := %s[:]; s[1].Set(24)' % p, 'q := &%s; q[0].A = [2]int{25, 26}' % p, '%s = %s{mkD(3), mkD(4)}' % (p, t)]
    elif u in ('[]D', '[]C', '[]int'):
        el = u[2:]; mv = 'mkD(%d)' % k if el == 'D' else 'mkC(%d)' % k if el == 'C' else '%d' % k
        O = ['%s = append(%s, %s)' % (p, p, mv), '%s = append(%s[:1], %s)' % (p, p, mv), '%s = %s[1:]' % (p, p), 's := %s; s[0] = %s' % (p, mv), '%s[0], %s[1] = %s[1], %s[0]' % (p, p, p, p), 'copy(%s, %s[1:])' % (p, p), 's := %s[:1:1]; s = append(s, %s); s[0] = %s' % (p, mv, mv), 'for j := range %s { %s[j] = %s }' % (p, p, mv)]
    elif u.startswith('map['):
        key = '1' if u.startswith('map[int]') else '"b"'; el = u[u.index(']') + 1:]
        O = ['delete(%s, %s)' % (p, key), 'm := %s; delete(m, %s)' % (p, key), 'clear(%s)' % p] + (['%s["z"] = %d' % (p, k), '%s["a"]++' % p, 'for kk := range %s { %s[kk] = 5 }' % (p, p)] if el == 'int' else ['%s[%s] = %s' % (p, '"a"' if key == '"b"' else '0', '&D{N: %d}' % k if el == '*D' else '&C{EN: %d}' % k)])
    elif u == '*int': O = ['*%s = %d' % (p, k), '%s = &z' % p, '(*%s)++' % p, 'q := %s; *q = 31' % p]
    elif u == '*D': O = ['%s.N = %d' % (p, k), '%s = &D{N: 5}' % p, 'c := *%s; c.A[0] = 41; z += c.A[0]' % p, '*%s = mkD(%d)' % (p, k), '%s.Set(%d)' % (p, k), 'z += %s.Get()' % p]
    elif u == '*[2]D': O = ['%s[0].N = %d' % (p, k), '*%s = [2]D{mkD(1), mkD(2)}' % p, 'c := *%s; c[1].A[0] = 51; z += c[1].A[0]' % p, 'for j := range %s { %s[j].Set(j) }' % (p, p), 's := %s[:]; s[0].X[1] = 52' % p]
    else: continue
    o = R.choice(O); body = setup.replace('; ', '\n\t') if 'func' not in setup else setup
    if rk == 'call' and re.search(r'(^|[ ,(])get\(\)', o) is None: continue
    fn.append('func p%d() {\n\ti, z := 1, 0\n\t_, _ = i, z\n\t%s\n\tbefore := flat(%s)\n\tcp := *(%s)\n\t%s\n\treport(%d, before, flat(%s), flat(&cp), z)\n}' % (n, body, chk, chk, o, n, chk)); n += 1
SRC = '''package main

import (
	"fmt"
	"sort"
)

type My int

func (m *My) Up() { *m += 10 }

type IA [2]int

type TA [2]D

type TS []D

type TC [2]C

type D struct {
	N int
	A [2]int
	S []int
	M map[string]int
	P *int
	X IA
	W My
}

func (d *D) Set(n int) { d.N, d.A[0], d.X[1] = n, n+1, n+2 }

func (d D) Get() int { d.A[0] += 1000; d.X[0]++; return d.N + d.A[0] + d.X[0] }

type E struct {
	EN int
	EA [2]D
}

type G[T any] struct {
	V T
	L []T
}

type C struct {
	D  D
	DA [2]D
	DS []D
	DM map[string]*D
	DP *D
	AP *[2]D
	E
	TA TA
	TS TS
	G  G[D]
}

type B struct {
	C
	CA [2]C
	CS []C
	CP *C
	CM map[int]*C
	CT TC
}

type Box[T any] struct{ V T }

type Wrap struct{ B }

type WrapP struct {
	*B
	n int
}

var pk B

func inc(p *int) { *p += 100 }

func take(d D) { d.A[0] = 1; d.N = 2 }

func mkD(n int) D {
	p := n + 7
	return D{n, [2]int{n + 1, n + 2}, []int{n + 3, n + 4}, map[string]int{"a": n + 5, "b": n + 6}, &p, IA{n + 8, n + 9}, My(n)}
}

func mkC(n int) C {
	dp := mkD(n + 40)
	x, y := mkD(n+50), mkD(n+60)
	return C{D: mkD(n), DA: [2]D{mkD(n + 10), mkD(n + 20)}, DS: []D{mkD(n + 30), mkD(n + 31)}, DM: map[string]*D{"a": &x, "b": &y}, DP: &dp, AP: &[2]D{mkD(n + 70), mkD(n + 80)},
		E: E{n + 90, [2]D{mkD(n + 91), mkD(n + 92)}}, TA: TA{mkD(n + 93), mkD(n + 94)}, TS: TS{mkD(n + 95), mkD(n + 96)}, G: G[D]{mkD(n + 97), []D{mkD(n + 98), mkD(n + 99)}}}
}

func mk() B {
	p, q, r := mkC(300), mkC(400), mkC(500)
	return B{C: mkC(0), CA: [2]C{mkC(100), mkC(200)}, CS: []C{mkC(250), mkC(260)}, CP: &p, CM: map[int]*C{0: &q, 1: &r}, CT: TC{mkC(600), mkC(700)}}
}

func keys[K int | string, V any](m map[K]V) []K {
	r := []K{}
	for k := range m {
		r = append(r, k)
	}
	sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
	return r
}

func (d *D) flat(r []int) []int {
	if d == nil {
		return append(r, -1)
	}
	r = append(r, d.N, d.A[0], d.A[1], d.X[0], d.X[1], int(d.W), len(d.S))
	r = append(r, d.S...)
	for _, k := range keys(d.M) {
		r = append(r, len(k), d.M[k])
	}
	if d.P != nil {
		r = append(r, *d.P)
	}
	return r
}

func flatDs(ds []D, r []int) []int {
	r = append(r, len(ds))
	for i := range ds {
		r = ds[i].flat(r)
	}
	return r
}

func (c *C) flat(r []int) []int {
	if c == nil {
		return append(r, -2)
	}
	r = flatDs(c.DS, flatDs(c.DA[:], c.D.flat(r)))
	for _, k := range keys(c.DM) {
		r = c.DM[k].flat(r)
	}
	r = c.DP.flat(r)
	if c.AP != nil {
		r = flatDs(c.AP[:], r)
	}
	r = flatDs(c.EA[:], append(r, c.EN))
	return flatDs(c.G.L, c.G.V.flat(flatDs(c.TS, flatDs(c.TA[:], r))))
}

func flat(b *B) []int {
	r := b.C.flat(nil)
	r = b.CA[1].flat(b.CA[0].flat(r))
	r = append(r, len(b.CS))
	for i := range b.CS {
		r = b.CS[i].flat(r)
	}
	r = b.CP.flat(r)
	for _, k := range keys(b.CM) {
		r = b.CM[k].flat(r)
	}
	return b.CT[1].flat(b.CT[0].flat(r))
}

func diff(a, b []int) string {
	s, n := "", 0
	for i := 0; i < len(a) && i < len(b) && n < 12; i++ {
		if a[i] != b[i] {
			s += fmt.Sprintf(" %d:%d>%d", i, a[i], b[i])
			n++
		}
	}
	if len(a) != len(b) {
		s += fmt.Sprintf(" len %d>%d", len(a), len(b))
	}
	return s
}

func report(n int, before, after, cp []int, z int) {
	fmt.Printf("%d root%s | copy%s | %d\\n", n, diff(before, after), diff(before, cp), z)
}

func run(n int, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic:", r)
		}
	}()
	f()
}

'''
src = SRC + '\n\n'.join(fn) + '\n\n'
for c in range(0, nf, 200): src += 'func runs%d() {\n' % (c // 200) + ''.join('\trun(%d, p%d)\n' % (i, i) for i in range(c, min(c + 200, nf))) + '}\n\n'
src += 'func main() {\n' + ''.join('\truns%d()\n' % (c // 200) for c in range(0, nf, 200)) + '}\n'
import subprocess
def write(fns):
    ks = [int(re.match(r'func p(\d+)', f).group(1)) for f in fns]
    src = SRC + '\n\n'.join(fns) + '\n\n'
    for c in range(0, len(ks), 200): src += 'func runs%d() {\n' % (c // 200) + ''.join('\trun(%d, p%d)\n' % (i, i) for i in ks[c:c + 200]) + '}\n\n'
    src += 'func main() {\n' + ''.join('\truns%d()\n' % (c // 200) for c in range(0, len(ks), 200)) + '}\n'
    os.makedirs(out, exist_ok=True)
    io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
    io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(8):  # Go's own compiler drops what is not legal
    write(fn); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True).stderr
    lines = {int(x) for x in re.findall(r'main\.go:(\d+):', e)}
    if not lines: break
    own = {}; cur = None
    for i, l in enumerate(io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'), 1):
        m = re.match(r'func p(\d+)\(', l); cur = m.group(1) if m else cur; own[i] = cur
    bad = {own[i] for i in lines}; fn = [f for f in fn if re.match(r'func p(\d+)', f).group(1) not in bad]
print(len(fn), 'functions after', rnd + 1, 'rounds'); sys.exit()
os.makedirs(out, exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src); print(nf, 'functions')
