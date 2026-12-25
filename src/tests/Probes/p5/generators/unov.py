import re,sys,glob
n=0
def f(m):
    global n; n+=1; i,a,b,r=m.groups()
    # split r at top-level comma
    d=0
    for k,c in enumerate(r):
        if c in '([{': d+=1
        if c in ')]}': d-=1
        if c==',' and d==0: break
    x,y=r[:k],r[k+1:].strip()
    return f'{i}{a} = {x}\n{i}{b} = {y}'
for p in glob.glob(sys.argv[1]+'/g*.go'):
    s=open(p).read(); s=re.sub(r'(?m)^(\t+)([^\s,]+), (\2\.X) = (.*)$',f,s); open(p,'w').write(s)
print(n)
