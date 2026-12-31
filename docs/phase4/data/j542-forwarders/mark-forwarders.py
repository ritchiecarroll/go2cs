# mark-forwarders.py: the lines J542 changes in a tree, without a conversion. MethodHolderNames has two more, of a defined type's method set entries.
# mark-forwarders.py src/core prod; the same with test; and src/tests prod.
import os,re,sys,glob
root,kind=sys.argv[1:3]
A='MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough]'; N='MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod]'
G='MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough]'; H='MethodImplOptions.NoInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough, global::System.Security.DynamicSecurityMethod]'
body=re.compile(r'^\s*(?:\[[^\n]*?\] )*(?:/\*linkname\*/ )?internal static (?:unsafe )?partial [^\n]*?(\S+?⁔)(?:<[^(\n]*>)?\(/\*this\*/ ([^\n]*)',re.M)
fwd=re.compile(r'\(this ([^\n]*)=> (?:ref )?[^\n]*?\.(\S+?⁔)(?:<[^(\n]*>)?\(')
def recv(t): # the first parameter's type: up to the comma or parenthesis outside every bracket, less the parameter's name
    d=0
    for i,c in enumerate(t):
        if c in '<([': d+=1
        elif c in '>)]' or c==',':
            if d==0: return t[:i].rsplit(' ',1)[0].strip()
            if c!=',': d-=1
    return t.strip()
istest=lambda f:f.endswith('_test.cs') or f in('package_test_info.cs','go2cs_test_host.cs') or f.endswith('_test_info.cs')
def pkg(d):
    b=os.path.basename(d)
    return os.path.dirname(d) if re.fullmatch(r'(windows|linux|darwin)(-\w+)?|amd64|arm64',b) else d
bodies={}; infos=[]
for d,ds,fs in os.walk(root):
    ds[:]=[x for x in ds if x not in('bin','obj','Generated','testdata')]
    for f in fs:
        if not f.endswith('.cs') or f.endswith('.g.cs'): continue
        t=istest(f)
        if t!=(kind=='test'): continue
        p=os.path.join(d,f); b=open(p,encoding='utf-8',newline='').read(); q=pkg(d)
        if pkg(q)!=q: q=pkg(q)
        for m in body.finditer(b): bodies.setdefault(q,set()).add((m[1],recv(m[2])))
        if '⁔' in b and 'StackTraceHidden' in b and ('// <MethodForwarders>' in b): infos.append((p,q,b))
n=0
for p,q,b in infos:
    out=[]; c=0
    for l in b.split('\n'):
        if 'StackTraceHidden' in l and (A in l or G in l):
            m=fwd.search(l)
            if m and (m[2],recv(m[1])) in bodies.get(q,()): l=l.replace(A,N).replace(G,H); c+=1
        out.append(l)
    if c: open(p,'w',encoding='utf-8',newline='').write('\n'.join(out)); n+=c; print(c,os.path.relpath(p,root))
print(n,'lines')
