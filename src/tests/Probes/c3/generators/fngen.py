# fngen.py <seed> <name>: one struct for each program, without closures, so that go2cs 1.26.11.1 builds it too; $OUT/<name>, structs with an ordinary field named as its type beside embedded types, most of them pointers and some
# nil; each method says who answers. Lines that Go refuses are taken out by fnfuzz.sh, which builds the program with go.
import os,random,sys
seed,name=int(sys.argv[1]),sys.argv[2]; R=random.Random(seed); pick=R.choice
drop=set(open(sys.argv[3]).read().split()) if len(sys.argv)>3 and os.path.exists(sys.argv[3]) else set()
MS=['Who','Tag','String']; SIG={'Who':'Who() string','Tag':'Tag(n int) string','String':'String() string'}
class T:  # a named type: package, name, fields (kind, type, pointer), receivers
    pass
def body(t,m,ptr):
    n=f'{t.pkg}.{t.name}'
    nil=f'if r == nil {{ return "nil {n}.{m}" }}; ' if ptr else ''
    return f'{nil}return "{n}.{m}(" + r.ID + ")"'
types=[]; ifaces=[]
def iface(pkg,nm,ms): i=T(); i.pkg,i.name,i.ms,i.kind=pkg,nm,ms,'iface'; ifaces.append(i); return i
for pkg in('lib','main'):
    iface(pkg,'Namer',['Who']); iface(pkg,'Both',['Who','Tag']); iface(pkg,'Shower',['String'])
def q(t,frm):  # t's name as package frm writes it
    if getattr(t,'std',None): return t.std
    a='[int]' if getattr(t,'gen',False) else ''
    return (f'{t.pkg}.' if t.pkg!=frm else '')+t.name+a
std=T(); std.std='fmt.Stringer'; std.name='Stringer'; std.pkg='fmt'; std.ms=['String']; std.kind='iface'
def struct(pkg,nm,level):
    t=T(); t.pkg,t.name,t.kind,t.level=pkg,nm,'struct',level; t.gen=R.random()<(.06 if level==0 else .65); t.fields=[]; used={'ID',*MS}
    cand=[x for x in types if x.level<level and (pkg=='main' or x.pkg=='lib')]; ifs=[x for x in ifaces if pkg=='main' or x.pkg=='lib']+[std]
    if level:
        for _ in range(pick([0,1,1,1,2])):
            x=pick(cand) if R.random()<.85 else pick(ifs)
            if x.name in used: continue
            used.add(x.name); t.fields.append(('embed',x,x.kind=='struct' and R.random()<.7))
        for _ in range(pick([1,1,1,2,2])):
            x=pick(ifs) if R.random()<.65 else pick(cand)
            if x.name in used: continue
            used.add(x.name); t.fields.append(('field',x,x.kind=='struct' and R.random()<.6))
        R.shuffle(t.fields)
    t.methods={m:R.random()<.6 for m in MS if R.random()<(.65 if level==0 else .2)}
    if level==0 and not t.methods: t.methods={'Who':True}
    types.append(t); return t
for i in range(3): struct('lib',f'L{i}',0)
for i in range(2): struct('main',f'M{i}',0)
for i in range(2): struct('lib',f'P{i}',1)
for i in range(3): struct('main',f'Q{i}',1)
for i in range(3): struct('main',f'U{i}',2)
def decl(t):
    a='[X any]' if t.gen else ''; o=[f'type {t.name}{a} struct {{','\tID string']
    for k,x,p in t.fields: o.append('\t'+('' if k=='embed' else x.name+' ')+('*' if p else '')+q(x,t.pkg))
    if t.gen: o.append('\tV X')
    o.append('}')
    for m,ptr in t.methods.items(): o.append(f'func (r {"*" if ptr else ""}{t.name}{"[X]" if t.gen else ""}) {SIG[m]} {{ {body(t,m,ptr)} }}')
    return '\n'.join(o)+'\n'
