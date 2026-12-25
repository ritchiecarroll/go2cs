# embi.py: $OUT/embi<n>, every interface of $LIST embedded by value, through a pointer, one struct further up and under a defined type
import os; OUT=os.environ.get('OUT','out')
import os,collections,sys
skip={'Error','Signal','ColumnConverter'}|set(sys.argv[1:])
L=[l.split() for l in open(os.environ['LIST'])]; P=collections.OrderedDict()
for p,n,i,m in L:
    if i not in skip: P.setdefault((p,n),[]).append(i)
ks=list(P); G=[ks[i:i+6] for i in range(0,len(ks),6)]; names=[]
for gi,g in enumerate(G):
    d=f'{OUT}/embi{gi}'; os.makedirs(d,exist_ok=True); names.append(f'embi{gi}'); imp=[];body=[];main=[]
    for pi,(p,n) in enumerate(g):
        imp.append(f'	p{pi} "{p}"')
        for t in P[p,n]:
            q=f'p{pi}.{t}'; w=f'{t}{pi}'
            body.append(f'type v{w} struct {{\n	{q}\n	n int\n}}\ntype d{w} struct{{ v{w} }}\ntype p{w} struct{{ *v{w} }}\ntype o{w} v{w}\n\nfunc take{w}(i {q}) string {{ return fmt.Sprintf("%T", i) }}\nfunc is{w}(v any) bool {{ _, ok := v.({q}); return ok }}\n')
            main.append(f'	{{\n		v := v{w}{{n: 1}}\n		fmt.Println(take{w}(v), take{w}(&v), take{w}(d{w}{{v}}), take{w}(&d{w}{{v}}), take{w}(p{w}{{&v}}), take{w}(&p{w}{{&v}}), take{w}(o{w}(v)))\n		fmt.Println(is{w}(v), is{w}(&v), is{w}(d{w}{{v}}), is{w}(p{w}{{&v}}), is{w}((*o{w})(&v)), is{w}(1), v.{t} == nil)\n		v.{t} = p{w}{{&v{w}{{n: 2}}}}\n		fmt.Println(take{w}(v.{t}), is{w}(v.{t}))\n	}}')
    open(d+'/main.go','w').write('package main\n\nimport (\n	"fmt"\n'+'\n'.join(imp)+'\n)\n\n'+'\n'.join(body)+'\nfunc main() {\n'+'\n'.join(main)+'\n}\n'); open(d+'/go.mod','w').write(f'module embi{gi}\n\ngo 1.23\n')
print(len(G),'programs',sum(map(len,P.values())),'interfaces')
