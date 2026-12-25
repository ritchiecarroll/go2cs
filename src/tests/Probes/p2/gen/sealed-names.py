# sealed-names.py SEED OUT [N] : N random structs (default 14) over the interfaces of another package that have unexported
# methods, with names that collide (a struct, an embed and an interface called alike). The program asks the other package and
# its own which interfaces each value and each pointer has, and calls the methods.
import random,sys,os
seed=int(sys.argv[1]); out=sys.argv[2]; n=int(sys.argv[3]) if len(sys.argv)>3 else 14
R=random.Random(seed)
M=['Name','Kind','seal','mark']
def sig(m): return {'Name':'Name() string','Kind':'Kind() string','seal':'seal(n int) string','mark':'mark()'}[m]
def body(m,who): return {'Name':f'Name() string {{ return "{who}.Name" }}','Kind':f'Kind() string {{ return "{who}.Kind" }}','seal':f'seal(n int) string {{ return "{who}.seal" + string(rune(48+n)) }}','mark':f'mark() {{ Marks += "{who} " }}'}[m]
names=['A','B','C','D','E','F']
ifs={}
for i in range(4):
    k=R.sample(M,R.choice([1,2,2,3])); 
    if not any(x in('seal','mark') for x in k): k.append('seal')
    ifs[names[i]]=k
class S: pass
def dep(e): return e.name
lib=[];main=[]
def mkstruct(pkg,avail,name):
    s=S(); s.name=name; s.pkg=pkg; s.emb=[]; s.f=[]; s.m={}
    used=set()
    for e in R.sample(avail,min(len(avail),R.choice([1,1,1,2,2]))):
        nm=e[1] if e[0]=='i' else e[1].name
        if nm in used: continue
        used.add(nm); s.emb.append((e,e[0]=='s' and R.random()<.3))
    for f in names[:4]:
        if f not in used and R.random()<.12: s.f.append(f); used.add(f)
    for m in M:
        if m in used: continue
        if R.random()<.08: s.m[m]=R.random()<.4
    return s
avl=[('i',k) for k in ifs]*2
for i in range(5):
    nm=R.choice(['Lx','lx'])+str(i); s=mkstruct('lib',avl,nm); lib.append(s); avl+=[('s',s)]*1
avm=[('i',k) for k in ifs]*2+[('s',s) for s in lib if s.name[0]=='L']
free=names[:]; R.shuffle(free)
for i in range(n):
    nm=free.pop() if free and R.random()<.45 else R.choice(['Mx','mx'])+str(i)
    s=mkstruct('main',avm,nm); main.append(s); avm+=[('s',s)]*2
def q(e,pkg):
    nm=e[1] if e[0]=='i' else e[1].name; p='lib' if e[0]=='i' else e[1].pkg
    return nm if p==pkg else p+'.'+nm
def lit(e,pkg):
    if e[0]=='i': return ('' if pkg=='lib' else 'lib.')+f'New("{e[1]}")'
    s=e[1]
    return ('' if s.pkg==pkg else 'lib.')+('Mk' if s.pkg==pkg or 1 else '')+s.name+'()'
def decl(s,pkg):
    t=f'type {s.name} struct {{\n'+''.join(f'\t{"*" if p else ""}{q(e,pkg)}\n' for e,p in s.emb)+''.join(f'\t{f} int\n' for f in s.f)+'}\n'
    for m,p in s.m.items():
        b=body(m,s.name).replace('Marks +=','Marks +=' if pkg=='lib' else 'lib.Marks +=')
        t+=f'func ({"*" if p else ""}{s.name}) {b}\n'
    t+=f'func Mk{s.name}() {s.name} {{\n\tvar v {s.name}\n'
    for j,(e,p) in enumerate(s.emb):
        nm=e[1] if e[0]=='i' else e[1].name
        if p: t+=f'\tp{j} := {lit(e,pkg)}\n\tv.{nm} = &p{j}\n'
        else: t+=f'\tv.{nm} = {lit(e,pkg)}\n'
    return t+'\treturn v\n}\n'
os.makedirs(out+'/lib',exist_ok=True)
open(out+'/go.mod','w').write('module example.com/probe\n\ngo 1.24\n')
L='package lib\n\nvar Marks string\n\ntype Val struct{ N string }\n'
for m in M: L+='func (v Val) '+body(m,'"+v.N+"').replace('""+','').replace('+v.N+".','+v.N+".')+'\n'
L=L.replace('return ""+v.N+"','return v.N+"').replace('+= ""+v.N+"','+= v.N+"')
L+='func New(n string) Val { return Val{n} }\n'
for k,v in ifs.items(): L+=f'type {k} interface {{\n'+''.join('\t'+sig(m)+'\n' for m in v)+'}\n'
for s in lib: L+=decl(s,'lib')
L+='func Is(v any) string {\n\tr := ""\n\tMarks = ""\n'
for k,v in ifs.items():
    L+=f'\tif x, ok := v.({k}); ok {{\n\t\tr += " {k}"\n'
    for m in v:
        L+={'Name':'\t\tr += "," + x.Name()\n','Kind':'\t\tr += "," + x.Kind()\n','seal':'\t\tr += "," + x.seal(3)\n','mark':'\t\tx.mark()\n'}[m]
    L+='\t}\n'
L+='\treturn r + " | " + Marks\n}\n'
open(out+'/lib/lib.go','w').write(L)
P='package main\n\nimport (\n\t"fmt"\n\n\t"example.com/probe/lib"\n)\n\n'
for s in main: P+=decl(s,'main')
P+='func show(n string, v any) {\n\t_, a := v.(interface{ Name() string })\n\t_, b := v.(interface{ seal(int) string })\n\t_, c := v.(interface{ mark() })\n\tfmt.Println(n, lib.Is(v), a, b, c)\n}\n\nfunc main() {\n'
for s in main: P+=f'\t{{\n\t\tv := Mk{s.name}()\n\t\tshow("{s.name}", v)\n\t\tshow("*{s.name}", &v)\n\t}}\n'
P+='}\n'
open(out+'/main.go','w').write(P)