cnt=[0]
def val(x,ptr,tag,frm,d=0):  # a value of x, or of *x
    cnt[0]+=1; id=f'{tag}{cnt[0]}'
    if x.kind=='iface':
        r=R.random()
        if r<.2: return 'nil'
        if r<.6: return f'{"lib." if frm!="lib" else ""}All{{"{id}"}}'
        return f'&{"lib." if frm!="lib" else ""}PAll{{"{id}"}}' if r<.93 else f'(*{"lib." if frm!="lib" else ""}PAll)(nil)'
    if ptr and R.random()<.28: return 'nil'
    f=''.join(f', {y.name}: {val(y,p,("E" if k=="embed" else "F"),frm,d+1)}' for k,y,p in x.fields)
    return f'{"&" if ptr else ""}{q(x,frm)}{{ID: "{id}"{f}}}'
allm=lambda n,p:'\n'.join(f'func (r {p}{n}) {SIG[m]} {{ {"if r == nil { return %cnil %s%c }; "%(34,n,34) if p else ""}return "{n}.{m}(" + r.ID + ")" }}' for m in MS)

lv=[t for t in types if t.level and t.pkg==('main' if R.random()<.85 else 'lib')]; O=pick(lv); need=[]
def reach(t):
    if t in need: return
    for k,x,p in t.fields:
        if x.kind=='struct': reach(x)
    need.append(t)
reach(O); v=val(O,False,'O','main'); ptrv=v
lib='package lib\n\nimport "fmt"\n\nvar _ fmt.Stringer\n\n'+'\n'.join(f'type {i.name} interface {{ {"; ".join(SIG[m] for m in i.ms)} }}' for i in ifaces if i.pkg=='lib')+'\n\ntype All struct{ ID string }\ntype PAll struct{ ID string }\n'+allm('All','')+'\n'+allm('PAll','*')+'\n\n'
lib+='\n'.join(decl(t) for t in need if t.pkg=='lib')
C={'Who':'i.Who()','Tag':'i.Tag(1)','String':'i.String()'}
fn=lambda pre,i:f'func {pre}{i.name}(i {i.name}) string {{ return {" + ".join(C[m]+" + "+chr(34)+" "+chr(34) for m in i.ms)} }}\n'
lib+='\n'+''.join(fn('Call',i) for i in ifaces if i.pkg=='lib')
main=f'package main\n\nimport (\n\t"fmt"\n\n\t"{name}/lib"\n)\n\nvar _ lib.All\n\n'+'\n'.join(f'type {i.name} interface {{ {"; ".join(SIG[m] for m in i.ms)} }}' for i in ifaces if i.pkg=='main')+'\n\n'
main+='\n'.join(decl(t) for t in need if t.pkg=='main')+'\n'+''.join(fn('call',i) for i in ifaces if i.pkg=='main')
o=q(O,'main'); main+=f'\nfunc mk() {o} {{ return {v} }}\n\n'
L=[]
for i in('Namer','Both','Shower'):
    L+=[(f'v{i}',f'x := mk(); return call{i}(x)'),(f'p{i}',f'x := mk(); return call{i}(&x)'),(f'vl{i}',f'x := mk(); return lib.Call{i}(x)'),(f'pl{i}',f'x := mk(); return lib.Call{i}(&x)'),
        (f'va{i}',f'var a any = mk(); i, ok := a.({i}); if !ok {{ return "no" }}; return call{i}(i)'),(f'pa{i}',f'x := mk(); var a any = &x; i, ok := a.({i}); if !ok {{ return "no" }}; return call{i}(i)')]
for k,m in enumerate(MS): L.append((f'd{m}',f'x := mk(); return x.{m}({"1" if m=="Tag" else ""})'))
L=[(k,l) for k,l in L if k not in drop]
main+=''.join(f'func f{k}() string {{ {l} }} //{k}\n' for k,l in L)
main+="""
func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
"""+''.join(f'\ttry("{k}", f{k})\n' for k,l in L)+'}\n'
d=os.path.join(os.environ.get('OUT','out'),name); os.makedirs(d+'/lib',exist_ok=True); open(d+'/main.go','w').write(main); open(d+'/lib/lib.go','w').write(lib); open(d+'/go.mod','w').write(f'module {name}\n\ngo 1.23\n')
