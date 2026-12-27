# aliasemb.py SEED STRUCTS NAME: structs that embed structs, interfaces and generic structs, each by its own name or under an alias, by value or by
# pointer, one to three deep, of this package or another. Who answers a method: of the value and the pointer, as an interface and through an assertion.
import os,random,re,subprocess,sys
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
M=['Name','Who','Get']
LIB='package lib\n\ntype Namer interface{ Name() string }\ntype Whoer interface{ Who() string }\ntype Said string\n\nfunc (s Said) Name() string { return "said " + string(s) }\nfunc (s Said) Who() string  { return "said who " + string(s) }\n\ntype Low struct{ N int }\n\nfunc (Low) Name() string { return "lib.Low" }\n\ntype Ptr struct{ N int }\n\nfunc (*Ptr) Who() string { return "lib.*Ptr" }\n\ntype Mid struct{ Low }\ntype Over struct{ Namer }\n\nfunc (Over) Name() string { return "lib.Over" }\n\ntype Gen[T any] struct{ V T }\n\nfunc (*Gen[T]) Name() string { return "lib.*Gen" }\n\ntype LowA = Low\ntype OverA = Over\ntype GenA = Gen[int]\ntype PtrA = Ptr\n'
out=[f'package main\n\nimport (\n\t"fmt"\n\n\t"example.com/{name}/lib"\n)\n\ntype namer interface{{ Name() string }}\ntype whoer interface{{ Who() string }}\ntype getter interface{{ Get() string }}\n']
T={'lib.Low':('Low','lib.Low{}'),'lib.Ptr':('Ptr','lib.Ptr{}'),'lib.Mid':('Mid','lib.Mid{}'),'lib.Over':('Over','lib.Over{lib.Said("o")}'),'lib.Gen[int]':('Gen','lib.Gen[int]{}'),'lib.LowA':('LowA','lib.LowA{}'),'lib.OverA':('OverA','lib.OverA{lib.Said("oa")}'),'lib.GenA':('GenA','lib.GenA{}'),'lib.PtrA':('PtrA','lib.PtrA{}')}
I={'lib.Namer':('Namer','lib.Said("i")'),'namer':('namer','lib.Said("j")'),'whoer':('whoer','lib.Said("k")'),'lib.Whoer':('Whoer','lib.Said("l")')}
al={}; out.append('type namerA = namer\n'); I['namerA']=('namerA','lib.Said("a")'); level={t:1 for t in T}; own=[]
for i in range(N):
    t=f's{i}'; gen=P(.15); par='[E any]' if gen else ''; arg='[int]' if gen else ''; F=[]; L=[]; used=set()
    pool=[x for x in T if level[x]<5]
    for _ in range(pick([0,1,1,1,2,2,3])):
        if P(.3): x=pick(list(I)); f,v=I[x]; ptr=False
        else: ap=[q for q in pool if q[0] in 'ab' or q[-1]=='A']; x=pick(ap if ap and P(.65) else pool[-14:] if P(.7) else pool); f,v=T[x]; ptr=P(.4)
        if f in used: continue
        used.add(f); F.append(('*' if ptr else '')+x); L.append((f,('&' if ptr else '')+v))
    body='; '.join(F+(['v E'] if gen else [])+(['n int'] if P(.3) and 'n' not in used else []))
    out.append(f'type {t}{par} struct{{ {body} }}'); inst=t+arg; lit=inst+'{'+', '.join(f'{f}: {v}' for f,v in L)+'}'
    for m in M:
        if P(.42 if F else .5): r=pick(['','*']); own.append((t,r,m,gen))
    level[inst]=1+max([level.get(x.lstrip('*'),0) for x in F] or [0]); T[inst]=(t,lit)
    if P(.8):
        a=f'a{i}'; al[t]=[a]; out.append(f'type {a} = {inst}'); T[a]=(a,a+lit[len(inst):]); level[a]=level[inst]
        if P(.2): b=f'b{i}'; al[t].append(b); out.append(f'type {b} = {a}'); T[b]=(b,b+lit[len(inst):]); level[b]=level[inst]
for t,r,m,gen in own:   # a method is declared through the type's name or an alias of it
    via=pick(al[t]) if t in al and not gen and P(.4) else t; body=f'return "{r}{t}"' if P(.6) else f'p := &x; _ = p; return "{r}{t}"'
    out.append(f'func (x {r}{via}{"[E]" if gen else ""}) {m}() string {{ {body} }}')
asks=[]
for t,(f,lit) in T.items():
    if t.startswith('lib.') or t[0] in 'ab': continue
    for m,w in (('Name','namer'),('Who','whoer'),('Get','getter')):
        asks+=[(f'{t}.{m} value',f'func() string {{ x := {lit}; var i {w} = x; return i.{m}() }}()'),(f'{t}.{m} pointer',f'func() string {{ x := {lit}; var i {w} = &x; return i.{m}() }}()'),(f'{t}.{m} call',f'func() string {{ x := {lit}; return x.{m}() }}()'),
          (f'{t}.{m} any',f'func() string {{ x := {lit}; i, ok := any(x).({w}); if !ok {{ return "no" }}; return i.{m}() }}()'),(f'{t}.{m} anyp',f'func() string {{ x := {lit}; i, ok := any(&x).({w}); if !ok {{ return "no" }}; return i.{m}() }}()')]
os.makedirs(name+'/lib',exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); open(name+'/lib/lib.go','w').write(LIB)
keep=list(enumerate(asks))
for _ in range(12):
    s='\n'.join(out)+'\n\n'; base=s.count('\n'); s+=''.join(f'func q{i}() string {{ return {x} }} // {h}\n' for i,(h,x) in keep)+'\nfunc main() {\n'+''.join(f'\tfmt.Println("q{i}", q{i}())\n' for i,_ in keep)+'}\n'
    open(name+'/main.go','w').write(s); said=subprocess.run(['go','build','-gcflags=-e','-o',os.devnull,'.'],cwd=name,capture_output=True,text=True).stderr
    if not said: break
    bad={int(x) for x in re.findall(r'main\.go:(\d+)',said)}; k=[x for j,x in enumerate(keep) if base+1+j not in bad]
    if len(k)==len(keep): sys.exit(said[:900])
    keep=k
print(name,len(keep),'questions')
