# loopgen.py SEED FUNCS NAME: random loops in generic functions, in methods over receiver fields, over iterators with defers, and with select and labels
import random,sys,os,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; random.seed(seed); R=random.choice; P=lambda p: random.random()<p
class G:
    def __init__(s,kind): s.k=kind; s.n=0; s.labels=[]; s.used=set(); s.ints=[]; s.ts=[]; s.depth=0; s.rf=0
    def nm(s,p): s.n+=1; return f'{p}{s.n}'
    def int(s): return R(s.ints+['r.i','r.n','len(r.s)',str(random.randint(0,4))]) if s.ints else R(['r.i','r.n','1','2'])
    def cond(s): return f'{s.int()} {R(["==","!=","<",">",">="])} {random.randint(0,4)}' if P(.7) else f'({s.int()}+{s.int()})%{R([2,3])} == {R([0,1])}'
    def jump(s):
        o=['return n + 100']
        if s.labels:
            o+=['break','continue']*2
            for l in s.labels: o+=[f'break {l}',f'continue {l}']*2
        j=R(o); m=re.match(r'(break|continue) (\w+)',j)
        if m: s.used.add(m[2])
        return j
    def body(s,k):
        L=['step()']
        for _ in range(k): L+=s.stmt()
        return L
    def scoped(s,ints,ts,k):
        a,b=list(s.ints),list(s.ts); s.ints+=ints; s.ts+=ts; s.depth+=1; L=s.body(k); s.depth-=1; s.ints,s.ts=a,b; return L
    def loop(s):
        l=s.nm('L'); s.labels.append(l); T=s.k=='gen'
        f=R('abcdefghijklmnopqr' + ('dpqr'*3 if T else '') + ('beio'*3 if s.k in('meth','val') else '') + ('fgfgfg' if s.k=='iter' else '')); n=random.randint(1,4); i,j=s.nm('i'),s.nm('j'); v=s.nm('v'); k=random.randint(1,4)
        pre=[]; ints=[i]; ts=[]
        if f=='a': h=f'for {i} := 0; {i} < {n}; {i}++'
        elif f=='b': h=f'for r.i = 0; r.i < {n}; r.i++'; ints=[]
        elif f=='c': h=f'for {i} := range {n}'
        elif f=='d' and T: h=f'for {i}, {v} := range vs'; ts=[v]
        elif f in'dp': h=f'for {i}, {v} := range r.s'; ints=[i,v]
        elif f=='e': h='for r.i, r.v = range r.s'; ints=[]
        elif f=='f': h=f'for {i} := range seq({n})'
        elif f=='g': h=f'for {i}, {v} := range pairs(r.s)'; ints=[i,v]
        elif f=='h': h=f'for {i}, {j} := 0, {n}; {i} < {j}; {i}, {j} = {i}+1, {j}-1'; ints=[i,j]
        elif f=='i': h=f'for r.n < {random.randint(2,9)}'; ints=[]
        elif f=='j': h=f'for {i} := 0; ; {i}++'
        elif f=='k': h=f'for range {n}'; ints=[]
        elif f=='l': h=f'for {i} := 0; {i} < {n};'
        elif f=='m': c=s.nm('c'); pre=[f'{c} := fill({n})']; h=f'for {i} := range {c}'
        elif f=='n': q=s.nm('q'); h=f'for {q} := r.next; {q} != nil; {q} = {q}.next'; ints=[f'{q}.n']
        elif f=='o': h=f'for r.t = r.s; len(r.t) > 0; r.t = r.t[1:]'; ints=['len(r.t)','r.t[0]']
        elif f=='q': h=f'for {i}, {v} := range [...]int{{4, 5, 6}}'; ints=[i,v]
        elif f=='r' and T: q=s.nm('w'); h=f'for {i}, {q} := range [2]T{{vs[0], vs[1]}}'; ts=[q]
        else: h=f'for {i} := range r.arr'; ints=[i,f'r.arr[{i}]']
        b=s.scoped(ints,ts,k)
        use=[x for x in ints+ts if re.fullmatch(r'\w+',x)]
        if use: b.insert(1,f'log("{l}", {", ".join(use)})')
        if f=='i': b.insert(1,'r.n++')
        if f=='j': b.insert(1,f'if {i} > {n} {{ break }}')
        if f=='l': b.append(f'{i}++')
        if f=='n': b.insert(1,f'log("{l}", {q}.n)')
        s.labels.pop()
        L=pre+([f'{l}:'] if l in s.used else [])+[h+' {']+b+['}']
        return L
    def stmt(s):
        k=R('log cap cap ptr def jump jump jump select select switch loop loop mod mut clos meth field inner dfn'.split())
        if s.k=='iter' and P(.25): k='def'
        if s.k=='sel' and P(.4): k='select'
        simple=[x for x in s.ints if re.fullmatch(r'[ijv]\d+',x)]
        if k=='log': return [f'log("s", {s.int()}, r.i, r.n)']
        if k=='cap':
            if s.ts and P(.6): t=R(s.ts); return [f'fs = append(fs, func() {{ mut(&{t}); log("cap", {t}) }})']
            if simple: x=R(simple); return [f'fs = append(fs, func() {{ {x} += 10; log("cap", {x}, r.i) }})']
            return ['fs = append(fs, func() { log("cap", r.i, r.v, n) })']
        if k=='ptr' and simple: return [f'ps = append(ps, &{R(simple)})']
        if k=='def': x=s.int(); return [R([f'defer log("defer", {x})',f'defer func() {{ log("defer", {x}); n++ }}()',f'defer func(x int) {{ r.n += x; log("defer", x, r.n) }}({x})'])]
        if k=='dfn' : return ['func() {','step()',f'defer func() {{ if e := recover(); e != nil {{ log("rec", e) }} }}()',f'if {s.cond()} {{ panic({s.int()}) }}',f'log("quiet", {s.int()})','}()']
        if k=='jump' and s.labels: return [f'if {s.cond()} {{ {s.jump()} }}']
        if k=='select' and s.labels:
            c=s.nm('c'); z=s.nm('z'); form=random.randint(0,4); jj=lambda: R([s.jump(),f'log("sel", {s.int()})',f'if {s.cond()} {{ {s.jump()} }}'])
            if form==0: return [f'select {{',f'case {z} := <-ready({s.int()}):',f'log("got", {z})',jj(),'case <-never:','log("never")','}']
            if form==1: return ['select {','case <-never:','log("never")','default:',jj(),'}']
            if form==2: return [f'{c} := make(chan int, 1)','select {',f'case {c} <- {s.int()}:',f'log("sent", <-{c})',jj(),'case never <- 1:','}']
            if form==3: return ['select {',f'case r.v = <-ready({s.int()}):',jj(),'}','log("v", r.v)']
            return ['select {',f'case {z}, ok := <-closed:',f'log("closed", {z}, ok)',f'fs = append(fs, func() {{ {z}++; log("z", {z}) }})',jj(),'}']
        if k=='switch' and s.labels: return [f'switch {s.int()} {{',f'case 0, {random.randint(1,2)}:',R([s.jump(),f'log("sw", {s.int()})','fallthrough']),'case 3:',R(['break',s.jump()]),'default:',R([s.jump(),f'log("def", {s.int()})']),'}']
        if k=='loop' and s.depth<3: return s.loop()
        if k=='mod' and simple: return [f'if {s.cond()} {{ {R(simple)}++ }}']
        if k=='mut' and s.ts: t=R(s.ts); return [f'mut(&{t})',f'log("mut", {t})']
        if k=='clos' and simple: x=R(simple); return [f'func() {{ {x}++ }}()']
        if k=='meth': return [R(['fs = append(fs, r.show)','r.bump()','fs = append(fs, r.val)','defer r.show()'])]
        if k=='field': return [R(['r.v += r.i','r.i++','r.s = append(r.s, r.i)' if P(.3) else 'r.v--',f'r.arr[{random.randint(0,2)}] += {s.int()}','n += r.i'])]
        if k=='inner': return ['func() int {',f'for {s.nm("u")} := range 3 {{ step(); if u{s.n} == {random.randint(0,2)} {{ return u{s.n} }} }}','return -1','}()'] if False else [f'n += func() int {{ for u := range 3 {{ step(); if u == {random.randint(0,2)} {{ return u }} }}; return -1 }}()']
        return ['n++']
