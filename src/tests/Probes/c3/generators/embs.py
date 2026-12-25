# embs.py: $OUT/embs<n>, every other type of $LIST embedded by value and by pointer, with the number of its methods
import os; OUT=os.environ.get('OUT','out')
import os,collections
L=[l.split() for l in open(os.environ['LIST'])]; P=collections.OrderedDict()
for p,n,i,m in L: P.setdefault((p,n),[]).append(i)
ks=list(P); G=[ks[i:i+8] for i in range(0,len(ks),8)]; names=[]
for gi,g in enumerate(G):
    d=f'{OUT}/embs{gi}'; os.makedirs(d,exist_ok=True); names.append(f'embs{gi}'); imp=[];body=[];main=[]
    for pi,(p,n) in enumerate(g):
        if p in('fmt','reflect'): alias=n+'2'
        imp.append(f'	p{pi} "{p}"')
        for t in P[p,n]:
            q=f'p{pi}.{t}'; w=f'{t}{pi}'
            body.append(f'type v{w} struct {{\n	{q}\n	n int\n}}\ntype p{w} struct {{\n	*{q}\n	n int\n}}\ntype d{w} struct{{ *v{w} }}\n')
            main.append(f'	show("{p}.{t}", reflect.TypeOf((*v{w})(nil)), reflect.TypeOf(p{w}{{}}), reflect.TypeOf(d{w}{{}}))')
    open(d+'/main.go','w').write('package main\n\nimport (\n	"fmt"\n	"reflect"\n'+'\n'.join(imp)+'\n)\n\n'+'\n'.join(body)+'''
func show(name string, ts ...reflect.Type) {
	fmt.Print(name)
	for i, t := range ts {
		fmt.Print(" ", t.NumMethod())
		if i == 0 {
			t = t.Elem()
			fmt.Print("/", t.NumMethod())
		}
	}
	for i := 0; i < ts[1].NumMethod(); i++ {
		m, ok := ts[0].MethodByName(ts[1].Method(i).Name)
		fmt.Print(" ", m.Name, ok)
	}
	fmt.Println()
}

func main() {
'''+'\n'.join(main)+'\n}\n'); open(d+'/go.mod','w').write(f'module embs{gi}\n\ngo 1.23\n')
print(len(G),'programs',len(L),'types')
