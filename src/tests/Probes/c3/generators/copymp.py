# copymp.py: $OUT/copymp, copies of a type parameter that is an array, [P ~[2]int]: one statement that reads and writes, named results
import os; OUT=os.environ.get('OUT','out')
# P ~[2]int as a type parameter; X the source, TT its type, EL an element path of the source ("[0]" written)
S={'x':('P','','x P, y P','mk','%s'),
 'h.V':('P','','h gen[P], h2 gen[P]','gen[P]{mk, 1}',None),
 'h':('gen[P]','.V','h gen[P], y gen[P]','gen[P]{mk, 1}',None),
 '(*p)':('P','','p *P, q0 *P','ptr(mk)',None),
 'g':('gen[P]','.V','g *gen[P], g2 *gen[P]','&gen[P]{mk, 1}',None),
 's[0]':('P','','s []P, s2 []P','[]P{mk, mk2}',None),
 'a':('[2]P','[1]','a [2]P, a2 [2]P','[2]P{mk, mk2}',None),
}
B=[ # statements; X source, Y another value of the type, EL array inside the value, TT type; r is the named result
 'o := X; XEL[0] = 9; r = o','o := X; X = Y; r = o','o := X; oEL[0] = 9; r = X; _ = o','var o TT = X; X = Y; r = o',
 'o, q := X, Y; o, q = q, o; r = q; _ = o','o, q := X, Y; o, q = q, o; r = o; _ = q','o := X; o, X = Y, o; r = o','o := X; o, X = Y, o; r = X; _ = o',
 'q := Y; XEL[0], q = 9, X; r = q','q := Y; q, XEL[0] = X, 9; r = q','X, r = Y, X','r, X = X, Y','a0 := X; b, a0 := a0, Y; r = b; _ = a0','b, X2 := X, 1; XEL[1] = 7; r = b; _ = X2',
 'r = X; XEL[0] = 9; return','r = X; v := r; rEL[0] = 9; use(v); r = v; return','v := r; vEL[0] = 9; r = X; use(v); return','r = X; v := r; vEL[0] = 9; use(v); return',
 'defer func() { rEL[1] = 8 }(); r = X; return X','defer func() { recover() }(); r = X; XEL[0] = 9; panic(1)','defer func() { recover(); XEL[0] = 9 }(); r = X; panic(1)',
 'defer func(v TT) { r = v }(X); XEL[0] = 9; return Y','f := func() TT { return X }; o := f(); XEL[0] = 9; r = o','f := func(z TT) TT { XEL[0] = 9; return z }; r = f(X)',
 'f := func(z TT) TT { zEL[0] = 9; return z }; r = f(X)','for i := range 2 { o := X; XEL[i] = 9; r = o }','for o, i := X, 0; i < 2; i++ { XEL[i] = 5; r = o }',
 'for i, o := 0, X; i < 1; i++ { X = Y; r = o }','l := []TT{X, Y}; l[0], l[1] = l[1], l[0]; XEL[0] = 9; r = l[1]','l := []TT{X}; l = append(l, l[0]); l[0]EL[0] = 9; r = l[1]',
 'l := []TT{X, Y}; for i, o := range l { l[0]EL[0] = 9; if i == 0 { r = o } }','l := [2]TT{X, Y}; for i, o := range l { l[1]EL[0] = 9; if i == 1 { r = o } }',
 'l := [2]TT{X, Y}; m := l; l[0]EL[0] = 9; r = m[0]','m := map[int]TT{1: X}; o := m[1]; oEL[0] = 9; r = m[1]','m := map[TT]int{X: 1}; XEL[0] = 9; for k := range m { r = k }',
 'c := make(chan TT, 2); c <- X; XEL[0] = 9; c <- X; r = <-c','c := make(chan TT, 1); c <- X; close(c); for o := range c { XEL[0] = 9; r = o }','select { case o := <-send(X): XEL[0] = 9; r = o }',
 'var i any = X; XEL[0] = 9; r = i.(TT)','var i any = X; o := i.(TT); oEL[0] = 9; r = i.(TT)','switch o := any(X).(type) { case TT: XEL[0] = 9; r = o }',
 'p1 := &X; o := *p1; p1EL[0] = 9; r = o','o := X; p1 := &o; p1EL[0] = 9; r = X','o := X; p1 := &oEL; p1[0] = 9; r = X; _ = o','o := X; set(&oEL[0]); r = X; _ = o','o := X; set(&XEL[0]); r = o',
 'k := box[TT]{X}; k2 := k; k.F0EL[0] = 9; r = k2.F0','k := struct{ Q TT }{X}; XEL[0] = 9; r = k.Q','k := &box[TT]{X}; k2 := *k; k.F0EL[0] = 9; r = k2.F0','k := box[box[TT]]{box[TT]{X}}; o := k.F0; k.F0.F0EL[0] = 9; r = o.F0',
 'o := X; if true { o := o; oEL[0] = 9; use(o) }; r = o','o := X; func() { o = Y }(); r = X; _ = o','o := X; go func() {}(); XEL[0]++; r = o','o := X; XEL[0] += 3; XEL[1], XEL[0] = XEL[0], XEL[1]; r = o',
 'r, _ = X, 0; X, _ = Y, 0','o := id(X); oEL[0] = 9; r = X; _ = o','o := X; w := o; o = Y; oEL[1] = 6; r = w','r = X; r, X = X, r; XEL[0] = 9','o := [1]TT{X}[0]; oEL[0] = 9; r = X; _ = o',
]
out=['package main','','import "fmt"','','type gen[Q any] struct {','	V Q','	N int','}','type box[Q any] struct{ F0 Q }','type N [2]int','','func ptr[Q any](q Q) *Q { return &q }','func id[Q any](q Q) Q { return q }','func send[Q any](q Q) chan Q { c := make(chan Q, 1); c <- q; return c }','func use(v any) { sink = v }','func set(p *int) { *p = 9 }','','var sink any','']
import re
calls=[]; DROP=set()
for si,(X,(TT,EL,ps,mk,_)) in enumerate(S.items()):
    p1,p2=ps.split(', '); n2=p2.split()[0]
    Y={'x':'y','h.V':'h2.V','h':'y','(*p)':'(*q0)','g':'(*g2)','s[0]':'s2[0]','a':'a2'}[X]
    for bi,b in enumerate(B):
        XX='(*g)' if X=='g' else X
        if TT=='[2]P' and 'map[TT]' in b: pass
        t=b.replace('X2','x2v').replace('XEL',X.replace('(*p)','(*p)')+EL).replace('X',XX).replace('Y',Y)
        t=re.sub(r'\bEL\b',EL,t).replace('EL',EL).replace('TT',TT)
        t=t.replace('p1[0]','(*p1)[0]')
        f=f'f{si}_{bi}'
        if f in DROP: continue
        show=X if X!='g' else '*g'
        out.append(f'func {f}[P ~[2]int]({ps}) (r {TT}) {{ {t}; return }}')
        a=mk.replace('mk2','P{5, 6}').replace('mk','P{1, 2}'); c=mk.replace('mk2','P{1, 2}').replace('mk','P{3, 4}')
        g=lambda s: s.replace('P{1, 2}','v12()').replace('P{3, 4}','v34()').replace('P{5, 6}','v56()')
        out.append(f'func c{f}[P ~[2]int](v12, v34, v56 func() P) string {{ u, w := {g(a)}, {g(c)}; r := {f}[P](u, w); return fmt.Sprint(r, " ", pr(u), " ", pr(w)) }}')
        calls.append(f)
