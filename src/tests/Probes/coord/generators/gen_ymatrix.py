# gen_ymatrix.py OUTDIR SEED TYPES: random defined types of every constructor with random method sets (value, pointer, promoted, generic), and what an interface holding one says: assertion, type switch, call, ==, map key, %T %v %+v, reflect
import io, os, random, re, subprocess, sys
out, seed, nt = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
METH = {'M0': ('() int', 'return {k}'), 'M1': ('() string', 'return "m{k}"'), 'M2': ('(a int) int', 'return a + {k}'), 'String': ('() string', 'return "S{k}"'), 'Error': ('() string', 'return "E{k}"'), 'M3': ('(v ...int) (int, error)', 'return len(v) + {k}, nil'), 'Set': ('(a int)', 'seen = append(seen, a+{k})'), 'Len': ('() int', 'return {k} * 2'), 'priv': ('() int', 'return {k} * 3'), 'M4': ('(p *int) *int', '*p += {k}; return p'), 'Unwrap': ('() error', 'return nil')}
CTOR = [('int', ['{T}(3)', '{T}(4)']), ('string', ['{T}("a")', '{T}("b")']), ('float64', ['{T}(1.5)']), ('bool', ['{T}(true)']), ('byte', ['{T}(65)', '{T}(7)']), ('rune', ['{T}(66)']), ('[]int', ['{T}{{1, 2}}', '{T}(nil)', '{T}{{}}']), ('[]byte', ['{T}("xy")', '{T}(nil)']), ('map[string]int', ['{T}{{"k": 1}}', '{T}(nil)']), ('[2]int', ['{T}{{1, 2}}', '{T}{{}}']), ('[1]any', ['{T}{{1}}', '{T}{{"q"}}']), ('func(int) int', ['{T}(nil)']), ('chan int', ['{T}(nil)']), ('struct{ A int; B string }', ['{T}{{1, "x"}}', '{T}{{}}']), ('struct{ p int; Q []int }', ['{T}{{1, nil}}', '{T}{{2, []int{{3}}}}']), ('struct{}', ['{T}{{}}']), ('complex128', ['{T}(1 + 2i)']), ('uint64', ['{T}(9)']), ('error', None), ('struct{ I any }', ['{T}{{1}}', '{T}{{[]int{{1}}}}', '{T}{{}}'])]
decl, vals, names = [], [], []; k = 0
def methods(T, base, gen=''):
    global k
    ms = []
    for m in R.sample(sorted(METH), R.choice([0, 1, 1, 2, 2, 3, 4])):
        k += 1; ptr = R.random() < .4 and base != 'error'; sig, b = METH[m]; ms.append((m, ptr)); decl.append('func (%s%s%s) %s%s { %s }' % ('*' if ptr else '', T, gen, m, sig, b.format(k=k)))
    return ms
plain = []
for i in range(nt):
    T = 'T%d' % i; r = R.random()
    if r < .6 or len(plain) < 3:
        u, vs = R.choice([c for c in CTOR if c[1]]); decl.append('type %s %s' % (T, u)); methods(T, u); vs = [v.format(T=T) for v in vs]; plain.append((T, u))
    elif r < .85:           # a struct that embeds others
        es = R.sample(plain, R.randint(1, 2)); es = [(('*' if R.random() < .4 else '') + e[0], e) for e in es]; extra = R.choice(['', '\n\tC int', '\n\terror', '\n\tfmt.Stringer', '\n\tI2'])
        decl.append('type %s struct {\n%s%s\n}' % (T, '\n'.join('\t' + e[0] for e in es), extra)); methods(T, 'struct') if R.random() < .4 else None
        z = lambda e: next(c[1][0] for c in CTOR if c[1] and c[0] == e[1]).format(T=e[0])
        vs = ['%s{%s}' % (T, ', '.join('%s: %s' % (e[1][0], ('ptrTo(%s)' % z(e[1])) if e[0][0] == '*' else z(e[1])) for e in es))]; vs += ['%s{}' % T] if not any(e[0][0] == '*' for e in es) and not extra.strip().startswith(('error', 'fmt', 'I2')) else []
        plain.append((T, None)) if 0 else None
    else:                   # generic
        u = R.choice(['struct{ V E }', '[]E', 'map[string]E', 'func(E)', '[2]E', 'struct{ N int; P *E }']); decl.append('type %s[E any] %s' % (T, u)); methods(T, 'g', '[E]'); a = R.choice(['int', 'string', '[]int', 'T0', 'any', '*int'])
        T = '%s[%s]' % (T, a); vs = ['%s{}' % T] if 'func' not in u else ['%s(nil)' % T]
    names.append(T); vals += [(T, v) for v in vs] + [('*' + T, 'ptrTo(%s)' % vs[0])] + ([('*' + T, '(*%s)(nil)' % T)] if R.random() < .3 else [])
