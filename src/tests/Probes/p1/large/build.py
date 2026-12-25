# build.py ROOT WORKERS: builds the projects of ROOT/order.txt (order.py), each alone, WORKERS at a time, a project after the
# ones it references. Restore the solution first. A project whose reference failed is skipped by name.
import re,os,subprocess,threading,time,sys
os.chdir(sys.argv[1]); W=int(sys.argv[2]); sys.setrecursionlimit(20000)
todo=open('order.txt').read().split(); allp=set(todo); refs={}; memo={}
def direct(p):
    if p not in refs:
        s=open(p,encoding='utf-8-sig').read() if os.path.exists(p) else ''; d=os.path.dirname(p)
        refs[p]={os.path.normpath(os.path.join(d,x.replace('\\','/'))) for x in re.findall(r'<ProjectReference Include="([^"]+)"',s) if '$(' not in x}
    return refs[p]
def closure(p):
    if p not in memo:
        memo[p]=set()
        for r in direct(p): memo[p]|={r}|closure(r)
    return memo[p]
need={p:closure(p)&allp for p in todo}; ok=set(); bad=set(); L=threading.Condition(); n=[0]
F='-c Debug --no-restore -p:BuildProjectReferences=false -m:1 -clp:ErrorsOnly'.split()+sys.argv[3:]
def work():
    while True:
        with L:
            p=next((p for p in todo if need[p]&bad or need[p]<=ok),None)
            if p is None:
                if not todo: return
                L.wait(3); continue
            todo.remove(p)
            if need[p]&bad: bad.add(p); print('SKIP',os.path.basename(p),flush=True); continue
        r=subprocess.run(['dotnet','build',p]+F,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
        with L:
            n[0]+=1; (bad if r.returncode else ok).add(p); print(n[0],'rc',r.returncode,time.strftime('%T'),os.path.basename(p),flush=True)
            if r.returncode: print('\n'.join(sorted({x for x in r.stdout.splitlines() if 'error ' in x})[:4]),flush=True)
            L.notify_all()
T=[threading.Thread(target=work) for _ in range(W)]
[t.start() for t in T]; [t.join() for t in T]; print('built',len(ok),'failed or skipped',len(bad)); sys.exit(1 if bad else 0)
