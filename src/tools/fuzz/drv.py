# drv.py GEN SEED UNITS : both releases build every unit they can; a line of Go's output that 1.26.11.1 has and the day's packages have not is a find.
import re,subprocess,sys,os,shutil,collections,difflib
os.environ['DOTNET_ROOT']='/root/.dotnet'
S='/tmp/claude-0/s/493993953219/scratchpad/c1'; H=S+'/h'; GEN,seed,units=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]); PF={'gen.py':'fz'}.get(GEN,GEN[:-3])
UN=re.compile(r'(?:unit|T|Box|q)(\d+)_|unit(\d+)\b')
def sh(c): return subprocess.run(['bash','-c',c],capture_output=True,text=True,errors='replace').stdout
def attr(line):
    m=re.match(r'(.*?\.cs)\((\d+),\d+\): (.*)',line); msg=m[3] if m else line
    if m and m[1].endswith('.g.cs') and UN.search(m[3]): f=[int(a or b) for a,b in UN.findall(m[3])]; return f[0],msg
    if m and os.path.exists(m[1]) and 'package_info' not in m[1]:
        L=open(m[1],encoding='utf-8-sig',errors='replace').read().splitlines()
        for i in range(min(int(m[2]),len(L))-1,-1,-1):
            k=re.findall(r'\bunit(\d+)\(\)|\bT(\d+)_\d',L[i])
            if k: return int(k[0][0] or k[0][1]),msg
    f=[int(a or b) for a,b in UN.findall(line)]; return (f[0] if f else None),msg
LOG=[]
def split(s):
    D=collections.defaultdict(list)
    for l in s.splitlines():
        m=re.match(r'u(\d+):',l)
        if m: D[int(m[1])].append(l)
    return D
def run(v):
    bad={}; seen=set(); only=set(range(units)); name=f'{PF}{v[0]}{seed}'; un=0
    for it in range(30):
        if not only: return bad,{},{}
        d=f'{H}/src/{name}'
        for x in (d,f'{H}/out-{v}/{name}'): shutil.rmtree(x,ignore_errors=True)
        sh(f'python3 -I {S}/fz/{GEN} {seed} {units} {d} {name} {",".join(map(str,sorted(only)))}; . {S}/env.sh; cd {d}; gofmt -w . ; go run . > {H}/log/{name}.go 2>{H}/log/{name}.goerr')
        sh(f'cd {H}; export DOTNET_ROOT=/root/.dotnet; rm -f log/{name}.{v}.*; bash conv.sh {v} {name} {d}; bash build.sh {v} {name} 2')
        ep=f'{H}/log/{name}.{v}.err'; errs=open(ep).read().splitlines() if os.path.exists(ep) else ['NO BUILD']
        if errs:
            got=0
            for l in errs:
                u,msg=attr(l)
                if u in only: bad.setdefault(u,[]).append(msg); got+=1
            only-=set(bad); LOG.append((v,it,sorted((u,m[0][:110]) for u,m in bad.items() if u not in seen))); seen|=set(bad)
            if not got:
                conv=[l.strip() for l in open(f'{H}/log/{name}.{v}.conv',errors='replace') if 'error GO2CS' in l or 'panic' in l]
                print(f'  {v}: UNATTRIBUTED',conv[:2],[e[-200:] for e in errs[:2]]); return bad,None,None
            continue
        b=sh(f'find {H}/out-{v}/{name}/.artifacts/bin -name {name} -type f').split()[0]
        p=subprocess.run(['timeout','120',b],capture_output=True); t=(p.stdout+p.stderr).decode(errors='replace').replace(name,'MOD')
        if p.returncode: print(f'  {v}: exit {p.returncode}',t[-300:])
        open(f'{H}/log/{name}.{v}.out','w').write(t)
        return bad,split(open(f'{H}/log/{name}.go').read().replace(name,'MOD')),split(t)
    return bad,None,None
def hit(G,C): return {i+k for a,b,n in difflib.SequenceMatcher(None,G,C,autojunk=False).get_matching_blocks() for i in [a] for k in range(n)}
V=os.environ.get('DRV','day')
db,dg,dc=run(V); ob,og,oc=run('old')
open(S+f'/fz/drv.{PF}{seed}.log','w').write('\n'.join(map(str,LOG)))
if None in (dg,og): print(f'seed {seed}: NOT MEASURED'); sys.exit()
both=[u for u in range(units) if u not in db and u not in ob]; tot=w=ow=0; F=[]
for u in both:
    G=dg[u]; a,b=hit(G,dc[u]),hit(G,oc[u]); tot+=len(G); w+=len(G)-len(a); ow+=len(G)-len(b)
    r=sorted(b-a)
    if r: F.append((u,r,G))
print(f'{GEN} seed {seed}: units {units}, day builds {units-len(db)}, old builds {units-len(ob)}, both {len(both)}: {tot} lines, wrong day {w} old {ow}, REGRESSED {sum(len(r) for _,r,_ in F)}')
for u in sorted(set(db)-set(ob)): print(f'  *** u{u} BUILT IN OLD: {db[u][0][:300]}')
for u,r,G in F:
    print(f'  *** u{u} {len(r)} lines'); k=0; R=set(r)
    for op,a,b,c,d in difflib.SequenceMatcher(None,G,dc[u],autojunk=False).get_opcodes():
        if op!='equal' and R&set(range(a,b)):
            k+=1
            if k>3: break
            for x in G[a:min(b,a+4)]: print('      Go  '+x[:240])
            for x in dc[u][c:min(d,c+4)]: print('      day '+x[:240])
open(S+f'/fz/drv.{PF}{seed}.log','w').write('\n'.join(map(str,LOG)))
for u in db: 
    if u in ob: print(f'  - u{u} day: {db[u][0][:150]}')
if os.environ.get('SHOWDAY'):
    k=0
    for u in range(units):
        if u in db: continue
        G,D=dg[u],dc[u]; ok=hit(G,D); miss=[G[i] for i in range(len(G)) if i not in ok]; ok2=hit(D,G); ext=[D[i] for i in range(len(D)) if i not in ok2]
        if miss:
            print(f'  ~~~ u{u} day differs in {len(miss)}'); 
            for a,b in list(zip(miss,ext+['-']*len(miss)))[:3]: print('      Go ',a[:300]); print('      day',b[:300]); k+=1
