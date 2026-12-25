# memgen.py <seed> <dir>: a random program over value copies, addresses and shared storage; it prints its state after every step
import random,sys,os
seed=int(sys.argv[1]); R=random.Random(seed); D=sys.argv[2]
HEAD='''package main

import "fmt"

type A = [3]int

type NA [3]int

type S struct {
	N int
	A [3]int
	P *int
	T string
}

type E struct {
	S
	K int
	Q [2][2]int
}

type M struct {
	S S
	L []int
	X [2]S
	E *E
	V any
}

type G[T any] struct {
	V T
	W [2]T
}

func (g G[T]) Get(i int) T    { return g.W[i%2] }
func (g *G[T]) Set(i int, v T) { g.W[i%2] = v; g.V = v }

func (s S) Val(k int) S   { s.N += k; s.A[k%3] += k; return s }
func (s *S) Ptr(k int) *S { s.N += k; s.A[k%3] -= k; return s }
func (a NA) Inc() NA      { a[0]++; return a }
func (a *NA) Put(k int)   { a[k%3] = k }

func mutS(s S) S             { s.N *= 2; s.A[1]++; s.T += "m"; return s }
func mutA(a [3]int) [3]int   { a[2] += 7; return a }
func mutE(e E) (E, int)      { e.N++; e.Q[1][0]--; e.S.A[0]++; return e, e.K }
func mutM(m M) M             { m.X[1].N++; m.S.A[2]++; if len(m.L) > 0 { m.L[0]++ }; return m }
func ptrS(s *S, a [3]int)    { s.A = a; a[0] = 99; s.N++ }
func vari(k int, s ...S) []S { if len(s) > 0 { s[k%len(s)].N += 10; s[0].A[k%3]++ }; return s }
func varA(a ...[3]int) (r [3]int) { for i, x := range a { x[0]++; r[i%3] += x[0]; a[i][1]-- }; return }
func named(s S) (r S)        { defer func() { r.N++; s.N++ }(); r = s; r.A[0] = 5; s.A[0] = 6; return r }
func keep[T any](v T) T      { w := v; return w }
func swap[T any](a, b *T)    { *a, *b = *b, *a }
func two(s S) (S, [3]int)    { return s, s.A }
func at(i, n int) int        { return ((i % n) + n) % n }
func ps(p *S) string         { if p == nil { return "nil" }; return ss(*p) }
func pi(p *int) string       { if p == nil { return "-" }; return fmt.Sprint(*p) }
func ss(s S) string          { return fmt.Sprint("{", s.N, s.A, pi(s.P), s.T, "}") }
func es(e E) string          { return fmt.Sprint("<", ss(e.S), e.K, e.Q, ">") }
func ms(m M) string          { e := "nil"; if m.E != nil { e = es(*m.E) }; v := "?"; switch x := m.V.(type) { case nil: v = "nil"; case S: v = ss(x); case *S: v = "&" + ss(*x); case [3]int: v = fmt.Sprint(x); case E: v = es(x); case int: v = fmt.Sprint(x) }; return fmt.Sprint("(", ss(m.S), m.L, ss(m.X[0]), ss(m.X[1]), e, v, ")") }
func sl(l []S) string        { r := "["; for _, s := range l { r += ss(s) }; return r + "]" }
'''
V={'int':['i0','i1'],'A':['a0','a1','a2'],'NA':['n0','n1'],'S':['s0','s1','s2'],'E':['e0','e1'],'M':['m0','m1'],'*S':['p0','p1'],'*A':['q0','q1'],'[]int':['l0','l1'],'[]S':['k0','k1'],'[][3]int':['b0'],'GA':['g0'],'GS':['h0'],'*int':['r0','r1'],'*E':['f0']}
def c(p): return R.random()<p
def ix(n): return str(R.randrange(n)) if c(.7) else f'at({R.choice(V["int"])}, {n})'
def six(l): return f'at({R.choice(V["int"]) if c(.4) else R.randrange(9)}, len({l}))'
def lv(t,d=0):
    o=[lambda:R.choice(V[t])] if t in V else []
    deep=d<3
    if deep:
        if t=='int': o+=[lambda:lv('A',d+1)+f'[{ix(3)}]',lambda:lv('S',d+1)+'.N',lambda:lv('E',d+1)+'.K',lambda:lv('E',d+1)+'.N',lambda:lv('E',d+1)+f'.Q[{ix(2)}][{ix(2)}]',lambda:(lambda l:f'{l}[{six(l)}]')(R.choice(V['[]int'])),lambda:'*'+R.choice(V['*int']),lambda:lv('NA',d+1)+f'[{ix(3)}]',lambda:R.choice(V['*A'])+f'[{ix(3)}]',lambda:lv('E',d+1)+f'.A[{ix(3)}]']
        if t=='A': o+=[lambda:lv('S',d+1)+'.A',lambda:lv('E',d+1)+'.A',lambda:'(*'+R.choice(V['*A'])+')',lambda:(lambda l:f'{l}[{six(l)}]')(R.choice(V['[][3]int'])),lambda:lv('GA',d+1)+'.V',lambda:lv('GA',d+1)+f'.W[{ix(2)}]',lambda:R.choice(V['*S'])+'.A']
        if t=='S': o+=[lambda:lv('E',d+1)+'.S',lambda:lv('M',d+1)+'.S',lambda:lv('M',d+1)+f'.X[{ix(2)}]',lambda:'(*'+R.choice(V['*S'])+')',lambda:(lambda l:f'{l}[{six(l)}]')(R.choice(V['[]S'])),lambda:lv('GS',d+1)+f'.W[{ix(2)}]',lambda:lv('GS',d+1)+'.V']
        if t=='E': o+=[lambda:'(*'+R.choice(V['*E'])+')']
    return R.choice(o)()
