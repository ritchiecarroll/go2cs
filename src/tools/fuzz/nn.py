# nn.py SEED UNITS OUTDIR MODNAME [only] : defined types over defined types, as elements, keys and fields, under fmt, reflect and json.
import random,sys,os
seed,units,out,mod=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3],sys.argv[4]
only=set(map(int,sys.argv[5].split(','))) if len(sys.argv)>5 else None
main=[];lib=[];calls=[]
class T:
    def __init__(s,name,kind,**k): s.name=name; s.kind=kind; s.lib=False; s.base=None; s.over=None; s.m=False; s.__dict__.update(k)
PR=[('int',lambda r:str(r.randint(-5,99))),('string',lambda r:r.choice(['"a"','"b"','""','"x y"'])),('bool',lambda r:r.choice(['true','false'])),('float64',lambda r:r.choice(['1.5','0','-2'])),('uint8',lambda r:str(r.randint(0,200))),('int8',lambda r:str(r.randint(-9,9))),('rune',lambda r:"'q'"),('complex128',lambda r:'2i')]
class U:
    def __init__(u,n): u.n=n; u.r=random.Random(f'{seed}.{n}.nn'); u.c=0; u.T=[]; u.b=[]
    def nm(u): u.c+=1; return f'T{u.n}_{u.c}'
    def pr(u):
        p=u.r.choice(PR); return T(p[0],'prim',lit=p[1])
    def q(u,t,inlib): return ('lib.' if t.lib and not inlib else '')+t.name if t.name[:1]=='T' else t.txt(inlib) if hasattr(t,'txt') else t.name
    def pick(u,lib,key=False,d=2):
        r=u.r; c=[t for t in u.T if (t.lib or not lib) and (not key or u.cmp(t))]
        if c and r.random()<.75: return r.choice(c)
        if d>0 and r.random()<.35: return u.comp(lib,key,d-1)
        return u.pr()
    def comp(u,lib,key,d):
        r=u.r; k=r.choice(['array','struct','ptr'] if key else ['array']*4+['slice']*4+['map']*3+['struct']*2+['chan','ptr','func']); t=T('',k)
        if k=='array': t.n=r.choice([0,1,2,2,3]); t.e=u.pick(lib,key,d); t.txt=lambda L:f'[{t.n}]{u.q(t.e,L)}'
        elif k=='slice': t.e=u.pick(lib,False,d); t.txt=lambda L:f'[]{u.q(t.e,L)}'
        elif k=='ptr': t.e=u.pick(lib,False,d); t.txt=lambda L:f'*{u.q(t.e,L)}'
        elif k=='chan': t.e=u.pick(lib,False,d); t.txt=lambda L:f'chan {u.q(t.e,L)}'
        elif k=='map': t.k=u.pick(lib,True,d); t.e=u.pick(lib,False,d); t.txt=lambda L:f'map[{u.q(t.k,L)}]{u.q(t.e,L)}'
        elif k=='func': t.a=u.pr(); t.e=u.pr(); t.txt=lambda L:f'func({u.q(t.a,L)}) {u.q(t.e,L)}'
        else:
            t.f=[(x,u.pick(lib,key,d)) for x in 'FG'[:r.randint(1,2)]]; t.txt=lambda L:'struct{ '+'; '.join(f'{x} {u.q(y,L)}' for x,y in t.f)+' }'
        return t
    def und(u,t):
        while t.over is not None: t=t.over
        return t
    def cmp(u,t):
        t=u.und(t); k=t.kind
        if k=='array': return u.cmp(t.e)
        if k=='struct': return all(u.cmp(y) for _,y in t.f)
        return k not in('slice','map','func')
    def pure(u,t,s=0):  # prints without an address
        t=u.und(t); k=t.kind
        if k in('chan','func','ptr'): return False
        if k in('array','slice'): return u.pure(t.e)
        if k=='map': return u.pure(t.k) and u.pure(t.e)
        if k=='struct': return all(u.pure(y) for _,y in t.f)
        return True
    def js(u,t,key=False):
        t=u.und(t); k=t.kind
        if k=='prim': return t.name!='complex128' and (not key or t.name in('string','int','int8','uint8','rune'))
        if key or k in('chan','func','ptr'): return False
        if k=='map': return u.js(t.k,True) and u.js(t.e)
        if k=='struct': return all(u.js(y) for _,y in t.f)
        return u.js(t.e)
    def nan(u,t): return False
    def lit(u,t,full=True,d=3):
        r=u.r; b=u.und(t); k=b.kind; n=u.q(t,False)
        if k=='prim': return f'{n}({b.lit(r) if full else dict(string=chr(34)*2,bool="false").get(b.name,"0")})'
        if k in('chan','func','ptr'):
            if full and k=='chan' and d>0 and r.random()<.5: return f'make({n}, 1)'
            return f'({n})(nil)'
        if not full or d<=0: return f'{n}{{}}'
        if k=='array': return n+'{'+', '.join(u.lit(b.e,True,d-1) for _ in range(r.randint(0,b.n)))+'}'
        if k=='slice': return n+'{'+', '.join(u.lit(b.e,r.random()<.8,d-1) for _ in range(r.randint(0,2)))+'}'
        if k=='map': return n+'{'+(u.lit(b.k,True,d-1)+': '+u.lit(b.e,r.random()<.8,d-1) if r.random()<.8 else '')+'}'
        return n+'{'+', '.join(f'{x}: {u.lit(y,True,d-1)}' for x,y in b.f if r.random()<.8)+'}'
    def declare(u):
        r=u.r; lib=r.random()<.3; b=u.comp(lib,False,1) if r.random()<.85 else u.pr(); prev=b
        for i in range(r.choice([1,2,2,3,3])):
            L=lib if i==0 else (prev.lib and r.random()<.5)
            t=T(u.nm(),'named',lib=L); t.over=prev; D=globals()['lib'] if L else main
            D.append(f'type {t.name} {u.q(prev,L)}\n')
            if r.random()<.2 and u.und(t).kind!='ptr': D.append(f'func (x {t.name}) String() string {{ return "S{t.name}" }}\n'); t.m=True
            u.T.append(t); prev=t
    def use(u,t):
        n,r=u.n,u.r; N=u.q(t,False); b=u.und(t); B=u.b; p=u.pure(t); o=B.append
        o(f'try({n}, "{t.name}", func() {{'); o(f'\tvar z {N}; e, x := {u.lit(t,False)}, {u.lit(t)}; _, _, _ = z, e, x')
        o(f'\tline({n}, "type", fmt.Sprintf("%T %T %T", z, e, x), reflect.TypeOf(e) == reflect.TypeOf(x), reflect.TypeOf(z) == reflect.TypeFor[{N}](), reflect.TypeFor[{N}]().Kind())')
        if p:
            for v in('z','e','x'): o(f'\tline({n}, "{v}", fmt.Sprintf("%v %+v %#v", {v}, {v}, {v}))')
            o(f'\tline({n}, "print", fmt.Sprint(x, []any{{x, &x != nil}}, map[string]any{{"k": x}}), fmt.Sprintf("%#v", []{N}{{x, z}}), fmt.Sprintf("%v", map[int]{N}{{1: x}}), fmt.Sprintf("%#v", [2]{N}{{x}}), fmt.Sprintf("%+v", struct{{ Q {N} }}{{x}}))')
        for w in(f'[]{N}',f'map[string]{N}',f'[1]{N}',f'*{N}'): 
            if r.random()<.5: o(f'\tline({n}, "in", reflect.TypeOf((*{w})(nil)).Elem().Elem() == reflect.TypeOf(x), reflect.TypeOf((*{w})(nil)).Elem().Elem())')
        o(f'\t{{ v := reflect.New(reflect.TypeOf(x)).Elem(); v.Set(reflect.ValueOf(x)); line({n}, "new", v.Type(), v.Kind(), v.Type().Name(), v.Type().Size() == reflect.TypeOf(&x).Elem().Size(), v.Type().Comparable(), v.IsZero(), reflect.Zero(v.Type()).IsZero()'+(', fmt.Sprintf("%#v %v", v.Interface(), reflect.Zero(v.Type()))' if p else '')+') }')
        k=b.kind
        if k in('array','slice','map','chan','ptr'): o(f'\tline({n}, "elem", reflect.TypeOf(x).Elem(), reflect.TypeOf(x).Elem().Kind())')
        if k=='array': o(f'\tline({n}, "len", reflect.TypeOf(x).Len(), reflect.TypeFor[{N}]().Len(), len(x), reflect.ValueOf(x).Len())'); 
        if k=='map': o(f'\tline({n}, "key", reflect.TypeOf(x).Key(), reflect.TypeOf(x).Key().Kind(), len(x))')
        if k=='struct': o(f'\tfor i := range reflect.TypeOf(x).NumField() {{ f := reflect.TypeOf(x).Field(i); line({n}, "field", f.Name, f.Type, f.Offset, reflect.ValueOf(x).Field(i).Type() == f.Type) }}')
        if k=='slice': o(f'\t{{ s := append(x, e...); s = append(s, {u.lit(b.e)}); c := make({N}, 2); n := copy(c, s); line({n}, "append", len(s), n, reflect.TypeOf(s) == reflect.TypeOf(c)'+(', fmt.Sprintf("%#v %v", s, c)' if p else '')+f'); m := reflect.MakeSlice(reflect.TypeOf(x), 1, 2); line({n}, "make", m.Type(), m.Index(0).Type()'+(', fmt.Sprintf("%#v", m.Interface())' if p else '')+') }')
        if k=='array' and b.n>0 and p: o(f'\t{{ y := x; y[0] = {u.lit(b.e)}; line({n}, "copy", fmt.Sprintf("%#v %#v", x, y)); q := &y; r := *q; for i := range r {{ r[i] = z[i] }}; line({n}, "deref", fmt.Sprintf("%v %v %v", y, r, len(r[:]))) }}')
        if k=='chan': o(f'\t{{ c := make({N}, 1); c <- {u.lit(b.e)}; w := <-c; close(c); w2, ok := <-c; line({n}, "chan", fmt.Sprintf("%T %T", w, w2), ok, cap(c)) }}')
        # chain
        c=t
        while c.over is not None and c.over.name[:1]=='T':
            c=c.over; C=u.q(c,False); o(f'\t{{ y := {C}(x); w := {N}(y); _, a := any(x).({C}); _, b := any(y).({C}); _, d := any(w).({N}); line({n}, "conv", a, b, d, reflect.TypeOf(y), reflect.TypeOf(x).ConvertibleTo(reflect.TypeOf(y)), reflect.TypeOf(x).AssignableTo(reflect.TypeOf(y)), reflect.ValueOf(x).Convert(reflect.TypeOf(y)).Type()'+(', fmt.Sprintf("%#v %v %v", y, y, w)' if p else '')+') }')
        if u.cmp(t):
            o(f'\t{{ y := x; m := map[{N}]int{{x: 1}}; m[y]++; m[z] += 5; var i, j any = x, y; line({n}, "cmp", x == y, x == z, len(m), m[x], i == j, fmt.Sprintf("%T", m), reflect.TypeOf(m).Key() == reflect.TypeOf(x)'+(', fmt.Sprintf("%v", m)' if p and u.und(t).kind=='prim' else '')+') }')
        if u.js(t): o(f'\t{{ s, err := json.Marshal(x); var y {N}; err2 := json.Unmarshal(s, &y); s2, _ := json.Marshal(map[string]{N}{{"a": x, "b": z}}); var m map[string]{N}; err3 := json.Unmarshal(s2, &m); line({n}, "json", string(s), err, err2, err3, reflect.DeepEqual(x, y), string(s2), len(m)'+(', fmt.Sprintf("%#v %v", y, m)' if p else '')+') }')
        if p and r.random()<.5: o(f'\tline({n}, "deep", reflect.DeepEqual(x, x), reflect.DeepEqual(x, z), reflect.DeepEqual(any(e), any(z)))')
        if r.random()<.4: o(f'\tline({n}, "gen", show(x), show([]{N}{{x}}), keep(x) == nil)')
        o('})')
