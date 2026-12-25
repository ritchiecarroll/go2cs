# errf.py PROG DIR BLD : errors by C# function / generated file
import re,sys,glob,os,collections
S,p,d,b=sys.argv[1:5]; out=collections.OrderedDict()
src={os.path.basename(f):open(f,errors='replace').read().split('\n') for f in glob.glob(f'{S}/{p}/{d}/src/example.com/*/*.cs')}
for l in open(f'{S}/{p}/{b}',errors='replace'):
    m=re.search(r'([^/\\]*?\.cs)\((\d+),(\d+)\): error (CS\d+): (.*?) \[',l)
    if not m: continue
    f,n,_,c,t=m.groups(); n=int(n); where=f
    if f in src:
        k=n-1
        while k>=0 and not re.match(r'(internal|public) static .*\(',src[f][k]): k-=1
        where=re.sub(r'.* (\w+)\(.*',r'\1',src[f][k].split('(')[0]+'('); t=src[f][n-1].strip()[:110]
    out[(where,c,t[:150])]=1
for k in out: print(*k)
