# gen_vmatrix.py OUTDIR SEED UNIVERSES: package variables that depend on each other across files and packages; the trace is the order of initialization
import io, os, random, re, shutil, sys
out, seed, nu = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = 'example.com/' + os.path.basename(out.rstrip('/\\'))
W = lambda p, s: (os.makedirs(os.path.dirname(p), exist_ok=True), io.open(p, 'w', newline='\n', encoding='utf-8').write(s))
shutil.rmtree(out, ignore_errors=True)
W(out + '/go.mod', 'module %s\n\ngo 1.26\n' % mod)
W(out + '/tr/tr.go', '''package tr

import (
	"fmt"
	"strings"
	"sync"
)

var (
	mu  sync.Mutex
	log []string
)

// T notes that name got v.
func T[V any](name string, v V) V {
	mu.Lock()
	defer mu.Unlock()
	log = append(log, name)
	return v
}

func Id[V any](v V) V { return v }

func Two(v int) (int, int) { return v, v + 1 }

func Err(v int) (int, error) { return v, nil }

func Go(f func() int) chan int {
	c := make(chan int)
	go func() { c <- f() }()
	return c
}

func Chan(v int) chan int {
	c := make(chan int, 1)
	c <- v
	return c
}

// Peek reads a value of Chan and puts it back.
func Peek(c chan int) int {
	v := <-c
	c <- v
	return v
}

// S is a struct with methods of both kinds.
type S struct {
	A int
	B []int
}

func (s S) Get() int { return s.A }

func (s *S) Ptr() int { return s.A + len(s.B) }

func (s S) String() string { return strings.Repeat("x", (s.A%7+7)%7) }

func Dump() {
	for i := 0; i < len(log); i += 12 {
		fmt.Println(strings.Join(log[i:min(i+12, len(log))], " "))
	}
}
''')
KIND = {  # type of variable: (initializer around an int expression, int getter)
 'int': ('%s', '%s'), 'str': ('fmt.Sprint(%s)', 'len(%s)'), 'sl': ('[]int{%s, 1}', '%s[0]'), 'mp': ('map[string]int{"k": %s}', '%s["k"]'), 'st': ('tr.S{A: %s}', '%s.A'), 'stm': ('tr.S{A: %s}', '%s.Get()'),
 'pt': ('&tr.S{A: %s}', '%s.Ptr()'), 'fn': ('func() int { return %s }', '%s()'), 'any': ('any(%s)', '%s.(int)'), 'arr': ('[2]int{%s, 1}', '%s[0]'), 'ifc': ('fmt.Stringer(tr.S{A: %s})', 'len(%s.String())'),
 'mv': ('tr.S{A: %s}.Get', '%s()'), 'ch': ('tr.Chan(%s)', 'tr.Peek(%s)'), 'go': ('<-tr.Go(func() int { return %s })', '%s'), 'id': ('tr.Id(%s)', '%s'), 'iife': ('func() int { return %s }()', '%s'),
 'sls': ('[]tr.S{{A: %s}, {B: []int{1}}}', '%s[0].A'), 'mf': ('map[string]func() int{"f": func() int { return %s }}', '%s["f"]()'), 'i64': ('int64(%s)', 'int(%s)'), 'pp': ('new(int)', '*%s'),
}
allp = []
for u in range(nu):
    pub = []  # exported names of earlier packages of this universe: (package, getter text)
    np = R.randint(2, 5)
    for p in range(np):
        pk = 'u%02dp%d' % (u, p); path = '%s/u%02d/%s' % (mod, u, 'abcde'[R.randrange(5)] + pk); files = [[], [], []][:R.randint(1, 3)]; ents = []  # (getter)
        newpub = []; n = R.randint(5, 16); tname = 0
        def expr(k=None):
            c = R.randint(0, 3) if k is None else k; ts = []
            for _ in range(c):
                if pub and R.random() < .3: q, g = R.choice(pub); used.add(q); ts.append(g)
                elif ents: ts.append(R.choice(ents))
            ts.append(str(R.randint(1, 9)))
            return ' + '.join(ts) if len(ts) < 3 or R.random() < .7 else '%s*(%s)' % (ts[0], ' + '.join(ts[1:]))
        used = set(); fused = {}
        items = []
        for i in range(n):
            r = R.random(); used = set()
            nm = R.choice(['v', 'V', 'x', 'Name', 'a']) + '%d' % i
            if r < .60:
                kd = R.choice(list(KIND)); ini, get = KIND[kd]; e = ini if kd == 'pp' else ini % expr()
                if kd in ('ifc',) and R.random() < .5: pass
                tr = R.random() < .75; e2 = 'tr.T("%s.%s", %s)' % (pk, nm, e) if tr else e
                items.append(('var %s = %s' % (nm, e2), set(used))); g = get % nm
            elif r < .66: items.append(('var %s, %s = tr.Two(tr.T("%s.%s", %s))' % (nm, nm + 'b', pk, nm, expr()), set(used))); ents.append(nm + 'b'); g = nm
            elif r < .69: items.append(('var %s, _ = tr.Err(%s)' % (nm, expr()), set(used))); g = nm
            elif r < .72: items.append(('var _ = tr.T("%s._%d", %s)' % (pk, i, expr()), set(used))); continue
            elif r < .75: items.append(('var %s int' % nm, set())); g = nm
            elif r < .85: items.append(('func %s() int { return %s }' % (nm, expr()), set(used))); g = nm + '()'
            elif r < .89: items.append(('func %s[T any](v T) int { _ = v; return %s }' % (nm, expr()), set(used))); g = nm + R.choice(['(1)', '("s")', '[int](2)'])
            elif r < .94:
                ty = 'T%d%s' % (i, 'x'); ptr = R.random() < .4
                items.append(('type %s struct{ F int }\n\nfunc (m %s%s) Me() int { return m.F + %s }' % (ty, '*' if ptr else '', ty, expr()), set(used)))
                g = R.choice(['(&%s{F: 2}).Me()' % ty, '(*%s).Me(&%s{})' % (ty, ty)] if ptr else ['%s{F: 2}.Me()' % ty, '%s.Me(%s{})' % (ty, ty), '(&%s{}).Me()' % ty]); ents.append(g); continue
            else:
                a = expr(); s1 = set(used); b = expr()
                items.append(('func %s(n int) int {\n\tif n <= 0 {\n\t\treturn %s\n\t}\n\treturn %s(n - 1)\n}\n\nfunc %s(n int) int {\n\tif n <= 0 {\n\t\treturn %s\n\t}\n\treturn %s(n - 1)\n}' % (nm, a, nm + 'r', nm + 'r', b, nm), s1 | set(used))); g = nm + '(%d)' % R.randint(0, 3)
            ents.append(g)
            if nm[0].isupper(): newpub.append((path, re.sub(r'\b%s\b' % nm, pk + '.' + nm, g)))
        for i in range(R.randint(0, 3)):
            used = set(); items.append(('func init() { tr.T("%s.init%d", %s) }' % (pk, i, expr(2)), set(used)))
        R.shuffle(items)
        for it in items: R.choice(files).append(it)
        for fi, f in enumerate(files):
            body = '\n\n'.join(t for t, _ in f); imp = set().union(*[s for _, s in f]) if f else set()
            if 'fmt.' in body: imp.add('fmt')
            if 'tr.' in body: imp.add(mod + '/tr')
            std = sorted(x for x in imp if '.' not in x); own = sorted(x for x in imp if '.' in x)
            alias = lambda x: '\t"%s"' % x if x.endswith('/tr') or '.' not in x else '\t%s "%s"' % (x.rsplit('/', 1)[1][1:], x)
            W('%s/u%02d/%s/%s.go' % (out, u, path.rsplit('/', 1)[1], ['m', 'b', 'z'][fi]), 'package %s\n\n%s%s\n' % (pk, 'import (\n%s\n)\n\n' % '\n'.join([alias(x) for x in std] + ([''] if std and own else []) + [alias(x) for x in own]) if imp else '', body))
        W('%s/u%02d/%s/zz.go' % (out, u, path.rsplit('/', 1)[1]), 'package %s\n\nimport (\n\t"fmt"\n%s)\n\n// Values shows every value.\nfunc Values() { fmt.Println("%s"%s) }\n' % (pk, '\n\t"%s/tr"\n' % mod if any('tr.' in e for e in ents) else '', pk, ''.join(', ' + e for e in ents)))
        allp.append((path, pk)); pub += newpub
R.shuffle(allp)
W(out + '/main.go', 'package main\n\nimport (\n%s\n\t"%s/tr"\n)\n\nfunc main() {\n\ttr.Dump()\n%s}\n' % ('\n'.join('\t%s "%s"' % (pk, x) for x, pk in allp), mod, ''.join('\t%s.Values()\n' % pk for _, pk in sorted(allp, key=lambda t: t[1]))))
print(len(allp), 'packages')
