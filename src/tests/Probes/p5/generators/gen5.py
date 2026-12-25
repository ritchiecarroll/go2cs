import random,sys
R=random; R.seed(int(sys.argv[1])); N=int(sys.argv[2])
# value copies, aliasing, evaluation order, labelled control flow, range over functions, channels
D=2
# locations: name -> kind
LEAF=['g.A[1]','g.B[0][1]','g.C.A[0]','g.D[1].A[1]','g.D[i2(k)].B[1][0]','g.M["a"]','g.S[1]','g.T[0].A[1]','g.T[i2(k)].N','g.P.A[1]','g.P.D[0].B[1][1]','g.P.N','g.N','h.N','h.C.A[1]','h.D[1].A[0]','a[1]','aa[1][0]','aa[i2(k)][1]','(*pa)[1]','pa[0]','*pi','ps.A[0]','ps.B[0][0]','k','n','ar[1].N','ar[0].A[1]','ch0.N','V(&g.E).A[0]','g.E.B[1][1]','g.X.E.A[1]','g.X.N']
def leaf(): return R.choice(LEAF)
W2=['a','g.A','g.B[0]','g.B[i2(n)]','g.C.A','g.D[1].A','aa[0]','aa[1]','*pa','ps.A','g.T[0].A','ar[1].A','g.E.A','h.C.A','g.P.A','G2(k, 7)','swap2(aa[1])','mm[a]','<-put(ca, g.A)','any(g.A).([2]int)','([2]int{k, n})','fa(&g).A','g.X.E.A','g.P.C.A','h.X.A']
LW2=[x for x in W2 if '(' not in x and '{' not in x and '<' not in x]
W22=['aa','g.B','ps.B','g.C.B','g.D[1].B','g.D[0].B','ar[0].B','([2][2]int{{1, k}, {n, 4}})','g.E.B','any(aa).([2][2]int)','<-put(cb, g.B)','g.X.B']
LW22=[x for x in W22 if '(' not in x and '{' not in x and '<' not in x]
C=['g.C','g.D[0]','g.D[i2(n)]','g.E','*ps','g.P.C','h.C','g.X.E','(C{A: a, B: aa, N: k})','g.D[1].with(n)','mc["x"]','any(g.C).(C)','<-put(cc, g.D[1])','id(g.E)','g.T[1].C','ident(g).D[1]','h.D[0]']
LC=[x for x in C if '(' not in x and '{' not in x and '<' not in x]+['mc["x"]']
S_=['g','h','ar[0]','ar[1]','g.T[0]','g.T[1]','*g.P','g.dup()','any(h).(G)','<-put(cg, g)','id(h)','ms[1]','ident(ar[1])']
LS=['h','ar[0]','ar[1]','g.T[0]','g.T[1]','*g.P','ms[1]','g']
def ie(d=2):
    r=R.random()
    if d<=0 or r<.4: return leaf() if R.random()<.8 else str(R.randint(-2,9))
    if r<.6: return f'({ie(d-1)} {R.choice("+-*^")} {ie(d-1)})'
    if r<.68: return f'step(&{R.choice(["n","k","g.N","g.A[1]","g.C.A[0]","aa[1][1]","g.P.N","h.N","ps.A[1]","g.T[0].N"])}, {ie(d-1)})'
    if r<.74: return f'sum({R.choice(W22)})'
    if r<.80: return f'({R.choice(C)}).tot()'
    if r<.85: return f'{R.choice(["g","h","ar[1]","g.T[0]"])}.bump({ie(d-1)})'
    if r<.9: return f'({R.choice(W2)})[i2({ie(d-1)})]'
    if r<.94: return f'mv({ie(d-1)})'
    return f'func() int {{ {leaf()}++; return {leaf()} }}()'
