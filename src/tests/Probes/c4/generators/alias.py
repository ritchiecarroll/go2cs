# alias.py SEED FUNCS NAME: pointers and slices into one storage (a local's field, an element, an array in a struct, another package's variable), and stores,
# swaps, copies and growth between them. A function prints every value, what the pointers read, and which of them are equal, also as unsafe.Pointer.
import os,random,subprocess,sys,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
LIB='''package lib

type In struct {
	A [2]int
	B int
}
type Rec struct {
	N   int
	Arr [3]int
	In  In
	P   *int
	Any any
}

var (
	N   = 1
	Arr = [3]int{2, 3, 4}
	Sl  = []int{5, 6, 7}
	R   = Rec{N: 8, Arr: [3]int{9, 10, 11}}
	Rs  = []Rec{{N: 12}, {N: 13}}
	P   = &N
	PR  = &R
	If  any
	G   = [2]In{{B: 14}, {B: 15}}
)

func Reset() {
	N, Arr, Sl, R, Rs = 1, [3]int{2, 3, 4}, []int{5, 6, 7}, Rec{N: 8, Arr: [3]int{9, 10, 11}}, []Rec{{N: 12}, {N: 13}}
	P, PR, If, G = &N, &R, nil, [2]In{{B: 14}, {B: 15}}
}
func (r *Rec) At(i int) *int { return &r.Arr[i] }
func (r *Rec) All() []int    { return r.Arr[:] }
func (r Rec) Copy() Rec      { r.N++; r.Arr[0]++; return r }
func Field(r *Rec) *int      { return &r.In.B }
'''
HEAD=f'''package main

import (
	"fmt"
	"strings"
	"unsafe"

	"example.com/{name}/lib"
)

type V struct {{
	n    int
	a, b [3]int
	r, t lib.Rec
	rs   []lib.Rec
	s, u []int
	g    [2][3]int
	in   *lib.In
	pr   *lib.Rec
	pa   *[3]int
	pp   **int
	p    [6]*int
	m    map[*int]int
	x    any
}}

func newV() *V {{
	lib.Reset()
	v := &V{{n: 20, a: [3]int{{21, 22, 23}}, b: [3]int{{24, 25, 26}}, s: []int{{27, 28, 29}}, u: []int{{30, 31, 32}}, g: [2][3]int{{{{33}}, {{34}}}}, m: map[*int]int{{}}}}
	v.r, v.t = lib.Rec{{N: 35, Arr: [3]int{{36, 37, 38}}}}, lib.Rec{{N: 39}}
	v.rs = []lib.Rec{{{{N: 40}}, {{N: 41}}}}
	v.in, v.pr, v.pa, v.pp = &v.r.In, &v.t, &v.a, &v.p[0]
	v.p = [6]*int{{&v.n, &v.a[1], &v.s[0], &v.r.N, &lib.N, &v.r.Arr[2]}}
	return v
}}
func rd(p *int) string {{ if p == nil {{ return "nil" }}; return fmt.Sprint(*p) }}
func (v *V) dump() string {{
	var b strings.Builder
	fmt.Fprint(&b, v.n, v.a, v.b, rec(v.r), rec(v.t), recs(v.rs), v.s, v.u, v.g, *v.in, rec(*v.pr), *v.pa, rd(*v.pp), "|", lib.N, lib.Arr, lib.Sl, rec(lib.R), recs(lib.Rs), rd(lib.P), rec(*lib.PR), lib.G, "|")
	for i, p := range v.p {{
		b.WriteString(" " + rd(p))
		for j := 0; j < i; j++ {{
			if p == v.p[j] {{ fmt.Fprint(&b, "=", j) }}
			if unsafe.Pointer(p) == unsafe.Pointer(v.p[j]) {{ fmt.Fprint(&b, "~", j) }}
		}}
		if n, ok := v.m[p]; ok {{ fmt.Fprint(&b, "m", n) }}
	}}
	fmt.Fprint(&b, " ", len(v.m), v.pa == &v.a, v.pa == &v.b, v.pr == &v.r, v.pr == lib.PR, v.in == &v.r.In, lib.P == v.p[4], unsafe.Pointer(v.pa) == unsafe.Pointer(&v.pa[0]), unsafe.Pointer(v.pr) == unsafe.Pointer(&v.pr.N))
	return b.String()
}}
func rec(r lib.Rec) string {{ return fmt.Sprint(r.N, r.Arr, r.In, rd(r.P), kind(r.Any)) }}
func recs(r []lib.Rec) string {{ s := ""; for _, x := range r {{ s += "{{" + rec(x) + "}}" }}; return s }}
func kind(x any) string {{
	switch y := x.(type) {{
	case *int:
		return "*" + rd(y)
	case int, [3]int, []int:
		return fmt.Sprint(y)
	case lib.Rec:
		return "Rec" + fmt.Sprint(y.N, y.Arr)
	case *lib.Rec:
		return "*Rec" + fmt.Sprint(y.N)
	case nil:
		return "nil"
	}}
	return "?"
}}
func ref[T any](p *T) *T          {{ return p }}
func put[T any](p *T, x T)        {{ *p = x }}
func swp[T any](p, q *T)          {{ *p, *q = *q, *p }}
func el[S ~[]E, E any](s S, i int) *E {{ return &s[i] }}
func nw[T any](x T) *T            {{ return &x }}
func add(p *int, n int) *int      {{ *p += n; return p }}
func ask(id string, f func() string) {{
	defer func() {{
		if r := recover(); r != nil {{ fmt.Println(id, "PANIC", strings.SplitN(fmt.Sprint(r), "\\n", 2)[0]) }}
	}}()
	fmt.Println(id, f())
}}
'''
n=lambda: str(R.randint(100,999)); i3=lambda: pick('012'); i2=lambda: pick('01')
def intv(): return pick(['v.n',f'v.a[{i3()}]',f'v.b[{i3()}]','v.r.N',f'v.r.Arr[{i3()}]',f'v.r.In.A[{i2()}]','v.t.In.B',f'v.t.Arr[{i3()}]',f'v.rs[{i2()}].N',f'v.rs[{i2()}].Arr[{i3()}]',f'v.s[{i3()}]',f'v.u[{i3()}]',f'v.g[{i2()}][{i3()}]','v.in.B',f'v.in.A[{i2()}]','v.pr.N',f'v.pr.Arr[{i3()}]',f'v.pa[{i3()}]','lib.N',f'lib.Arr[{i3()}]',f'lib.Sl[{i3()}]','lib.R.N',f'lib.R.Arr[{i3()}]','lib.R.In.B',f'lib.Rs[{i2()}].N',f'lib.Rs[{i2()}].Arr[{i3()}]',f'lib.G[{i2()}].B','lib.PR.In.B'])
def ptr(): return pick([f'&{intv()}']*4+[f'ref(&{intv()})',f'v.p[{R.randint(0,5)}]',f'v.r.At({i3()})',f'v.pr.At({i3()})',f'lib.R.At({i3()})',f'lib.PR.At({i3()})',f'el(v.s, {i3()})',f'el(v.a[:], {i3()})',f'el(lib.Sl, {i3()})',f'&v.pr.All()[{i3()}]','lib.Field(&lib.R)','lib.Field(v.pr)','lib.P','nw(7)',f'(*int)(unsafe.Pointer(&{intv()}))',f'&v.pa[:][{i3()}]',f'&append(v.s[:1:3], 9)[{i2()}]'])
def arrv(): return pick(['v.a','v.b','v.r.Arr','v.t.Arr',f'v.rs[{i2()}].Arr',f'v.g[{i2()}]','v.pr.Arr','*v.pa','lib.Arr','lib.R.Arr',f'lib.Rs[{i2()}].Arr','lib.PR.Arr'])
def recv(): return pick(['v.r','v.t',f'v.rs[{i2()}]','*v.pr','lib.R',f'lib.Rs[{i2()}]','*lib.PR'])
def sl(): return pick(['v.s','v.u','lib.Sl']*2+[f'{a}[:]' for a in('v.a','v.r.Arr','v.pa','v.g[1]','lib.Arr','v.pr.Arr')]+['v.pr.All()','lib.R.All()'])
def stmt():
    k=R.random(); q=f'v.p[{R.randint(0,5)}]'
    if k<.26: return f'{q} = {ptr()}'
    if k<.38: return f'*{q} = {pick([n(),intv(),"*"+f"v.p[{R.randint(0,5)}]"])}'
    if k<.46: return f'{intv()} = {pick([n(),intv(),"*"+q])}'
    if k<.52: return f'{arrv()} = {arrv()}'
    if k<.58: return f'{recv()} = {pick([recv(),recv()+".Copy()" if P(.5) else recv(),"lib.Rec{N: "+n()+"}"])}'.replace('*v.pr.Copy()','v.pr.Copy()').replace('*lib.PR.Copy()','lib.PR.Copy()')
    if k<.64: a,b=pick([(arrv,arrv),(recv,recv),(intv,intv)]); x,y=a(),b(); return pick([f'{x}, {y} = {y}, {x}',f'swp(&{x}, &{y})',f'put(&{x}, {y})'])
    if k<.71: return pick(['v.pa = &'+a for a in('v.a','v.b','v.r.Arr','v.t.Arr','v.rs[1].Arr','v.g[1]','lib.Arr','lib.R.Arr','v.pr.Arr')]+['v.pr = &'+a for a in('v.r','v.t','v.rs[0]','lib.R','lib.Rs[1]')]+['v.pr = lib.PR','lib.PR = &v.r','lib.PR = &lib.Rs[0]','v.in = &v.t.In','v.in = &lib.R.In','v.in = &lib.G[1]','v.in = &v.pr.In'])
    if k<.76: return pick([f'v.pp = &v.p[{R.randint(0,5)}]','v.pp = &lib.P','v.pp = &v.r.P','v.pp = &lib.R.P',f'*v.pp = {ptr()}',f'lib.P = {ptr()}',f'v.r.P = {ptr()}',f'lib.R.P = {ptr()}',f'**v.pp = {n()}'])
    if k<.83: return pick([f'v.s = {sl()}',f'v.u = {sl()}[:]',f'v.s = append(v.s, {n()})',f'v.s = append(v.s[:1], {n()}, {n()})',f'copy({sl()}, {sl()})',f'lib.Sl = {sl()}',f'v.rs = append(v.rs, {recv()})[:2]',f'v.rs = append(v.rs[:1:1], {recv()})',f'copy(v.rs, lib.Rs)'])
    if k<.88: return pick([f'v.m[{q}] = {n()}',f'v.m[{ptr()}]++',f'delete(v.m, {q})',f'add({ptr()}, {n()})',f'*add({q}, 1) *= 2'])
    if k<.93: return pick([f'v.r.Any = {ptr()}',f'v.r.Any = {arrv()}',f'v.t.Any = v.r',f'lib.If = v.pr',f'if r, ok := lib.If.(*lib.Rec); ok {{\n\t\tr.N = {n()}\n\t\tv.pr = r\n\t}}',f'if p, ok := v.r.Any.(*int); ok {{\n\t\t*p = {n()}\n\t}}',f'if a, ok := v.r.Any.([3]int); ok {{\n\t\ta[0] = 1\n\t\t{arrv()} = a\n\t}}'])
    return pick([f'for i := range v.p {{\n\t\t*v.p[i] += i\n\t}}',f'for i := range v.rs {{\n\t\tp := &v.rs[i]\n\t\tp.N = {n()}\n\t\tdefer func() {{ p.Arr[0] = 1 }}()\n\t}}',f'func() {{\n\t\tx := {arrv()}\n\t\tp := &x[1]\n\t\t{arrv()} = x\n\t\t*p = {n()}\n\t\t{arrv()} = x\n\t\t{q} = p\n\t}}()',f'func(r lib.Rec) {{ r.Arr[1] = {n()}; {q} = &r.Arr[1]; {recv()} = r }}({recv()})',f'{{\n\t\tx := {recv()}\n\t\t{q}, x.N = &x.N, {n()}\n\t\t{recv()} = x\n\t}}'])
TR=os.environ.get('TRACE'); fs=[]
for c in range(N):
    st=[stmt() for _ in range(R.randint(5,11))]; fs.append((c,''.join(f'\t{x}\n'+('\tout += "\\n   " + v.dump()\n' if TR else '') for x in st)))
os.makedirs(name+'/lib',exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); open(name+'/lib/lib.go','w').write(LIB)
def text(fs): return HEAD+''.join(f'\nfunc q{c}() string {{ // f{c}\n\tv, out := newV(), ""\n{b}\treturn out + v.dump()\n}}\n' for c,b in fs)+'\nfunc main() {\n'+''.join(f'\task("q{c}", q{c})\n' for c,_ in fs)+'}\n'
for _ in range(8):
    s=text(fs); open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    L=s.split('\n'); bad=set()
    for m in re.finditer(r'main\.go:(\d+)',said):
        i=int(m[1])-1
        while i>0 and not L[i].startswith('func q'): i-=1
        if i==0: sys.exit(said[:600])
        bad.add(int(re.match(r'func q(\d+)',L[i])[1]))
    if not bad: sys.exit(said[:600])
    fs=[f for f in fs if f[0] not in bad]
print(name,len(fs),'functions of',N)
