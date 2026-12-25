# dl.py NAME V [skip-regex] : every differing line, grouped by op and shape, lengths masked
import sys,re,collections
n,v=sys.argv[1:3]; L=__import__('os').environ['PROBES_WORK']+'/log/'
def rd(p):
  d=collections.OrderedDict()
  for l in open(p,errors='replace'):
    k,_,r=re.sub(r'(t\d)-(new|old)/one',r'\1/one',l.rstrip('\n')).partition(' '); d.setdefault(k,[]).append(r)
  return d
g,c=rd(f'{L}{n}.go.out'),rd(f'{L}{n}-{v}.out'); m=lambda s:re.sub(r'0x[0-9a-f]+','0x?',re.sub(r'\[(\d+|\?)\]','[#]',s)); G=collections.defaultdict(list); only=0
for k in c:
  if k in g and g[k]!=c[k]:
    d=[(a,b) for a,b in zip(g[k],c[k]) if re.sub(r'0x[0-9a-f]+','',a)!=re.sub(r'0x[0-9a-f]+','',b)]
    e=[(a,b) for a,b in d if m(a)!=m(b)]
    if not d and len(g[k])==len(c[k]): continue
    if not e and len(g[k])==len(c[k]): only+=1; continue
    p=k.split('.'); G[p[1]+'.'+p[4]].append((k,e or [(str(len(g[k]))+' lines',str(len(c[k]))+' lines')]))
print('length only',only)
for q,x in sorted(G.items()): print(q,len(x),sorted({'.'.join(k.split('.')[2:4]) for k,_ in x})); [print('    go  ',a[:260],'\n    here',b[:260]) for a,b in x[0][1][:3]]
