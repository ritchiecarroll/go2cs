import random,sys,os
r=random.Random(int(sys.argv[1])); n=int(sys.argv[2]); name=sys.argv[3]
HEAD='''package main

import "fmt"

type S[E any] struct {
	a [3]E
	n int
}

type A[E any] [3]E

type W[E any] struct {
	s S[E]
	m [2]S[E]
}

type N struct {
	a [3]int
	n int
}

type Arr interface{ ~[3]int }

func (s S[E]) with(i int, v E) S[E] { s.a[i] = v; return s }
func (s *S[E]) set(i int, v E)      { s.a[i] = v }
func (s S[E]) self() S[E]           { return s }
func (a A[E]) with(i int, v E) A[E] { a[i] = v; return a }
func (a *A[E]) set(i int, v E)      { a[i] = v }
func (a A[E]) self() A[E]           { return a }

func id[T any](v T) T                  { return v }
func mut[T any](v T, f func(*T)) T     { f(&v); return v }
func two[T any](a, b T) (T, T)         { return b, a }
func pick[T any](c bool, a, b T) T     { if c { return a }; return b }
func out[T any](k int, vs ...T)        { fmt.Println(k, vs) }
'''
# value kinds: (type text in a generic body over E, make expr with ints, element write, instantiation notes)
K={'S':('S[E]',lambda a,b:f'S[E]{{a: [3]E{{e({a}), e({b})}}, n: {a}}}',lambda x,i,v:f'{x}.a[{i}] = e({v})'),
   'A':('A[E]',lambda a,b:f'A[E]{{e({a}), e({b})}}',lambda x,i,v:f'{x}[{i}] = e({v})'),
   'R':('[3]E',lambda a,b:f'[3]E{{e({a}), 2: e({b})}}',lambda x,i,v:f'{x}[{i}] = e({v})'),
   'Z':('[2]S[E]',lambda a,b:f'[2]S[E]{{{{n: {a}}}, {{a: [3]E{{e({b})}}}}}}',lambda x,i,v:f'{x}[{i%2}].a[{i}] = e({v})'),
   'W':('W[E]',lambda a,b:f'W[E]{{s: S[E]{{n: {a}}}, m: [2]S[E]{{1: {{a: [3]E{{e({b})}}}}}}}}',lambda x,i,v:f'{x}.m[{i%2}].a[{i}] = e({v})'),
   'P':('P',lambda a,b:f'mk({a}, {b})',lambda x,i,v:f'{x}[{i}] = {v}'),
   'T':('T',lambda a,b:f'mk({a}, {b})',lambda x,i,v:f'bump(&{x}, {v})')}
