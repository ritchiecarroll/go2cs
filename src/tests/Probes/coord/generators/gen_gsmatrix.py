# gen_gsmatrix.py OUTDIR SEED FUNCS: the shared-storage operations of gen_smatrix inside generic functions over [S ~[]E, M ~map[int]E, E any]
import io, os, random, re, subprocess, sys
out, seed, nf = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]); R = random.Random(seed); mod = os.path.basename(out.rstrip('/\\'))
A = {  # type arguments: (S, M, E, make, mutate)
 'int': ('[]int', 'map[int]int', 'int', 'return n', '*p += 100'), 'dint': ('Lint', 'Mint', 'int', 'return n', '*p *= 3'), 'str': ('Lstr', 'map[int]string', 'string', 'return fmt.Sprint("s", n)', '*p += "!"'),
 'st': ('[]St', 'Mst', 'St', 'return St{n, [2]int{n, 1}, []int{n}}', 'p.A[1]++; p.N--; p.L[0] = 7'), 'arr': ('[]Arr', 'map[int]Arr', 'Arr', 'return Arr{n, n + 1}', 'p[0] += 50'), 'my': ('Lmy', 'Mmy', 'My', 'return My(n)', '*p = -*p'),
 'any': ('[]any', 'map[int]any', 'any', 'return []any{n, "x", Arr{n, 1}, St{N: n}}[n%4]', '*p = nil'), 'ptr': ('[]*int', 'map[int]*int', '*int', 'return &n', '**p += 5'), 'byt': ('[]byte', 'map[int]byte', 'byte', 'return byte(n)', '*p ^= 1'), 'sl': ('[][]int', 'map[int][]int', '[]int', 'return []int{n, n}', '(*p)[1] = 9'),
}
fn = []; vs = ['a', 'b', 'c']
for f in range(nf):
    L = ['\tr := make(S, %d, %d)' % (R.randint(3, 6), 8), '\tfor i := range r { r[i] = mk(i) }', '\ta, b := r, r[1:3]', '\tvar c S', '\tvar arr [3]E', '\tfor i := range arr { arr[i] = mk(20 + i) }', '\tm := M{}', '\te := mk(1)', '\ttype pair struct { S S; E E }', '\th := pair{r, mk(2)}', '\t_, _, _ = m, e, h']
    v = lambda: 'mk(%d)' % R.randint(0, 99)
    for s in range(R.randint(8, 18)):
        x, y = R.choice(vs), R.choice(vs); i, j, k = sorted(R.randint(0, 5) for _ in range(3)); g = lambda c, t: 'if %s { %s }' % (c, t); li = 'len(%s) > %d' % (x, i)
        t = R.choice([
         '%s = append(%s, %s)' % (x, y, v()), '%s = append(%s, %s...)' % (x, y, R.choice(vs)), g('len(%s) >= %d' % (y, j), '%s = %s[%d:%d]' % (x, y, i, j)), g('cap(%s) >= %d' % (y, k), '%s = %s[%d:%d:%d]' % (x, y, i, j, k)),
         'o("n", copy(%s, %s))' % (x, y), g(li, '%s[%d] = %s' % (x, i, v())), g(li, 'p := &%s[%d]; *p = %s' % (x, i, v())), g(li, 'p := &%s[%d]; mut(p)' % (x, i)), g(li, 'mut(&%s[%d])' % (x, i)), g(li, 'p := &%s[%d]; %s = append(%s, %s); mut(p)' % (x, i, x, x, v())),
         'for i := range %s { mut(&%s[i]) }' % (x, x), 'for i := range %s { p := &%s[i]; *p = mk(i) }' % (x, x), 'for _, w := range %s { e = w; mut(&e); break }' % x, g(li, 'e = %s[%d]; mut(&%s[%d])' % (x, i, x, i)), g(li, 'defer mut(&%s[%d])' % (x, i)),
         g(li, 'f := func() { mut(&%s[%d]) }; f(); f()' % (x, i)), g(li, 'q := []*E{&%s[%d], &e}; mut(q[0]); *q[1] = %s' % (x, i, v())), 'p := &arr[%d]; mut(p)' % R.randint(0, 2), 'z := arr; mut(&z[%d]); o("z", z)' % R.randint(0, 2), 's := arr[:]; mut(&s[1])', '%s = arr[%d:%d:3]' % (x, min(i, 3), max(min(i, 3), min(j, 3))),
         g(li, 'm[%d] = %s[%d]' % (j, x, i)), g(li, '%s[%d] = m[%d]' % (x, i, j) if False else 'if w, ok := m[%d]; ok { %s[%d] = w }' % (j, x, i)), 'if w, ok := m[%d]; ok { mut(&w); o("w", w) }' % j, 'mut(&h.E); mut(&h.S[%d])' % R.randint(0, 2), 'k := h; mut(&k.E); mut(&k.S[0]); o("k", k.E)', 'hp := &h; hp.S[1] = %s; mut(&hp.S[1])' % v(),
         g('len(%s) > %d && len(%s) > %d' % (x, i, y, j), '%s[%d], %s[%d] = %s[%d], %s[%d]' % (x, i, y, j, y, j, x, i)), '%s = slices.Clone(%s)' % (x, y), g('len(%s) >= %d' % (x, i), '%s = slices.Insert(%s, %d, %s)' % (x, x, i, v())), g('len(%s) >= %d' % (x, j), '%s = slices.Delete(%s, %d, %d)' % (x, x, i, j)), 'slices.Reverse(%s)' % x, 'clear(%s)' % x if R.random() < .2 else 'e = mk(3)',
         '%s = keep(%s, mut)' % (x, y), 'mutAll(%s, mut)' % x, 'pp := &%s; if len(*pp) > 1 { mut(&(*pp)[1]); (*pp)[0] = %s }' % (x, v()), 'ch := make(chan S, 1); ch <- %s; w := <-ch; if len(w) > 0 { mut(&w[0]) }' % x, 'x := any(%s).(S); if len(x) > 1 { mut(&x[1]) }' % x,
        ])
        L.append('\t{ %s }' % t if ':=' in t and not t.startswith(('for ', 'if ')) else '\t' + t)
        L.append('\to("%d", len(a), cap(a), a, len(b), cap(b), b, len(c), cap(c), c, arr, m, e, h.E)' % s)
    fn.append('func f%d[S ~[]E, M ~map[int]E, E any](o func(string, ...any), mk func(int) E, mut func(*E)) {\n%s\n}' % (f, '\n'.join(L)))
