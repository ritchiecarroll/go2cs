# copymy.py: $OUT/copymy, copies through channels, closures, defer, loops, maps, methods, embedded and nested structs
import os; OUT=os.environ.get('OUT','out')
# bodies over a generic struct: B is a body with X the source variable, M a change of it
T={'gen[E]':('gen[E]{V: a, N: 1}','gen[E]{V: b, N: 2}',['X = y','X.V = y.V','X.V = v','set(&X.V)','X, y = y, X','X.put(v)','(&X).put(v)','func() { X = y }()','q := &X; *q = y','q := &X; q.V = v','X.N, X.V = 5, v']),
 'emb[E]':('emb[E]{gen[E]{V: a, N: 1}, 1}','emb[E]{gen[E]{V: b, N: 2}, 2}',['X = y','X.gen = y.gen','X.V = v','set(&X.V)','X, y = y, X','X.put(v)','X.gen.V = v']),
 'two[E]':('two[E]{a, b, [2]E{a, b}}','two[E]{b, a, [2]E{b, a}}',['X = y','X.A, X.B = X.B, X.A','X.A = v','set(&X.A)','set(&X.C[1])','X.C[0] = v','X.C = y.C','X.C[0], X.C[1] = X.C[1], X.C[0]','for i := range X.C { X.C[i] = v }']),
 '[2]gen[E]':('[2]gen[E]{{V: a}, {V: b}}','[2]gen[E]{{V: b}, {V: a}}',['X = y','X[0] = y[0]','X[0].V = v','set(&X[1].V)','X[0], X[1] = X[1], X[0]','for i := range X { X[i].V = v }','X[0].put(v)']),
}
B=[
 'ch := make(chan TT, 1); ch <- X; M; r = <-ch',
 'f := func(z TT) TT { M; return z }; r = f(X)',
 'f := func() TT { return X }; z := f(); M; r = z',
 'func() { defer func(z TT) { r = z }(X); M }()',
 'var i any = X; M; r = i.(TT)',
 's := []TT{X, X}; M; r = s[1]',
 'm := map[string]TT{"k": X}; M; r = m["k"]',
 'm := map[string]TT{}; m["k"] = X; M; r = m["k"]',
 's := make([]TT, 0, 2); s = append(s, X); M; r = s[0]',
 'for k := 0; k < 2; k++ { z := X; if k == 0 { M }; r = z }',
 'z := X; for k := 0; k < 2; k++ { if k == 1 { M } }; r = z',
 'z, w := X, X; M; r = z; _ = w',
 'var z TT = X; M; r = z',
 'z := X; w := z; M; r = w',
 'p := &X; z := *p; M; r = z',
 'h := box[TT]{X}; M; r = h.F',
 'h := &box[TT]{F: X}; M; r = h.F',
 'h := [1]TT{X}; M; r = h[0]',
 'if z := X; true { M; r = z }',
 'switch z := X; { default: M; r = z }',
 'for _, z := range []TT{X} { M; r = z }',
 'z := id(X); M; r = z',
 'z := X; M; X = z; r = X',
 'r = X; M',
 'z := X; g := func() TT { return z }; M; r = g()',
 'type loc struct{ Q TT }; l := loc{X}; M; r = l.Q',
 'z := struct{ Q TT }{X}; M; r = z.Q',
 'z := pairOf(X, X); M; r = z.L',
 'z := X; done := make(chan bool); go func() { M; done <- true }(); <-done; r = z',
 'c := cellOf(X); M; r = c.get()',
 'var z TT; z, _ = X, 0; M; r = z',
 'z := X; func() { defer func() { recover() }(); M; panic(1) }(); r = z',
]
out=['package main','','import "fmt"','','type gen[E any] struct {','	V E','	N int','}','func (g *gen[E]) put(v E) { g.V = v }','type emb[E any] struct {','	gen[E]','	K int','}','type two[E any] struct {','	A, B E','	C    [2]E','}','type box[Q any] struct{ F Q }','type pair[P any] struct{ L, R P }','type cell[P any] struct{ f func() P }','func (c cell[P]) get() P { return c.f() }','func cellOf[P any](p P) cell[P] { return cell[P]{func() P { return p }} }','func pairOf[P any](l, r P) pair[P] { return pair[P]{l, r} }','func id[P any](p P) P { return p }','']
calls=[]
for ti,(t,(xa,ya,ms)) in enumerate(T.items()):
    for bi,b in enumerate(B):
        for mi,m in enumerate(ms):
            for src in (0,1):
                f=f'f{ti}_{bi}_{mi}_{src}'; X='x' if not src else 'h0.F'
                pre='' if not src else 'h0 := box[TT]{x}; '
                mm=m.replace('X',X)
                body=(pre+b).replace('X',X).replace('M;',mm+';').replace('M }','%s }'%mm).replace('; M','; '+mm).replace('TT',t)
                out.append(f'func {f}[E any](x, y, w0 {t}, v E, set func(*E)) string {{ r := w0; {body}; return fmt.Sprint(r, {X}) }}')
                calls.append((f,xa,ya))
out+=['','func all[E any](name string, fa, fb, fv func() E, set func(*E)) {','	var a, b, v E']
for f,xa,ya in calls: out.append(f'	a, b, v = fa(), fb(), fv()\n	try(name, "{f}", func() string {{ return {f}({xa}, {ya}, {ya}, v, set) }})')
out+=['}','','func try(name, f string, g func() string) {','	defer func() {','		if r := recover(); r != nil {','			fmt.Println(name, f, "stopped")','		}','	}()','	fmt.Println(name, f, g())','}','','type S struct{ A [2]int }','','func main() {','	all("arr", func() [2]int { return [2]int{1, 2} }, func() [2]int { return [2]int{3, 4} }, func() [2]int { return [2]int{5, 6} }, func(p *[2]int) { p[0] = 9 })','	all("str", func() S { return S{[2]int{1, 2}} }, func() S { return S{[2]int{3, 4}} }, func() S { return S{[2]int{5, 6}} }, func(p *S) { p.A[1] = 9 })','	all("int", func() int { return 1 }, func() int { return 2 }, func() int { return 3 }, func(p *int) { *p = 9 })','}']
os.makedirs(f'{OUT}/copymy',exist_ok=True); open(f'{OUT}/copymy/go.mod','w').write('module copymy\n\ngo 1.23\n'); open(f'{OUT}/copymy/main.go','w').write('\n'.join(out)+'\n'); print(len(calls))