def rv(t,d=0):
    n=str(R.randrange(1,50))
    if t=='int': return R.choice([lambda:n,lambda:lv('int',1),lambda:f'{lv("int",1)}+{n}',lambda:f'len({R.choice(V["[]S"])})',lambda:rv('S',d+1)+'.N' if d<2 else n])()
    if d>2: return lv(t,2)
    if t=='A': return R.choice([lambda:lv('A'),lambda:lv('A'),lambda:f'A{{{n}, 2: {rv("int",3)}}}',lambda:f'mutA({rv("A",d+1)})',lambda:f'[3]int({lv("NA",1)})',lambda:f'keep({rv("A",d+1)})',lambda:lv('GA',1)+f'.Get({n})',lambda:f'ma[{R.randrange(4)}]',lambda:f'varA({rv("A",d+1)}, {rv("A",d+1)})',lambda:f'fa({rv("A",d+1)})',lambda:rv('S',d+1)+'.A'])()
    if t=='NA': return R.choice([lambda:lv('NA'),lambda:f'NA({rv("A",d+1)})',lambda:lv('NA',1)+'.Inc()'])()
    if t=='S': return R.choice([lambda:lv('S'),lambda:lv('S'),lambda:f'S{{N: {n}, A: {rv("A",d+1)}, P: {rv("*int",2)}, T: "{R.choice("abc")}"}}',lambda:f'mutS({rv("S",d+1)})',lambda:lv('S',1)+f'.Val({n})',lambda:f'named({rv("S",d+1)})',lambda:f'ms0[{R.randrange(4)}]',lambda:f'keep({rv("S",d+1)})',lambda:f'fs({rv("S",d+1)})',lambda:f'(*{lv("S",1)}.Ptr({n}))',lambda:lv('GS',1)+f'.Get({n})',lambda:lv('E',1)+f'.Val({n})',lambda:f'via({rv("S",d+1)}).(S)',lambda:f'pass({rv("S",d+1)})'])()
    if t=='E': return R.choice([lambda:lv('E'),lambda:f'E{{S: {rv("S",d+1)}, K: {n}, Q: {lv("E",1)}.Q}}',lambda:f'fst(mutE({rv("E",d+1)}))'])()
    if t=='M': return R.choice([lambda:lv('M'),lambda:f'mutM({lv("M",1)})',lambda:f'M{{S: {rv("S",d+1)}, L: {rv("[]int",1)}, X: [2]S{{{rv("S",d+1)}, {rv("S",d+1)}}}, V: {rv(R.choice(["S","A","E","int","*S"]),d+1)}}}'])()
    if t=='*S': return R.choice([lambda:R.choice(V['*S']),lambda:'&'+lv('S'),lambda:f'&S{{N: {n}, A: {rv("A",d+1)}}}',lambda:lv('S',1)+f'.Ptr({n})'])()
    if t=='*A': return R.choice([lambda:'&'+R.choice(['s0.A','m0.S.A','a0','a1','e1.S.A','m1.X[1].A','g0.V','g0.W[1]','p1.A']),lambda:R.choice(V['*A']),lambda:'(*[3]int)(l0[:3])'])()
    if t=='*int': return R.choice([lambda:R.choice(V['*int']),lambda:'&'+R.choice(['i0','a1[1]','s1.N','s2.A[2]','e0.Q[1][1]','m0.X[1].A[0]','l0[0]','k0[0].N','k1[0].A[1]','p0.A[0]','b0[0][2]','n1[1]'])])()
    if t=='*E': return R.choice([lambda:'&'+R.choice(V['E']),lambda:'&'+R.choice(['e0','e1']),lambda:R.choice(V['*E'])])()
    if t=='[]int': return R.choice([lambda:R.choice(V['[]int']),lambda:f'append({R.choice(V["[]int"])}[:2:{R.choice([2,3])}], {n}, {n})',lambda:f'{R.choice(["a0","a1","s1.A","m0.S.A","n0","e0.A","p0.A"])}[:]',lambda:f'append([]int(nil), {R.choice(V["[]int"])}...)',lambda:f'[]int{{{n}, 1, 2, 3}}'])()
    if t=='[]S': return R.choice([lambda:R.choice(V['[]S']),lambda:f'append({R.choice(V["[]S"])}[:1:{R.choice([1,2])}], {rv("S",d+1)})',lambda:f'm{R.randrange(2)}.X[:]',lambda:f'vari({n}, {R.choice(V["[]S"])}...)',lambda:f'vari({n}, {rv("S",d+1)}, {rv("S",d+1)})',lambda:f'[]S{{{rv("S",d+1)}, {rv("S",d+1)}}}'])()
    if t=='[][3]int': return R.choice([lambda:'b0',lambda:f'append(b0[:1:1], {rv("A",d+1)}, {rv("A",d+1)})',lambda:f'[][3]int{{{rv("A",d+1)}, {rv("A",d+1)}}}',lambda:'g0.W[:]'])()
    if t=='GA': return R.choice([lambda:'g0',lambda:f'G[A]{{V: {rv("A",d+1)}, W: [2]A{{{rv("A",d+1)}, {rv("A",d+1)}}}}}',lambda:'keep(g0)'])()
    if t=='GS': return R.choice([lambda:'h0',lambda:f'G[S]{{V: {rv("S",d+1)}, W: h0.W}}',lambda:'keep(h0)'])()
