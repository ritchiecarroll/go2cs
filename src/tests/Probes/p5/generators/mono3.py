# mono.py SEED N DIR TYPE MUT INIT : ggen's program with its type parameters written out
import subprocess,sys,re,glob,os
seed,n,d,ty,mut,init=sys.argv[1:7]; here=os.path.dirname(os.path.abspath(__file__))
subprocess.run([sys.executable,here+'/ggen3.py',seed,n,d],check=True)
for f in glob.glob(d+'/*.go'):
    s=open(f).read()
    if f.endswith('main.go'):
        i=s.index('	mi := func');
        s=s[:i]+mut+''.join('\n\trun("f%d %s", func() { show("ret", f%d(%s, mm)) })'%(k,ty.replace('"',"'"),k,init) for k in range(int(n)))+'\n}\n'
    s=re.sub(r'\b(D1|Em|S1|S2)\[T\]',r'\1',s); s=re.sub(r'\[T any, W any\]','[W any]',s); s=s.replace('[T any]','')
    s=re.sub(r'\bT\b',ty,s)
    open(f,'w').write(s)
