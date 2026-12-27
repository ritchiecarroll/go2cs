# stores.py SEED FUNCS NAME: sequences of stores, swaps and assignments of several values over arrays, structs, slices, maps and pointers into them, plain and
# in generic functions, with calls that change what the statement also reads. A function prints all it holds after its last statement (or each, TRACE).
import os,random,subprocess,sys,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
HEAD='''package main

import (
	"fmt"
	"slices"
	"strings"
)

type In struct {
	Two [2]int
	T   string
}
type S struct {
	X   int
	Arr [3]int
	In  In
	Sl  []int
	M   map[string]int
}
type Row [3]int
type W struct {
	S
	Row Row
	A   any
}
type Box[T any] struct{ V T }

func (b *Box[T]) Set(v T)        { b.V = v }
func (b *Box[T]) Swap(p *T)      { b.V, *p = *p, b.V }
func (b Box[T]) Get() T          { return b.V }
func (s *S) Put(i, v int) int    { s.Arr[i] = v; s.X++; return s.X }
func (s S) With(i, v int) S      { s.Arr[i] = v; return s }
func (r *Row) Turn()             { r[0], r[1], r[2] = r[1], r[2], r[0] }

type V struct {
	i, j  int
	a, b  [3]int
	s, t  S
	w     W
	ps    *S
	pa    *[3]int
	pi    *int
	sl    []S
	sa    [][3]int
	in    []int
	g     [2][3]int
	m     map[string][3]int
	ms    map[string]S
	mi    map[string]int
	box   Box[[3]int]
	bs    Box[S]
	r     Row
	x     any
	str   string
	log   []string
}

func newV() *V {
	v := &V{a: [3]int{1, 2, 3}, b: [3]int{4, 5, 6}, in: []int{7, 8, 9}, g: [2][3]int{{1}, {2}}, str: "s"}
	v.s = S{X: 1, Arr: [3]int{10, 11, 12}, In: In{[2]int{13, 14}, "in"}, Sl: []int{15, 16, 17}, M: map[string]int{"a": 1}}
	v.t = S{X: 2, Arr: [3]int{20, 21, 22}, Sl: []int{25, 26, 27}, M: map[string]int{}}
	v.w = W{S: S{Arr: [3]int{30, 31, 32}, Sl: []int{1, 2, 3}, M: map[string]int{}}, Row: Row{33, 34, 35}}
	v.sl = []S{{Arr: [3]int{40}, Sl: []int{1, 2, 3}, M: map[string]int{}}, {Arr: [3]int{50}, Sl: []int{4, 5, 6}, M: map[string]int{}}}
	v.sa = [][3]int{{60}, {70}}
	v.m = map[string][3]int{"a": {80}, "b": {90}}
	v.ms = map[string]S{"a": {Arr: [3]int{100}}}
	v.mi = map[string]int{"a": 5, "b": 6}
	v.box.V = [3]int{110, 111, 112}
	v.ps, v.pa, v.pi = &v.t, &v.b, &v.in[0]
	return v
}

func (v *V) dump() string {
	return fmt.Sprint(v.i, v.j, v.a, v.b, v.s, v.t, v.w, *v.ps, *v.pa, *v.pi, v.sl, v.sa, v.in, v.g, v.m, v.ms, v.mi, v.box, v.bs, v.r, v.x, v.str, strings.Join(v.log, ","))
}
func (v *V) say(s string, n int) int { v.log = append(v.log, fmt.Sprint(s, n)); return n }
func (v *V) moveI() int              { v.i = 1 - v.i; v.log = append(v.log, "mi"); return v.i }
func (v *V) moveA() [3]int           { v.a[0]++; v.log = append(v.log, "ma"); return v.a }
func (v *V) grow() int               { v.in = append(v.in[:1:1], v.in...); return len(v.in) % 2 }

func set[T any](p *T, x T) T                  { o := *p; *p = x; return o }
func swp[T any](p, q *T)                      { *p, *q = *q, *p }
func at[L ~[]E, E any](l L, i int, x E) E     { o := l[i]; l[i] = x; return o }
func swpAt[E any](l []E, i, j int)            { l[i], l[j] = l[j], l[i] }
func put[K comparable, E any](m map[K]E, k K, x E) (E, bool) { o, ok := m[k]; m[k] = x; return o, ok }
func two[T, U any](a T, b U) (T, U)           { return a, b }
func rot[T any](a, b, c T) (T, T, T)          { return b, c, a }
func set3[T ~[3]int](p *T, i, x int) T        { o := *p; (*p)[i] = x; return o }
func arr(n int) [3]int                        { return [3]int{n, n + 1, n + 2} }
func mk(n int) S                              { return S{X: n, Arr: arr(n), In: In{[2]int{n, n}, "mk"}, Sl: []int{n, n, n}, M: map[string]int{"k": n}} }
func ask(id string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(id, "PANIC", strings.SplitN(fmt.Sprint(r), "\\n", 2)[0])
		}
	}()
	fmt.Println(id, f())
}
'''
n=lambda: str(R.randint(100,999))
def ix(): return pick(['0','1','v.i','v.j','v.i','1-v.j','v.moveI()']) if P(.9) else pick(['v.say("i", 1)','v.mi["zz"]'])
def ky(): return pick(['"a"','"b"','"c"','string(rune(97 + v.i))'])
def lint(d=0): return pick(['v.s.X','v.i' if d else 'v.t.X',f'v.a[{ix()}]',f'v.s.Arr[{ix()}]',f'v.ps.Arr[{ix()}]',f'v.sl[{ix()}].X',f'v.sl[{ix()}].Arr[{ix()}]',f'v.g[{ix()}][{ix()}]',f'v.sa[{ix()}][{ix()}]',f'v.pa[{ix()}]',f'v.in[{ix()}]',f'v.mi[{ky()}]',f'v.s.In.Two[{ix()}]',f'v.s.Sl[{ix()}]','*v.pi',f'v.w.Arr[{ix()}]',f'v.w.Row[{ix()}]',f'v.box.V[{ix()}]',f'v.r[{ix()}]',f'v.bs.V.Arr[{ix()}]',f'v.s.M[{ky()}]','v.w.X'])
def larr(ad=False): return pick(['v.a','v.b','v.s.Arr','v.t.Arr','v.ps.Arr','*v.pa',f'v.sa[{ix()}]',f'v.g[{ix()}]',f'v.sl[{ix()}].Arr','v.w.Arr','v.box.V','v.bs.V.Arr']+([] if ad else [f'v.m[{ky()}]']*2))
def lst(ad=False): return pick(['v.s','v.t','*v.ps',f'v.sl[{ix()}]','v.w.S','v.bs.V']+([] if ad else [f'v.ms[{ky()}]']))
def rint(): return pick([lint(1),lint(1),n(),'len(v.in)',f'v.s.Put({pick("012")}, {n()})','v.moveI()',f'v.say("r", {n()})',lint(1)+'+'+lint(1)])
def rarr(): return pick([larr(),larr(),larr(),f'arr({n()})',f'[3]int{{{lint(1)}, {n()}}}','v.moveA()','v.box.Get()',f'[3]int(v.r)','[3]int(v.w.Row)',f'v.s.With({pick("012")}, {n()}).Arr'])
def rst(): return pick([lst(),lst(),f'mk({n()})',f'v.s.With({pick("012")}, {n()})','v.bs.Get()',f'S{{Arr: {larr()}, X: {lint(1)}}}'])
LR={'i':(lint,rint),'a':(larr,rarr),'s':(lst,rst)}
def stmt():
    k=R.random()
    if k<.12: t=pick('iaas'); return f'{LR[t][0]()} = {LR[t][1]()}'
    if k<.36:
        T=[pick('iaas') for _ in range(pick([2,2,2,3]))]; L=[LR[t][0]() if P(.9) else '_' for t in T]
        if P(.25): L[0],T[0]=pick([('v.i','i'),('v.j','i')])
        return ', '.join(L)+' = '+', '.join(('1 - v.i' if l in('v.i','v.j') else LR[t][1]()) for l,t in zip(L,T))
    if k<.44: t=pick('iaas'); a,b=LR[t][0](),LR[t][0](); return f'{a}, {b} = {b}, {a}'
    if k<.50: a,b,c=(pick([larr,lst])() ,0,0) if 0 else (larr(),larr(),larr()); return f'{a}, {b}, {c} = rot({b}, {c}, {a})'
    if k<.56: t,u=pick('ias'),pick('ias'); return f'{LR[t][0]()}, {LR[u][0]()} = two({LR[t][1]()}, {LR[u][1]()})'
    if k<.61: return pick([f'{larr()}, v.log = v.m[{ky()}], append(v.log, "m")',f'if x, ok := v.m[{ky()}]; ok {{\n\t\t{larr()} = x\n\t}}',f'if x, ok := v.x.([3]int); ok {{\n\t\t{larr()} = x\n\t}}',f'if x, ok := v.x.(S); ok {{\n\t\t{lst()} = x\n\t}}'])
    if k<.66: return pick([f'v.x = {rarr()}',f'v.x = {rst()}',f'v.x, {larr()} = {larr()}, {rarr()}',f'v.w.A = {rarr()}',f'v.x = v.w'])
    if k<.72: return pick([f'v.pa = &{larr(1)}',f'v.ps = &{pick(["v.s","v.t","v.sl[1]","v.w.S","v.bs.V"])}',f'v.pi = &{pick(["v.a[1]","v.s.Arr[0]","v.sl[0].Arr[2]","v.g[1][1]","v.pa[1]","v.in[1]","v.s.In.Two[1]","v.box.V[0]"])}',f'v.in = {larr(1)}[:]'.replace('*v.pa[:]','v.pa[:]'),f'v.s.Sl, v.in = v.in, v.s.Sl'])
    if k<.79: t=pick('aas'); f={'a':larr,'s':lst}[t]; return pick([f'swp(&{f(1)}, &{f(1)})',f'{f()} = set(&{f(1)}, {LR[t][1]()})',f'set(&{f(1)}, {LR[t][1]()})'])
    if k<.84: return pick([f'{larr()} = at(v.sa, {ix()}, {rarr()})',f'swpAt(v.sa, 0, 1)',f'swpAt(v.sl, {ix()}, {ix()})',f'swpAt(v.g[:], 0, 1)',f'{lst()} = at(v.sl, {ix()}, {rst()})',f'{larr()}, _ = put(v.m, {pick([chr(34)+chr(97)+chr(34),chr(34)+chr(98)+chr(34)])}, {rarr()})',f'swpAt({larr(1)}[:], 0, 2)'.replace('*v.pa[:]','v.pa[:]'),f'slices.Reverse(v.sa)','slices.Reverse(v.g[:])'])
    if k<.89: return pick(['v.box.Set('+rarr()+')','v.box.Swap(&'+larr(1)+')','v.bs.Set('+rst()+')','v.bs.Swap(&'+lst(1)+')','v.w.Row.Turn()','v.r.Turn()',f'v.r = Row({larr()})',f'v.w.Row, v.r = v.r, v.w.Row',f'v.w.Row = set3(&v.r, {pick("012")}, {n()})',f'{larr()} = set3(&{larr(1)}, {pick("012")}, {n()})'])
    if k<.93: a=pick(['v.a','v.s.Arr','v.g[1]','v.ps.Arr','v.sl[0].Arr']); return f'for i, x := range {a} {{\n\t\t{a}[(i+1)%3] += x\n\t\t{lint()} = x + i\n\t}}'
    if k<.96: return f'for i, x := range v.{pick(["sa","g"])} {{\n\t\t{larr()} = x\n\t\tx[0] = {n()}\n\t\t{pick(["v.sa","v.g"])}[1-i] = x\n\t}}'
    return pick([f'func() {{\n\t\tx := {larr()}\n\t\tdefer func() {{ {larr()} = x }}()\n\t\t{larr()} = {rarr()}\n\t\tx[1] = {n()}\n\t}}()',f'{lint()} {pick(["+=","*=","^="])} {rint()}',f'{lint()}++',f'{{\n\t\tx, y := {rarr()}, {rst()}\n\t\tx, y.Arr = y.Arr, x\n\t\t{larr()}, {lst()} = x, y\n\t}}','v.str, v.j = v.str+"x", v.grow()'])
TR=os.environ.get('TRACE'); fs=[]; main=[]
for c in range(N):
    st=[stmt() for _ in range(R.randint(4,9))]; body=''.join(f'\t{x}\n'+('\tout += "\\n   " + v.dump()\n' if TR else '') for x in st); fs.append((c,st,body))
os.makedirs(name,exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
def text(fs): return HEAD+''.join(f'\nfunc q{c}() string {{ // f{c}\n\tv, out := newV(), ""\n{b}\treturn out + v.dump()\n}}\n' for c,_,b in fs)+'\nfunc main() {\n'+''.join(f'\task("q{c}", q{c})\n' for c,_,_ in fs)+'}\n'
for _ in range(8):
    s=text(fs); open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    L=s.split('\n'); bad=set()
    for m in re.finditer(r'main\.go:(\d+)',said):
        i=int(m[1])-1
        while i>0 and not L[i].startswith('func q'): i-=1
        if i==0: sys.exit(said[:600])
        bad.add(int(re.match(r'func q(\d+)',L[i])[1]))
    fs=[f for f in fs if f[0] not in bad]
print(name,len(fs),'functions of',N)
