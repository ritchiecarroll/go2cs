# nomaporder.py A B: lines that differ when the words inside a line may stand in any order
import io,re,sys
a,b=[io.open(x,encoding='utf-8').read().replace('\r','').split('\n') for x in sys.argv[1:3]]
key=lambda s: sorted(re.findall(r'[^\s\[\]]+',s)); bad=[(x,y) for x,y in zip(a,b) if x!=y and key(x)!=key(y)]
print(len(a),len(b),'lines;',sum(x!=y for x,y in zip(a,b)),'differ;',len(bad),'when order does not count')
for x,y in bad[:24]: print('  ours',x[:170]); print('  Go  ',y[:170])