c=[0]
def num(): c[0]+=1; return c[0]
def gen(t):
    k=r.choice('SSSAARRZWPPTT'); ty,mk,wr=K[k]; L=[]; V=['x','y']; SL=['sl']; k0=[0]
    def nm(p): k0[0]+=1; return f'{p}{k0[0]}'
    L+=[f'sl := []{ty}{{x, y, {mk(num(),num())}}}',f'mp := map[int]{ty}{{0: y}}',f'ar := [2]{ty}{{x, y}}',f'p := &x','h := struct {','\tv '+ty,'\tk int','}{x, 1}']
    def val(d=1):
        z=r.random(); v=r.choice(V)
        if z<.45: return v
        if z<.55: return f'sl[{r.randint(0,2)}]'
        if z<.62: return 'mp[0]'
        if z<.69: return f'ar[{r.randint(0,1)}]'
        if z<.75: return '*p'
        if z<.8: return 'h.v'
        if z<.85: return f'id({v})'
        if z<.9: return f'pick(len(sl) > {r.randint(1,4)}, {val(0) if d else v}, {v})'
        if z<.94 and k in 'SA': return f'{v}.self()'
        if z<.97 and k in 'SA': return f'{v}.with({r.randint(0,2)}, e({num()}))'
        return mk(num(),num())
    def place():
        z=r.random()
        if z<.5: return r.choice(V)
        if z<.65: return f'sl[{r.randint(0,2)}]'
        if z<.78: return f'ar[{r.randint(0,1)}]'
        if z<.9: return '*p'
        return 'h.v'
    def wrt(x): return wr(f'({x})' if x[0]=='*' else x,r.randint(0,2),num())
    def stmt(d):
        z=r.random(); ind='\t'
        if z<.24: v=nm('o'); s=[f'{v} := {val()}']; V.append(v); return s
        if z<.42: return [f'{place()} = {val()}']
        if z<.58: return [wrt(place())]
        if z<.63: a,b=r.sample(V,2); return [f'{a}, {b} = {b}, {a}']
        if z<.67: a,b=r.sample(V,2); return [f'{a}, {b} = two({val()}, {val()})']
        if z<.71: return [f'mp[{r.randint(0,1)}] = {val()}']
        if z<.75: return [f'sl = append(sl, {val()})']
        if z<.79: return [f'p = &{r.choice(V)}']
        if z<.82 and k in 'SA': return [f'{r.choice(V)}.set({r.randint(0,2)}, e({num()}))']
        if d<=0: return [wrt(r.choice(V))]
        if z<.87:
            q=nm('q'); b=[f'if i{q} > 2 {{','\tbreak','}']; keep=list(V); V.append(q)
            for _ in range(r.randint(1,3)): b+=stmt(d-1)
            b.append(f'{r.choice(keep)} = {q}'); V[:]=keep
            return [f'for i{q}, {q} := range sl {{']+[ind+x for x in b]+['}']
        if z<.92:
            g=nm('g'); keep=list(V); b=[]
            for _ in range(r.randint(1,2)): b+=stmt(0)
            V[:]=keep; o=nm('o'); V.append(o)
            return [f'{o} := {val()}',f'{g} := func() {{']+[ind+x for x in b]+['}',f'{g}()']
        if z<.96:
            keep=list(V); b=[]
            for _ in range(r.randint(1,3)): b+=stmt(d-1)
            V[:]=keep; return [f'if len(sl) > {r.randint(1,4)} {{']+[ind+x for x in b]+['}']
        o=nm('o'); v=val(); V.append(o); return [f'var {o} {ty} = {v}',f'out({t}, {o}, {r.choice(V)})']
    for _ in range(r.randint(4,10)): L+=stmt(2)
    use=[v for v in V if v not in('x','y')]
    L+=[f'out({t}, sl...)',f'out({t}, x, y, mp[0], ar[0], ar[1], *p, h.v'+''.join(', '+v for v in use)+')']
    if k in 'SARZW': sig=f'func t{t}[E any](x, y {ty}, e func(int) E)'
    elif k=='P': sig=f'func t{t}[P Arr](x, y P, mk func(int, int) P)'
    else: sig=f'func t{t}[T any](x, y T, mk func(int, int) T, bump func(*T, int))'
    ret=r.random()<.4
    if ret: sig+=f' (T0 []{ty})'; L.append(f'return []{ty}{{{r.choice(V)}, {val()}}}')
    calls=[]
    if k in 'SARZW':
        for e,f in r.sample([('int','func(i int) int { return i }'),('string','func(i int) string { return fmt.Sprint("s", i) }'),('N','func(i int) N { return N{a: [3]int{i, -i}, n: i} }'),('any','func(i int) any { return i }')],2):
            tt=ty.replace('[E]',f'[{e}]').replace(']E',f']{e}')
            a=mk(1,2).replace('[E]',f'[{e}]').replace(']E',f']{e}').replace('e(','_e('); b=mk(3,4).replace('[E]',f'[{e}]').replace(']E',f']{e}').replace('e(','_e(')
            calls.append(f'{{\n\t\t_e := {f}\n\t\ta, b := {a}, {b}\n\t\t'+(f'fmt.Println({t}, t{t}(a, b, _e))' if ret else f't{t}(a, b, _e)')+f'\n\t\tfmt.Println({t}, a, b)\n\t\t_ = _e\n\t}}')
    elif k=='P':
        for q in ('[3]int','D3'):
            calls.append(f'{{\n\t\tm := func(i, j int) {q} {{ return {q}{{i, j}} }}\n\t\ta, b := m(1, 2), m(3, 4)\n\t\t'+(f'fmt.Println({t}, t{t}(a, b, m))' if ret else f't{t}(a, b, m)')+f'\n\t\tfmt.Println({t}, a, b)\n\t}}')
    else:
        for q,m,bu in (('[3]int','return [3]int{i, j}','p[1] = v'),('N','return N{a: [3]int{i, j}, n: i}','p.a[2] = v'),('S[string]','return S[string]{a: [3]string{fmt.Sprint(i)}, n: j}','p.a[1] = fmt.Sprint(v)'),('int','return i*10 + j','*p += v'))[:]:
            if r.random()<.6: calls.append(f'{{\n\t\tm := func(i, j int) {q} {{ {m} }}\n\t\tbu := func(p *{q}, v int) {{ {bu} }}\n\t\ta, b := m(1, 2), m(3, 4)\n\t\t'+(f'fmt.Println({t}, t{t}(a, b, m, bu))' if ret else f't{t}(a, b, m, bu)')+f'\n\t\tfmt.Println({t}, a, b)\n\t}}')
    return sig+' {\n\t'+'\n\t'.join(L)+'\n}',f'func c{t}() {{\n\t'+'\n\t'.join(calls)+'\n}'
F=[]
for t in range(n): F.append((t,)+gen(t))
def prog(keep): return HEAD+'\ntype D3 [3]int\n\n'+'\n\n'.join(a+'\n\n'+b for t,a,b in F if t in keep)+'\n\nfunc main() {\n'+'\n'.join(f'\tc{t}()' for t,_,_ in F if t in keep)+'\n}\n'
import subprocess,re
d='./'+name; os.makedirs(d,exist_ok=True); open(d+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); keep={t for t,_,_ in F}
for _ in range(30):
    src=prog(keep); open(d+'/main.go','w').write(src); p=subprocess.run(['go','build','-gcflags=-e','-o','/dev/null','.'],cwd=d,capture_output=True,text=True)
    if p.returncode==0: break
    L=src.split('\n'); bad=set()
    for m in re.finditer(r'main\.go:(\d+):',p.stderr):
        j=int(m[1])-1
        while j>=0 and not re.match(r'func [tc]\d+[\[(]',L[j]): j-=1
        if j>=0: bad.add(int(re.match(r'func [tc](\d+)',L[j])[1]))
    if not bad: print(p.stderr[:600]); break
    if _==0: print(p.stderr[:500])
    keep-=bad
print(name,len(keep),'functions')
