# ordgen.py SEED N NAME [READS]: statements of nested calls that print their order, with calls whose results spread
import random,sys,os,subprocess,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; reads=len(sys.argv)>4; random.seed(seed); R=random.choice; P=lambda p: random.random()<p
cnt=[0]
def n(): cnt[0]+=1; return str(cnt[0]%90+1)
def I(d):
    if d<=0: return R(['h('+n()+')']*3+[n()]+(['gi','ps.n','ar[1]','*pi'] if reads else []))
    k=random.randint(0,19); s=lambda: I(d-1-random.randint(0,1))
    if k<=2: return f'f({T(d-1)})'
    if k==3: return f'k({s()}, {s()})'
    if k==4: return f'k({s()}, f({T(d-1)}))'
    if k==5: return f'{s()} + {s()}'
    if k==6: return f'len([]int{{{s()}, {s()}}})'
    if k==7: return f'[]int{{{s()}, {s()}}}[1]'
    if k==8: return f'map[int]int{{{1000+int(n())}: {s()}, h({n()}): {s()}, 2: {s()}}}[2]'
    if k==9: return f'min({s()}, {s()})'
    if k==10: return f'P{{{s()}, {s()}}}.b'
    if k==11: return f'bi({B(d-1)})'
    if k==12: return f'int(int64({s()}))'
    if k==13: return f'len(append([]int{{{s()}}}, {s()}, {s()}))'
    if k==14: return f'any({s()}).(int)'
    if k==15: return f'len(sl({s()})[h(0):min(2, {s()})])'
    if k==16: return f'<-ch({s()})'
    if k==17: return f'P{{{s()}, 1}}.m({s()}, {s()})'
    if k==18: return f'mk({s()}).m(f({T(d-1)}), {s()})'
    return f'kv({s()}, {s()}, {s()})'
def T(d):
    return R([f'g({I(d-1)})',f'g({I(d-1)})',f'g2({I(d-1)}, {I(d-2)})',f'mk({I(d-1)}).two()'])
def B(d):
    if d<=0: return R([f'ok({n()})','h('+n()+') > 3'])
    k=random.randint(0,6)
    if k<=1: return f'{I(d-1)} == {I(d-1)}'
    if k==2: return f'({B(d-1)} && {B(d-1)})'
    if k==3: return f'({B(d-1)} || {B(d-1)})'
    if k==4: return f'fb({T(d-1)})'
    if k==5: return f'!{B(d-1)}'
    return f'(fb({T(d-1)}) && {B(d-1)})'
def S(i):
    d=random.randint(1,3); a,b,c=I(d),I(d),I(d)
    F=['pr({a}, {b})','pp({t})','ps.vv({a}, {b})','ps.vp({t})','mk({a}).vp({t})','fnv({t})','vs[idx({z})]({t})','mk({a}).fld()({t})','v, w = {a}, {b}','v, w = {a}, 0','v = {a}','x, y := {a}, {b}; v, w = x, y','v += {a}','ar[idx({z})] = {a}','ar[idx({z})], v = {a}, {b}','mp[{a}] = {b}','mp[{a}], v = {b}, {c}','v = k({a}, {b})','v, w = f({t}), {b}','v, w = {a}, f({t})','q.x, q.y = map[int]int{{{a}: {b}}}, map[int]int{{h(7): {c}}}','fmt.Print({a}, {b}, "; ")','if {B} {{ v = 1 }}','if v = {a}; {B} {{ v = 2 }}','switch {a} {{ case {b}: v = 1; case {c}: v = 2 }}','for j := {a}; j < {b} && j < 2; j++ {{ v++ }}','defer k({a}, {b})','go k({a}, 0); <-done','func() int {{ return {a} }}()','v, w = func() (int, int) {{ return {a}, {b} }}()','v, ok1 := mp[{a}]; _ = ok1; w = v','cc <- {a}; v = <-cc','bo, v = {B}, {a}','v, bo = {a}, {B}','var z1, z2 int = {a}, {b}; v, w = z1, z2','v, w = map[int]int{{h({z}): 1, 2: f({t})}}[2], 0','v, w = map[int]int{{h({z}): 1, 2: f({t})}}[2], {b}','q = Q{{map[int]int{{{a}: {b}}}, map[int]int{{1: {c}}}}}','pq := &P{{{a}, {b}}}; v = pq.b','for j := range {a} % 3 {{ v += j }}']
    st=R(F).format(a=a,b=b,c=c,t=T(d),B=B(d),z=n())
    if st.startswith('go k'): st=st.replace('go k(','go kd(')
    return f'func s{i}() {{\n\tvar v, w int\n\tvar bo bool\n\tvar q Q\n\t{st}\n\tfmt.Print(" = ", v, w, bo, len(q.x), len(q.y), gi, ar, len(mp))\n}}'
