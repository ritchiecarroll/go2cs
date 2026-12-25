# cmp.py NAME V : Go's lines against the converted program's, by the line's id
import sys,re,collections
n,v=sys.argv[1:3]; L=__import__('os').environ['PROBES_WORK']+'/log/'
def rd(p):
  d=collections.OrderedDict()
  for l in open(p,errors='replace'):
    l=l.rstrip('\n'); k,_,r=l.partition(' '); d.setdefault(k,[]).append(r)
  return d
norm=lambda s:re.sub(r'0x[0-9a-f]+','0x?',s)
g,c=rd(f'{L}{n}.go.out'),rd(f'{L}{n}-{v}.out'); ex=set(open(f'{L}{n}-{v}.excl').read().split())
bad=[];miss=[]
for k,r in g.items():
  p=k.split('.'); 
  if p[0] in ex or (len(p)>4 and p[0]+p[4] in ex): continue
  if k not in c: miss.append(k); continue
  if [norm(x) for x in r]!=[norm(x) for x in c[k]]: bad.append((k,r[0],c[k][0]))
extra=[k for k in c if k not in g]
print(f'{v} {n} lines go {len(g)} here {len(c)} excluded {len(ex)} DIFFER {len(bad)} MISSING {len(miss)} EXTRA {len(extra)}'); print(' missing',miss[:4],'extra',[(k,c[k][0][:120]) for k in extra[:3]])
open(f'{L}{n}-{v}.bad','w').write(''.join(f'{k}\t{a}\t{b}\n' for k,a,b in bad))
cl=collections.defaultdict(list)
for k,a,b in bad:
  t=re.sub(r'\d+','#',b)[:70] if 'PANIC' in b else 'WRONG '+k.split('.',4)[-1] ; cl[t].append((k,a,b))
for t,x in sorted(cl.items(),key=lambda z:-len(z[1]))[:25]: print(' ',len(x),t,'e.g.',x[0][0],'| go:',x[0][1][:150],'| here:',x[0][2][:150])
