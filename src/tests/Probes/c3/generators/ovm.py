# ovm.py <first seed> <programs> <layouts each>: random structs as ordinary variables and elements, seen as bytes. OUT names the folder.
import random,sys,os
S0,NP,NL=map(int,sys.argv[1:4])
SC={'uint8':1,'int8':1,'bool':1,'uint16':2,'int16':2,'uint32':4,'int32':4,'float32':4,'uint64':8,'int64':8,'float64':8}
class T:
    def __init__(s,kind,name,size,align,**k): s.kind,s.name,s.size,s.align=kind,name,size,align; s.__dict__.update(k)
def al(o,a): return (o+a-1)//a*a
class G:
    def __init__(s,r): s.r=r; s.n=0; s.decl=[]; s.named=[]; s.structs=[]
    def nm(s,p): s.n+=1; return f'{p}{s.n}'
    def scalar(s):
        n=s.r.choice(list(SC)); 
        if s.r.random()<.15:
            for t in s.named:
                if t.kind=='nscalar' and s.r.random()<.5: return t
            b=s.r.choice([x for x in SC if x!='bool']); nn=s.nm('N'); t=T('nscalar',nn,SC[b],SC[b],base=b); s.named.append(t)
            m=s.r.random()
            s.decl.append(f'type {nn} {b}\n'+(f'func (n {nn}) String() string {{ return fmt.Sprint("{nn}:", {b}(n)) }}\n' if m<.5 else '')+f'func (n *{nn}) Bump() {{ *n++ }}\n'); t.str=m<.5
            return t
        return T('scalar',n,SC[n],SC[n],base=n)
    def array(s,d):
        n=s.r.choice([1,2,2,3,4,4,6,8]); e=s.typ(d-1,True); 
        t=T('array',f'[{n}]{e.name}',n*e.size,e.align,elem=e,n=n)
        if s.r.random()<.45:
            nn=s.nm('A'); u=T('narray',nn,t.size,t.align,elem=e,n=n); s.named.append(u); d2=f'type {nn} {t.name}\n'
            u.str=s.r.random()<.5; u.val=s.r.random()<.7; u.ptr=s.r.random()<.7
            if u.str: d2+=f'func (a {nn}) String() string {{ return fmt.Sprint("{nn}<", len(a), a[0], ">") }}\n'
            if u.val: d2+=f'func (a {nn}) Last() {e.name} {{ x := a[{n-1}]; a[0] = a[{n-1}]; return x }}\n'
            if u.ptr: d2+=f'func (a *{nn}) Rot() *{nn} {{ x := a[0]; copy(a[:], a[1:]); a[{n-1}] = x; return a }}\n'
            s.decl.append(d2); return u
        return t
    def struct(s,d,top=False):
        nn=s.nm('S'); o=0; a=1; fs=[]
        for i in range(s.r.randrange(2,7 if top else 4)):
            t=s.typ(d-1); o=al(o,t.align); emb=t.kind=='struct' and s.r.random()<.25 and not any(f[3] for f in fs)
            fs.append((t.name if emb else f'F{i}',t,o,emb)); o+=t.size; a=max(a,t.align)
        t=T('struct',nn,al(o,a),a,fields=fs); t.str=(not top) and s.r.random()<.25; t.ptr=s.r.random()<.4
        s.decl.append(f'type {nn} struct {{\n'+''.join(f'\t{"" if e else n+" "}{x.name}\n' for n,x,_,e in fs)+'}\n'+(f'func (s {nn}) String() string {{ return fmt.Sprint("{nn}(", s.{fs[0][0]}, ")") }}\n' if t.str else ''))
        s.structs.append(t); return t
    def typ(s,d,inarr=False):
        k=s.r.random()
        if d<=0 or k<.4: return s.scalar()
        if k<.5 and s.named: 
            c=[t for t in s.named]; return s.r.choice(c)
        if k<.8: return s.array(d)
        if k<.86 and s.structs: return s.r.choice(s.structs)
        return s.struct(d)
    # paths: (expr, type)
    def paths(s,e,t,d=0):
        out=[('(*h)' if e=='h' else e,t)]
        if t.kind=='struct':
            for n,x,_,emb in t.fields: out+=s.paths(e+'.'+n,x,d+1)
        elif t.kind in('array','narray'):
            for i in {0,t.n-1,s.r.randrange(t.n)}: out+=s.paths(f'{e}[{i}]' if s.r.random()<.8 else f'{e}[(ix+{i})%{t.n}]',t.elem,d+1)
        return out
    def conv(s,t,v): # a Go expression of scalar type t from int v
        if t.base=='bool': return 'true' if v%2 else 'false'
        return f'{t.name}({v})'
    def lit(s,t):
        if t.kind in('scalar','nscalar'): return s.conv(t,s.r.randrange(1,100))
        if t.kind in('array','narray'):
            n=s.r.randrange(0,t.n+1); return f'{t.name}{{{", ".join(s.lit(t.elem) for _ in range(n))}}}'
        fs=[f for f in t.fields if s.r.random()<.6]; return f'{t.name}{{{", ".join(f"{n}: {s.lit(x)}" for n,x,_,_ in fs)}}}'
    def nan(s,t): # may hold a NaN or a bad bool: bytes are kept small so that never matters
        return False
    def use(s,h,t,oth):
        r=s.r; P=s.paths(h,t); e,x=r.choice(P); k=r.random(); same=[p for p in P if p[1].name==x.name and p[0]!=e]; T1='\t'
        if k<.2: return f'\tsay({e})\n'
        if k<.3: return f'\tsay(fmt.Sprintf("{r.choice(["%v","%+v","%T","%v|%T"])}"{", "+e if True else ""}{", "+e if False else ""}))\n'.replace('%v|%T"','%v|%T", '+e+'+""' if False else '%v|%T"').replace('"%v|%T", '+e,'"%v|%T", '+e+', '+e)
        if k<.4: return f'\t{e} = {s.lit(x)}\n'
        if k<.48 and same: return f'\t{e} = {r.choice(same)[0]}\n'
        if k<.53 and same: o=r.choice(same)[0]; return f'\t{e}, {o} = {o}, {e}\n'
        if k<.6: v=s.nm('v'); q=[y for y,z in s.paths(v,x) if z.kind in('scalar','nscalar')]; z=[z for y,z in s.paths(v,x) if z.kind in('scalar','nscalar')]; q0,z0=s.paths(v,x)[-1]; return f'\t{v} := {e}\n\t{q0} = {s.lit(z0)}\n\tsay({v}, {e}, {v} == {e})\n'
        if k<.67: v=s.nm('p'); q0,z0=s.r.choice(s.paths(v if x.kind in('struct','array','narray') else '*'+v,x)); q0=q0 if q0!=v else '*'+v; return f'\t{v} := &{e}\n\t{q0} = {s.lit(z0)}\n\tsay(*{v}, {v} == &{e})\n'
        if k<.72 and x.kind in('array','narray') and x.kind: v=s.nm('i'); return f'\tfor {v}, y := range {e} {{\n\t\tsay({v}, y)\n\t}}\n'
        if k<.77 and x.kind in('array','narray'): return f'\tcopy({e}[{r.randrange(x.n)}:], {e}[:])\n\tsay(len({e}[:{r.randrange(1,x.n+1)}]), {e}[{x.n-1}:])\n'
        if k<.9:
            c=[]
            for y,z in P:
                if z.kind=='narray':
                    if z.val: c.append(f'say({y}.Last())')
                    if z.ptr: c.append(f'{y}.Rot()')
                    if z.str: c.append(f'say({y}.String())')
                if z.kind=='nscalar': c.append(f'{y}.Bump()')
                if z.kind=='struct' and z.str: c.append(f'say({y}.String())')
            if c: return '\t'+r.choice(c)+'\n'
        if k<.93: return f'\tsay(any({e}) == any({s.lit(x)}), any({e}) == any({e}))\n'
        if k<.96: return f'\tm{s.n} := map[{x.name}]int{{{e}: 1}}\n\tm{s.n}[{s.lit(x)}]++\n\tsay(len(m{s.n}), m{s.n}[{e}])\n'
        if x.kind in('scalar','nscalar') and x.base!='bool': return f'\t{e}++\n'
        return f'\tsay({e} == {s.lit(x)})\n'
    def pad(s,t):
        if t.kind in('scalar','nscalar'): return []
        if t.kind in('array','narray'): q=s.pad(t.elem); return [i*t.elem.size+x for i in range(t.n) for x in q]
        used=[True]*t.size
        for _,x,o,_ in t.fields:
            for k in range(o,o+x.size): used[k]=False
        r=[k for k in range(t.size) if used[k]]
        for _,x,o,_ in t.fields: r+=[o+k for k in s.pad(x)]
        return sorted(r)
    def opaths(s,t,e='h',o=0):
        out=[(e,t,o)]
        if t.kind=='struct':
            for n,x,fo,_ in t.fields: out+=s.opaths(x,e+'.'+n,o+fo)
        elif t.kind in('array','narray'):
            i=s.r.randrange(t.n); out+=s.opaths(t.elem,f'{e}[{i}]',o+i*t.elem.size)
        return out
    def arith(s,t):
        P=[p for p in s.opaths(t) if p[1].kind in('scalar','nscalar')]
        if s.r.random()<.35: P=[p for p in s.opaths(t)[1:]]
        e,x,o=s.r.choice(P); q=s.nm('q'); k=s.r.random()
        off=s.r.choice([str(o),f'uintptr({o})']) ; how=f'unsafe.Add(unsafe.Pointer(h), {o})' if k<.6 else f'unsafe.Pointer(uintptr(unsafe.Pointer(h)) + {o})'
        w=f'\t*{q} = {s.lit(x)}\n' if s.r.random()<.6 else ''
        return f'\t{q} := (*{x.name})({how})\n{w}\tsay(*{q}, *{q} == {e}, {q} == &{e})\n'
    def layout(s,i):
        t=s.struct(3,True); r=s.r; m=r.choice('ABCDE'); Z=t.size; sl=''; tot=1
        if m=='A': root=f'\tvar v {t.name}\n\th := &v\n\tb := unsafe.Slice((*byte)(unsafe.Pointer(h)), {Z})\n'
        if m=='B': root=f'\tvs := make([]{t.name}, 3)\n\th := &vs[1]\n\tb := unsafe.Slice((*byte)(unsafe.Pointer(&vs[0])), {3*Z})\n'; tot=3
        if m=='C': root=f'\th := new({t.name})\n\tb := (*[{Z}]byte)(unsafe.Pointer(h))[:]\n'
        if m=='D': root=f'\tvar vs [2]{t.name}\n\th := &vs[1]\n\tb := unsafe.Slice((*byte)(unsafe.Pointer(&vs[0])), {2*Z})\n'; tot=2
        if m=='E': root=f'\tout := struct {{\n\t\tn uint64\n\t\tt {t.name}\n\t}}{{n: 5}}\n\th := &out.t\n\tb := unsafe.Slice((*byte)(unsafe.Pointer(h)), {Z})\n'
        body=''.join(s.arith(t) if r.random()<.3 else s.use('h',t,None) for _ in range(r.randrange(4,10)))
        if m in 'BD': sl='\tvs[0] = vs[1]\n'+s.use('vs[0]',t,None)+f'\tsay(vs[0] == vs[1], len(vs))\n\tfor i, x := range vs {{\n\t\tsay(i, x)\n\t}}\n'
        if m=='B' and r.random()<.5: sl+=f'\tws := append(vs, {s.lit(t)})\n\tws[0] = ws[3]\n\tsay(ws, vs[0] == ws[0])\n'
        extra=f'\tg := *h\n\tsay(g, g == *h, unsafe.Sizeof(g))\n\tch := make(chan {t.name}, 1)\n\tch <- g\n\tmm := map[{t.name}]int{{g: 1}}\n\tmm[*h]++\n\tsay(<-ch == g, len(mm), mm[g])\n' if r.random()<.7 else ''
        return f'func l{i}(ix int) {{\n{root}\tfill(b)\n{body}{extra}{sl}\tfor _, i := range []int{{{", ".join(str(k+q*Z) for q in range(tot) for k in s.pad(t))}}} {{\n\t\tb[i] = 0\n\t}}\n\tsay(b)\n}}\n'
HEAD='''package main

import (
	"fmt"
	"unsafe"
)

func say(xs ...any) { fmt.Println(xs...) }
func fill(b []byte) {
	for i := range b {
		b[i] = byte(i % 7 % 2)
	}
}

var _ unsafe.Pointer

'''
for p in range(S0,S0+NP):
    n=f'ovm{p}'; D=os.path.join(os.environ['OUT'],n); os.makedirs(D,exist_ok=True); open(D+'/go.mod','w').write(f'module {n}\n\ngo 1.24\n')
    out=[]
    g=G(random.Random(p)); ls=[g.layout(i) for i in range(NL)]
    open(D+'/main.go','w').write(HEAD+'\n'.join(g.decl)+'\n'+'\n'.join(ls)+'\nfunc main() {\n\tfor i, f := range []func(int){'+', '.join(f'l{i}' for i in range(NL))+'} {\n\t\tfunc() {\n\t\t\tdefer func() {\n\t\t\t\tif e := recover(); e != nil {\n\t\t\t\t\tfmt.Println("PANIC", e)\n\t\t\t\t}\n\t\t\t}()\n\t\t\tfmt.Println("--", i)\n\t\t\tf(1)\n\t\t}()\n\t}\n}\n')