def unit(n):
    u=U(n)
    for _ in range(u.r.randint(2,4)): u.declare()
    for t in u.T: u.use(t)
    calls.append(f'func unit{n}() {{\n'+'\n'.join(u.b)+'\n}\n')
UU=[x for x in range(units) if only is None or x in only]
for x in UU: unit(x)
os.makedirs(out+'/lib',exist_ok=True)
open(out+'/go.mod','w').write(f'module {mod}\n\ngo 1.26\n')
open(out+'/lib/lib.go','w').write('package lib\n\nfunc Use() {}\n\n'+'\n'.join(lib))
open(out+'/main.go','w').write(f'''package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"{mod}/lib"
)

func line(n int, name string, a ...any) {{ fmt.Printf("u%d: %s", n, name); for _, x := range a {{ fmt.Printf(" | %v", x) }}; fmt.Println() }}

func show[X any](x X) string {{ return fmt.Sprintf("%T", x) }}

func keep[X any](x X) any {{ return x }}

func try(n int, name string, f func()) {{
	defer func() {{
		if e := recover(); e != nil {{
			fmt.Printf("u%d: panic %s %v\\n", n, name, e)
		}}
	}}()
	f()
}}

'''+'\n'.join(main)+'\n'+'\n'.join(calls)+'\nfunc main() {\n\tlib.Use(); _, _ = json.Marshal, reflect.TypeOf\n'+'\n'.join(f'\tunit{x}()' for x in UU)+'\n}\n')
