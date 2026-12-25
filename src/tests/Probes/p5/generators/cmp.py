import sys,collections
def rd(f):
    d=collections.OrderedDict();k=None
    for l in open(f,errors='replace'):
        if l.startswith('== '): k=l[3:].strip(); d[k]=[]
        elif k: d[k].append(l.rstrip('\n'))
    return d
a,b=rd(sys.argv[1]),rd(sys.argv[2]); loud=collections.Counter(); sil=collections.defaultdict(list)
for k in a:
    B=b.get(k,[])
    if a[k]==B: continue
    f,t=k.split(' ',1); p=[l for l in B if l.startswith('panic')]
    x=next(((i,p_,q) for i,(p_,q) in enumerate(zip(a[k],B)) if p_!=q),None)
    if p and (x is None or x[2].startswith('panic') or x[2].startswith('panic') ): loud[(t,p[0].split(' ',3)[-1][:110])]+=1
    else: sil[f].append((t,x,p[:1]))
print(len(a),'cases; loud',sum(loud.values()),'silent functions',len(sil))
for k,v in loud.most_common(12): print('  LOUD',v,k)
for f in sil:
    t,x,p=sil[f][0]; print('  SIL',f,[z[0] for z in sil[f]],str(x)[:260],str(p)[:90])
