# order.py ROOT: writes ROOT/order.txt, the projects below ROOT whose assembly is not built yet, in the order of their references
import re,os,sys
os.chdir(sys.argv[1]); refs={}; size={}; order=[]; seen=set()
have={f for d,_,fs in os.walk('.') if '/bin' in d for f in fs if f.endswith('.dll')}
for t in ('pkg','src'):
    for d,ds,fs in os.walk(t):
        ds[:]=[x for x in ds if x not in ('bin','obj')]
        for f in fs:
            if f.endswith('.csproj') and os.path.exists(os.path.join(d,'package_info.cs')):
                p=os.path.join(d,f); s=open(p,encoding='utf-8-sig').read(); a=re.search(r'<AssemblyName>([^<]+)',s)
                refs[p]=({os.path.normpath(os.path.join(d,x.replace('\\','/'))) for x in re.findall(r'<ProjectReference Include="([^"]+)"',s) if '$(' not in x},(a.group(1).strip() if a else f[:-7])+'.dll' not in have)
def go(p):
    if p in seen or p not in refs: return
    seen.add(p)
    for r in sorted(refs[p][0]): go(r)
    if refs[p][1]: order.append(p)
sys.setrecursionlimit(20000)
for p in sorted(refs): go(p)
open('order.txt','w').write(''.join(p+'\n' for p in order)); print(len(refs),'projects,',len(order),'to build')
