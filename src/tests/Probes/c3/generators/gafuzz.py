# gafuzz.py <seed> <name> [functions]: $OUT/<name>, random generic functions over arrays; every variable holds a value from the start, so no zero without a length is asked
import random,sys,os
seed,name=int(sys.argv[1]),sys.argv[2]; R=random.Random(seed); pick=R.choice
T=['E','P','gen[E]','gen[P]','[2]E','[2]P','box[gen[E]]','two[E, P]']
INIT={'E':'mk(%d)','P':'mp(%d)','gen[E]':'gen[E]{V: mk(%d), N: 1}','gen[P]':'gen[P]{V: mp(%d), N: 2}','[2]E':'[2]E{mk(%d), mk(7)}','[2]P':'[2]P{mp(%d), mp(8)}','box[gen[E]]':'box[gen[E]]{gen[E]{V: mk(%d)}}','two[E, P]':'two[E, P]{A: mk(%d), B: mp(5), C: [2]E{mk(6), mk(4)}}'}
class F:
    def __init__(s): s.v={t:[] for t in T}; s.sl={t:[] for t in T}; s.mp={t:[] for t in T}; s.pt={t:[] for t in T}; s.n=0; s.o=[]; s.ind=1; s.noassign=set()
    def new(s,p): s.n+=1; return f'{p}{s.n}'
    def put(s,l): s.o.append('\t'*s.ind+l)
    def lv(s,t,d=0):   # an assignable place of type t
        c=[x for x in s.v[t] if x not in s.noassign]
        c+= [f'{x}[{R.randrange(2)}]' for x in s.sl[t]]+[f'(*{x})' for x in s.pt[t]]
        if d<3:
            if t=='E': c+=[s.lv('gen[E]',d+1)+'.V' for _ in range(2)]+[f"{s.lv('[2]E',d+1)}[{R.randrange(2)}]",s.lv('two[E, P]',d+1)+'.A',f"{s.lv('two[E, P]',d+1)}.C[{R.randrange(2)}]"]
            if t=='P': c+=[s.lv('gen[P]',d+1)+'.V',f"{s.lv('[2]P',d+1)}[{R.randrange(2)}]",s.lv('two[E, P]',d+1)+'.B']
            if t=='gen[E]': c+=[s.lv('box[gen[E]]',d+1)+'.F']
            if t=='[2]E': c+=[s.lv('two[E, P]',d+1)+'.C']
        return pick(c)
    def rv(s,t,d=0):
        r=R.random(); k=R.randrange(1,9)
        if r<.55 or d>2: return s.lv(t)
        if r<.62: return INIT[t]%k
        if r<.70: return f'id({s.rv(t,d+1)})'
        if r<.75 and s.mp[t]: return f'{pick(s.mp[t])}[1]'
        if r<.80: return f'any({s.rv(t,d+1)}).({t})'
        if r<.85: return f'func() {t} {{ return {s.rv(t,d+1)} }}()'
        if r<.88: return f'[1]{t}{{{s.rv(t,d+1)}}}[0]'
        if r<.91: return f'<-send({s.rv(t,d+1)})'
        if t=='gen[E]': return f'gen[E]{{V: {s.rv("E",d+1)}, N: {k}}}'
        if t=='gen[P]': return f'gen[P]{{V: {s.rv("P",d+1)}, N: {k}}}'
        if t=='[2]E': return f'[2]E{{{s.rv("E",d+1)}, {s.rv("E",d+1)}}}'
        if t=='two[E, P]': return f'two[E, P]{{{s.rv("E",d+1)}, {s.rv("P",d+1)}, {s.rv("[2]E",d+1)}}}'
        return s.lv(t)
    def stmt(s,depth):
        t=pick(T); r=R.randrange(24)
        if r<4: x=s.new('v'); e=s.rv(t); s.put(f'{x} := {e}'); s.put(f'_ = {x}'); s.v[t].append(x)
        elif r<7: s.put(f'{s.lv(t)} = {s.rv(t)}')
        elif r==7: a,b=s.lv(t),s.lv(t); s.put(f'{a}, {b} = {b}, {a}')
        elif r==8:
            IN={'E':{'gen[E]','[2]E','box[gen[E]]','two[E, P]'},'P':{'gen[P]','[2]P','two[E, P]'},'gen[E]':{'box[gen[E]]'},'[2]E':{'two[E, P]'}}
            u=pick([u for u in T if u not in IN.get(t,()) and t not in IN.get(u,())]); s.put(f'{s.lv(t)}, {s.lv(u)} = {s.rv(t)}, {s.rv(u)}')
        elif r<11: s.put(f'{s.lv("P")}[{R.randrange(2)}] = {R.randrange(10,99)}')
        elif r==11: s.put(f'set(&{s.lv("E")})')
        elif r==12: x=s.new('l'); s.put(f'{x} := []{t}{{{s.rv(t)}, {s.rv(t)}}}'); s.put(f'_ = {x}'); s.sl[t].append(x)
        elif r==13 and s.sl[t]: x=pick(s.sl[t]); s.put(f'{x} = append({x}, {s.rv(t)})')
        elif r==14: x=s.new('m'); s.put(f'{x} := map[int]{t}{{1: {s.rv(t)}}}'); s.put(f'_ = {x}'); s.mp[t].append(x)
        elif r==15 and s.mp[t]: s.put(f'{pick(s.mp[t])}[1] = {s.rv(t)}')
        elif r==16: x=s.new('q'); s.put(f'{x} := &{s.lv(t)}'); s.put(f'_ = {x}'); s.pt[t].append(x)
        elif r==17 and len(s.sl[t])>1: a,b=R.sample(s.sl[t],2); s.put(f'copy({a}, {b})')
        elif depth<3 and r>17:
            saved=[{k:list(v) for k,v in d.items()} for d in (s.v,s.sl,s.mp,s.pt)]; na=set(s.noassign)
            if r==18: i=s.new('i'); s.put(f'for {i} := range 2 {{'); s.ind+=1; s.put(f'_ = {i}'); close='}'
            elif r==19: s.put('func() {'); s.ind+=1; close='}()'
            elif r==20: x=s.new('d'); s.put('func() {'); s.ind+=1; s.put(f'defer func({x} {t}) {{ {s.lv(t)} = {x} }}({s.rv(t)})'); close='}()'
            elif r==21: x=s.new('z'); s.put(f'for _, {x} := range []{t}{{{s.rv(t)}, {s.rv(t)}}} {{'); s.ind+=1; s.put(f'_ = {x}'); s.v[t].append(x); close='}'
            elif r==22: x=s.new('w'); s.put(f'if {x} := ({s.rv(t)}); true {{'); s.ind+=1; s.put(f'_ = {x}'); s.v[t].append(x); close='}'
            else: x=s.new('g'); arg=s.rv(t); s.put(f'func({x} {t}) {{'); s.ind+=1; s.put(f'_ = {x}'); s.v[t].append(x); close=f'}}({arg})'
            for _ in range(R.randrange(2,6)): s.stmt(depth+1)
            s.ind-=1; s.put(close); s.v,s.sl,s.mp,s.pt=saved; s.noassign=na
        else: s.put(f'trace({s.rv(t)})')
