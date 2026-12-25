# gengen.py SEED FUNCS NAME: random bodies of generic functions, each called with arrays and plain types as T
import random,sys,os,subprocess,re
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; random.seed(seed); R=random.choice
# type argument: (value 1, value 2, a mutation of *p, comparable)
A={
'int':('3','4','*p += 10',1),'string':('"s"','"t"','*p += "!"',1),'bool':('true','false','*p = !*p',1),'float64':('1.5','2.5','*p *= 2',1),
'[2]int':('[2]int{1, 2}','[2]int{3, 4}','p[0] += 10',1),'[3]string':('[3]string{"a"}','[3]string{"b", "c"}','p[1] += "!"',1),
'[2][2]int':('[2][2]int{{1}, {2}}','[2][2]int{{3}, {4, 5}}','p[1][0] += 10',1),'Arr':('Arr{1, 2}','Arr{5}','p[0]--',1),'[0]int':('[0]int{}','[0]int{}','_ = p',1),
'St':('St{1, [2]int{1, 2}}','St{2, [2]int{3, 4}}','p.a[1] += 10',1),'Pl':('Pl{1, "x"}','Pl{2, "y"}','p.n++',1),
'[]int':('[]int{1, 2}','[]int{3}','*p = append(*p, 9); (*p)[0]++',0),'map[string]int':('map[string]int{"a": 1}','map[string]int{"b": 2}','if *p != nil { (*p)["z"] = 9 }',0),
'any':('any(5)','any("w")','*p = 7.5',1),'Name':('Name("n")','Name("m")','*p += "?"',1),'[2]any':('[2]any{1, "x"}','[2]any{nil, 2.5}','p[0] = [1]int{3}',1),
'[2][]int':('[2][]int{{1}, {2}}','[2][]int{nil, {3}}','p[0] = append(p[0], 8)',0),
'complex128':('1i','2+3i','*p *= 2',1),'uint8':('200','7','*p += 100',1),'[2]Pl':('[2]Pl{{1, "x"}}','[2]Pl{{}, {2, "y"}}','p[0].s += "!"',1),'error':('error(nil)','errBase','*p = errBase',1),
}
arr=[k for k in A if k.startswith('[') and not k.startswith('[]') or k in('Arr','St')]
class B:
    def __init__(s,comp,helpers): s.t=['v','w']; s.p=[]; s.s=[]; s.m=[]; s.b=[]; s.a=[]; s.x=[]; s.f=[]; s.c=[]; s.n=0; s.comp=comp; s.h=helpers; s.L=[]
    def new(s,k): s.n+=1; return f'{k}{s.n}'
    def val(s):
        o=[R(s.t)]*4
        if s.p: o+=['*'+R(s.p)]*3
        if s.s: o+=[R(s.s)+'[0]']*2
        if s.m: o+=[R(s.m)+'["a"]',R(s.m)+'["none"]']
        if s.b: o+=[R(s.b)+'.V',R(s.b)+'.Get()',f'*{R(s.b)}.Ptr()']
        if s.a: o+=[R(s.a)+'[1]']
        if s.f: o+=[R(s.f)+'()']
        o+=['*new(T)','zero[T]()',f'same({R(s.t)})',f'*ptr({R(s.t)})',f'any({R(s.t)}).(T)',f'func() T {{ return {R(s.t)} }}()',f'[]T{{{R(s.t)}, {R(s.t)}}}[1]',f'[2]T{{{R(s.t)}}}[1]',f'Box[T]{{V: {R(s.t)}}}.V',f'first({R(s.t)}, {R(s.t)})',f'pick({R(["true","false"])}, {R(s.t)}, {R(s.t)})']
        for h in s.h: o+=[f'{h}({R(s.t)}, {R(s.t)}, mut)']
        return R(o)
    def loc(s): # an addressable T
        o=[R(s.t[1:] or s.t)]*2
        if s.p: o+=['*'+R(s.p)]*3
        if s.s: o+=[R(s.s)+'[0]',R(s.s)+'[1]']
        if s.b: o+=[R(s.b)+'.V']*2
        if s.a: o+=[R(s.a)+'[0]',R(s.a)+'[1]']
        return R(o)
    def addr(s): l=s.loc(); return l[1:] if l[0]=='*' else '&'+l
    def stmt(s):
        k=R('decl var ptr new slice map box arr any fn chan set set set mut mut mut append swap range rangep defer copy mapset boxset cl eq sw go varp comp arrcp slicecp inc field'.split())
        L=s.L
        if k=='decl': x=s.new('t'); L+=[f'{x} := {s.val()}']; s.t.append(x)
        elif k=='var': x=s.new('t'); L+=[f'var {x} T']; s.t.append(x)
        elif k=='ptr': x=s.new('p'); L+=[f'{x} := {s.addr()}']; s.p.append(x)
        elif k=='new': x=s.new('p'); L+=[f'{x} := new(T)',f'*{x} = {s.val()}']; s.p.append(x)
        elif k=='varp': x=s.new('p'); L+=[f'var {x} *T = ptr({s.val()})']; s.p.append(x)
        elif k=='slice': x=s.new('s'); L+=[R([f'{x} := []T{{{s.val()}, {s.val()}}}',f'{x} := make([]T, 2, 5)',f'{x} := append([]T(nil), {s.val()}, {s.val()})'])]; s.s.append(x)
        elif k=='map': x=s.new('m'); L+=[f'{x} := map[string]T{{"a": {s.val()}}}']; s.m.append(x)
        elif k=='box': x=s.new('b'); L+=[R([f'{x} := Box[T]{{V: {s.val()}}}',f'{x} := &Box[T]{{V: {s.val()}}}',f'{x} := mk({s.val()})'])]; s.b.append(x)
        elif k=='arr': x=s.new('a'); L+=[R([f'{x} := [2]T{{{s.val()}, {s.val()}}}',f'var {x} [2]T'])]; s.a.append(x)
        elif k=='any': x=s.new('x'); L+=[f'var {x} any = {s.val()}']; s.x.append(x)
        elif k=='fn': x=s.new('f'); l=s.loc(); L+=[f'{x} := func() T {{ return {l} }}']; s.f.append(x)
        elif k=='cl': L+=[f'func() {{ {s.loc()} = {s.val()} }}()']
        elif k=='chan': x=s.new('c'); L+=[f'{x} := make(chan T, 2)',f'{x} <- {s.val()}',f'{s.loc()} = <-{x}']
        elif k=='go': x=s.new('c'); L+=[f'{x} := make(chan T)',f'go func(q T) {{ mut(&q); {x} <- q }}({s.val()})',f'{s.loc()} = <-{x}']
        elif k=='set': L+=[f'{s.loc()} = {s.val()}']
        elif k=='mut': L+=[f'mut({s.addr()})']
        elif k=='append' and s.s: x=R(s.s); L+=[f'{x} = append({x}, {s.val()})']
        elif k=='swap':
            a,b=s.loc(),s.loc(); L+=[f'{a}, {b} = {b}, {a}']
        elif k=='range' and s.s+s.a: x=R(s.s+s.a); L+=[f'for i, q := range {x} {{ mut(&q); if i == 0 {{ {s.loc()} = q }} }}']
        elif k=='rangep' and s.s+s.a: x=R(s.s+s.a); L+=[f'for i := range {x} {{ mut(&{x}[i]) }}']
        elif k=='defer': L+=[f'defer func(q T) {{ mut(&q); show("deferred", q) }}({s.val()})']
        elif k=='copy' and s.b: x=s.new('t'); b=R(s.b); L+=[f'{x} := {b}.V',f'mut(&{b}.V)']; s.t.append(x)
        elif k=='arrcp' and s.a: x=s.new('a'); a=R(s.a); L+=[f'{x} := {a}',f'mut(&{x}[0])']; s.a.append(x)
        elif k=='slicecp' and s.s: x=s.new('s'); a=R(s.s); L+=[f'{x} := make([]T, len({a}))',f'copy({x}, {a})',f'mut(&{a}[0])']; s.s.append(x)
        elif k=='mapset' and s.m: L+=[f'{R(s.m)}["{R("ab")}"] = {s.val()}']
        elif k=='boxset' and s.b: L+=[f'{R(s.b)}.Set({s.val()})']
        elif k=='eq' and s.comp: L+=[f'show("eq", {s.val()} == {s.val()}, {R(s.t)} != {R(s.t)})']
        elif k=='comp' and s.comp: x=s.new('k'); a=s.val(); L+=[f'{x} := map[T]int{{{a}: 1}}',f'{x}[{s.val()}] += 2',f'_, ok{x} := {x}[{s.val()}]',f'show("key", len({x}), ok{x})']
        elif k=='sw': L+=[f'switch q := any({s.val()}).(type) {{ case [2]int: q[0] = 77; show("array", q); case T: mut(&q); show("own", q); default: show("other", q) }}'] if False else [f'if q, ok := any({s.val()}).(T); ok {{ mut(&q); show("own", q) }}']
        elif k=='field' and s.b: L+=[f'nest := Box[Box[T]]{{V: Box[T]{{V: {s.val()}}}}}',f'mut(&nest.V.V)',f'cp := nest',f'mut(&cp.V.V)',f'show("nest", nest.V.V, cp.V.V)'] if not any('nest :=' in l for l in L) else []
        elif k=='inc': L+=[f'for range 2 {{ mut({s.addr()}) }}']
