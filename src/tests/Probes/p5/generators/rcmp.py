# rcmp.py GO GO2 CS : token-wise, a token that differs between two runs of Go is a pointer
import sys,re,collections
rd=lambda f:open(f,errors='backslashreplace').read().split('\n')
T=lambda l:re.findall(r'0x[0-9a-fA-F]+|[0-9A-Za-z_.]+|.',l)
a,a2,b=map(rd,sys.argv[1:4]); c=collections.Counter();
if len(a)!=len(b): print('LINES',len(a),len(b))
for x,x2,y in zip(a,a2,b):
    if x==y: continue
    tx,t2,ty=T(x),T(x2),T(y)
    if len(tx)==len(ty)==len(t2) and all(p==q or p!=r for p,r,q in zip(tx,t2,ty)): continue
    n=next((i for i,(u,v) in enumerate(zip(tx,ty)) if u!=v and (i>=len(t2) or t2[i]==u)),0)
    c[x.split(' ')[1] if ' ' in x else '']+=1
    print('GO',x[:18],'..',''.join(tx[max(0,n-12):n+30])[:200]); print('CS',' '*18,'..',''.join(ty[max(0,n-12):n+30])[:200])
print(c)
