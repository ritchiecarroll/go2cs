# field-names.py SEED OUT [N] : N random types (default 30) in each of three packages, lib2 <- lib <- main: structs that embed
# others by value and by pointer, and types defined over them, all with fields and methods out of the same five names (ID,
# Kind, Tag, id, note), so that promotion, shadowing, ambiguity and unexported names of two packages meet. The program writes
# and reads every member that Go resolves, through a value and through a pointer.
import random,sys,os
seed=int(sys.argv[1]); out=sys.argv[2]; n=int(sys.argv[3]) if len(sys.argv)>3 else 30
R=random.Random(seed); F=['ID','Kind','Tag','id','note']
T={}; order={'lib2':[],'lib':[],'main':[]}
class Ty: pass
def exp(n): return n[0].isupper()
def struct(t):
    while t.over: t=t.over
    return t
def resolve(t,name,pkg):
    # returns ('f',owner)|('m',type)|None ; name keyed by package if unexported
    lvl=[(t,1)]; seen=set()
    while lvl:
        hit=[]; nxt={}
        for (ty,cnt) in lvl:
            if ty in seen: continue
            seen.add(ty)
            if name in ty.meth and (exp(name) or ty.pkg==pkg): hit+=[('m',ty)]*cnt; 
            s=struct(ty)
            if name in s.fields and (exp(name) or s.pkg==pkg): hit+=[('f',s)]*cnt
            for (e,p) in s.emb: 
                if e.name==name and (exp(name) or s.pkg==pkg): hit+=[('e',e)]*cnt
                nxt[e]=min(2,nxt.get(e,0)+cnt)
        if hit: return hit[0] if len(hit)==1 else None
        lvl=list(nxt.items())
    return None
c=0
for pkg,k in (('lib2',n),('lib',n),('main',int(n*1.6))):
    for i in range(k):
        c+=1; t=Ty(); t.pkg=pkg; t.over=None; t.meth={}; t.fields=[]; t.emb=[]
        up=R.random()<.6
        t.name=('XYZ'[['lib2','lib','main'].index(pkg)] if up else 'xyz'[['lib2','lib','main'].index(pkg)])+str(c)
        vis=[u for q in order for u in order[q] if q==pkg or exp(u.name)]
        same=order[pkg]
        if vis and R.random()<.3: t.over=R.choice(vis[-15:])
        else:
            for f in F:
                if R.random()<(.16 if vis else .5): t.fields.append(f)
            if vis:
                for u in R.sample(vis,min(len(vis),R.choice([1,1,2,2,2,3]))): t.emb.append((u,R.random()<.25))
        s=struct(t)
        for m in F:
            if R.random()<.05 and m not in s.fields: t.meth[m]=R.random()<.5
        T[t.name]=t; order[pkg].append(t)
        # drop invalid: pointer embed of pointer etc never happens
def q(t,pkg): return t.name if t.pkg==pkg else t.pkg+'.'+t.name
def mk(t,pkg): return ('' if t.pkg==pkg else t.pkg+'.')+'Mk'+t.name
os.makedirs(out+'/lib',exist_ok=True); os.makedirs(out+'/lib2',exist_ok=True)
open(out+'/go.mod','w').write('module example.com/probe\n\ngo 1.24\n')
for pkg in order:
    b=[]; 
    for t in order[pkg]:
        if t.over: b.append(f'type {t.name} {q(t.over,pkg)}\n')
        else:
            b.append(f'type {t.name} struct {{\n'+''.join(f'\t{"*" if p else ""}{q(e,pkg)}\n' for e,p in t.emb)+''.join(f'\t{f} string\n' for f in t.fields)+'}\n')
        for m,p in t.meth.items(): b.append(f'func (v {"*" if p else ""}{t.name}) {m}() string {{ return "{t.name}.{m}()" }}\n')
        if t.over: b.append(f'func Mk{t.name}(s string) {t.name} {{ return {t.name}({mk(t.over,pkg)}(s)) }}\n')
        else:
            b.append(f'func Mk{t.name}(s string) {t.name} {{\n\tvar v {t.name}\n')
            for e,p in t.emb:
                b.append(f'\t{e.name.lower()} := {mk(e,pkg)}(s + "/{e.name}")\n\tv.{e.name} = {"&" if p else ""}{e.name.lower()}\n')
            for f in t.fields: b.append(f'\tv.{f} = s + "/{f}"\n')
            b.append('\treturn v\n}\n')
    if pkg!='main':
        # accessor use inside the package too
        pass
    use=[]
    for t in order[pkg] if pkg!='main' else order['main']+[u for q2 in('lib','lib2') for u in order[q2] if exp(u.name)]:
        L=[]
        for f in F:
            r=resolve(t,f,pkg)
            if not r: continue
            k=f'"{t.name}.{f}"'
            if r[0]=='m': L.append(f'\tout({k}, v.{f}(), p.{f}())\n'+(f'\t{{\n\t\tf := v.{f}\n\t\tg := p.{f}\n\t\tout({k}, f(), g())\n\t}}\n' if r[1].pkg==pkg else ''))
            else: L.append(f'\tp.{f} += "!"\n\tv.{f} += "?"\n\t{{\n\t\tr := &p.{f}\n\t\t*r += "+"\n\t}}\n\tout({k}, v.{f}, p.{f})\n')
        if L: use.append((t,L))
    fn=[]
    for t,L in use: fn.append(f'func use{t.name}() {{\n\tv := {mk(t,pkg)}("")\n\tp := &v\n'+''.join(L)+'}\n')
    calls=''.join(f'\tuse{t.name}()\n' for t,_ in use)
    b.append('func out(a ...any) { fmt.Println(a...) }\n'); b+=fn
    imps=[x for x in ('lib','lib2') if x!=pkg and any(x+'.' in s for s in b)]
    head=f'package {pkg}\n\nimport (\n\t"fmt"\n'+''.join(f'\t"example.com/probe/{x}"\n' for x in imps)+')\n'
    if pkg=='main': b.append('func main() {\n'+''.join(f'\t{x}.Use()\n' for x in ['lib2']+(['lib'] if 'lib' in imps else []))+calls+'}\n'); 
    else: b.append('func Use() {\n'+calls+'}\n')
    if pkg=='main' and 'lib2' not in imps: head=head.replace(')\n','\t"example.com/probe/lib2"\n)\n')
    open(f'{out}/{"" if pkg=="main" else pkg+"/"}{pkg}.go','w').write(head+''.join(b))