def func(i):
    s=F(); 
    for j,t in enumerate(T): s.v[t]+= [f'a{j}',f'b{j}']; s.pt[t].append(f'c{j}')
    for _ in range(R.randrange(14,30)): s.stmt(0)
    ps=', '.join(f'a{j}, b{j} {t}, c{j} *{t}' for j,t in enumerate(T)); res=pick(T)
    end='\t'+'trace('+', '.join(x for t in T for x in s.v[t]+[f'*{p}' for p in s.pt[t]])+')\n'+''.join(f'\ttrace({x})\n' for t in T for x in s.sl[t]+s.mp[t])
    args=', '.join(f'{INIT[t]%1}, {INIT[t]%2}, ptr({INIT[t]%3})' for t in T)
    return f'func f{i}[E any, P ~[2]int]({ps}, mk func(int) E, mp func(int) P, set func(*E)) {res} {{\n'+'\n'.join(s.o)+'\n'+end+f'\treturn {s.rv(res)}\n}}\nfunc r{i}[E any, P ~[2]int](mk func(int) E, mp func(int) P, set func(*E)) {{ trace(f{i}[E, P]({args}, mk, mp, set)) }}\n'
N=int(sys.argv[3]) if len(sys.argv)>3 else 12
head='''package main

import "fmt"

type gen[Q any] struct {
	V Q
	N int
}
type box[Q any] struct{ F Q }
type two[Q, S any] struct {
	A Q
	B S
	C [2]Q
}
type N [2]int
type S struct{ A [2]int }

func id[Q any](q Q) Q      { return q }
func ptr[Q any](q Q) *Q    { return &q }
func send[Q any](q Q) chan Q { c := make(chan Q, 1); c <- q; return c }

func trace(vs ...any) { fmt.Println(vs...) }

'''
body='\n'.join(func(i) for i in range(N))
main='''
func arr(i int) [2]int { return [2]int{i, i + 1} }
func nam(i int) N      { return N{i, i + 1} }
func str(i int) S      { return S{[2]int{i, i + 1}} }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "stopped")
		}
	}()
	fmt.Println(name)
	f()
}

func main() {
'''+''.join(f'''	try("f{i} arr", func() {{ r{i}(arr, arr, func(p *[2]int) {{ p[0] += 50 }}) }})
	try("f{i} nam", func() {{ r{i}(nam, nam, func(p *N) {{ p[1] += 50 }}) }})
	try("f{i} str", func() {{ r{i}(str, arr, func(p *S) {{ p.A[0] += 50 }}) }})
	try("f{i} int", func() {{ r{i}(func(i int) int {{ return i }}, nam, func(p *int) {{ *p += 50 }}) }})
''' for i in range(N))+'}\n'
d=f'{os.environ.get("OUT","out")}/{name}'; os.makedirs(d,exist_ok=True); open(d+'/main.go','w').write(head+body+main); open(d+'/go.mod','w').write(f'module {name}\n\ngo 1.23\n')
