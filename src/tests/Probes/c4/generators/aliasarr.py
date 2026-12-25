# aliasarr.py SEED CASES NAME: local variables of an array type, under an alias, a chain of aliases, a defined type or written out, that live in a
# box since their address is taken or a function literal uses them. One line for a function.
import os,random,sys,subprocess
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
EL={'int':('7','8'),'string':('"x"','"y"'),'byte':("'a'","'b'"),'bool':('true','true'),'float64':('1.5','2.5'),'rec':('rec{n: 1}','rec{s: [2]int{3, 4}}'),'*int':(None,None),
 '[2]int':('[2]int{1}','[2]int{0, 2}'),'pair':('pair{1}','pair{0, 2}'),'[]int':('[]int{1}','[]int{2, 3}'),'any':('5','"z"'),'def':('def{1}','def{2}'),'struct{ v [2]int }':('struct{ v [2]int }{[2]int{1}}','struct{ v [2]int }{}'),
 'map[string]int':('map[string]int{"a": 1}','nil'),'lib.Vec':('lib.Vec{1}','lib.Vec{0, 2}'),'lib.Rec':('lib.Rec{N: 1}','lib.Rec{}'),'[2][2]string':('[2][2]string{{"q"}}','[2][2]string{1: {1: "w"}}')}