calls = ''
for f in range(nf):
    for k in R.sample(list(A), 3): S, M, E, mk, mu = A[k]; calls += '\trun("%d/%s", func(o func(string, ...any)) { f%d[%s, %s](o, func(n int) %s { %s }, func(p *%s) { %s }) })\n' % (f, k, f, S, M, E, mk, E, mu)
src = '''package main

import (
	"fmt"
	"slices"
)

type St struct {
	N int
	A [2]int
	L []int
}

type Arr [2]int

type My int

type Lint []int

type Mint map[int]int

type Lstr []string

type Mst map[int]St

type Lmy []My

type Mmy map[int]My

func keep[S ~[]E, E any](s S, mut func(*E)) S {
	if len(s) > 0 {
		p := &s[len(s)-1]
		mut(p)
	}
	return s[:len(s):len(s)]
}

func mutAll[S ~[]E, E any](s S, mut func(*E)) {
	for i := range s {
		mut(&s[i])
	}
}

func show(v any) any {
	switch v := v.(type) {
	case *int:
		if v == nil {
			return "nil"
		}
		return *v
	case []*int:
		return ptrs(v)
	case [3]*int:
		return ptrs(v[:])
	case map[int]*int:
		r := map[int]any{}
		for k, p := range v {
			r[k] = show(p)
		}
		return r
	}
	return fmt.Sprintf("%#v", v)
}

func ptrs(v []*int) any {
	r := make([]any, len(v))
	for i, p := range v {
		r[i] = show(p)
	}
	return r
}

func run(n string, f func(func(string, ...any))) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic:", r)
		}
	}()
	f(func(s string, vs ...any) {
		fmt.Print(n, ".", s)
		for _, v := range vs {
			fmt.Print(" ", show(v))
		}
		fmt.Println()
	})
}

''' + '\n\n'.join(fn) + '\n\nfunc main() {\n' + calls + '}\n'
os.makedirs(out, exist_ok=True)
io.open(os.path.join(out, 'go.mod'), 'w', newline='\n').write('module example.com/%s\n\ngo 1.26\n' % mod)
io.open(os.path.join(out, 'main.go'), 'w', newline='\n', encoding='utf-8').write(src); print(nf, 'functions')