src=r'''package main

import (
	"fmt"
	"iter"
)

type rec struct {
	i, n, v int
	s, t    []int
	arr     [3]int
	next    *rec
}

func (r *rec) show() { log("show", r.i, r.n, r.v) }
func (r rec) val()   { log("val", r.i, r.n, r.arr) }
func (r *rec) bump() { r.n++; r.v += 2 }

type St struct {
	n int
	a [2]int
}

var (
	steps  int
	never  chan int
	closed = func() chan int { c := make(chan int); close(c); return c }()
)

func step() {
	if steps++; steps > 150 {
		panic("budget")
	}
}
func log(what string, vs ...any) {
	fmt.Print(what)
	for _, v := range vs {
		fmt.Print(" ", v)
	}
	fmt.Print("; ")
}
func ready(v int) chan int { c := make(chan int, 1); c <- v; return c }
func fill(n int) chan int {
	c := make(chan int, n)
	for i := range n {
		c <- i * 2
	}
	close(c)
	return c
}
func seq(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer log("seqend", n)
		for i := range n {
			if !yield(i) {
				log("stopped", i)
				return
			}
		}
	}
}
func pairs(s []int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := 0; i < len(s); i++ {
			if !yield(i, s[i]) {
				return
			}
		}
	}
}
func fresh() *rec {
	return &rec{s: []int{3, 1, 2}, arr: [3]int{7, 8, 9}, next: &rec{n: 1, next: &rec{n: 2, next: &rec{n: 3}}}}
}
func run(what string, f func() int) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Print("panic ", e)
		}
		fmt.Println()
	}()
	steps = 0
	fmt.Print(what, ": ")
	fmt.Print("= ", f())
}

'''
F=[]; calls=[]
for i in range(N):
    k=R(['gen','meth','val','iter','sel']); g=G(k); L=[]
    for _ in range(random.randint(1,2)): L+=g.loop()
    head=['var fs []func()','var ps []*int','_, _ = fs, ps',f'defer func() {{ log("end", n, r.i, r.n, r.v); if len(fs) > 0 {{ fs[0]() }} }}()']
    tail=['for _, f := range fs { step(); f() }','for _, p := range ps { step(); log("p", *p) }','return n + 1']
    B='\n\t'.join(head+L+tail)
    for l in set(re.findall(r'^\s*(L\d+):$',B,re.M)):
        if not re.search(r'(break|continue) '+l+r'\b',B): B=re.sub(r'\n\s*'+l+':(?=\n)','',B)
    if k=='gen':
        F.append(f'func l{i}[T any](r *rec, vs []T, mut func(*T)) (n int) {{\n\t{B}\n}}')
        for t,a,m in random.sample([('int','[]int{1, 2, 3}','*p += 10'),('string','[]string{"a", "b"}','*p += "!"'),('[2]int','[][2]int{{1, 2}, {3, 4}}','p[0] += 10'),('St','[]St{{1, [2]int{1, 2}}, {2, [2]int{3, 4}}, {}}','p.a[1] += 10'),('[]int','[][]int{{1}, {2}}','(*p)[0]++'),('any','[]any{1, "x"}','*p = 5')],2):
            calls.append(f'\trun("{i} {t}", func() int {{ return l{i}(fresh(), {a}, func(p *{t}) {{ {m} }}) }})')
    else:
        F.append(f'func (r {"rec" if k=="val" else "*rec"}) l{i}() (n int) {{\n\t{B}\n}}'); calls.append(f'\trun("{i} {k}", fresh().l{i})')
d=f'./{name}'; os.makedirs(d,exist_ok=True); open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
open(d+'/main.go','w').write(src+'\n\n'.join(F)+'\n\nfunc main() {\n'+'\n'.join(calls)+'\n}\n')
