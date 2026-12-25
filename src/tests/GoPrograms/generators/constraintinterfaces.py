# gen_shmatrix.py NAME SEED   random interfaces whose methods take and give funcs, maps, slices and pointers over types of one-word and other
# packages, as constraints of generic structs: the package's own interface and another package's, pointer, value and interface type arguments
import io, os, random, sys
name, seed = sys.argv[1], int(sys.argv[2]); R = random.Random(seed); NI = 14
IMPORTS = {'io': 'io', 'time': 'time', 'context': 'context', 'fs': 'io/fs', 'url': 'net/url', 'bytes': 'bytes', 'strings': 'strings', 'sort': 'sort', 'big': 'math/big', 'os': 'os', 'iter': 'iter', 'atomic': 'sync/atomic', 'be': 'example.com/%s/be' % name}
LEAF = ['int', 'string', 'bool', 'float64', 'error', 'any', 'byte', 'io.Reader', 'io.Reader', 'time.Duration', 'time.Duration', 'time.Time', 'context.Context', 'context.Context', 'fs.FileMode',
        'fs.FileInfo', '*url.URL', '*bytes.Buffer', '*strings.Builder', 'sort.IntSlice', '*big.Int', 'be.Rec', '*be.Rec', 'be.Kind', 'be.Named', 'be.LoadFunc', 'be.Index', 'time.Month', 'os.FileInfo', 'os.FileMode', '*atomic.Int64']
KEY = ['int', 'string', 'time.Duration', 'be.Kind', 'fs.FileMode', 'time.Month']
class F:
    def __init__(s, ps, rs, var=False): s.ps, s.rs, s.var = ps, rs, var
class M:
    def __init__(s, k, e): s.k, s.e = k, e
class G:
    def __init__(s, n, a): s.n, s.a = n, a
class S:
    def __init__(s, e): s.e = e
def ty(d):
    r = R.random()
    if d <= 0 or r < .38: return R.choice(LEAF)
    if r < .70: return fn(d - 1)
    if r < .85: return M(R.choice(KEY), ty(d - 1))
    if r < .93: return S(ty(d - 1))
    n = R.choice(['be.Box', 'be.Box', 'iter.Seq', 'iter.Seq2', 'be.Pair'])
    return G(n, [R.choice(KEY + ['io.Reader', 'be.Rec']) if n != 'be.Pair' else R.choice(KEY)] * 0 + [ty(d - 1) if n != 'be.Pair' else R.choice(KEY)] + ([ty(d - 1)] if n in ('iter.Seq2', 'be.Pair') else []))
def fn(d): return F([ty(d) for _ in range(R.choice([0, 1, 1, 2]))], [ty(d) for _ in range(R.choice([0, 1, 1, 1, 2]))], R.random() < .12)
def sp(t):
    if isinstance(t, str): return t
    if isinstance(t, G): return '%s[%s]' % (t.n, ', '.join(sp(a) for a in t.a))
    if isinstance(t, S): return '[]' + sp(t.e)
    if isinstance(t, M): return 'map[%s]%s' % (t.k, sp(t.e))
    return 'func' + sig(t)
def sig(f, names=False):
    ps = [sp(p) for p in f.ps]
    if f.var and ps: ps[-1] = '...' + ps[-1]
    if names: ps = ['a%d %s' % (i, p) for i, p in enumerate(ps)]
    rs = [sp(r) for r in f.rs]
    return '(' + ', '.join(ps) + ')' + ('' if not rs else ' ' + rs[0] if len(rs) == 1 else ' (' + ', '.join(rs) + ')')
Z = {'int': '7', 'string': '"s"', 'bool': 'true', 'float64': '2.5', 'error': 'be.Err', 'any': 'any(9)', 'byte': 'byte(65)', 'io.Reader': 'io.Reader(strings.NewReader("rd"))', 'time.Duration': '3 * time.Second',
     'time.Time': 'time.Unix(60, 0).UTC()', 'context.Context': 'context.Background()', 'fs.FileMode': 'fs.FileMode(0o640)', 'fs.FileInfo': 'fs.FileInfo(nil)', '*url.URL': '&url.URL{Host: "h"}',
     '*bytes.Buffer': 'bytes.NewBufferString("buf")', '*strings.Builder': 'new(strings.Builder)', 'sort.IntSlice': 'sort.IntSlice{3, 1}', '*big.Int': 'big.NewInt(12)', 'be.Rec': 'be.Rec{A: 1, B: "r"}',
     '*be.Rec': '&be.Rec{A: 2, B: "p"}', 'be.Kind': 'be.Kind(4)', 'be.Named': 'be.Named(be.Word("w"))', 'be.LoadFunc': 'be.LoadFunc(func(io.Reader) error { return nil })',
     'be.Index': 'be.Index{"i": strings.NewReader("ix")}', 'time.Month': 'time.March', 'os.FileInfo': 'os.FileInfo(nil)', 'os.FileMode': 'os.FileMode(0o600)', '*atomic.Int64': 'new(atomic.Int64)'}