LAB=[0]
def st(d,ind,ctx):
    T='\t'*ind; r=R.random()
    def body(c=None,m=3):
        L=[]
        for _ in range(R.randint(1,m)): L+=st(d-1,ind+1,c if c is not None else ctx)
        return L
    if d<=0 or r<.42:
        q=R.random()
        if q<.16: return [T+f'{leaf()} {R.choice(["=","+=","-=","^="])} {ie()}']
        if q<.28: return [T+f'{R.choice(LW2)} = {R.choice(W2)}']
        if q<.36: return [T+f'{R.choice(LW22)} = {R.choice(W22)}']
        if q<.46: return [T+f'{R.choice(LC)} = {R.choice(C)}']
        if q<.56: return [T+f'{R.choice(LS)} = {R.choice(S_)}']
        if q<.62: return [T+f'{R.choice(LW2)}, {R.choice(LW2)} = {R.choice(W2)}, {R.choice(W2)}']
        if q<.68: return [T+f'{leaf()}, {leaf()}, {R.choice(LC)} = {ie(1)}, {ie(1)}, {R.choice(C)}']
        if q<.73: return [T+f'pa = &{R.choice(["a","g.A","g.B[1]","aa[0]","g.C.A","g.T[1].A","ps.A","g.E.A"])}']
        if q<.78: return [T+f'pi = &{R.choice(["n","g.N","a[0]","g.B[1][0]","g.D[1].A[1]","aa[i2(k)][0]","ps.A[1]","ps.N","pa[1]","g.S[0]","g.T[1].N","g.E.N"])}']
        if q<.83: return [T+f'ps = &{R.choice(["g.C","g.D[0]","g.D[i2(n)]","h.C","g.E","g.T[0].C","g.P.D[1]","ar[1].D[0]"])}']
        if q<.87: return [T+f'mv = {R.choice(["g","h","ar[0]","g.T[1]"])}.{R.choice(["peek","bump"])}']
        if q<.90: return [T+f'mm[{R.choice(W2)}] = {R.choice(W2)}']
        if q<.93: return [T+f'fs = append(fs, func() int {{ return {ie(1)} }})']
        if q<.96: return [T+f'g.T = append(g.T{R.choice(["","[:1]","[:1:1]"])}, {R.choice(S_)})']
        return [T+f'show({R.choice(W2)}, {R.choice(C)}, {ie(1)})']
    if r<.50: return [T+f'if {ie(1)} {R.choice(["<","==",">","!="])} {ie(1)} {{']+body()+[T+'} else {']+body()+[T+'}']
    if r<.55: return [T+f'if {R.choice([W2,W22,C])[0] if 0 else R.choice(W2)} == {R.choice(["a","g.A","aa[1]","ps.A"])} {{']+body()+[T+'}']
    if r<.80 and ctx['l']<2:
        LAB[0]+=1; lb=f'L{LAB[0]}'; x=f'x{LAB[0]}'; y=f'y{LAB[0]}'
        c=dict(ctx,l=ctx['l']+1,labs=ctx['labs']+[lb]); k=R.random()
        if k<.2: h=f'for {x}, {y} := range {R.choice(LW2)} {{'; u=f'show({x}, {y})'
        elif k<.32: h=f'for {x}, {y} := range {R.choice(LW22)} {{'; u=f'{y}[0]++; show({x}, {y})'
        elif k<.44: h=f'for {x}, {y} := range g.D {{'; u=f'{y}.A[1] += {x}; show({y})'
        elif k<.52: h=f'for {x}, {y} := range g.T {{'; u=f'{y}.N++; if {x} > 3 {{ break }}; show({y}.N, {y}.A)'
        elif k<.60: h=f'for {x}, {y} := range &g.B {{'; u=f'show({x}, {y})'
        elif k<.74: h=f'for {x}, {y} := range seq({R.choice(W2)}) {{'; u=f'show({x}, {y})'
        elif k<.82: h=f'for {x}, {y} := range pairs(g.D[:]) {{'; u=f'{y}.N += 2; show({x}, {y}.N)'
        else: h=f'for {x} := range 3 {{'; u=f'fs = append(fs, func() int {{ {x}++; return {x} * n }})'
        B=body(c); us=[T+'\t'+u]
        fuel=T+f'\tif fuel--; fuel < 0 {{ {"return" if ctx["fn"]==0 else "return 1"} }}'
        return [T+lb+':',T+h,fuel]+us+B+[T+f'\tif n == 12345 {{ continue {lb} }}',T+'}']
    if r<.85 and ctx['labs']:
        return [T+f'if {ie(1)} > {R.randint(0,5)} {{ {R.choice(["break","continue"])} {R.choice(ctx["labs"])} }}']
    if r<.89: return [T+'func() {',T+'\tdefer func() { if e := recover(); e != nil { fmt.Print("R", e, " ") } }()']+body(dict(ctx,l=2,labs=[],fn=0))+[T+f'\tif {ie(1)} > 2 {{ panic({ie(1)}) }}',T+'}()']
    if r<.92: return [T+f'n = func() (z int) {{',T+f'\tdefer func() {{ z += {ie(1)} }}()']+body(dict(ctx,l=2,labs=[],fn=1),2)+[T+f'\treturn {ie(1)}',T+'}()']
    if r<.95 and ctx['l']==0: return [T+f'defer show("d", {R.choice(W2)}, {R.choice(C)}, {ie(1)})']
    if r<.98: return [T+f'switch {R.choice(["v := any("+R.choice(W2)+")","v := any("+R.choice(C)+")"])}; w := v.(type) {{',T+'case [2]int:',T+'\tw[0]++; show(w, v)',T+'case C:',T+'\tw.A[1] = 9; show(w, v)',T+'}']
    return [T+f'select {{',T+f'case ca <- {R.choice(W2)}:',T+'\tshow(<-ca)',T+'default:',T+'\tshow("none")',T+'}']
