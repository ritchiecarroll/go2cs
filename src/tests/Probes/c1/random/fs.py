# fs.py SEED UNITS OUTDIR MODNAME [only] : func types with arrays and one-way channels, and containers of them, in every place reflect meets one.
import random,sys,os
seed,units,out,mod=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3],sys.argv[4]
only=set(map(int,sys.argv[5].split(','))) if len(sys.argv)>5 else None
main=[];lib=[];calls=[]
def F(r,d,n,L):
    ps=[S(r,d-1,n,L) for _ in range(r.randint(0,3))]; rs=[S(r,d-1,n,L) for _ in range(r.choice([0,1,1,2]))]
    if r.random()<.15: ps.append('...'+r.choice(['int','string','error','any']))
    return ps,rs
def txt(f): 
    ps,rs=f; return 'func('+', '.join(ps)+')'+(' '+rs[0] if len(rs)==1 else ' ('+', '.join(rs)+')' if rs else '')
def cont(r,x): return r.choice(['[]%s','map[string]%s','*%s','chan %s','**%s','[][]%s','map[int][]%s','[]*%s','chan []%s'])%(x if not x.startswith('func') or True else x)
def paren(x): return x
def S(r,d,n,L):
    x=r.random()
    if x<.25: return r.choice(['int','string','error','bool','[]int','map[string]int','any','*int'])
    if x<.5: return r.choice(['[%d]int','*[%d]int','[%d]string','[%d][2]byte','*[%d][3]int'])%r.randint(1,4)
    if x<.68: return r.choice(['<-chan int','chan<- int','chan int','<-chan string','chan<- error'])
    if x<.74: return 'struct{ X %s }'%(txt(F(r,d,n,L)) if d>0 else '[2]int')
    if x<.79 and d>0: return 'interface{ M(%s) }'%txt(F(r,d,n,L))
    if x<.86: return 'lib.T%d_0'%n if not L else 'T%d_0'%n
    if d<=0: return 'int'
    f=txt(F(r,d,n,L)); return f if r.random()<.5 else cont(r,f)