def zero(t, d=0):
    if isinstance(t, str): return Z[t]
    if isinstance(t, G):
        if t.n == 'be.Box': return '%s{V: %s}' % (sp(t), zero(t.a[0], d + 1))
        if t.n == 'be.Pair': return '%s{K: %s, V: %s}' % (sp(t), zero(t.a[0], d + 1), zero(t.a[1], d + 1))
        return '%s(func(yield func(%s) bool) { yield(%s) })' % (sp(t), ', '.join(sp(a) for a in t.a), ', '.join(zero(a, d + 1) for a in t.a))
    if isinstance(t, S): return '%s{%s}' % (sp(t), zero(t.e, d + 1))
    if isinstance(t, M): return '%s{%s: %s}' % (sp(t), Z[t.k], zero(t.e, d + 1))
    return 'func%s { %s }' % (sig(t), 'return ' + ', '.join(zero(r, d + 1) for r in t.rs) if t.rs else '')
cnt = [0]
def show(t, v, ind, out, d=0):
    p = '\t' * ind
    if isinstance(t, str):
        e = {'error': '%s == be.Err', 'io.Reader': 'be.Read(%s)', 'context.Context': '%s.Err()', 'fs.FileInfo': '%s == nil', '*url.URL': '%s.Host', '*bytes.Buffer': '%s.String()', '*strings.Builder': '%s.Len()',
             '*big.Int': '%s.String()', '*be.Rec': '%s.B', 'be.Named': '%s.Name()', 'be.LoadFunc': '%s(nil)', 'be.Index': 'len(%s)', 'os.FileInfo': '%s == nil', '*atomic.Int64': '%s.Load()'}.get(t, '%s') % v
        out.append('%sfmt.Println("  ", %s)' % (p, e)); return
    cnt[0] += 1; x = 'x%d' % cnt[0]
    if isinstance(t, G):
        if t.n == 'be.Box': show(t.a[0], v + '.V', ind, out, d + 1); return
        if t.n == 'be.Pair': show(t.a[0], v + '.K', ind, out, d + 1); show(t.a[1], v + '.V', ind, out, d + 1); return
        ns = ['%s_%d' % (x, i) for i in range(len(t.a))]
        out.append('%sfor %s := range %s {' % (p, ', '.join(ns), v))
        for n, a in zip(ns, t.a): show(a, n, ind + 1, out, d + 1)
        out.append(p + '}'); return
    if isinstance(t, S): out.append('%sfor _, %s := range %s {' % (p, x, v)); show(t.e, x, ind + 1, out, d + 1); out.append(p + '}'); return
    if isinstance(t, M): out.append('%sfor k%s, %s := range %s {\n%s\tfmt.Println("  key", k%s)' % (p, x, x, v, p, x)); show(t.e, x, ind + 1, out, d + 1); out.append(p + '}'); return
    args = ', '.join(zero(a) for a in t.ps); names = ['%s_%d' % (x, i) for i in range(len(t.rs))]
    if d > 3 or not names: out.append('%s%s(%s)' % (p, v, args) if not names else '%s%s = %s(%s)' % (p, ', '.join('_' for _ in names), v, args)); return
    out.append('%s%s := %s(%s)' % (p, ', '.join(names), v, args))
    for n, r in zip(names, t.rs): show(r, n, ind, out, d + 1)
ifaces = []
for i in range(NI): ifaces.append((R.random() < .45, [('M%d%s' % (i, c), fn(2)) for c in 'abc'[:R.choice([1, 2, 3])]]))
def qual(s, pkg): return s.replace('be.', '') if pkg == 'be' else s
def idecl(i, pkg):
    return 'type I%d interface {\n%s}\n' % (i, ''.join('\t%s%s\n' % (m, qual(sig(f), pkg)) for m, f in ifaces[i][1]))