IF = {'I0': 'M0() int', 'I1': 'M1() string', 'I2': 'M2(a int) int', 'I3': 'M3(v ...int) (int, error)', 'IL': 'Len() int', 'IP': 'priv() int', 'I4': 'M4(p *int) *int', 'ISet': 'Set(int)'}
ifs = ['type %s interface{ %s }' % (n, m) for n, m in IF.items()] + ['type I01 interface {\n\tI0\n\tI1\n}', 'type I0L interface {\n\tI0\n\tIL\n}', 'type I2S interface {\n\tI2\n\tfmt.Stringer\n}', 'type IG[E any] interface{ M2(a E) E }', 'type IES interface {\n\terror\n\tfmt.Stringer\n}']
AI = list(IF) + ['I01', 'I0L', 'I2S', 'IG[int]', 'IES', 'error', 'fmt.Stringer', 'interface{ M0() int; M2(int) int }', 'interface{ Unwrap() error }', 'interface{ M1() string }']
def tests():
    fs = []
    a = ['func asserts(k int, v any) {', '\tvar o []string', '\tyes := func(n string, ok bool) { if ok { o = append(o, n) } }']
    for i, t in enumerate(AI): a.append('\t{ _, ok := v.(%s); yes(%s, ok) }' % (t, '"' + re.sub(r'\W+', '_', t) + '"'))
    pl = ['int', 'string', '[]int', 'map[string]int', '[2]int', 'func(int) int', 'struct{ A int; B string }', 'float64', '[]byte', 'byte', 'rune', 'bool', 'struct{}', 'chan int', '*int', '[1]any', 'any']
    for t in pl: a.append('\t{ _, ok := v.(%s); yes("%s", ok) }' % (t, re.sub(r'\W+', '_', t)))
    fs.append('\n'.join(a) + '\n\tfmt.Println(k, "as", o)\n}')
    c = ['func calls(k int, v any) {', '\tdefer func() { if r := recover(); r != nil { fmt.Println(k, "call panics", short(r)) } }()', '\tn := 5']
    for t, e in [('I0', 'x.M0()'), ('I1', 'x.M1()'), ('I2', 'x.M2(3)'), ('IL', 'x.Len()'), ('IP', 'x.priv()'), ('I01', 'x.M1()'), ('I0L', 'x.Len()'), ('I2S', 'x.String()'), ('IG[int]', 'x.M2(8)'), ('error', 'x.Error()'), ('fmt.Stringer', 'x.String()'), ('interface{ M0() int; M2(int) int }', 'x.M0()+x.M2(1)'), ('I4', '*x.M4(&n)')]: c.append('\tif x, ok := v.(%s); ok { fmt.Println(k, "call", %s) }' % (t, e))
    c += ['\tif x, ok := v.(I3); ok { a, e := x.M3(1, 2); fmt.Println(k, "call", a, e) }', '\tif x, ok := v.(ISet); ok { x.Set(2); fmt.Println(k, "set", seen); f := x.Set; f(4); fmt.Println(k, "set", seen) }', '}']; fs.append('\n'.join(c))
    for s in range(6):
        cases = R.sample(sorted(set(names + ['*' + n for n in names] + AI + pl[:-1] + ['nil', 'nil'])), min(26, 10 + 2 * nt)); b = ['func sw%d(k int, v any) {' % s, '\tswitch x := v.(type) {']; i = 0; default = R.randint(0, 8)
        while i < len(cases):
            g = cases[i:i + R.choice([1, 1, 1, 2, 3])]; i += len(g)
            if i > default >= 0: b.append('\tdefault:\n\t\tfmt.Printf("%%d sw%d default %%T\\n", k, x)' % s); default = -1
            b.append('\tcase %s:\n\t\tfmt.Printf("%%d sw%d c%d %%T\\n", k, x)' % (', '.join(g), s, i))
        fs.append('\n'.join(b + ['\t}', '}']))
    return fs