def named(ps,rs): return '('+', '.join('p%d %s'%(i,p) for i,p in enumerate(ps))+')'+(' ('+', '.join('r%d %s'%(i,x) for i,x in enumerate(rs))+')' if rs else '')
def unit(n):
    r=random.Random(f'{seed}.{n}.fs'); T=f'T{n}_'
    f0=F(r,1,n,True); lib.append(f'type {T}0 {txt(f0)}\n')
    libf=F(r,2,n,True); lib.append(f'type {T}1 struct{{ N int }}\nfunc ({T}1) Mv{named(*libf)} {{ return }}\nfunc (*{T}1) Mp{named(*libf)} {{ return }}\nfunc {T}2{named(*libf)} {{ return }}\n')
    if not libf[1]: lib[-1]=lib[-1].replace('{ return }','{}')
    q=lambda f:([p.replace(f'{T}0',f'lib.{T}0') for p in f[0]],[p.replace(f'{T}0',f'lib.{T}0') for p in f[1]])
    lf=q(libf); m=[]; b=[]
    fs=[F(r,2,n,False) for _ in range(2)]+[lf]
    bod=lambda f:'{ return }' if f[1] else '{}'
    m.append(f'type {T}10 struct{{ lib.{T}1 }}\ntype {T}11 struct{{ *lib.{T}1 }}')
    b.append(f'e, ep := {T}10{{}}, {T}11{{&lib.{T}1{{}}}}')
    for k,f in enumerate(fs):
        t=txt(f); c1,c2=cont(r,t),cont(r,t); u=f'{T}{20+k}'
        m.append(f'type {u}a = {t}'); m.append(f'func {u}f{named(*f)} {bod(f)}')
        m.append(f'type {u}s struct{{ F, G {u}a; K {c1}; D {c2}; H struct{{ X {u}a }} }}')
        m.append(f'func (x {u}s) V{named(*f)} {bod(f)}\nfunc (x *{u}s) P{named(*f)} {bod(f)}')
        m.append(f'type {u}i interface{{ V({", ".join(f[0])}) ({", ".join(f[1])}) }}')
        m.append(f'func {u}c(a {u}a, c {c1}, d {c2}) (x {u}a, y {c1}, z {c2}) {{ return }}\nfunc ({u}s) C(a {u}a, c {c1}) (x {u}a, y {c1}) {{ return }}')
        m.append(f'func {u}g[X any](x X, a {u}a, c {c1}) ({u}a, X) {{ return a, x }}')
        b.append(f'{{ var s {u}s; var i {u}i = s; var z {u}a; b := reflect.TypeOf({u}f); line({n}, b)')
        pl=[f'reflect.TypeOf({u}a(func{named(*f)} {bod(f)}))',f'reflect.TypeOf(s.V)','reflect.TypeOf(s.P)','reflect.TypeOf(i.V)','reflect.TypeOf(z)',f'reflect.TypeFor[{u}a]()',f'reflect.TypeOf((*{u}a)(nil)).Elem()','reflect.TypeOf(&z).Elem()',
          'reflect.ValueOf(s).MethodByName("V").Type()','reflect.ValueOf(&s).MethodByName("P").Type()','reflect.TypeOf(s).Field(0).Type','reflect.TypeOf(&s).Elem().Field(1).Type','reflect.TypeOf(s).Field(4).Type.Field(0).Type',
          f'reflect.TypeOf({u}c).In(0)',f'reflect.TypeOf({u}c).Out(0)','reflect.TypeOf(s.C).In(0)','reflect.TypeOf(s).Method(0).Type.In(1)',f'reflect.ValueOf({u}c).Call([]reflect.Value{{reflect.Zero(b), reflect.Zero(reflect.TypeOf(s).Field(2).Type), reflect.Zero(reflect.TypeOf(s).Field(3).Type)}})[0].Type()',
          f'reflect.TypeOf({u}g[int]).In(1)','reflect.New(b).Elem().Type()','reflect.Zero(b).Type()','reflect.TypeOf(reflect.New(b).Interface()).Elem()','reflect.SliceOf(b).Elem()','reflect.MakeSlice(reflect.SliceOf(b), 1, 1).Index(0).Type()',
          'reflect.StructOf([]reflect.StructField{{Name: "F", Type: b}}).Field(0).Type','reflect.MapOf(reflect.TypeOf(0), b).Elem()']
        if k==2: pl+=[f'reflect.TypeOf(e.Mv)','reflect.TypeOf(e.Mp)','reflect.TypeOf(ep.Mv)','reflect.TypeOf(ep.Mp)',f'reflect.TypeOf(lib.{T}2)','reflect.ValueOf(&e).MethodByName("Mp").Type()','reflect.ValueOf(ep).MethodByName("Mv").Type()']
        b.append(f'places({n}, b, '+', '.join(pl)+')')
        b.append(f'places({n}, reflect.TypeOf({u}c).In(1), reflect.TypeOf(s).Field(2).Type, reflect.TypeOf(s.C).In(1), reflect.TypeOf(s.C).Out(1), reflect.TypeOf({u}c).Out(1), reflect.TypeOf(s.C), reflect.TypeOf({u}g[int]).In(2), reflect.TypeOf(s.C).In(1), reflect.TypeFor[{c1}](), reflect.TypeOf((*{c1})(nil)).Elem(), reflect.ValueOf(s).Field(2).Type())')
        b.append(f'line({n}, reflect.TypeOf({u}c), reflect.TypeOf(s).Method(0).Type, reflect.TypeFor[{u}i]().Method(0).Type, reflect.TypeOf({u}s.V), reflect.TypeOf((*{u}s).P), reflect.TypeOf({u}i.V), reflect.TypeOf(s).Field(4).Type)')
        b.append(f'_, a0 := any(s.V).({T}20a); _, a1 := any(s.V).({T}21a); _, a2 := any(z).({T}20a); _, a3 := any({u}f).({T}22a); fmt.Println("u{n}: assert", a0, a1, a2, a3)')
        b.append(f'reflect.ValueOf(&s).Elem().Field(0).Set(reflect.ValueOf({u}f)); fmt.Println("u{n}: set", s.F != nil, reflect.TypeOf(s.F) == b, reflect.TypeOf(any(s.F)) == reflect.TypeOf({T}20f)) }}')
    main.append('\n'.join(m)); calls.append(f'func unit{n}() {{\n'+'\n'.join(b)+'\n}\n')
U=[u for u in range(units) if only is None or u in only]
for u in U: unit(u)
os.makedirs(out+'/lib',exist_ok=True)
open(out+'/go.mod','w').write(f'module {mod}\n\ngo 1.26\n')
open(out+'/lib/lib.go','w').write('package lib\n\n'+'\n'.join(lib))
open(out+'/main.go','w').write(f'''package main

import (
	"fmt"
	"reflect"
	"{mod}/lib"
)

func line(n int, ts ...reflect.Type) {{
	for i, t := range ts {{
		fmt.Printf("u%d: t%d %v\\n", n, i, t)
	}}
}}

func places(n int, b reflect.Type, ts ...reflect.Type) {{
	for i, t := range ts {{
		fmt.Printf("u%d: place %d %v\\n", n, i, t == b)
	}}
}}

func try(n int, f func()) {{
	defer func() {{
		if e := recover(); e != nil {{
			fmt.Printf("u%d: panic %v\\n", n, e)
		}}
	}}()
	f()
}}

'''+'\n'.join(main)+'\n'+'\n'.join(calls)+'\nfunc main() {\n'+'\n'.join(f'try({u}, unit{u})' for u in U)+'\n}\n')
