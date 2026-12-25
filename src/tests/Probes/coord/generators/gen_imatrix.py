# gen_imatrix.py OUTDIR: own packages named like the library's (and like C#'s words), imported beside them in every form
import io, os, sys
out = sys.argv[1]; mod = os.path.basename(out.rstrip('/\\'))
# own package name -> the library package of that name with a type, an interface or a function to use beside it
STD = {
 'errors': ('errors', 'error', 'errors.New("s")'), 'http': ('net/http', 'http.Header', 'http.Header{}'), 'context': ('context', 'context.Context', 'context.Background()'), 'io': ('io', 'io.Reader', 'io.Reader(nil)'),
 'fs': ('io/fs', 'fs.FileMode', 'fs.FileMode(1)'), 'template': ('text/template', '*template.Template', 'template.New("s")'), 'rand': ('math/rand', '*rand.Rand', 'rand.New(rand.NewSource(1))'), 'log': ('log', '*log.Logger', 'log.Default()'),
 'sync': ('sync', '*sync.Mutex', '&sync.Mutex{}'), 'sort': ('sort', 'sort.IntSlice', 'sort.IntSlice{2, 1}'), 'types': ('go/types', 'types.Object', 'types.Object(nil)'), 'strings': ('strings', '*strings.Builder', '&strings.Builder{}'),
 'bytes': ('bytes', '*bytes.Buffer', '&bytes.Buffer{}'), 'url': ('net/url', '*url.URL', '&url.URL{Host: "h"}'), 'json': ('encoding/json', 'json.RawMessage', 'json.RawMessage("1")'), 'time': ('time', 'time.Duration', 'time.Second'),
 'os': ('os', 'os.FileMode', 'os.FileMode(2)'), 'net': ('net', 'net.IP', 'net.IP{1}'), 'big': ('math/big', '*big.Int', 'big.NewInt(3)'), 'list': ('container/list', '*list.List', 'list.New()'), 'token': ('go/token', 'token.Token', 'token.ADD'),
}
PLAIN = ['object', 'string2', 'system', 'core', 'task', 'golib', 'internalx', 'event', 'namespacex', 'action', 'func2', 'lib', 'model', 'v1', 'util', 'go2', 'builtin2', 'main2', 'global', 'params', 'checked', 'record', 'value', 'using2', 'windows', 'collections']
W = lambda p, s: (os.makedirs(os.path.dirname(p), exist_ok=True), io.open(p, 'w', newline='\n', encoding='utf-8').write(s))
os.makedirs(out, exist_ok=True)
W(os.path.join(out, 'go.mod'), 'module example.com/%s\n\ngo 1.26\n' % mod)
PKG = '''package %(n)s

import "fmt"

// T is the package's struct, I its interface, F its func type, G its generic struct, N a defined number.
type T struct {
	V    int
	Next *T
}

func (t T) M() T { t.V++; return t }

func (t *T) Set(v int) { t.V = v }

func (t T) String() string { return fmt.Sprint("%(n)s.", t.V) }

type I interface {
	M() T
	String() string
}

type F func(T) (I, error)

type G[X any] struct{ X X }

func (g G[X]) Get() X { return g.X }

type N int

const C N = 3

var Default = New(5)

func New(v int) T { return T{V: v} }

func Make(f F, t T) (I, error) { return f(t) }

type A = map[string]T
'''
USE = '''package main

import (
	"fmt"
%(imp)s)

type s%(k)s struct {
	%(q)s.T
	f %(q)s.F
	g %(q)s.G[%(q)s.N]
%(sf)s}

type e%(k)s struct{ %(q)s.I }

type d%(k)s %(q)s.T

type a%(k)s = %(q)s.T

type c%(k)s = func(%(q)s.T, %(q)s.N) (%(q)s.I, error)

type p%(k)s[X %(q)s.I] struct{ x X }

func (p p%(k)s[X]) get() %(q)s.T { return p.x.M() }

func f%(k)s(t %(q)s.T, xs ...%(q)s.I) (r %(q)s.I, err error) {
	for _, x := range xs {
		r = x
	}
	if r == nil {
		r = t
	}
	return r, nil
}

func u%(k)s() {
	s := s%(k)s{T: %(q)s.New(1), f: func(t %(q)s.T) (%(q)s.I, error) { return t.M(), nil }, g: %(q)s.G[%(q)s.N]{X: %(q)s.C}%(si)s}
	s.Set(2)
	r, err := %(q)s.Make(s.f, s.T)
	x, _ := f%(k)s(%(q)s.Default, r, &s.T)
	var e e%(k)s = e%(k)s{r}
	d := d%(k)s(s.T)
	var a a%(k)s = %(q)s.T(d)
	var c c%(k)s = func(t %(q)s.T, n %(q)s.N) (%(q)s.I, error) { t.V += int(n); return t, nil }
	y, _ := c(a, 4)
	m := %(q)s.A{"k": a}
	p := p%(k)s[%(q)s.T]{x: a}
	var i any = s.T
	_, isI := i.(%(q)s.I)
	_, isT := i.(%(q)s.T)
	fmt.Println("%(k)s", r, err, x, e.M(), d.V, y, m["k"], p.get(), s.g.Get(), isI, isT)
	fmt.Printf("%%T %%T %%T\\n", s, m, c)
%(su)s}
'''
calls = []
for n in STD:
    W(os.path.join(out, n, n + '.go'), PKG % dict(n=n))
for n in PLAIN:
    W(os.path.join(out, n, n + '.go'), PKG % dict(n=n))
B = 'example.com/%s/' % mod
for n, (sp, st, sv) in STD.items():
    base = sp.split('/')[-1]
    # 1: own package under an alias, the library's plain; 2: the library's under an alias, own plain; 3: own alone; 4: both aliased
    for form, (imp, q, l) in {'a': ('\town%s "%s%s"\n\t"%s"\n' % (n, B, n, sp), 'own' + n, base), 'b': ('\t"%s%s"\n\tstd%s "%s"\n' % (B, n, n, sp), n, 'std' + n), 'c': ('\t"%s%s"\n' % (B, n), n, None), 'd': ('\tmy%s "%s%s"\n\tlib%s "%s"\n' % (n, B, n, n, sp), 'my' + n, 'lib' + n)}.items():
        k = form.upper() + n
        t = st if l is None else st.replace(base + '.', l + '.')
        v = sv if l is None else sv.replace(base + '.', l + '.')
        if l is not None and n == 'errors':
            sf, si, su = '\tstd error\n', ', std: ' + v, '\tfmt.Println(s.std)\n'
        elif l is not None:
            sf, si, su = '\tstd %s\n' % t, ', std: ' + v, '\tfmt.Printf("%T\\n", s.std)\n'
        else:
            sf = si = su = ''
        W(os.path.join(out, 'use_%s_%s.go' % (n, form)), USE % dict(imp=imp, k=k, q=q, sf=sf, si=si, su=su))
        calls.append('u' + k)
for n in PLAIN:
    for form, (imp, q) in {'c': ('\t"%s%s"\n' % (B, n), n), 'd': ('\tmy%s "%s%s"\n' % (n, B, n), 'my' + n)}.items():
        k = form.upper() + n
        W(os.path.join(out, 'use_%s_%s.go' % (n, form)), USE % dict(imp=imp, k=k, q=q, sf='', si='', su=''))
        calls.append('u' + k)
W(os.path.join(out, 'main.go'), 'package main\n\nfunc main() {\n' + ''.join('\t%s()\n' % c for c in calls) + '}\n')
print(len(calls), 'files,', len(STD) + len(PLAIN), 'packages')
