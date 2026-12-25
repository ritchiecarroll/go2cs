# slicegen.py SEED FUNCS NAME: random operations on slices and arrays that share storage; the type of a slice and of its element vary
import random,sys,os
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; random.seed(seed); R=random.choice; P=lambda p: random.random()<p
# element: (type, literal maker, mutation of an addressable X)
E={'int':(lambda:str(random.randint(1,99)),'X += 100'),'byte':(lambda:str(random.randint(1,99)),'X ^= 7'),'string':(lambda:f'"s{random.randint(1,99)}"','X += "!"'),'P':(lambda:f'P{{{random.randint(1,9)}, {random.randint(1,9)}}}','X.b += 100'),
'[2]int':(lambda:f'[2]int{{{random.randint(1,9)}, {random.randint(1,9)}}}','X[1] += 100'),'any':(lambda:R(['1','"x"','2.5','P{1, 2}']),'X = "m"'),'[]int':(lambda:f'[]int{{{random.randint(1,9)}}}','X = append(X, 7)'),'*P':(lambda:f'&P{{{random.randint(1,9)}, 0}}','X.a++'),'E2':(lambda:str(random.randint(1,99)),'X -= 1000')}
S={'int':['[]int','L','L2','G[int]'],'byte':['[]byte','B','json.RawMessage','G[byte]'],'string':['[]string','SS','G[string]'],'P':['[]P','PS','G[P]'],'[2]int':['[][2]int','AS'],'any':['[]any','Any','G[any]'],'[]int':['[][]int','LL','G[[]int]'],'*P':['[]*P','PP'],'E2':['[]E2','ES']}
def fn(i):
    e=R(list(E)); lit,mut=E[e]; ts=S[e]; L=[]; sl={}; ar={}; n=[0]; T0=R(ts)
    def nm(p): n[0]+=1; return f'{p}{n[0]}'
    def new(t,x,dst=None): v=nm('s'); L.append(f'{v} := {x}'); sl[v]=t; return v
    def lits(k): return ', '.join(lit() for _ in range(k))
    def mutate(x): return mut.replace('X',x)
    v=nm('s'); t=R(ts); L.append(f'{v} := {t}{{{lits(5)}}}'); sl[v]=t
    a=nm('a'); L.append(f'{a} := [4]{e}{{{lits(4)}}}'); ar[a]=1
    def idx(x): return f'{x}[{random.randint(0,1)}]'
    for _ in range(random.randint(8,18)):
        x=R(list(sl)); t=sl[x]; y=R(list(sl)); k=random.randint(0,21)
        g=f'if len({x}) > 2 {{'
        lo,hi=sorted((random.randint(0,2),random.randint(0,3))); mx=hi+random.randint(0,1)
        if k in(0,1): v=nm('s'); L+= [f'{v} := {x}[min({lo}, len({x})):]' if P(.5) else f'{v} := {x}[:min({hi}, len({x}))]']; sl[v]=t
        elif k in(2,3): v=nm('s'); L+=[f'{v} := {x}[min({lo}, cap({x})):min({hi}, cap({x})):min({mx}, cap({x}))]']; sl[v]=t
        elif k==4: v=nm('s'); q=R(ts); L+=[f'{v} := {q}({x})']; sl[v]=q
        elif k==5: v=nm('s'); q=R(ts); L+=[f'{v} := {q}({x}[min({lo}, len({x})):len({x}):cap({x})])']; sl[v]=q
        elif k==6: L+=[f'{x} = append({x}, {lits(random.randint(1,2))})']
        elif k==7: L+=[f'{x} = append({x}[:min(1, len({x}))], {lit()})']
        elif k==8: v=nm('s'); L+=[f'{v} := append({x}, {y}...)']; sl[v]=t
        elif k==9: L+=[f'log("copy", copy({x}, {y}))']
        elif k==10: L+=[f'log("copy", copy({x}[min(1, len({x})):], {x}))']
        elif k==11: v=nm('s'); a=R(list(ar)); L+=[f'{v} := {a}[{lo}:{R(["",str(hi)])}]' if P(.6) else f'{v} := {a}[{lo}:{hi}:{mx}]']; sl[v]=f'[]{e}'
        elif k==12: v=nm('s'); a=R(list(ar)); q=R(ts); L+=[f'{v} := {q}({a}[{lo}:{hi}:{mx}])']; sl[v]=q
        elif k==13: v=nm('a'); a=R(list(ar)); L+=[f'{v} := {a}']; ar[v]=1
        elif k==14: a=R(list(ar)); L+=[mutate(f'{a}[{random.randint(0,3)}]')]
        elif k==15: L+=[f'if len({x}) >= 4 {{ p := (*[4]{e})({x}); {mutate("p[2]")}; c := *p; {mutate("c[1]")}; log("arr", show(c[:])) }}']
        elif k==16: L+=[f'for i := range {x} {{ {mutate(f"{x}[i]")} }}']
        elif k==17: L+=[f'for i, q := range {x} {{ {mutate("q")}; if i == 1 {{ {x}[0] = q }} }}']
        elif k==18: L+=[f'func(z {t}) {{ if len(z) > 0 {{ {mutate("z[0]")} }}; z = append(z, {lit()}); log("in", show(z)) }}({x})']
        elif k==19: L+=[R([f'if len({x}) > 1 {{ {x}[0], {x}[1] = {x}[1], {x}[0] }}',f'if len({x}) > 0 {{ q := &{x}[len({x})-1]; {mutate("(*q)" if e not in("[2]int",) else "q")} }}',f'clear({x}[:min(1, len({x}))])',f'slices.Reverse({x})',f'{x} = slices.Insert({x}, min(1, len({x})), {x}[:min(1, len({x}))]...)',f'{x} = slices.Delete({x}, 0, min(1, len({x})))'])]
        elif k==20: v=nm('m'); L+=[f'{v} := map[string]{t}{{"k": {x}}}',f'if len({v}["k"]) > 0 {{ {mutate(v+chr(91)+chr(34)+"k"+chr(34)+chr(93)+"[0]")} }}',f'{v}["k"] = append({v}["k"][:0:0], {v}["k"]...)',f'if len({v}["k"]) > 0 {{ {mutate(v+chr(91)+chr(34)+"k"+chr(34)+chr(93)+"[0]")} }}',f'log("map", show({v}["k"]))']
        elif k==21: v=nm('h'); L+=[f'{v} := struct{{ S {t}; A [4]{e} }}{{{x}[:len({x}):len({x})], {R(list(ar))}}}',f'{v}.S = append({v}.S, {lit()})',f'{mutate(v+".A[0]")}',f'log("st", show({v}.S), show({v}.A[:]))']
        if P(.45): z=R(list(sl)); L+=[f'if len({z}) > 0 {{ {mutate(z+"[len("+z+")/2]")} }}']
    L+=[f'log("{v}", len({v}), cap({v}) >= len({v}), show({v}))' for v in sl]+[f'log("{v}", show({v}[:]))' for v in ar]
    # capacity of a slice cut with three indexes is Go's exactly
    return f'func f{i}() {{\n\t'+'\n\t'.join(L)+'\n}'
src=r'''package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type (
	E2  int
	P   struct{ a, b int }
	L   []int
	L2  L
	B   []byte
	SS  []string
	PS  []P
	AS  [][2]int
	Any []any
	LL  [][]int
	PP  []*P
	ES  []E2
)
type G[T any] []T

var _ json.RawMessage

func show[S ~[]T, T any](s S) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%T[", s)
	for i, v := range s {
		if i > 0 {
			b.WriteString(" ")
		}
		if p, ok := any(v).(*P); ok {
			if p == nil {
				b.WriteString("nil")
			} else {
				fmt.Fprint(&b, "&", *p)
			}
			continue
		}
		fmt.Fprint(&b, v)
	}
	return b.String() + "]"
}
func log(vs ...any) { fmt.Print(append(vs, "; ")...) }
func run(i int, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Print("panic ", e)
		}
		fmt.Println()
	}()
	fmt.Print(i, ": ")
	f()
}

'''
d=f'./{name}'; os.makedirs(d,exist_ok=True); open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
open(d+'/main.go','w').write(src+'\n\n'.join(fn(i) for i in range(N))+'\n\nfunc main() {\n'+'\n'.join(f'\trun({i}, f{i})' for i in range(N))+'\n}\n')