src='''package main

import "fmt"

type P struct{ a, b int }
type Q struct{ x, y map[int]int }
type M struct{ n int }

var (
	gi   = 3
	ar   [3]int
	mp   = map[int]int{}
	ps   = &M{4}
	pi   = &gi
	cc   = make(chan int, 1)
	done = make(chan int)
)

func h(n int) int          { fmt.Print("h", n, " "); EFFECT; return n }
func idx(n int) int        { fmt.Print("i", n, " "); return n % 3 }
func g(n int) (int, int)   { fmt.Print("g", n, " "); return n, n + 1 }
func g2(a, b int) (int, int) { fmt.Print("G", a, ",", b, " "); return b, a }
func f(a, b int) int       { fmt.Print("f", a, ",", b, " "); return a - b }
func fb(a, b int) bool     { fmt.Print("F", a, ",", b, " "); return a%2 == 0 }
func k(a, b int) int       { fmt.Print("k", a, ",", b, " "); return a + b }
func kd(a, b int)          { fmt.Print("K", a, ",", b, " "); done <- 1 }
func kv(xs ...int) int     { fmt.Print("v", xs, " "); return len(xs) }
func ok(n int) bool        { fmt.Print("o", n, " "); return n%2 == 0 }
func bi(b bool) int        { if b { return 1 }; return 0 }
func sl(n int) []int       { fmt.Print("s", n, " "); return []int{1, 2, 3} }
func ch(n int) chan int    { fmt.Print("c", n, " "); c := make(chan int, 1); c <- n; return c }
func mk(n int) *M          { fmt.Print("m", n, " "); return &M{n} }
func (p P) m(a, b int) int { fmt.Print("p", p.a, ",", a, ",", b, " "); return b }
func (m *M) m(a, b int) int { fmt.Print("M", m.n, ",", a, ",", b, " "); return a }
func (m *M) two() (int, int) { fmt.Print("t", m.n, " "); return m.n, 1 }

func pr(a, b int)          { fmt.Print("r", a, ",", b, " ") }
func pp(a, b int)          { fmt.Print("R", a, ",", b, " "); gi++ }
func (m *M) vv(a, b int)   { fmt.Print("V", m.n, ",", a, ",", b, " ") }
func (m *M) vp(a, b int)   { fmt.Print("W", m.n, ",", a, ",", b, " ") }
func (m *M) fld() func(a, b int) { fmt.Print("fld", m.n, " "); return pp }

var fnv = pp
var vs = []func(a, b int){pp, pr, pp}

func run(i int, fn func()) {
	gi, ar, mp, ps.n = 3, [3]int{}, map[int]int{}, 4
	defer func() {
		if e := recover(); e != nil {
			fmt.Print("panic ", e)
		}
		fmt.Println()
	}()
	fmt.Print(i, ": ")
	fn()
}

'''.replace('EFFECT','gi++; ps.n += 2; ar[1]++' if reads else 'ar[2]++')
Bd=[(i,S(i)) for i in range(N)]
d=f'./{name}'; os.makedirs(d,exist_ok=True); open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
def w(): open(d+'/main.go','w').write(src+'\n\n'.join(b for _,b in Bd)+'\n\nfunc main() {\n'+'\n'.join(f'\trun({i}, s{i})' for i,_ in Bd)+'\n}\n')
w()
for _ in range(30):
    out=subprocess.run(['go','build','-gcflags=-e','-o','/dev/null','.'],cwd=d,capture_output=True,text=True).stderr; bad={int(m) for m in re.findall(r'main\.go:(\d+):',out)}
    if not bad: 
        if out: print(out[:300])
        break
    L=open(d+'/main.go').read().split('\n'); drop=set()
    for x in bad:
        for j in range(x-1,-1,-1):
            m=re.match(r'func s(\d+)',L[j])
            if m: drop.add(int(m[1])); break
    if not drop: print(out[:300]); break
    Bd=[b for b in Bd if b[0] not in drop]; w()
print(name,len(Bd),'statements')
