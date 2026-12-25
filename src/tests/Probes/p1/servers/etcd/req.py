# usage: req.py OUTFILE -- CMD...   starts one node, sends the requests, writes the answers, stops it
import sys,subprocess,json,time,base64,urllib.request,urllib.error,os,shutil,signal,re
out=sys.argv[1]; cmd=sys.argv[3:]
here=os.path.dirname(os.path.abspath(__file__)); data=here+'/data-'+os.path.basename(out)
shutil.rmtree(data,ignore_errors=True)
P=os.environ.get('EP','23790'); Q=str(int(P)+1); U='http://127.0.0.1:'+P; W='http://127.0.0.1:'+Q
b=lambda s:base64.b64encode(s.encode()).decode()
log=open(out+'.log','wb')
p=subprocess.Popen(cmd+['--name','n1','--data-dir',data,'--quota-backend-bytes=500000000','--listen-client-urls',U,'--advertise-client-urls',U,
 '--listen-peer-urls',W,'--initial-advertise-peer-urls',W,'--initial-cluster','n1='+W],stdout=log,stderr=log)
def req(path,body=None,tok=None):
    h={'Content-Type':'application/json'}
    if tok: h['Authorization']=tok
    r=urllib.request.Request(U+path,data=None if body is None else json.dumps(body).encode(),headers=h)
    try:
        with urllib.request.urlopen(r,timeout=60) as x: return x.status,x.read().decode()
    except urllib.error.HTTPError as e: return e.code,e.read().decode()
t0=time.time()
while True:
    try:
        s,t=req('/health')
        if s==200: break
    except Exception: pass
    if p.poll() is not None or time.time()-t0>180: print('NOT HEALTHY',p.poll()); sys.exit(1)
    time.sleep(.2)
print('healthy after %.1fs'%(time.time()-t0))
f=open(out,'w')
def do(path,body=None,tok=None,hide=False):
    s,t=req(path,body,tok)
    if hide: t=re.sub(r'"token":"[^"]*"','"token":"T"',t)
    f.write('%s %s\n  %s %s\n'%(path,json.dumps(body),s,t.strip())); return t
do('/health'); do('/version')
K='/v3/kv/'
for i in range(3): do(K+'put',{'key':b('k%d'%i),'value':b('v%d'%i)})
do(K+'put',{'key':b('k0'),'value':b('w0'),'prev_kv':True})
do(K+'range',{'key':b('k0')}); do(K+'range',{'key':b('k'),'range_end':b('l'),'sort_order':'DESCEND'})
do(K+'range',{'key':b('k'),'range_end':b('l'),'limit':2}); do(K+'range',{'key':b('k'),'range_end':b('l'),'count_only':True})
do(K+'txn',{'compare':[{'key':b('k1'),'target':'VALUE','value':b('v1')}],'success':[{'requestPut':{'key':b('t'),'value':b('yes')}}],'failure':[{'requestRange':{'key':b('k1')}}]})
do(K+'txn',{'compare':[{'key':b('k1'),'target':'VERSION','version':'9'}],'success':[{'requestPut':{'key':b('t'),'value':b('no')}}],'failure':[{'requestRange':{'key':b('k1')}}]})
do(K+'deleterange',{'key':b('k2'),'prev_kv':True}); do(K+'compaction',{'revision':'4'}); do(K+'range',{'key':b('k0'),'revision':'2'})
do(K+'put',{'value':b('x')})
do('/v3/lease/grant',{'TTL':'600','ID':'77'}); do(K+'put',{'key':b('L'),'value':b('l'),'lease':'77'})
do('/v3/lease/timetolive',{'ID':'77','keys':True}); do('/v3/lease/revoke',{'ID':'77'}); do(K+'range',{'key':b('L')})
do('/v3/cluster/member/list',{}); M='/v3/maintenance/'
t=json.loads(req(M+'status',{})[1])
for k in('dbSize','dbSizeInUse','raftIndex','raftAppliedIndex'): t.pop(k,None)
f.write('status %s\n'%json.dumps(t,sort_keys=True))
do(M+'hash',{}); do(M+'alarm',{'action':'GET'}); do(M+'defragment',{})
A='/v3/auth/'
do(A+'user/add',{'name':'root','password':'pw'}); do(A+'role/add',{'name':'root'}); do(A+'user/grant',{'user':'root','role':'root'})
do(A+'enable',{}); do(A+'authenticate',{'name':'root','password':'no'}); tk=json.loads(req(A+'authenticate',{'name':'root','password':'pw'})[1])['token']
do(A+'authenticate',{'name':'root','password':'pw'},hide=True); do(K+'range',{'key':b('k0')}); do(K+'range',{'key':b('k0')},tok=tk)
names=sorted({l.split('{')[0].split(' ')[0] for l in req('/metrics')[1].splitlines() if l and l[0]!='#'})
f.write('metrics %d %s\n'%(len(names),' '.join(names)))
p.send_signal(signal.SIGTERM); rc=p.wait(60); f.write('exit %s\n'%rc); f.close(); shutil.rmtree(data,ignore_errors=True)
