import sys,re,os,collections
H=os.environ['PROBES_WORK']
for n in sys.argv[1:]:
  keys={}
  for f in os.listdir(f'{H}/src/{n}'):
    if f.endswith('.go'):
      for m in re.finditer(r'^// ((\d{4})\.\S+)',open(f'{H}/src/{n}/{f}').read(),re.M): keys[m[2]]=m[1]
  rd=lambda p:set(open(p).read().split())
  new=rd(f'{H}/log/{n}-new.excl'); old=rd(f'{H}/log/{n}-old.excl')
  print('==',n,'red here',len(new),'red in old',len(old),'both',len(new&old))
  for t,S in(('RED HERE, GREEN IN OLD',new-old),('red in both',new&old)):
    G=collections.defaultdict(list)
    for i in S: k=keys[i[:4]].split('.'); G[k[1]+'.'+i[4:].strip('.')].append('.'.join(k[2:]))
    print(t)
    for k,v in sorted(G.items()): print('  ',k,len(v),' '.join(sorted(v)[:12]))
