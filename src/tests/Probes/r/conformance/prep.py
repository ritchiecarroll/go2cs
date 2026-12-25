# Lists $GOROOT/test/fixedbugs/issue*.go whose first directive is "// run", ascending by number, and applies the
# file's build constraint for windows/amd64/gc/cgo. Writes list.json.
import os,re,json,collections
T=os.path.join(os.environ['GOROOT'],'test','fixedbugs'); WORK=os.environ['PROBE_WORK']
tags={'windows','amd64','gc','cgo'}|{f'go1.{i}' for i in range(1,27)}
def ev(e):
    e=re.sub(r'[A-Za-z_][\w.]*',lambda m:str(m.group(0) in tags),e).replace('&&',' and ').replace('||',' or ').replace('!',' not ')
    return eval(e)
out=[];why=collections.Counter()
for f in os.listdir(T):
    m=re.match(r'issue(\d+)(\w*)\.go$',f)
    if not m: continue
    s=open(os.path.join(T,f),encoding='utf-8',errors='replace').read()
    c=None; act=None
    for l in s.splitlines():
        if l.startswith('//go:build'): c=c or l[10:].strip()
        elif l.startswith('//') and act is None: act=l[2:].strip()
        elif l.startswith('package'): break
    act=act or 'none'
    a=act.split() or ['none']
    if a[0]!='run': why[a[0]]+=1; continue
    ok=c is None or ev(c)
    out.append(dict(n=int(m.group(1)),name=f[:-3],args=a[1:],build=c,ok=bool(ok),out=os.path.exists(os.path.join(T,f[:-3]+'.out')),lines=s.count('\n'),src=s))
out.sort(key=lambda x:(x['n'],x['name']))
json.dump(out,open(os.path.join(WORK,'list.json'),'w'))
print(len(out),'run;',sum(not x['ok'] for x in out),'constrained out;',sum(x['out'] for x in out),'with .out'); print(why.most_common(12))
print([ (x['name'],x['args']) for x in out if x['args']][:40]); print([ (x['name'],x['build']) for x in out if x['build']][:60])
print(out[0]['name'],out[100]['name'],out[228]['name'],out[-1]['name'])
