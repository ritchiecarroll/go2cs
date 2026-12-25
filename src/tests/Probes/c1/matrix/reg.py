# reg.py NAME : uses green in 1.26.11.1 and red here; lines right there and wrong here; lines wrong here without a message
import re,sys,os,collections
n=sys.argv[1]; H=os.environ['PROBES_WORK']
uses={};keys={}
for f in sorted(os.listdir(f'{H}/src/{n}')):
  if f.endswith('.go'):
    for m in re.finditer(r'^// ((\d{4})\.\S+)|^func u(\d{4})([a-z][a-z0-9]*)\(',open(f'{H}/src/{n}/{f}').read(),re.M):
      if m[2]: keys[m[2]]=m[1]
      else: uses[m[3]+m[4]]=m[3]
ex={v:set(open(f'{H}/log/{n}-{v}.excl').read().split()) for v in('new','old')}
gr=lambda v,u:u not in ex[v] and uses[u] not in ex[v]
bad={v:{l.split('\t')[0]:l.rstrip('\n').split('\t')[1:] for l in open(f'{H}/log/{n}-{v}.bad')} for v in('new','old')}
pre={l.strip() for l in open(f'{H}/log/{n}-new.excl')} & {l.strip() for l in open(f'{H}/log/{n}-old.excl')}
G={v:{u for u in uses if gr(v,u)} for v in('new','old')}
print(f'{n}: uses {len(uses)} green here {len(G["new"])} green there {len(G["old"])} both {len(G["new"]&G["old"])}')
R=G['old']-G['new']; print('GREEN THERE, RED HERE',len(R)); c=collections.Counter(re.sub(r'^\d+\.','',keys[uses[u]])+'.'+u[4:] for u in R); [print('  ',k) for k in sorted(c)[:60]]
def useof(k): p=k.split('.'); return p[0]+p[4] if len(p)>4 and p[0]+p[4] in uses else None
W=[]
for k,(g,h) in bad['new'].items():
  p=k.split('.'); u=useof(k); there=(gr('old',u) if u else p[0] not in ex['old'] and any(x in G['old'] for x in uses if uses[x]==p[0]))
  if there and k not in bad['old']: W.append((k,g,h))
print('RIGHT THERE, WRONG HERE',len(W)); cl=collections.defaultdict(list)
for k,g,h in W: cl['PANIC' if 'PANIC' in h else k.split('.',4)[-1]].append((k,g,h))
for t,x in cl.items(): print('  ',len(x),t,x[0][0],'| go:',x[0][1][:160],'| here:',x[0][2][:200])
S=[(k,g,h) for k,(g,h) in bad['new'].items() if 'PANIC' not in h and re.sub(r'\[\d+\]','[?]',g)!=re.sub(r'\[\d+\]','[?]',h)]
print('WRONG HERE WITHOUT A MESSAGE (not only [?])',len(S)); [print('  ',k,'| go:',g[:170],'| here:',h[:170]) for k,g,h in S[:40]]