LEN={'2':2,'3':3,'4':4,'size':3,'len("abc")':3,'1 << 1':2,"lib.Size":2}
out=[f'''package main

import (
	"fmt"

	"example.com/{name}/lib"
)

const size = 3

type rec struct {{
	n int
	s [2]int
}}
type pair = [2]int
type def [2]int

func ask(id string, f func() any) {{
	defer func() {{
		if r := recover(); r != nil {{
			fmt.Println(id, "PANIC", r)
		}}
	}}()
	fmt.Println(id, f())
}}

func touch[T any](p *T) *T {{ return p }}
func call(f func())        {{ f() }}
''']
main=[]
for c in range(N):
    e=pick([x for x in EL if x!='*int']); lt=pick(list(LEN)); n=LEN[lt]; a,b=EL[e]; how=pick(['alias','alias','alias','chain','defined','aliasdef','plain','local','lib'])
    if how=='lib': T,e,n=pick([('lib.Vec','int',2),('lib.Grid','[2]int',3),('lib.Recs','lib.Rec',2),('lib.Vec2','int',2),('lib.Names','string',3)]); a,b=EL[e]
    else:
        T=f'v{c}'; w=f'[{lt}]{e}'
        if how=='alias': out.append(f'type {T} = {w}')
        elif how=='chain': out.append(f'type u{c} = {w}\ntype {T} = u{c}')
        elif how=='defined': out.append(f'type {T} {w}')
        elif how=='aliasdef': out.append(f'type u{c} {w}\ntype {T} = u{c}')
        elif how=='plain': T=w
    i,j=R.randrange(n),R.randrange(n); pre=f'\ttype {T} = {w}\n' if how=='local' else ''
    form=pick(['addr','elem','closure','named','loop','two','defer','slice','init','copy','eq','goto','cond','ptrptr','range','swap','struct','param','retptr'])
    B={'addr':f'\tvar x {T}\n\tp := &x\n\tp[{i}] = {a}\n\treturn fmt.Sprint(x, len(x), len(p))',
     'elem':f'\tvar x {T}\n\tp := &x[{i}]\n\t*p = {a}\n\tx[{j}] = {b}\n\treturn fmt.Sprint(x, *p)',
     'closure':f'\tvar x {T}\n\tcall(func() {{ x[{i}] = {a} }})\n\tcall(func() {{ x[{j}] = {b} }})\n\treturn fmt.Sprint(x, len(x))',
     'loop':f'\tvar fs []func() any\n\tfor i := 0; i < 3; i++ {{\n\t\tvar x {T}\n\t\tif i > 0 {{\n\t\t\tx[{i}] = {a}\n\t\t}}\n\t\tfs = append(fs, func() any {{ x[{j}] = {b}; return x }})\n\t}}\n\treturn fmt.Sprint(fs[0](), fs[1](), fs[2]())',
     'two':f'\tvar x, y {T}\n\tp, q := &x, &y\n\tp[{i}] = {a}\n\tq[{j}] = {b}\n\treturn fmt.Sprint(x, y)',
     'slice':f'\tvar x {T}\n\ts := x[:]\n\ts[{i}] = {a}\n\tcall(func() {{ s[{j}] = {b} }})\n\treturn fmt.Sprint(x, len(s), cap(s))',
     'init':f'\tvar x = {T}{{{i}: {a}}}\n\tp := touch(&x)\n\tp[{j}] = {b}\n\treturn fmt.Sprint(x)',
     'copy':f'\tvar x {T}\n\ty := x\n\tp, q := &x, &y\n\tp[{i}] = {a}\n\tx, y = y, x\n\treturn fmt.Sprint(*p, *q, len(y))',
     'eq':f'\tvar x {T}\n\tp := touch(&x)\n\treturn fmt.Sprintf("%v %T %d", *p, x, len(p))',
     'goto':f'\tn := 0\nagain:\n\tvar x {T}\n\tp := &x\n\tn++\n\tif n < 3 {{\n\t\tp[{i}] = {a}\n\t\tgoto again\n\t}}\n\treturn fmt.Sprint(x, n)',
     'cond':f'\tvar x {T}\n\tif p := &x; len(p) > 0 {{\n\t\tp[{i}] = {a}\n\t}}\n\tswitch p := &x[{j}]; {{\n\tdefault:\n\t\t*p = {b}\n\t}}\n\treturn fmt.Sprint(x)',
     'ptrptr':f'\tvar x {T}\n\tp := &x\n\tq := &p\n\t(*q)[{i}] = {a}\n\t*p = {T}{{}}\n\t(**q)[{j}] = {b}\n\treturn fmt.Sprint(x)',
     'range':f'\tvar x {T}\n\tp, k := &x, 0\n\tfor i := range p {{\n\t\tk += i + 1\n\t}}\n\tfor i, v := range x {{\n\t\tk += i\n\t\t_ = v\n\t}}\n\treturn fmt.Sprint(k, x)',
     'swap':f'\tvar x {T}\n\tp := &x\n\tf := func(y {T}) {T} {{ x, y = y, x; return y }}\n\ty := f({T}{{{i}: {a}}})\n\treturn fmt.Sprint(*p, y)',
     'struct':f'\tvar x struct {{\n\t\tA {T}\n\t\tB int\n\t}}\n\tp := &x.A\n\tp[{i}] = {a}\n\tcall(func() {{ x.A[{j}] = {b}; x.B++ }})\n\treturn fmt.Sprint(x)',
     'param':f'\tf := func(x {T}) any {{ p := &x; p[{i}] = {a}; return x }}\n\tvar z {T}\n\treturn fmt.Sprint(f(z), z)',
     'retptr':f'\tf := func() *{T} {{ var x {T}; return &x }}\n\tp, q := f(), f()\n\tp[{i}] = {a}\n\treturn fmt.Sprint(*p, *q)'}
    if form=='named': out.append(f'func g{c}() (x {T}, n int) {{\n\tdefer func() {{ x[{i}] = {a}; n = len(x) }}()\n\tp := &x\n\tp[{j}] = {b}\n\treturn\n}}\n' if how!='local' else ''); body=f'\treturn fmt.Sprint(g{c}())' if how!='local' else '\treturn 1'
    elif form=='defer': body=f'\tvar x {T}\n\tfunc() {{\n\t\tdefer func() {{ recover(); x[{j}] = {b} }}()\n\t\tx[{i}] = {a}\n\t\tpanic(1)\n\t}}()\n\treturn fmt.Sprint(x)'
    else: body=B[form]
    if pre and form=='named': pre=''
    out.append(f'func q{c}() any {{ // {how} {form}\n{pre}{body}\n}}\n'); main.append(f'\task("q{c}", q{c})')
os.makedirs(name+'/lib',exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
open(name+'/lib/lib.go','w').write('package lib\n\nconst Size = 2\n\ntype Rec struct {\n\tN int\n\tA [2]string\n}\ntype Vec = [2]int\ntype Vec2 = Vec\ntype Grid = [3][2]int\ntype Recs = [Size]Rec\ntype Names = [3]string\n')
open(name+'/main.go','w').write('\n'.join(out)+'\nfunc main() {\n'+'\n'.join(main)+'\n}\n')
