# fnfuzz.py <seed> <name>: $OUT/<name>, structs with an ordinary field named as its type beside embedded types, most of them pointers and some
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
    t=T(); t.pkg,t.name,t.kind,t.level=pkg,nm,'struct',level; t.gen=level==0 and R.random()<.2; t.fields=[]; used={'ID',*MS}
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
lib='package lib\n\nimport "fmt"\n\nvar _ fmt.Stringer\n\n'+'\n'.join(f'type {i.name} interface {{ {"; ".join(SIG[m] for m in i.ms)} }}' for i in ifaces if i.pkg=='lib')+'\n\ntype All struct{ ID string }\ntype PAll struct{ ID string }\n'+allm('All','')+'\n'+allm('PAll','*')+'\n\n'
lib+='\n'.join(decl(t) for t in types if t.pkg=='lib')
CALL={'Who':'i.Who()','Tag':'i.Tag(1)','String':'i.String()'}
lib+='\n'.join(f'func Call{i.name}(i {i.name}) string {{ return {" + ".join([chr(34)+"lib "+chr(34)]+[CALL[m]+" + "+chr(34)+" "+chr(34) for m in i.ms])} }}\nfunc Is{i.name}(v any) string {{ if i, ok := v.({i.name}); ok {{ return Call{i.name}(i) }}; return "no" }}' for i in ifaces if i.pkg=='lib')+'\n'
main='package main\n\nimport (\n\t"fmt"\n\t"%s/lib"\n)\n\nvar _ fmt.Stringer\nvar _ lib.All\n\n'%name+'\n'.join(f'type {i.name} interface {{ {"; ".join(SIG[m] for m in i.ms)} }}' for i in ifaces if i.pkg=='main')+'\n\n'
main+='\n'.join(decl(t) for t in types if t.pkg=='main')
main+='\n'.join(f'func call{i.name}(i {i.name}) string {{ return {" + ".join([CALL[m]+" + "+chr(34)+" "+chr(34) for m in i.ms])} }}\nfunc is{i.name}(v any) string {{ if i, ok := v.({i.name}); ok {{ return call{i.name}(i) }}; return "no" }}' for i in ifaces if i.pkg=='main')
main+='''

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
'''
L=[]
for t in types:
    if not t.level: continue
    for k in range(2):
        v=f'{t.name.lower()}{"ab"[k]}'; L.append((None,f'{v} := {val(t,False,"O","main")}')); L.append((None,f'_ = {v}'))
        for e,en in((v,'v'),('&'+v,'p')):
            for i in('Namer','Both','Shower'):
                L.append((f'{v}{en}{i}c',f'try("{v} {en} call{i}", func() string {{ return call{i}({e}) }})'))
                L.append((f'{v}{en}{i}l',f'try("{v} {en} lib.Call{i}", func() string {{ return lib.Call{i}({e}) }})'))
                L.append((f'{v}{en}{i}a',f'try("{v} {en} is{i}", func() string {{ return is{i}({e}) + "|" + lib.Is{i}({e}) }})'))
            L.append((f'{v}{en}s',f'try("{v} {en} stringer", func() string {{ var s fmt.Stringer = {e}; return s.String() }})'))
            L.append((f'{v}{en}m',f'try("{v} {en} value", func() string {{ f := ({e}).Who; return f() }})'))
        L.append((f'{v}w',f'try("{v} direct", func() string {{ return {v}.Who() + {v}.Tag(2) }})')); L.append((f'{v}n',f'try("{v} list", func() string {{ l := []Namer{{{v}, &{v}}}; m := map[string]lib.Namer{{"k": {v}}}; return l[0].Who() + l[1].Who() + m["k"].Who() }})'))
        L.append((f'{v}g',f'try("{v} generic", func() string {{ return who({v}) + who(&{v}) }})'))
main+='\n'.join('\t'+l+(f' //{k}' if k else '') for k,l in L if k not in drop)+'\n}\n\nfunc who[Q Namer](q Q) string { return q.Who() }\n'
d=os.path.join(os.environ.get('OUT','out'),name); os.makedirs(d+'/lib',exist_ok=True); open(d+'/main.go','w').write(main); open(d+'/lib/lib.go','w').write(lib); open(d+'/go.mod','w').write(f'module {name}\n\ngo 1.23\n')