u=[0]
def st(d=0):
    u[0]+=1; k=u[0]; n=str(R.randrange(1,20)); t=R.choice(['int','A','A','S','S','S','E','M','NA','*S','*A','[]int','[]S','[][3]int','GA','GS','*int','*E'])
    o=[lambda:f'{lv(t)} = {rv(t)}']*6+[
     lambda:(lambda t:f'{lv(t)}, {lv(t)} = {rv(t)}, {rv(t)}')(R.choice(['int','A','S','NA','E'])),
     lambda:(lambda t:f'{lv(t)}, {lv(t)} = {lv(t)}, {lv(t)}')(R.choice(['int','A','S'])),
     lambda:f'{lv("S")}, {lv("A")} = two({rv("S")})',
     lambda:f'{lv("int")} += {rv("int")}', lambda:f'{lv("int")}++',
     lambda:f'swap(&{lv("S")}, &{lv("S")})', lambda:f'swap(&{lv("A")}, &{lv("A")})',
     lambda:f'ptrS(&{lv("S")}, {rv("A")})', lambda:f'{lv("NA")}.Put({n})',
     lambda:f'g0.Set({n}, {rv("A")})', lambda:f'h0.Set({n}, {rv("S")})',
     lambda:f'ms0[{R.randrange(4)}] = {rv("S")}', lambda:f'ma[{R.randrange(4)}] = {rv("A")}',
     lambda:f'copy({R.choice(V["[]S"])}, {rv("[]S")})', lambda:f'copy({R.choice(V["[]int"])}, {rv("[]int")})', lambda:f'copy(b0, {rv("[][3]int")})',
     lambda:f'for i{k}, x{k} := range {lv("A")} {{\n\t\t{R.choice(V["int"])} += i{k} * x{k}\n\t\t{lv("int",1)} = x{k}\n\t}}',
     lambda:f'for i{k}, x{k} := range {R.choice(V["[]S"])} {{\n\t\tx{k}.A[i{k}%3]++\n\t\t{lv("S",1)} = x{k}\n\t\tx{k}.N--\n\t}}',
     lambda:f'for i{k}, x{k} := range {lv("M",1)}.X {{\n\t\t{lv("M",1)}.X[i{k}].N += x{k}.N\n\t\tx{k} = mutS(x{k})\n\t\t{lv("A",1)} = x{k}.A\n\t}}',
     lambda:f'for i{k} := range {lv("S",1)}.A {{\n\t\tfn = append(fn, func() {{ {R.choice(V["int"])} += i{k} }})\n\t}}',
     lambda:f'func() {{\n\t\tdefer ptrS(&{lv("S",1)}, {rv("A",1)})\n\t\tdefer func(s S) {{ {lv("S",1)} = s }}({rv("S",1)})\n\t\t{lv("S",1)} = {rv("S",1)}\n\t}}()',
     lambda:f'{{\n\t\tv{k} := {rv(t)}\n\t\tw{k} := v{k}\n\t\tfn = append(fn, func() {{ {lv(t,1)} = v{k} }})\n\t\t{lv(t,1)} = w{k}\n\t}}',
     lambda:f'{{\n\t\ts{k}x := {rv("S")}\n\t\tz{k} := &s{k}x\n\t\tz{k}.A[1] = {n}\n\t\tt{k} := s{k}x\n\t\ts{k}x.N++\n\t\t{lv("S",1)}, {lv("S",1)} = t{k}, *z{k}\n\t}}',
     lambda:f'if len(fn) > 0 {{\n\t\tfn[0]()\n\t\tfn = fn[1:]\n\t}}',
     lambda:f'm{R.randrange(2)}.V = {rv(R.choice(["S","A","E","int","*S"]))}', lambda:f'm{R.randrange(2)}.E = {rv("*E")}', lambda:f'm{R.randrange(2)}.L = {rv("[]int")}',
     lambda:f'if x{k}, ok := m{R.randrange(2)}.V.(S); ok {{\n\t\tx{k}.A[0] = {n}\n\t\t{lv("S",1)} = x{k}\n\t}}',
     lambda:f'if x{k}, ok := m{R.randrange(2)}.V.([3]int); ok {{\n\t\tx{k}[0] = {n}\n\t\t{lv("A",1)} = x{k}\n\t}}',
     lambda:f'{R.choice(V["int"])} = b2i({lv("A")} == {rv("A")}) + 2*b2i({lv("S")} == {rv("S")})',
     lambda:f'ar{k} := {R.choice(["m0.X","h0.W","[2]S{s0, s1}"])}\n\tar{k}[0].N, ar{k}[1].A[1] = {n}, {n}\n\t{lv("S",1)} = ar{k}[{R.randrange(2)}]']
    return R.choice(o)()
