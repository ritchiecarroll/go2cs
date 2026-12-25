# gen_bmatrix.py OUTDIR SEED FUNCS   COPIES OF VALUES: arrays and structs that hold arrays cross every place where Go copies; after each step what every place holds
import io, os, random, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
n = lambda: R.randint(0, 99); b01 = lambda: R.randint(0, 1)
def S(): return 'S{%d, [2]int{%d, %d}}' % (n(), n(), n())
T = {  # name: (Go type, a literal, mutations of an lvalue, named with methods, comparable)
 'a3': ('[3]int', lambda: '[3]int{%d, %d, %d}' % (n(), n(), n()), [lambda l: '%s[%d]++' % (l, R.randint(0, 2)), lambda l: '%s[%d] = %d' % (l, R.randint(0, 2), n()), lambda l: '%s[0], %s[1] = %s[1], %s[0]' % (l, l, l, l)], 0, 1),
 'arr': ('Arr', lambda: 'Arr{%d, %d}' % (n(), n()), [lambda l: '%s[%d]++' % (l, R.randint(0, 2)), lambda l: '%s.Inc(%d)' % (l, b01())], 1, 1),
 's': ('S', S, [lambda l: '%s.A[%d]++' % (l, b01()), lambda l: '%s.N = %d' % (l, n()), lambda l: '%s.Inc(%d)' % (l, b01()), lambda l: '%s.A = [2]int{%d, 1}' % (l, n())], 1, 1),
 'u': ('U', lambda: 'U{%d, [2]int{%d, %d}}' % (n(), n(), n()), [lambda l: '%s.A[%d]++' % (l, b01()), lambda l: '%s = U(S(%s))' % (l, l), lambda l: '(*S)(&%s).Inc(%d)' % (l, b01())], 0, 1),
 't': ('T', lambda: 'T{In: %s, L: [2]S{{A: [2]int{%d, %d}}}}' % (S(), n(), n()), [lambda l: '%s.In.A[%d]++' % (l, b01()), lambda l: '%s.L[%d].A[%d]++' % (l, b01(), b01()), lambda l: '%s.L[%d] = %s.In' % (l, b01(), l), lambda l: '%s.In = %s.L[%d]' % (l, l, b01()), lambda l: '%s.In.Inc(%d)' % (l, b01()), lambda l: '%s.L[0], %s.L[1] = %s.L[1], %s.L[0]' % (l, l, l, l), lambda l: '%s.Inc(%d)' % (l, b01())], 1, 1),
 'e': ('E', lambda: 'E{Arr{%d, %d}, %d}' % (n(), n(), n()), [lambda l: '%s.Arr[%d]++' % (l, R.randint(0, 2)), lambda l: '%s.K++' % l, lambda l: '%s.Inc(%d)' % (l, b01())], 1, 1),
 'e2': ('E2', lambda: 'E2{%s, [1]S{%s}}' % (S(), S()), [lambda l: '%s.A[%d]++' % (l, b01()), lambda l: '%s.X[0].A[%d]++' % (l, b01()), lambda l: '%s.S = %s.X[0]' % (l, l), lambda l: '%s.X[0] = %s.S' % (l, l), lambda l: '%s.Inc(%d)' % (l, b01())], 1, 1),
 'aa': ('[2][2]int', lambda: '[2][2]int{{%d, %d}, {%d, 1}}' % (n(), n(), n()), [lambda l: '%s[%d][%d]++' % (l, b01(), b01()), lambda l: '%s[0] = %s[1]' % (l, l), lambda l: '%s[0], %s[1] = %s[1], %s[0]' % (l, l, l, l)], 0, 1),
 'as': ('[2]S', lambda: '[2]S{%s, %s}' % (S(), S()), [lambda l: '%s[%d].A[%d]++' % (l, b01(), b01()), lambda l: '%s[1] = %s[0]' % (l, l), lambda l: '%s[%d].Inc(%d)' % (l, b01(), b01())], 0, 1),
 'gi': ('G[int]', lambda: 'G[int]{%d, [2]int{%d, %d}}' % (n(), n(), n()), [lambda l: '%s.A[%d]++' % (l, b01()), lambda l: '%s.V++' % l, lambda l: '%s.Swap()' % l], 1, 1),
 'gs': ('G[S]', lambda: 'G[S]{V: %s, A: [2]S{%s}}' % (S(), S()), [lambda l: '%s.V.A[%d]++' % (l, b01()), lambda l: '%s.A[%d] = %s.V' % (l, b01(), l), lambda l: '%s.V = %s.A[%d]' % (l, l, b01()), lambda l: '%s.A[%d].A[%d]++' % (l, b01(), b01()), lambda l: '%s.Swap()' % l], 1, 1),
 'anx': ('struct { A [2]int; N int }', lambda: 'struct { A [2]int; N int }{[2]int{%d, %d}, %d}' % (n(), n(), n()), [lambda l: '%s.A[%d]++' % (l, b01()), lambda l: '%s.N++' % l], 0, 1),
 'i': ('I', lambda: 'I{A: [2]any{%d, %s}, L: []int{%d, %d}, M: map[string]int{"k": %d}}' % (n(), R.choice([S(), '"x"', '[2]int{%d, 1}' % n()]), n(), n(), n()), [lambda l: '%s.A[%d] = %d' % (l, b01(), n()), lambda l: 'if len(%s.L) > 0 { %s.L[0]++ }' % (l, l), lambda l: 'if %s.M != nil { %s.M["k"]++ }' % (l, l), lambda l: '%s.L = append(%s.L, %d)' % (l, l, n()), lambda l: '%s.A[1] = %s.A' % (l, l)], 1, 0),
 'gt': ('G[T]', lambda: 'G[T]{V: T{In: %s}}' % S(), [lambda l: '%s.V.L[%d].A[%d]++' % (l, b01(), b01()), lambda l: '%s.V.In = %s.A[%d].L[%d]' % (l, l, b01(), b01()), lambda l: '%s.A[%d] = %s.V' % (l, b01(), l), lambda l: '%s.Swap()' % l], 1, 1),
}
fn = []; decl = []; used = set()
for f in range(nf):
    k = R.choice([x for x in T if x != 'anx']); GT, lit, muts, meth, cmpb = T[k]; used.add(k)
    mut = lambda l: R.choice(muts)(l)
    guard = lambda c, t: 'if %s { %s }' % (c, t)
    L = ['var a, b %s = %s, %s' % (GT, lit(), lit()), 'var arr [3]%s; sl := []%s{%s, %s}; m := map[int]%s{0: %s}; p := new(%s); var i any = %s; ch := make(chan %s, 9); var w W%s; var fs []func() string' % (GT, GT, lit(), lit(), GT, lit(), GT, lit(), GT, k), 'g%s = %s' % (k, lit()), 'defer func() { o("late", a, b, *p) }()']
    def src(d=0):
        c = R.randrange(34); x = (lambda: src(d + 1)) if d < 2 else (lambda: R.choice(['a', 'b', '*p', 'arr[%d]' % R.randint(0, 2)]))
        return ['a', 'b', 'arr[%d]' % R.randint(0, 2), 'sl[%d%%len(sl)]' % n(), 'm[%d]' % b01(), '*p', 'i.(%s)' % GT, 'w.In', 'w.As[%d]' % b01(), 'g%s' % k, 'get%s()' % k, 'id(%s)' % x(), 'func() %s { return %s }()' % (GT, x()), 'first(%s, %s)' % (x(), x()),
                'G[%s]{V: %s}.V' % (GT, x()), '[]%s{%s, %s}[1]' % (GT, x(), x()), 'map[string]%s{"x": %s}["x"]' % (GT, x()), '[2]%s{%s, %s}[0]' % (GT, x(), x()), 'unbox[%s](%s)' % (GT, x()), 'w.Get()', '(&w).PGet()', 'apply(%s, func(q *%s) { %s })' % (x(), GT, mut('(*q)')),
                'last(%s, %s)' % (x(), x()), 'last(sl...)', 'any(%s).(%s)' % (x(), GT), 'reflect.ValueOf(%s).Interface().(%s)' % (x(), GT), '*ptr(%s)' % x(), 'swap(m, %d, %s)' % (b01(), x()), 'slices.Clone(sl)[0]', 'maps.Clone(m)[%d]' % b01(), '(*[1]%s)(sl[:1])[0]' % GT, 'W%s{In: %s}.In' % (k, x()), 'sm(%s)' % x(), 'func(v %s) %s { %s; return v }(%s)' % (GT, GT, mut('v'), x())][c]
    lv = lambda: R.choice(['a', 'b', 'arr[%d]' % R.randint(0, 2), 'sl[%d]' % b01(), '(*p)', 'w.In', 'w.As[%d]' % b01(), 'g%s' % k])
    for s in range(R.randint(14, 30)):
        c = R.randrange(46); x = src
        if c < 7: t = '%s = %s' % (lv().replace('(*p)', '*p'), x())
        elif c < 13: t = mut(lv())
        elif c < 14: t = 'a, b = %s, %s' % (x(), x())
        elif c < 15: t = 'arr[%d], a = a, arr[%d]' % (R.randint(0, 2), R.randint(0, 2))
        elif c < 16: t = 'm[%d] = %s' % (b01(), x())
        elif c < 17: t = 'i = %s' % x()
        elif c < 18: t = 'sl = append(sl, %s)' % x()
        elif c < 19: t = 'ch <- %s' % x() if L.count('ch') < 6 else 'i = b'; t = 'select { case ch <- %s: default: }' % x()
        elif c < 20: t = 'select { case a = <-ch: default: }'
        elif c < 21: t = 'select { case v, ok := <-ch: %s; b = v; o("ok", ok, v); default: }' % mut('v')
        elif c < 22: t = 'w = W%s{In: %s, As: [2]%s{%s, 1: %s}}' % (k, x(), GT, x(), x())
        elif c < 23: t = 'arr = [3]%s{%s, 2: %s}' % (GT, x(), x())
        elif c < 24: t = 'sl = []%s{%s, %s, %s}' % (GT, x(), x(), x())
        elif c < 26: t = 'p = %s' % R.choice(['&a', '&b', '&arr[%d]' % R.randint(0, 2), '&sl[%d]' % b01(), '&w.In', '&w.As[%d]' % b01(), '&g%s' % k, 'new(%s)' % GT, 'ptr(%s)' % x()])
        elif c < 27: t = 'fs = append(fs, func() string { return fmt.Sprint(%s) })' % R.choice(['a', 'b', '*p', 'arr', 'w.In', 'm[0]'])
        elif c < 28: t = '{ v := %s; fs = append(fs, func() string { %s; return fmt.Sprint(v) }); %s }' % (x(), mut('v'), mut('v'))
        elif c < 29: t = 'defer o("deferred", %s)' % x()
        elif c < 30: t = 'defer func(v %s) { %s; o("args", v) }(%s)' % (GT, mut('v'), x())
        elif c < 31 and meth: t = 'fs = append(fs, %s.Show)' % R.choice(['a', 'b', 'arr[1]', 'w.In', 'p', 'sl[0]', 'get%s()' % k])
        elif c < 32: t = 'for j, v := range arr { if j == 0 { arr[2] = %s; %s }; %s; o("in", j, v) }' % (x(), mut('arr[1]'), mut('v'))
        elif c < 33: t = 'for j, v := range &arr { if j == 0 { arr[2] = %s; %s }; o("in", j, v) }' % (x(), mut('arr[1]'))
        elif c < 34: t = 'for j, v := range sl { %s; if j == 0 { %s; b = v }; o("in", j, v) }' % (mut('v'), mut('sl[1]'))
        elif c < 35: t = 'switch v := i.(type) { case %s: %s; b = v }' % (GT, mut('v'))
        elif c < 36: t = 'if v, ok := i.(%s); ok { %s; a = v }' % (GT, mut('v'))
        elif c < 37: t = 'a = func() (r %s) { defer func() { %s }(); r = %s; return r }()' % (GT, mut('r'), x())
        elif c < 38: t = '{ x, y := pair(%s); %s; a, b = x, y }' % (x(), mut('x'))
        elif c < 39: t = 'set(%s, %s)' % (R.choice(['&a', '&arr[0]', '&w.In', '&sl[1]', 'p']), x())
        elif c < 40: t = '{ done := make(chan %s); go func(v %s) { %s; done <- v }(a); %s; b = <-done }' % (GT, GT, mut('v'), mut('b'))
        elif c < 41: t = R.choice(['copy(sl, sl[1:])', 'copy(sl[1:], sl)', 'sl = slices.Insert(sl, 1, %s)' % x(), 'sl = append(sl[:1:1], sl...)', 'copy(sl, arr[:])', 'copy(arr[1:], sl)'])
        elif c < 42: t = '{ q := &arr; q[1] = %s; %s; r := *q; %s; b = r[1] }' % (x(), mut('q[1]'), mut('r[1]'))
        elif c < 43: t = '{ x := arr; %s; arr[0] = x[1]; y := w; %s; w.As[0] = y.In }' % (mut('x[1]'), mut('y.In'))
        elif c < 44: t = 'reflect.ValueOf(&%s).Elem().Set(reflect.ValueOf(%s))' % (R.choice(['a', 'arr[1]', 'w.In']), x())
        elif c < 45: t = 'o("same", a == b, arr[0] == a, any(a) == any(b), i == any(a))' if cmpb else 'o("len", len(a.L), len(a.M))'
        else: t = 'm[0], a = a, m[0]'
        L.append(t); L.append('o("%d", a, b, arr, sl, m, *p, i, len(ch), w, g%s)' % (s, k))
    L.append('for _, h := range fs { o("f", h()) }')
    fn.append('func f%d(o func(string, ...any)) {\n\t%s\n}' % (f, '\n\t'.join(L)))
