# red.py new|old NAME SRC : maps every build error to a case; writes log/NAME.V.red (ids for the exclusion) and prints the classes
import sys,re,os,collections
v,n,srcd=sys.argv[1:4]; H=os.environ['PROBES_WORK']; O=f'{H}/out-{v}/{n}'
keys={}
for f in os.listdir(srcd):
  if f.endswith('.go'):
    for l in open(f'{srcd}/{f}'):
      m=re.match(r'// ((\d{4})\.\S+)',l)
      if m: keys[m[2]]=m[1]
cache={}
def lines(p):
  if p not in cache:
    try: cache[p]=open(p,encoding='utf-8-sig',errors='replace').read().split('\n')
    except OSError: cache[p]=[]
  return cache[p]
use=re.compile(r'\bu(\d{4})([a-z][a-z0-9]*)\('); red=collections.defaultdict(set); un=[]
for l in sorted(set(open(f'{H}/log/{n}.{v}.build',errors='replace'))):
  m=re.search(r'^\s*(.*?)\((\d+),(\d+)\): error ([A-Z0-9]+): (.*?)(?: \[[^\]]+\])?\s*$',l)
  if not m:
    if ' error ' in l: un.append(l.strip()[:300])
    continue
  p,ln,_,code,msg=m.groups()
  w=re.search(r'\b(c\d+\.cs):(\d+):\d+',msg)
  if w:
    for d,_,fs in os.walk(O+'/src'):
      if w[1] in fs: p=os.path.join(d,w[1]); ln=w[2]
  L=lines(p); ln=int(ln); id=None
  if '.g.cs' not in p:
    for q in range(min(ln,len(L))-1,-1,-1):
      if re.match(r'(internal|public|private) static ',L[q]) or re.match(r'(partial struct|\[GoType)',L[q]):
        w=use.search(L[q]); w2=re.search(r'\D(\d{4})\b',L[q]) or re.search(r'(\d{4})',L[q])
        id=(w[1]+w[2]) if w else (w2 and w2[1]); break
  if not id:
    w=(re.search(r'(\d{4})',os.path.basename(p)) if '.g.cs' in p else None) or re.search(r'[A-Za-z](\d{4})',msg) or (L and ln<=len(L) and re.search(r'[A-Za-z](\d{4})',L[ln-1])); id=w and w[1]
  if id: red[id].add((code,re.sub(r'\d{4}','#',msg)))
  else: un.append(l.strip()[:300])
uses=set(); 
for f in os.listdir(srcd):
  if f.endswith('.go'): uses|=set(''.join(x) for x in re.findall(r'func u(\d{4})([a-z][a-z0-9]*)\(',open(f'{srcd}/{f}').read()))
done=set(open(f'{H}/log/{n}.excl').read().split()) if os.path.exists(f'{H}/log/{n}.excl') else set()
for id in [x for x in red if len(x)==4 and x+'ifac' in uses and x+'ifac' not in done and x+'ifac' not in red and any(c in ('CS1929','CS0311','CS0535','CS0029','CS1061','CS0426') for c,_ in red[x])]: red[id+'ifac']=red.pop(id)
open(f'{H}/log/{n}.{v}.red','w').write('\n'.join(sorted(red))+'\n')
cls=collections.defaultdict(list)
for id,s in red.items():
  k=keys.get(id[:4],id); cls[tuple(sorted({c for c,_ in s}))].append((k+('.'+id[4:] if len(id)>4 else ''),sorted(s)[0]))
print(f'{v} {n} red cases {len(red)} unmapped {len(un)}'); [print('  UNMAPPED',u) for u in un[:4]]
for c,L in sorted(cls.items(),key=lambda x:-len(x[1])): print(' ',len(L),c,'e.g.',sorted(L)[0][0],'|',sorted(L)[0][1][1][:230])