B=[]
for i in range(R.randrange(45,80)): B.append('\t'+st()+f'\n\tdump({i})')
body='''
func b2i(b bool) int { if b { return 1 }; return 0 }
func fst[T, U any](t T, _ U) T { return t }
func via(v any) any { return v }
func pass(s S) S { ch := make(chan S, 1); ch <- s; s.A[0] = -1; return <-ch }

func main() {
	i0, i1 := 3, 4
	x0, x1 := 100, 200
	a0, a1, a2 := A{1, 2, 3}, A{4, 5, 6}, A{7, 8, 9}
	n0, n1 := NA{1, 1, 1}, NA{2, 2, 2}
	s0, s1, s2 := S{1, a0, &x0, "x"}, S{2, a1, &x1, "y"}, S{N: 3}
	e0, e1 := E{S: s0, K: 5}, E{S: s1, K: 6, Q: [2][2]int{{1, 2}, {3, 4}}}
	l0, l1 := []int{1, 2, 3, 4}, []int{5, 6, 7}
	k0, k1 := []S{s0, s1}, []S{s2, s0, s1}
	b0 := [][3]int{a0, a1}
	m0, m1 := M{S: s0, L: l0, X: [2]S{s1, s2}, E: &e0, V: s1}, M{S: s2, L: l1, V: a2}
	g0 := G[A]{V: a0, W: [2]A{a1, a2}}
	h0 := G[S]{V: s0, W: [2]S{s1, s2}}
	p0, p1 := &s0, &S{N: 9}
	q0, q1 := &a0, &m0.S.A
	r0, r1 := &x0, &a1[1]
	f0 := &e1
	ms0 := map[int]S{0: s0, 1: s1}
	ma := map[int][3]int{0: a0, 2: a2}
	var fn []func()
	fa := func(a [3]int) [3]int { a[1] *= 2; i1 += a[1] % 5; return a }
	fs := func(s S) S { s.A = a2; s.T = "f"; a2[0]++; return s }
	dump := func(n int) {
		if i0 > 1<<30 || i0 < -(1<<30) { i0 %= 1000 }
		if i1 > 1<<30 || i1 < -(1<<30) { i1 %= 1000 }
		for _, s := range []*S{&s0, &s1, &s2, p0, p1, &m0.S, &m1.S, &e0.S, &e1.S} { if len(s.T) > 6 { s.T = s.T[:3] }; s.N %= 100000 }
		fmt.Println(n, i0, i1, x0, x1, a0, a1, a2, n0, n1, l0, l1, b0, *q0, *q1, *r0, *r1, len(fn))
		fmt.Println(" ", ss(s0), ss(s1), ss(s2), ps(p0), ps(p1), es(e0), es(e1), es(*f0), sl(k0), sl(k1))
		fmt.Println(" ", ms(m0), ms(m1), g0, ss(h0.V), sl(h0.W[:]), ss(ms0[0]), ss(ms0[1]), ss(ms0[2]), ss(ms0[3]), ma)
	}
	dump(-1)
'''
os.makedirs(D,exist_ok=True); src=HEAD+body+'\n'.join(B)+'\n\t_, _, _, _ = fa, fs, ms0, ma\n}\n'
open(D+'/main.go','w').write(src); open(D+'/go.mod','w').write(f'module {os.path.basename(D)}\n\ngo 1.26\n')
