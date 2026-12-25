# copymf.py: $OUT/copymf, copymx with fresh inputs for every case, in the forms that go2cs 1.26.11.1 builds as well
import os; OUT=os.environ.get('OUT','out')
import itertools
# source kinds: name, params, expression read, its type, mutations of the source, what is printed of it
K=[
('st','x gen[E], y gen[E]','x','gen[E]',['x = y','x.V = v','set(&x.V)','x, y = y, x','p := &x; *p = y','p := &x.V; *p = v','func() { x = y }()','x = gen[E]{V: v}','x.N++'],'x'),
('fl','x gen[E], y gen[E]','x.V','E',['x = y','x.V = v','set(&x.V)','x.V, y.V = y.V, x.V','p := &x; p.V = v'],'x'),
('tp','x E, y E','x','E',['x = y','set(&x)','x, y = y, x','p := &x; *p = v','func() { x = y }()'],'x'),
('ar','x [2]E, y [2]E','x','[2]E',['x = y','x[0] = v','set(&x[0])','x[0], x[1] = x[1], x[0]','x, y = y, x','for i := range x { x[i] = v }'],'x'),
('ae','x [2]E, y [2]E','x[0]','E',['x = y','x[0] = v','set(&x[0])','x[0], x[1] = x[1], x[0]'],'x'),
('pt','x *gen[E], y *gen[E]','*x','gen[E]',['*x = *y','x.V = v','set(&x.V)','*x, *y = *y, *x','x.N = 7'],'*x'),
('pe','x *E, y *E','*x','E',['*x = *y','*x = v','set(x)','*x, *y = *y, *x'],'*x'),
('sl','x []E, y []E','x[0]','E',['x[0] = v','set(&x[0])','copy(x, y)','x[0], x[1] = x[1], x[0]','for i := range x { x[i] = v }'],'x'),
('sg','x []gen[E], y []gen[E]','x[0]','gen[E]',['x[0] = y[0]','x[0].V = v','set(&x[0].V)','copy(x, y)','x[0], x[1] = x[1], x[0]','p := &x[0]; p.V = v'],'x'),
('ag','x [2]gen[E], y [2]gen[E]','x','[2]gen[E]',['x = y','x[0].V = v','set(&x[0].V)','x[0] = y[0]','x[0], x[1] = x[1], x[0]'],'x'),
('ne','x box[E], y box[E]','x','box[E]',['x = y','x.G = y.G','x.G.V = v','set(&x.G.V)','x, y = y, x'],'x'),
('ng','x box[E], y box[E]','x.G','gen[E]',['x = y','x.G = y.G','x.G.V = v','set(&x.G.V)'],'x'),
]
B=[('o := %s','o'),('var o @ = %s','o'),('var o @; o = %s','o'),('o, q := %s, 1; _ = q','o'),('t := %s; o := t','o'),('o := [1]@{%s}','o[0]'),('o := func() @ { return %s }()','o')]
U=[('$','plain'),('[]@{$}','lit'),('append([]@(nil), $)','app'),('map[int]@{1: $}','map'),('any($)','any'),('hold[@]{$}','fld')]
out=['package main','','import "fmt"','','type gen[E any] struct {','	V E','	N int','}','type over[E any] gen[E]','type box[E any] struct{ G gen[E] }','type hold[H any] struct{ F H }','']
calls=[]; n=0
mk={'gen[E]':'gen[E]{V: %s, N: 1}','over[E]':'over[E]{V: %s, N: 1}','E':'%s','[2]E':'[2]E{%s, b}','[2]gen[E]':'[2]gen[E]{{V: %s}, {V: b}}','box[E]':'box[E]{gen[E]{V: %s, N: 1}}'}
def arg(t,e):
    if t=='[]E': return f'[]E{{{e}, b}}'
    if t=='[]gen[E]': return f'[]gen[E]{{{{V: {e}}}, {{V: b}}}}'
    if t.startswith('*'): return f'ptr({mk[t[1:]]%e})'
    return mk[t]%e
for (k,ps,ex,ty,ms,pr) in K:
    ptype=ps.split(', ')[0].split(' ',1)[1]
    for bi,(b,o) in enumerate(B):
        for mi,m in enumerate(ms):
            for ui,(u,_) in enumerate(U):
                if ui and bi in(3,6) or bi in(1,) and ui%2: continue
                n+=1; f=f'{k}{bi}{mi}{ui}'
                bind=(b%ex).replace('@',ty); use=u.replace('$',o).replace('@',ty)
                out.append(f'func {f}[E any]({ps}, v E, set func(*E)) string {{ {bind}; {m}; r := {use}; return fmt.Sprint(r, {pr}) }}')
                calls.append((f,ptype))
        # the copy is changed, the source must stay
        for ci,c in enumerate({'gen[E]':['OO.V = v','set(&OO.V)'],'over[E]':['OO.V = v','set(&OO.V)'],'E':['set(&OO)'],'[2]E':['OO[0] = v','set(&OO[1])'],'[2]gen[E]':['OO[0].V = v','set(&OO[1].V)'],'box[E]':['OO.G.V = v','set(&OO.G.V)']}[ty]):
            f=f'{k}{bi}c{ci}'; n+=1
            out.append(f'func {f}[E any]({ps}, v E, set func(*E)) string {{ {(b%ex).replace("@",ty)}; {c.replace("OO",o)}; return fmt.Sprint({o}, {pr}) }}'); calls.append((f,ptype))
out+=['','func ptr[P any](p P) *P { return &p }','','func all[E any](name string, fa, fb, fv func() E, set func(*E)) {']
for f,t in calls: out.append(f'	try(name, "{f}", func() string {{ a, b, v := fa(), fb(), fv(); _ = b; return {f}({arg(t,"a")}, {arg(t,"b")}, v, set) }})')
out+=['}','','func try(name, f string, g func() string) {','	defer func() {','		if r := recover(); r != nil {','			fmt.Println(name, f, "stopped")','		}','	}()','	fmt.Println(name, f, g())','}','','type S struct{ A [2]int }','','func main() {','	all("arr", func() [2]int { return [2]int{1, 2} }, func() [2]int { return [2]int{3, 4} }, func() [2]int { return [2]int{5, 6} }, func(p *[2]int) { p[0] = 9 })','	all("str", func() S { return S{[2]int{1, 2}} }, func() S { return S{[2]int{3, 4}} }, func() S { return S{[2]int{5, 6}} }, func(p *S) { p.A[1] = 9 })','	all("int", func() int { return 1 }, func() int { return 2 }, func() int { return 3 }, func(p *int) { *p = 9 })','}']
os.makedirs(f'{OUT}/copymf',exist_ok=True); open(f'{OUT}/copymf/go.mod','w').write('module copymf\n\ngo 1.23\n'); open(f'{OUT}/copymf/main.go','w').write('\n'.join(out)+'\n'); print(n)