def head(pkg, body):
    use = sorted(p for a, p in IMPORTS.items() if (a + '.') in body and not (pkg == 'be' and a == 'be')); use += ['fmt'] if 'fmt.' in body else []
    import re
    use = [p for a, p in IMPORTS.items() if re.search(r'(?:(?<![\w.])|(?<=\.\.\.))%s\.[A-Z]' % a, body) and not (pkg == 'be' and a == 'be')] + (['fmt'] if 'fmt.' in body else []) + (['errors'] if 'errors.' in body else [])
    return 'package %s\n\nimport (\n%s)\n\n' % (pkg, ''.join('\t"%s"\n' % p for p in sorted(set(use)))) + body
be = '''type Rec struct {
	A int
	B string
}

type Kind int
type Named interface{ Name() string }
type Word string
type LoadFunc func(rd io.Reader) error
type Index map[string]io.Reader
type Box[T any] struct{ V T }
type Pair[K comparable, V any] struct {
	K K
	V V
}

func (w Word) Name() string { return string(w) }

var Err = errors.New("e")

func Read(r io.Reader) string {
	if r == nil {
		return "nil"
	}
	b, _ := io.ReadAll(r)
	return string(b)
}

''' + '\n'.join(idecl(i, 'be') for i in range(NI) if ifaces[i][0])
main, calls = [], []
for i, (foreign, ms) in enumerate(ifaces):
    if not foreign: main.append(idecl(i, 'main'))
    C = ('be.' if foreign else '') + 'I%d' % i
    for kind, recv in (('P', '*P%d'), ('V', 'V%d')):
        main.append('type %s%d struct{ n int }\n' % (kind, i))
        for m, f in ms:
            b = ['\tfmt.Println("%s%d.%s")' % (kind, i, m)]
            for j, p in enumerate(f.ps):
                if f.var and j == len(f.ps) - 1: b.append('\tfmt.Println("  n", len(a%d))' % j)
                elif not isinstance(p, str) and R.random() < .7: show(p, 'a%d' % j, 1, b, 1)
            if f.rs: b.append('\treturn ' + ', '.join(zero(r) for r in f.rs))
            main.append('func (x %s) %s%s {\n%s\n}\n' % (recv % i, m, sig(f, True), '\n'.join(b)))
    main.append('type G%d[T %s] struct {\n\tv T\n\tlast time.Time\n}\n' % (i, C))
    b = []
    for m, f in ms:
        args = ', '.join(zero(a) for a in f.ps); names = ['r%s%d' % (m[-1], j) for j in range(len(f.rs))]
        b.append('\t' + (', '.join(names) + ' := ' if names else '') + 'g.v.%s(%s)' % (m, args))
        for n, r in zip(names, f.rs): show(r, n, 1, b)
    main.append('func (g *G%d[T]) Do() {\n%s\n}\n' % (i, '\n'.join(b)))
    main.append('func New%d[T %s](v T) *G%d[T] { return &G%d[T]{v: v} }\n' % (i, C, i, i))
    calls.append('\t(&G%d[*P%d]{v: &P%d{}}).Do()\n\tNew%d(V%d{}).Do()' % (i, i, i, i, i))
    if R.random() < .4: calls.append('\tNew%d[%s](&P%d{}).Do()' % (i, C, i))
    if R.random() < .3:
        main.append('type H%d[T %s, U interface{ comparable }] struct {\n\tm map[U]T\n}\n\nfunc (h H%d[T, U]) Each(f func(U, T)) {\n\tfor k, v := range h.m {\n\t\tf(k, v)\n\t}\n}\n' % (i, C, i))
        calls.append('\tH%d[*P%d, string]{m: map[string]*P%d{"k": {}}}.Each(func(k string, p *P%d) { fmt.Println(k, p.n) })' % (i, i, i, i))
body = '\n'.join(main) + '\nfunc main() {\n' + '\n'.join(calls) + '\n}\n'
os.makedirs(name + '/be', exist_ok=True)
w = lambda p, s: io.open(p, 'w', encoding='utf-8', newline='\n').write(s)
w(name + '/go.mod', 'module example.com/%s\n\ngo 1.26\n' % name); w(name + '/be/be.go', head('be', be)); w(name + '/main.go', head('main', body))
