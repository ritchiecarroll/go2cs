# fz.py SEED UNITS : what is wrong now, and which of it is right in 1.26.11.1
import re,subprocess,sys,os,shutil,collections
os.environ['DOTNET_ROOT']='/root/.dotnet'
S='/tmp/claude-0/s/493993953219/scratchpad/c1'; H=S+'/h'; seed,units=int(sys.argv[1]),int(sys.argv[2]); GEN=sys.argv[3] if len(sys.argv)>3 else 'gen.py'; PF={'gen.py':'fz'}.get(GEN,GEN[:-3])
UN=re.compile(r'(?:unit|T|Box|q)(\d+)_|unit(\d+)\b')
def sh(c): return subprocess.run(['bash','-c',c],capture_output=True,text=True,errors='replace').stdout
def attr(line,name,v):
    m=re.match(r'(.*?\.cs)\((\d+),\d+\): (.*)',line)
    msg=m[3] if m else line
    found=[int(a or b) for a,b in UN.findall(line)]
    if m and os.path.exists(m[1]) and 'package_info' not in m[1]:
        L=open(m[1],encoding='utf-8-sig',errors='replace').read().splitlines()
        for i in range(min(int(m[2]),len(L))-1,-1,-1):
            k=re.findall(r'\bunit(\d+)\(\)|\bT(\d+)_\d',L[i])
            if k: return int(k[0][0] or k[0][1]),msg
    return (found[0] if found else None),msg
def run(v,only,tag):
    bad={}; only=set(only); name=f'{PF}{tag}{seed}'
    for it in range(12):
        if not only: break
        d=f'{H}/src/{name}'; 
        for x in (d,f'{H}/out-{v}/{name}'): shutil.rmtree(x,ignore_errors=True)
        sh(f'python3 -I {S}/fz/{GEN} {seed} {units} {d} {name} {",".join(map(str,sorted(only)))}; . {S}/env.sh; cd {d}; gofmt -w . ; go run . > {H}/log/{name}.go 2>{H}/log/{name}.goerr')
        sh(f'cd {H}; export DOTNET_ROOT=/root/.dotnet; rm -f log/{name}.{v}.*; bash conv.sh {v} {name} {d}; bash build.sh {v} {name} 2')
        errs=open(f'{H}/log/{name}.{v}.err').read().splitlines() if os.path.exists(f'{H}/log/{name}.{v}.err') else ['NO BUILD']
        ce=[l for l in open(f'{H}/log/{name}.{v}.conv',errors='replace') if 'error GO2CS' in l or 'panic' in l]
        if errs:
            got=0
            for l in errs:
                u,msg=attr(l,name,v)
                if u in only: bad.setdefault(u,[]).append(msg); got+=1
            for u in list(bad): only.discard(u)
            if not got: print(f'  {v}: UNATTRIBUTED',ce[:2],errs[:3]); return bad,None
            continue
        b=sh(f'find {H}/out-{v}/{name}/.artifacts/bin -name {name} -type f').split()[0]
        p=subprocess.run(['timeout','120',b],capture_output=True); 
        open(f'{H}/log/{name}.{v}.out','wb').write(p.stdout+p.stderr)
        sp=lambda s:(lambda D:[D[(re.match(r'u(\d+):',l) or [0,-1])[1]].append(l) for l in s.splitlines()] and D or D)(collections.defaultdict(list))
        G=sp(open(f'{H}/log/{name}.go').read()); C=sp((p.stdout+p.stderr).decode(errors='replace'))
        if p.returncode: print(f'  {v}: exit {p.returncode}',C.get(-1,[])[:4])
        for u in sorted(only):
            a,c=G[str(u)],C[str(u)]
            if a!=c:
                i=next((i for i in range(min(len(a),len(c))) if a[i]!=c[i]),min(len(a),len(c)))
                x,y=(a+['<none>'])[min(i,len(a))],(c+['<none>'])[min(i,len(c))]
                j=next((j for j in range(min(len(x),len(y))) if x[j]!=y[j]),0); bad[u]=[f'OUTPUT line {i}: Go …{x[max(0,j-60):j+80]}  C# …{y[max(0,j-60):j+80]}']
        return bad,only
    return bad,only
bad,_=run('day',range(units),'n')
print(f'seed {seed}: {units} units, wrong now: {sorted(bad)}')
if bad:
    old,_=run('old',bad,'o')
    for u in sorted(bad):
        st='OLD RED ' if u in old else '*** RIGHT IN 1.26.11.1 ***'
        print(f'  u{u} {st} now: {bad[u][0][:330]}'); 
        if u in old: print(f'       old: {old[u][0][:200]}')