for k in sorted(used):
    GT = T[k][0]; decl.append('var g%s %s\n\nfunc get%s() %s { return g%s }\n\ntype W%s struct {\n\tIn %s\n\tAs [2]%s\n}\n\nfunc (w W%s) Get() %s { return w.In }\n\nfunc (w *W%s) PGet() %s { return w.As[0] }' % (k, GT, k, GT, k, k, GT, GT, k, GT, k, GT))
head = '''package main

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"
)

type Arr [3]int

func (a Arr) Show() string  { a[0] += 1000; return fmt.Sprint("arr", a) }
func (a *Arr) Inc(i int)    { a[i] += 100 }

type S struct {
	N int
	A [2]int
}

func (s S) Show() string { s.A[0] += 1000; return fmt.Sprint("s", s.N, s.A) }
func (s *S) Inc(i int)   { s.A[i] += 100 }

type U S

type T struct {
	In S
	L  [2]S
}

func (t T) Show() string { t.L[0].A[0] += 1000; return fmt.Sprint("t", t.In, t.L) }
func (t *T) Inc(i int)   { t.L[i].Inc(i) }

type E struct {
	Arr
	K int
}

type E2 struct {
	S
	X [1]S
}

type G[X any] struct {
	V X
	A [2]X
}

func (g G[X]) Show() string { g.A[0] = g.V; return fmt.Sprint("g", g.V, g.A) }
func (g *G[X]) Swap()       { g.V, g.A[1] = g.A[1], g.V }

type I struct {
	A [2]any
	L []int
	M map[string]int
}

func (i I) Show() string { i.A[0] = 1000; return fmt.Sprint("i", i.A, i.L, i.M) }

func id[X any](v X) X                { return v }
func first[X any](v, _ X) X          { return v }
func last[X any](v ...X) X           { return v[len(v)-1] }
func pair[X any](v X) (X, X)         { return v, v }
func set[X any](p *X, v X)           { *p = v }
func ptr[X any](v X) *X              { return &v }
func unbox[X any](v any) X           { return v.(X) }
func apply[X any](v X, f func(*X)) X { f(&v); return v }
func swap[X any](m map[int]X, k int, v X) X {
	old := m[k]
	m[k] = v
	return old
}

func sm[X any](v X) X {
	var m sync.Map
	m.Store("k", v)
	r, _ := m.Load("k")
	return r.(X)
}

'''
mainf = '''func run(name string, f func(func(string, ...any))) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "recovered:", r)
		}
	}()
	f(func(tag string, v ...any) { fmt.Printf("%s %s %+v\\n", name, tag, v) })
}

func main() {
''' + ''.join('\trun("f%d", f%d)\n' % (f, f) for f in range(nf)) + '}\n'
os.makedirs(out, exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
io.open(os.path.join(out, 'main.go'), 'w', newline='\n').write(head + '\n\n'.join(decl) + '\n\n' + '\n\n'.join(fn) + '\n\n' + mainf)
