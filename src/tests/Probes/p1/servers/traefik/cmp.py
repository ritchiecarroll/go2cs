# cmp.py OUT -- CMD...
import sys,subprocess,threading,http.server,http.client,time,json,gzip,hashlib,signal,os,re
out=sys.argv[1]; cmd=sys.argv[3:]; here=os.path.dirname(os.path.abspath(__file__))
def backend(port,name):
    class H(http.server.BaseHTTPRequestHandler):
        protocol_version='HTTP/1.1'
        def log_message(s,*a): pass
        def do(s):
            n=int(s.headers.get('Content-Length') or 0); body=s.rfile.read(n) if n else b''
            if s.headers.get('Transfer-Encoding')=='chunked':
                while True:
                    k=int(s.rfile.readline().strip() or b'0',16); body+=s.rfile.read(k); s.rfile.readline()
                    if k==0: break
            hs=sorted('%s: %s'%(k,v) for k,v in s.headers.items() if k.lower() not in('x-real-ip','x-forwarded-server'))
            t='%s %s %s\n%s\nbody %d %s\n'%(name,s.command,s.path,'\n'.join(hs),len(body),hashlib.sha256(body).hexdigest()[:12])
            b=t.encode()+(b'x'*4000 if '/gz' in s.path else b'')
            s.send_response(200); s.send_header('Content-Type','text/plain'); s.send_header('Content-Length',str(len(b))); s.end_headers()
            if s.command!='HEAD': s.wfile.write(b)
        do_GET=do_PUT=do_POST=do_HEAD=do_DELETE=do
    v=http.server.ThreadingHTTPServer(('127.0.0.1',port),H); threading.Thread(target=v.serve_forever,daemon=True).start()
backend(18081,'one'); backend(18082,'two')
log=open(out+'.log','wb')
p=subprocess.Popen(cmd+['--entrypoints.web.address=127.0.0.1:18080','--entrypoints.traefik.address=127.0.0.1:18090','--providers.file.filename='+here+'/dyn.yml','--api.insecure=true','--metrics.prometheus=true','--ping=true','--accesslog=true','--log.level=INFO','--global.checknewversion=false','--global.sendanonymoususage=false'],stdout=log,stderr=log,cwd=here)
f=open(out,'w'); N=[0]
def req(m,path,h={},body=None,port=18080):
    c=http.client.HTTPConnection('127.0.0.1',port,timeout=90); c.request(m,path,body=body,headers=h); r=c.getresponse(); d=r.read(); c.close(); return r,d
def do(m,path,h={},body=None,port=18080,show=True):
    r,d=req(m,path,h,body,port)
    if r.getheader('Content-Encoding')=='gzip': d=gzip.decompress(d); 
    hs=sorted('%s: %s'%(k,v) for k,v in r.getheaders() if k not in('Date',) and not(k=='X-Retry-In') and not(k=='Retry-After') and not (k=='Content-Length' and r.getheader('Content-Encoding')))
    f.write('%s %s %s\n  %d %s\n'%(m,path,h,r.status,' | '.join(hs))); 
    if show: f.write('  '+d.decode(errors='replace')[:6000].replace('\n','\n  ')+'\n')
t0=time.time()
while True:
    try:
        if req('GET','/ping',port=18090)[0].status==200 and req('GET','/a/x')[0].status==200: break
    except Exception: pass
    if p.poll() is not None or time.time()-t0>240: print('NOT UP',p.poll()); sys.exit(1)
    time.sleep(.3)
print('up after %.1fs'%(time.time()-t0))
do('GET','/a/1?x=1&y=%20z'); do('HEAD','/a/2'); do('POST','/a/3',{'Content-Type':'text/x'},b'hello'); do('GET','/none')
do('GET','/zz',{'Host':'x.example'}); do('PUT','/m',body=b'm'); do('GET','/m'); do('GET','/r/12'); do('GET','/r/ab')
do('GET','/auth/a'); do('GET','/auth/a',{'Authorization':'Basic dTpwdw=='}); do('GET','/auth/a',{'Authorization':'Basic dTp4'}); do('GET','/auth/a',{'Authorization':'Basic dTpteVBhc3N3b3Jk'})
do('GET','/old/7'); do('GET','/gz/1',{'Accept-Encoding':'gzip'}); do('GET','/gz/1'); do('GET','/s/abc'); do('GET','/n?k=v'); do('GET','/n',{'X-K':'v'})
for i in range(8): do('GET','/w/%d'%i)
for i in range(4): do('GET','/rate')
do('GET','/dead'); do('GET','/a/../r/5'); do('GET','/a/%2e%2e/x')
do('POST','/a/big',body=bytes(range(256))*12288)
time.sleep(3)
for u in('/api/overview','/api/version','/api/entrypoints','/api/http/routers','/api/http/services','/api/http/middlewares','/api/http/routers/path@file','/api/http/routers/none@file','/api/rawdata'):
    r,d=req('GET',u,port=18090); j=re.sub(r'"startDate": "[^"]*"','"startDate":"T"',json.dumps(json.loads(d),sort_keys=True,indent=1)) if d.strip()[:1] in(b'{',b'[') else d.decode()
    f.write('%s %d\n%s\n'%(u,r.status,j))
r,d=req('GET','/metrics',port=18090); f.write('metrics '+' '.join(sorted({l.split('{')[0].split(' ')[0] for l in d.decode().splitlines() if l and l[0]!='#'}))+'\n')
do('GET','/dashboard/',port=18090,show=False)
p.send_signal(signal.SIGTERM); rc=p.wait(60); f.write('exit %s\n'%rc); f.close()