src=r'''package main

import (
	"errors"
	"fmt"
)

type (
	Arr  [2]int
	Name string
	Pl   struct {
		n int
		s string
	}
	St struct {
		n int
		a [2]int
	}
)

type Box[T any] struct {
	V T
	N int
}

func (b Box[T]) Get() T   { return b.V }
func (b *Box[T]) Set(v T) { b.V = v; b.N++ }
func (b *Box[T]) Ptr() *T { return &b.V }
func mk[T any](v T) Box[T] { return Box[T]{V: v} }

func ptr[T any](v T) *T   { p := new(T); *p = v; return p }
func zero[T any]() (z T)  { return }
func same[T any](v T) T   { return v }
func first[T any](vs ...T) T { return vs[0] }
func pick[T any](b bool, x, y T) T {
	if b {
		return x
	}
	return y
}

var errBase = errors.New("base")

func run(what string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(what, "panic")
		}
	}()
	show(what, f())
}

func show(what string, vs ...any) {
	fmt.Print(what)
	for _, v := range vs {
		fmt.Printf(" %T=%v;", v, v)
	}
	fmt.Println()
}

'''
F=[]; calls=[]; hs={0:[],1:[]}
for i in range(N):
    comp=random.random()<.4; b=B(comp,R([[],hs[0][-2:]]) if True else [])
    for _ in range(random.randint(5,12)): b.stmt()
    end=[f'show("{i} t", {", ".join(b.t)})']
    if b.p: end+=[f'show("{i} p", {", ".join("*"+p for p in b.p)})']
    for s in b.s: end+=[f'show("{i} {s}", len({s}), {s}[0], {s}[1])']
    for m in b.m: end+=[f'show("{i} {m}", len({m}), {m}["a"], {m}["b"])']
    for x in b.b: end+=[f'show("{i} {x}", {x}.V, {x}.N)']
    for a in b.a: end+=[f'show("{i} {a}", {a}[0], {a}[1])']
    if b.x: end+=[f'show("{i} x", {", ".join(b.x)})']
    for f in b.f: end+=[f'show("{i} {f}", {f}())']
    F.append(f'func g{i}[T {"comparable" if comp else "any"}](v, w T, mut func(*T)) T {{\n\t'+'\n\t'.join(b.L+end)+f'\n\treturn {R(b.t)}\n}}')
    if not comp: hs[0].append(f'g{i}')
    ks=[k for k in A if A[k][3] or not comp]; pickd=random.sample([k for k in ks if k in arr],2)+random.sample([k for k in ks if k not in arr],2); random.shuffle(pickd)
    calls+=[f'\trun("{i} {k}", func() any {{ return g{i}[{k}]({A[k][0]}, {A[k][1]}, func(p *{k}) {{ {A[k][2]} }}) }})' for k in pickd]
d=f'./{name}'; os.makedirs(d,exist_ok=True); open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
mains=[calls[i:i+40] for i in range(0,len(calls),40)]
open(d+'/main.go','w').write(src+'\n\n'.join(F)+'\n\n'+'\n\n'.join(f'func part{j}() {{\n'+'\n'.join(m)+'\n}' for j,m in enumerate(mains))+'\n\nfunc main() {\n'+'\n'.join(f'\tpart{j}()' for j in range(len(mains)))+'\n}\n')
