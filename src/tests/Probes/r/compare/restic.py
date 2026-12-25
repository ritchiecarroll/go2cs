# restic-cmp.py <go exe> <C# dll> <work dir>: each program writes a repository; both read, check, restore and prune both of them
import sys,os,re,random,shutil,subprocess,time
sys.stdout.reconfigure(encoding='utf-8')
go,dll,W=map(os.path.abspath,sys.argv[1:4]); P={'go':[go],'cs':[dll] if dll.endswith('.exe') else ['dotnet',dll]}
shutil.rmtree(W,ignore_errors=True); os.makedirs(W); src=os.path.join(W,'data'); r=random.Random(7)
def put(n,b):
    f=os.path.join(src,n); os.makedirs(os.path.dirname(f),exist_ok=True); open(f,'wb').write(b)
put('empty.txt',b''); put('a/hello.txt',b'hello\r\n'*50); put('a/b/c/deep.bin',r.randbytes(3_000_000)); put('big.bin',r.randbytes(9_000_000)+bytes(4_000_000)); put('dup.bin',r.randbytes(1)*0+open(os.path.join(src,'big.bin'),'rb').read()); put('\u00e9 \u4e16 name.txt','\u00fcber'.encode()); put('text.log',b''.join(b'line %d\n'%i for i in range(200000)))
for i in range(300): put(f'many/{i%10}/f{i}.dat',r.randbytes(r.randrange(0,5000)))
def tree(d): return {os.path.relpath(os.path.join(p,f),d):open(os.path.join(p,f),'rb').read() for p,_,F in os.walk(d) for f in F}
def run(who,repo,*a,inp=None):
    env=dict(os.environ,RESTIC_PASSWORD='probe-only',RESTIC_REPOSITORY=os.path.join(W,'repo-'+repo),RESTIC_CACHE_DIR=os.path.join(W,'cache-'+who),RESTIC_PROGRESS_FPS='0.01',TZ='UTC'); t=time.time()
    try: p=subprocess.run(P[who]+list(a),cwd=W,env=env,input=inp,stdin=None if inp is not None else subprocess.DEVNULL,capture_output=True,timeout=900); return p.returncode,p.stdout.decode('utf-8','replace'),p.stderr.decode('utf-8','replace'),time.time()-t
    except subprocess.TimeoutExpired: return 'TIMEOUT','','',900
bad=0; n=0
def ok(name,c,more=''):
    global bad,n; n+=1
    if not c: bad+=1; print('DIFFERS',name,more[:900])
def mask(s): return re.sub(r'\d+:\d\d(:\d\d)?|in \d\S*|\d+(\.\d+)?m?s\b|took \S+','T',s)
for w in P:
    for step,a in (('init',['init']),('backup1',['backup','data','--host','h','--tag','one'])):
        c,o,e,t=run(w,w,*a); print(f'{w} {step} rc={c} {t:.1f}s'); ok(f'{w} {step}',c==0,o+e)
put('a/hello.txt',b'changed'); os.remove(os.path.join(src,'many','0','f0.dat')); put('new.txt',b'new')
for w in P:
    c,o,e,t=run(w,w,'backup','data','--host','h','--tag','two'); print(f'{w} backup2 rc={c} {t:.1f}s',re.findall(r'(?:Files|Dirs):.*|Added.*',o)); ok(f'{w} backup2',c==0,o+e)
    c,o,e,t=run(w,w,'backup','--stdin','--stdin-filename','in.txt','--host','h',inp=b'from stdin\n'*1000); ok(f'{w} stdin',c==0,o+e)
want=tree(src)
for repo in P:
    R={}
    for w in P:
        c,o,e,t=run(w,repo,'snapshots','--json'); R[w]=o; ok(f'snapshots {w} of {repo}',c==0,e)
        c,o,e,t=run(w,repo,'check','--read-data'); print(f'{w} checks {repo}: rc={c} {t:.1f}s'); ok(f'check {w} of {repo}',c==0 and 'no errors were found' in o,o+e)
        tg=os.path.join(W,f'out-{repo}-{w}'); c,o,e,t=run(w,repo,'restore','latest','--tag','two','--target',tg); print(f'{w} restores {repo}: rc={c} {t:.1f}s'); got=[p for p,_,_ in os.walk(tg) if os.path.basename(p)=='data']
        ok(f'restore {w} of {repo}',c==0 and got and tree(got[0])==want,o+e)
    ok(f'snapshots json of {repo}',R['go']==R['cs'],R['go']+'\n'+R['cs'])
    import json; ids=[s['id'] for s in json.loads(R['go'])]; print(repo,'snapshots',len(ids))
    for a in (['snapshots'],['snapshots','--group-by','tags'],['ls','latest','--tag','two'],['ls','-l',ids[0]],['ls','--json',ids[0]],['diff',ids[0],ids[1]],['diff','--json',ids[0],ids[1]],['stats'],['stats','--mode','raw-data'],['stats','--mode','files-by-contents','--json'],['find','hello.txt'],['find','--json','*.bin'],['dump',ids[2],'/in.txt'],['list','snapshots'],['list','index'],['list','packs'],['list','blobs'],['cat','config'],['cat','snapshot',ids[0]],['cat','masterkey'],['tag','--add','x',ids[0]],['nope'],['ls','ffffffff'],['restore'],['--help'],['backup','--help'],['key','list'],['forget','--keep-last','1','--dry-run'],['check','--json'],['unlock'],['version']):
        A=run('go',repo,*a); 
        if a[0]=='tag': ok(f'tag of {repo}',A[0]==0,A[2]); ids=[s['id'] for s in json.loads(run('go',repo,'snapshots','--json')[1])]; continue
        B=run('cs',repo,*a); S=(lambda s:'\n'.join(sorted(s.split('\n')))) if a[0] in('list','find','forget') or '--group-by' in a else (lambda s:s)
        ok(f'{a} of {repo}',(A[0],S(mask(A[1])),mask(A[2]))==(B[0],S(mask(B[1])),mask(B[2])),f'{A[0]} {B[0]}\n--go {mask(A[1])[-300:]} {mask(A[2])[-200:]}\n--cs {mask(B[1])[-300:]} {mask(B[2])[-200:]}')
for repo,w in (('go','cs'),('cs','go')):
    for x,a in ((w,['forget','--keep-last','1','--prune']),(repo,['check','--read-data'])):
        c,o,e,t=run(x,repo,*a); print(f'{x} {a[0]} on {repo}: rc={c} {t:.1f}s'); ok(f'{x} {a} on {repo}',c==0,o+e)
    tg=os.path.join(W,f'last-{repo}'); c,o,e,t=run(repo,repo,'restore','latest','--path',src,'--target',tg); got=[p for p,_,_ in os.walk(tg) if os.path.basename(p)=='data']; ok(f'restore after prune {repo}',c==0 and got and tree(got[0])==want,o+e)
c1=run('go','go','snapshots','--password-command','nope')[0]; c2=run('cs','go','snapshots','--password-command','nope')[0]; ok('wrong password command',c1==c2,f'{c1} {c2}')
print(n,'comparisons;',n-bad,'same or good;',bad,'not')