fs = tests(); idx = list(range(len(vals)))
def fields(): return ['v%d' % i for i in idx]
HEAD = '''package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

var seen []int

func ptrTo[T any](v T) *T { return &v }

func short(r any) string { s := fmt.Sprint(r); if i := strings.Index(s, "0x"); i >= 0 { s = s[:i] }; return s }

func same(k, j int, a, b any) {
	defer func() { if r := recover(); r != nil { fmt.Println(k, j, "== panics", r) } }()
	if a == b { fmt.Println(k, j, "equal") }
}

func key(k int, m map[any]int, v any) {
	defer func() { if r := recover(); r != nil { fmt.Println(k, "key panics", r) } }()
	m[v]++
	fmt.Println(k, "key", len(m), m[v])
}

func show(k int, v any) {
	defer func() { if r := recover(); r != nil { fmt.Println(k, "show panics", short(r)) } }()
	t := reflect.TypeOf(v)
	fmt.Printf("%d %T kind %v methods %d comparable %v name %q\\n", k, v, t.Kind(), t.NumMethod(), t.Comparable(), t.Name())
	for i := range t.NumMethod() { fmt.Println(k, " ", t.Method(i).Name, t.Method(i).Type) }
	for _, it := range []reflect.Type{reflect.TypeFor[I0](), reflect.TypeFor[I01](), reflect.TypeFor[error](), reflect.TypeFor[fmt.Stringer](), reflect.TypeFor[IG[int]](), reflect.TypeFor[IP]()} { fmt.Print(t.Implements(it), " ") }
	fmt.Println()
	if t.Kind() != reflect.Pointer && t.Kind() != reflect.Func && t.Kind() != reflect.Chan && !strings.Contains(fmt.Sprintf("%#v", v), "0x") {
		fmt.Printf("%d %v | %+v | %#v | %s\\n", k, v, v, v, short(fmt.Sprintf("%d", v)))
	}
	if e, ok := v.(error); ok {
		w := fmt.Errorf("w: %w", e)
		fmt.Println(k, "err", errors.Is(w, e), errors.Unwrap(w) == e, short(w))
	}
}

'''
def write():
    src = HEAD + '\n\n'.join(ifs) + '\n\n' + '\n\n'.join(decl) + '\n\n' + '\n\n'.join(fs) + '\n\nfunc main() {\n\tvar vs []any\n' + ''.join('\tvs = append(vs, %s)\n' % vals[i][1] for i in idx) + '''	vs = append(vs, nil, 3, "a", []int{1}, struct{ A int; B string }{1, "x"}, errors.New("e"))
	m := map[any]int{}
	for k, v := range vs {
		if v != nil { show(k, v) }
		asserts(k, v)
		calls(k, v)
%s		key(k, m, v)
		for j, w := range vs { if j >= k { same(k, j, v, w) } }
	}
}
''' % ''.join('\t\tsw%d(k, v)\n' % s for s in range(6))
    os.makedirs(out, exist_ok=True); io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod); io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src)
for rnd in range(30):
    write(); subprocess.run(['gofmt', '-w', 'main.go'], cwd=out); e = subprocess.run(['go', 'build', '-gcflags=-e', '-o', 'x.exe', '.'], cwd=out, capture_output=True, text=True, encoding='utf-8').stderr
    if not e.strip(): break
    if rnd == 0: print('\n'.join(sorted({re.sub(r'.*?go:\d+:\d+: ', '', l)[:130] for l in e.split('\n') if 'main.go' in l})[:12]))
    L = io.open(os.path.join(out, 'main.go'), encoding='utf-8').read().split('\n'); done = False
    for q in sorted({int(x) for x in re.findall(r'main\.go:(\d+):', e)}):
        l = L[q - 1].strip()
        m = re.match(r'case (.*):$', l)
        if m:                       # impossible or duplicate case: take the named type out
            for f in range(len(fs)):
                for w in re.findall(r'main\.go:%d:\d+: (?:impossible type switch case: .*?cannot have dynamic type (\S+)|duplicate case (\S+) in type switch)' % q, e):
                    t = [x for x in w if x][0]; n = re.sub(r'(?m)^\tcase %s:$' % re.escape(m.group(1)), '\tcase %s:' % ', '.join([x for x in re.split(r', (?![^{]*})', m.group(1)) if x != t] or ['uintptr']), fs[f]); done |= n != fs[f]; fs[f] = n
        d = [x for x in decl if l and l in re.sub(r'\s+', ' ', x)] if l.startswith('func (') else []
        for x in d: decl.remove(x); done = True
        if 'vs = append' in l:
            for i in list(idx):
                if vals[i][1] in l: idx.remove(i); done = True
    if not done: print('stuck', e[:900]); break
print(len(names), 'types', len(idx), 'values after', rnd + 1, 'rounds')
