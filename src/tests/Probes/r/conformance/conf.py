# conf.py go|conv|build|run|report FROM TO: one stage over the programs FROM to TO of list.json (prep.py writes it).
# Reads GOROOT, PROBE_WORK (a work folder), GO2CS (the converter) and GO2CS_SRC (src of the tree with a built library).
import json,os,subprocess,sys,re,shutil,time
from concurrent.futures import ThreadPoolExecutor
R=os.environ['PROBE_WORK']; W=os.path.join(R,'w'); SRC=os.environ['GO2CS_SRC']; CONV=os.environ['GO2CS']
L=json.load(open(os.path.join(R,'list.json')))
st,a,b=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]); S=[x for x in L[a:b] if x['ok']]
env=dict(os.environ,GOTOOLCHAIN='local',GOFLAGS='-mod=mod',TMP=os.path.join(R,'tmp'),TEMP=os.path.join(R,'tmp'),DOTNET_CLI_TELEMETRY_OPTOUT='1',DOTNET_DbgEnableMiniDump='0')
env['PATH']=os.path.join(env['GOROOT'],'bin')+os.pathsep+env['PATH']; os.makedirs(env['TMP'],exist_ok=True)
GO=os.path.join(env['GOROOT'],'bin','go.exe')
RES=os.path.join(R,'res.json'); res=json.load(open(RES)) if os.path.exists(RES) else {}
def d(x): return os.path.join(W,x['name'])
def sh(c,cwd,t):
    t0=time.time()
    p=subprocess.Popen(c,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    try: o,e=p.communicate(timeout=t); rc=p.returncode
    except subprocess.TimeoutExpired:
        subprocess.run(['taskkill','/F','/T','/PID',str(p.pid)],capture_output=True); o,e=p.communicate(); rc='TIMEOUT'
    return dict(rc=rc,out=o.decode('utf-8','replace')[:200000],err=e.decode('utf-8','replace')[:200000],t=round(time.time()-t0,1))
def go(x):
    D=d(x); os.makedirs(D,exist_ok=True); open(os.path.join(D,x['name']+'.go'),'w',encoding='utf-8',newline='').write(x['src'])
    open(os.path.join(D,'go.mod'),'w',newline='').write(f"module {x['name'].replace('_','')}\n\ngo 1.26\n")
    g=[f for f in x['args'] if f.startswith('-gcflags')]
    os.makedirs(os.path.join(D,'gobin'),exist_ok=True); r=sh([GO,'build','-o',os.path.join(D,'gobin','prog.exe'),'.'],D,300)
    if r['rc']!=0: return dict(stage='build',**r)
    return dict(stage='run',**sh([os.path.join(D,'gobin','prog.exe')],D,60))
def conv(x):
    D=d(x)
    return sh([CONV,'-go2cspath',SRC,D],R,180)
def run(x):
    D=d(x); n=[f for f in os.listdir(D) if f.endswith('.csproj')]
    if not n: return None
    e=os.path.join(D,'bin','Release','net10.0',n[0][:-7]+'.exe')
    if not os.path.exists(e): return None
    return sh([e],D,30)
def save(): json.dump(res,open(RES,'w'))
if st in('go','conv','run'):
    f={'go':go,'conv':conv,'run':run}[st]
    T=S if st=='go' else [x for x in S if res.get(x['name'],{}).get('go',{}).get('stage')=='run' and res[x['name']]['go']['rc']==0]
    if st=='run': T=[x for x in T if res[x['name']].get('conv',{}).get('rc')==0]
    with ThreadPoolExecutor(1 if st=='conv' else 6 if st=='go' else 4) as p:
        for x,r in zip(T,p.map(f,T)): res.setdefault(x['name'],{})[st]=r
    save(); print(st,len(T),'done')
if st=='build':
    P=[]
    for x in S:
        D=d(x)
        if res.get(x['name'],{}).get('conv',{}).get('rc')!=0: continue
        if x['name'] in ('issue29264','issue29312'): continue  # 100 nested slices: csc never returns
        for f in os.listdir(D):
            if f.endswith('.csproj'): P.append(os.path.join(D,f))
    t=os.path.join(R,f'trav{a}.proj')
    open(t,'w').write('<Project><ItemGroup>'+''.join(f'<P Include="{p}"/>' for p in P)+'</ItemGroup><Target Name="Restore"><MSBuild Projects="@(P)" Targets="Restore" BuildInParallel="true" ContinueOnError="true" Properties="Restoring=1"/></Target><Target Name="Build"><MSBuild Projects="@(P)" Targets="Build" BuildInParallel="true" ContinueOnError="true"/></Target></Project>')
    for tg in('Restore','Build'):
        lg=os.path.join(R,f'{tg}{a}.log'); t0=time.time()
        r=subprocess.run(['dotnet','msbuild',t,'-t:'+tg,'-m:8','-nr:false','-v:q','-p:Configuration=Release',f'-p:go2csPath={SRC}\\','-nologo','-clp:NoSummary',f'-flp:logfile={lg};verbosity=quiet;errorsonly']+(['-p:BuildProjectReferences=false'] if tg=='Build' else []),env=env,cwd=R,capture_output=True,timeout=900)
        print(tg,'rc',r.returncode,len(P),'projects',round(time.time()-t0),'s')
    lg=open(os.path.join(R,f'Build{a}.log'),encoding='utf-8-sig',errors='replace').read().splitlines()
    for x in S:
        if x['name'] in res:
            E=sorted({l.strip() for l in lg if (os.sep+x['name']+os.sep) in l and 'error' in l}); res[x['name']]['build']=E
    save()
if st=='report':
    import collections
    c=collections.OrderedDict()
    for x in S:
        r=res.get(x['name'],{}); g=r.get('go')
        if not g: k='no-go'
        elif g['stage']=='build': k='go-build-fail'
        elif g['rc']!=0: k='go-fail'
        elif r['conv']['rc']!=0: k='refused/convfail'
        elif r.get('build'): k='nobuild'
        elif not r.get('run'): k='noexe'
        elif r['run']['rc']=='TIMEOUT': k='hang'
        elif r['run']['rc']==0 and r['run']['out']==g['out'] and r['run']['err'].replace('\r','')==g['err'].replace('\r',''): k='same'
        elif r['run']['rc']==0: k='differs'
        else: k='crash'
        c.setdefault(k,[]).append(x['name'])
    for k,v in c.items(): print(f'{k}: {len(v)}', '' if k=='same' else ' '.join(v))
