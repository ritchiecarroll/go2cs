# xpkg.py SEED STRUCTS NAME: structs of two packages that embed structs, pointers and interfaces, exported or not, one to four deep. Who has a method:
# by assertion to an interface of either package, of the value and the pointer, by reflect's count, and who answers. One line for a question.
import os,random,re,subprocess,sys
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
M=['Name','Who','Get']
def make(pkg,n,pool,ifs,pre):   # pool: (type text, field name, depth); returns declarations
    out=[]; mine=[]
    for i in range(n):
        t=(pre.upper() if pkg=='main' or P(.7) else pre)+str(i) if pkg=='lib' else pre+str(i); F=[]; used=set()
        for _ in range(pick([0,1,1,1,2,2,2,3])):
            x,f,d,isif=pick(ifs) if P(.3) or not (pool or mine) else pick(mine[-8:] if mine and (P(.6) or not pool) else pool)
            if f in used or d>3: continue
            used.add(f); ptr=not isif and P(.3); F.append((('*' if ptr else '')+x,f,d,ptr,isif))
        out.append(f'type {t} struct {{ '+'; '.join([a[0] for a in F]+(['N int'] if P(.4) else []))+' }')
        for m in M:
            if P(.2 if F else .5): r=pick(['','*']); out.append(f'func ({r}{t}) {m}() string {{ return "{pkg}.{r}{t}" }}')
        mine.append((t,t,1+max([a[2] for a in F] or [0]),False)); FI[(pkg,t)]=F
    return out,mine
FI={}
LI=[('Namer','Namer',0,True),('whoer','whoer',0,True),('getter','getter',0,True),('Both','Both',0,True),('namerA','namerA',0,True)]
lib,lm=make('lib',N//2,[],LI,'l')
LIB='package lib\n\ntype Namer interface{ Name() string }\ntype whoer interface{ Who() string }\ntype Whoer interface{ Who() string }\ntype getter interface{ Get() string }\ntype Getter interface{ Get() string }\ntype Both interface { Namer; Getter }\ntype namerA interface { Namer; Get() string }\n\ntype Said string\n\nfunc (s Said) Name() string { return "said" }\nfunc (s Said) Who() string { return "said who" }\nfunc (s Said) Get() string { return "said get" }\n\n'+'\n'.join(lib)+'\n\n'
def lit(pkg,t,here):
    q=lambda x: x if pkg==here else pkg+'.'+x
    L=[]
    for x,f,d,ptr,isif in FI[(pkg,t)]:
        b=x.lstrip('*'); 
        if isif: L.append(f'{f}: '+('Said("i")' if here=='lib' else 'lib.Said("i")'))
        else:
            p2='lib' if b.startswith('lib.') else pkg; L.append(f'{f}: '+('&' if ptr else '')+lit(p2,b.split('.')[-1],here))
    return q(t)+'{'+', '.join(L)+'}'
ex=[m for m in lm if m[0][0].isupper()]
for m in ex: LIB+=f'func New{m[0]}() {m[0]} {{ return {lit("lib",m[0],"lib")} }}\n'
pool=[('lib.'+m[0],m[0],m[2],False) for m in ex]; MI=[('lib.Namer','Namer',0,True),('lib.Both','Both',0,True),('who','who',0,True)]
main,mm=make('main',N,pool,MI,'m')
def mk(t):
    L=[]
    for x,f,d,ptr,isif in FI[('main',t)]:
        b=x.lstrip('*')
        if isif: L.append(f'{f}: lib.Said("m")')
        elif b.startswith('lib.'): L.append(f'{f}: '+(f'ptr(lib.New{b[4:]}())' if ptr else f'lib.New{b[4:]}()'))
        else: L.append(f'{f}: '+('&' if ptr else '')+mk(b))
    return t+'{'+', '.join(L)+'}'
HEAD=f'''package main

import (
	"fmt"
	"reflect"

	"example.com/{name}/lib"
)

type who interface{{ Who() string }}
type get interface{{ Get() string }}

func ptr[T any](v T) *T {{ return &v }}
func ask(id string, f func() string) {{
	defer func() {{
		if r := recover(); r != nil {{
			fmt.Println(id, "PANIC", r)
		}}
	}}()
	fmt.Println(id, f())
}}
func name(v any) string {{ if i, ok := v.(lib.Namer); ok {{ return i.Name() }}; return "no" }}
func who1(v any) string {{ if i, ok := v.(lib.Whoer); ok {{ return i.Who() }}; return "no" }}
func who2(v any) string {{ if i, ok := v.(who); ok {{ return i.Who() }}; return "no" }}
func get1(v any) string {{ if i, ok := v.(lib.Getter); ok {{ return i.Get() }}; return "no" }}
func get2(v any) string {{ if i, ok := v.(interface{{ Get() string }}); ok {{ return i.Get() }}; return "no" }}
func both(v any) string {{ if i, ok := v.(lib.Both); ok {{ return i.Name() + i.Get() }}; return "no" }}
func num(v any) string  {{ t := reflect.TypeOf(v); s := fmt.Sprint(t.NumMethod()); for i := range t.NumMethod() {{ s += " " + t.Method(i).Name }}; return s }}

'''+'\n'.join(main)+'\n\n'
asks=[]
for t,_,_,_ in mm:
    for f in('name','who1','who2','get1','get2','both','num'): asks+=[(f'{t} {f} value',f'{f}({mk(t)})'),(f'{t} {f} pointer',f'{f}(&{mk(t)})')]
    for m in M: asks.append((f'{t}.{m} call',f'func() string {{ x := {mk(t)}; return x.{m}() }}()'))
    for m,w in(('Name','lib.Namer'),('Get','lib.Getter')): asks+=[(f'{t}.{m} var',f'func() string {{ var i {w} = {mk(t)}; return i.{m}() }}()'),(f'{t}.{m} varp',f'func() string {{ var i {w} = &{mk(t)}; return i.{m}() }}()')] if len(sys.argv)>4 else []
os.makedirs(name+'/lib',exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); open(name+'/lib/lib.go','w').write(LIB)
keep=list(enumerate(asks))
for _ in range(12):
    s=HEAD; base=s.count('\n'); s+=''.join(f'func q{i}() string {{ return {x} }} // {h}\n' for i,(h,x) in keep)+'\nfunc main() {\n'+''.join(f'\task("q{i}", q{i})\n' for i,_ in keep)+'}\n'
    open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    bad={int(x) for x in re.findall(r'main\.go:(\d+)',said)}; k=[x for j,x in enumerate(keep) if base+1+j not in bad]
    if len(k)==len(keep): sys.exit(name+' '+said[:300])
    keep=k
print(name,len(keep),'questions')