def func(i):
    L=[]
    for _ in range(R.randint(6,10)): L+=st(3,1,dict(l=0,labs=[],fn=0))
    return f'''func f{i}(g G, k, n int) {{
	fuel := 40
	h := g; h.N = 5
	a, aa := g.A, g.B
	pa, pi, ps := &g.A, &g.N, &g.C
	ar := [2]G{{g, h}}
	ch0 := &ar[1]
	mv := g.peek
	mm := map[[2]int][2]int{{{{1, 2}}: {{3, 4}}, a: {{k, n}}}}
	mc := map[string]C{{"x": g.C}}
	ms := []G{{h, g}}
	var fs []func() int
	ca, cb, cc, cg := make(chan [2]int, 1), make(chan [2][2]int, 1), make(chan C, 1), make(chan G, 1)
	use(ca, cb, cc, cg, fuel, h, a, aa, pa, pi, ps, ar, ch0, mv, mm, mc, ms, fs)
'''+'\n'.join(L)+'''
	for _, f := range fs { show(f(), f()); if len(fs) > 30 { break } }
	show(g, h, a, aa, *pa, *pi, *ps, ar[1].N, ar[0].D, mm[a], mc, ms[1].C, k, n, len(g.T))
}
'''
print('''package main
import ("fmt"; "iter")
type C struct { A [2]int; B [2][2]int; N int }
type X struct { E C; N int; A [2]int; B [2][2]int }
type G struct { N int; A [2]int; B [2][2]int; C C; D [2]C; E C; X X; S []int; M map[string]int; T []G; P *G }
func (c C) with(n int) C { c.A[0] = n; c.B[1][0] = n; return c }
func (c C) tot() int { c.N++; return c.N + c.A[0] + c.A[1]*2 + sum(c.B) }
func (g G) dup() G { g.D[0].A[0]++; return g }
func (g *G) bump(d int) int { g.A[0] += d; g.D[1].B[0][1]++; return g.A[0] }
func (g G) peek(d int) int { g.A[0] += d; return g.A[0] + g.D[1].B[0][1] }
func V(c *C) *C { return c }
func fa(g *G) *G { return g }
func ident(g G) G { return g }
func id[T any](x T) T { return x }
func i2(k int) int { return k & 1 }
func G2(a, b int) [2]int { return [2]int{a, b} }
func swap2(a [2]int) [2]int { a[0], a[1] = a[1], a[0]; return a }
func step(p *int, d int) int { *p += d; return *p }
func sum(b [2][2]int) int { t := 0; for _, r := range b { for _, x := range r { t = t*3 + x } }; return t }
func put[T any](c chan T, v T) chan T { c <- v; return c }
func seq(a [2]int) iter.Seq2[int, int] { return func(y func(int, int) bool) { defer fmt.Print("e "); for i, x := range a { if !y(i, x) { fmt.Print("s "); return } } } }
func pairs(l []C) iter.Seq2[int, *C] { return func(y func(int, *C) bool) { for i := range l { if !y(i, &l[i]) { return } } } }
func use(...any) {}
func show(a ...any) { for _, x := range a { if g, ok := x.(G); ok { fmt.Print(g.N, g.A, g.B, g.C, g.D, g.E, g.X, g.S, g.M, len(g.T), " "); continue }; fmt.Print(x, " ") } }
func call(i int, f func()) { defer func() { if r := recover(); r != nil { fmt.Print("PANIC ", r) }; fmt.Println() }(); fmt.Print("f", i, " "); f() }
func mkg(s int) G { t := G{N: s, A: [2]int{s + 1, 2}, B: [2][2]int{{1, s}, {3, 4}}, C: C{A: [2]int{5, 6}, N: 7}, S: []int{1, 2, 3}, M: map[string]int{"a": 1}, D: [2]C{{N: 1}, {A: [2]int{8, 9}}}}; u := t; u.S = []int{4, 5}; u.M = map[string]int{}; u.P = &G{S: []int{0, 0}, M: map[string]int{}}; u.T = []G{{S: []int{0, 0}, M: map[string]int{}}, {S: []int{0, 0}, M: map[string]int{}}}; t.T = []G{u, u}; t.P = &u; return t }
''')
calls=[]
for i in range(N):
    print(func(i))
    for a in ('mkg(1), 0, 3','mkg(-2), 5, -1'): calls.append(f'call({i}, func() {{ f{i}({a}) }})')
for k in range(0,len(calls),200): print(f'func m{k}() {{\n'+'\n'.join(calls[k:k+200])+'\n}')
print('func main() { '+'; '.join(f'm{k}()' for k in range(0,len(calls),200))+' }')
