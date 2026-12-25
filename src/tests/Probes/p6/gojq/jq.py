# jq.py <go exe> <native exe> : every case of gojq's cli/test.yaml, both programs
import yaml,subprocess,sys,time
from concurrent.futures import ThreadPoolExecutor
import os
D=os.environ['WORK']+'/src/gojq/cli'
T=yaml.safe_load(open(D+'/test.yaml'))
def run(e,t):
    env={'PATH':'/usr/bin:/bin','HOME':'/nohome','TZ':'UTC'}
    for x in t.get('env') or []: k,_,v=x.partition('='); env[k]=v
    try: p=subprocess.run([e]+[str(a) for a in t.get('args') or []],input=str(t.get('input') or '').encode(),capture_output=True,cwd=D,env=env,timeout=60); return p.returncode,p.stdout,p.stderr
    except subprocess.TimeoutExpired: return 'timeout',b'',b''
def one(t): return t,run(sys.argv[1],t),run(sys.argv[2],t)
s=time.time(); bad=[]
with ThreadPoolExecutor(3) as x: R=list(x.map(one,T))
for t,g,n in R:
    if g!=n: bad.append(t['name']); print('DIFF',t['name'],t.get('args'),'\n  go ',g,'\n  c# ',n)
print(f"cases {len(R)} equal {len(R)-len(bad)} differ {len(bad)} rc0 {sum(g[0]==0 for _,g,_ in R)} {time.time()-s:.0f}s")