out+=['','func pr(v any) string {','	switch v := v.(type) {','	case *[2]int:','		return fmt.Sprint(*v)','	case *N:','		return fmt.Sprint(*v)','	case *gen[[2]int]:','		return fmt.Sprint(*v)','	case *gen[N]:','		return fmt.Sprint(*v)','	}','	return fmt.Sprint(v)','}','','func try(name, f string, g func() string) {','	defer func() {','		if r := recover(); r != nil {','			fmt.Println(name, f, "stopped")','		}','	}()','	fmt.Println(name, f, g())','}','','func a12() [2]int { return [2]int{1, 2} }','func a34() [2]int { return [2]int{3, 4} }','func a56() [2]int { return [2]int{5, 6} }','func n12() N { return N{1, 2} }','func n34() N { return N{3, 4} }','func n56() N { return N{5, 6} }','','func main() {']
for f in calls: out.append(f'	try("arr", "{f}", func() string {{ return c{f}(a12, a34, a56) }})\n	try("str", "{f}", func() string {{ return c{f}(n12, n34, n56) }})')
out+=['}']
os.makedirs(f'{OUT}/copymp',exist_ok=True); open(f'{OUT}/copymp/go.mod','w').write('module copymp\n\ngo 1.23\n'); open(f'{OUT}/copymp/main.go','w').write('\n'.join(out)+'\n'); print(len(calls))
