import random,sys,os
r=random.Random(int(sys.argv[1])); N=int(sys.argv[2]); d=sys.argv[3]; os.makedirs('./'+d,exist_ok=True)
INT=['0','1','7','-3','1+2','(4)','1 << 3','cI','cI + 1','-cI','7 / 2','7 % 4',"'a'",'len("abc")','^2','cK']; U=[x for x in INT if '-' not in x and '^' not in x]
S8=['0','1','7','1+2','(4)','1 << 3','7 / 2','cI + 1','cI']
FL=['0','1','-2','2.5','1 / 2.0','1.0 / 4','cF','cF * 2','-cF','1e3','cI','cI / 2','7 / 2','(3)','1 << 3']
ST=['""','"a"','"a" + "b"','cS','cS + "x"','`r`','("p")','string(\'c\')']; DS=[x for x in ST if 'string(' not in x]
BO=['true','false','1 < 2','!cB','cB','n > 2','n > 2 && m < 9','!(n == 3)']
T={'int':INT,'int8':S8,'uint8':S8,'int16':INT,'uint16':U,'int32':INT,'rune':INT,'uint32':U,'int64':INT,'uint64':U,'uint':U,'uintptr':U,'float32':FL,'float64':FL,
'Cnt':INT,'Sm':S8,'Big':U,'Ff':FL,'Fd':FL,'string':ST,'Nm':DS,'bool':BO,'Fg':BO,'time.Duration':INT,'complex128':FL+['2i','1+2i'],
'any':INT+FL+ST+BO+['nil','Sm(3)','E{1}'],'error':['nil','E{2}','&P{3}','errors.New("x")'],'fmt.Stringer':['nil','E{4}','Cnt(5)'],'[]int':['nil','[]int{1}','xs'],'*P':['nil','&P{1}'],'map[string]int':['nil','map[string]int{"a": 1}'],'E':['E{}','E{6}'],'[2]int':['[2]int{}','[2]int{1, 2}','ar'],'func() int':['nil','func() int { return 3 }']}
VAR={'int':'vi','int8':'vi8','uint8':'vu8','int16':'vi16','uint16':'vu16','int32':'vi32','rune':'vi32','uint32':'vu32','int64':'vi64','uint64':'vu64','uint':'vu','uintptr':'vup','float32':'vf32','float64':'vf64','Cnt':'vCnt','Sm':'vSm','Big':'vBig','Ff':'vFf','Fd':'vFd','string':'vs','Nm':'vNm','bool':'vb','Fg':'vFg','time.Duration':'vd','complex128':'vc'}
def val(t,k=.25): return VAR[t] if t in VAR and r.random()<k else r.choice(T[t])
def ret(ts): return 'return '+', '.join(val(t) for t in ts)
def body(ts,I):
    t='\t'*I; k=r.randrange(7)
    if k==0: return [t+ret(ts)]
    if k==1: return [f'{t}if n > {r.randrange(5)} {{',f'{t}\t{ret(ts)}',f'{t}}}',t+ret(ts)]
    if k==2: return [f'{t}switch n % {r.randrange(2,4)} {{',f'{t}case 0:',f'{t}\t{ret(ts)}',f'{t}case 1:',f'{t}\t{ret(ts)}',f'{t}}}',t+ret(ts)]
    if k==3: return [f'{t}for i := range 3 {{',f'{t}\tif i == {r.randrange(4)} {{',f'{t}\t\t{ret(ts)}',f'{t}\t}}',f'{t}}}',t+ret(ts)]
    if k==4: return [f'{t}if n > m {{',f'{t}\tpanic("no")',f'{t}}}',t+ret(ts)]
    if k==5: return [f'{t}if n > {r.randrange(5)} {{',f'{t}\t{ret(ts)}',f'{t}}} else {{',f'{t}\t{ret(ts)}',f'{t}}}']
    return [f'{t}defer func() {{ q++ }}()',t+ret(ts)]
def rt(ts): return ts[0] if len(ts)==1 else '('+', '.join(ts)+')'
def lit(ts,I,par=''): return f'func({par}) {rt(ts)} {{\n'+'\n'.join(body(ts,I+1))+'\n'+'\t'*I+'}'
KT=list(T); GEN=[t for t in KT if t not in('func() int','error','fmt.Stringer','any','[]int','map[string]int')]
def stmt(i):
    t=r.choice(KT); u=r.choice(KT); k=r.randrange(17); S=f'show({i}'
    sh=lambda e,tt: f'{e}()' if tt=='func() int' else e
    if t=='func() int' or u=='func() int': t,u='int','Sm'
    if k==0: return f'\tf := {lit([t],1)}\n\t{S}, f(), f)\n\t_ = f'
    if k==1: return f'\tf := {lit([t],1)}\n\tx := f()\n\t{S}, x, any(x))'
    if k==2: return f'\t{S}, {lit([t],1)}())'
    if k==3: return f'\tvar f func() {t} = {lit([t],1)}\n\tg := f\n\t{S}, g())'
    if k==4: return f'\t{S}, call({lit([t],1)}))'
    if k==5: return f'\t{S}, call2({lit([t,u],1)}))'
    if k==6: return f'\tf := {lit([t,u],1)}\n\ta, b := f()\n\t{S}, a, b)'
    if k==7: return f'\tms := map[string]func() {t}{{"a": {lit([t],1)}, "b": {lit([t],1)}}}\n\t{S}, ms["a"](), ms["b"]())'
    if k==8: return f'\tfs := []func() {t}{{{lit([t],1)}, {lit([t],1)}}}\n\tfor _, f := range fs {{\n\t\t{S}, f())\n\t}}'
    if k==9: return f'\tf := {lit([t],1)}\n\tif n > 2 {{\n\t\tf = {lit([t],2)}\n\t}}\n\t{S}, f())'
    if k==10 and t in VAR: return f'\t{S}, apply({VAR[t]}, {lit([t],1,"_ "+t)}))'
    if k==11 and t in VAR: return f'\tx := {VAR[t]}\n\tx = {lit([t],1)}()\n\t{S}, x, append([]{t}{{x}}, {val(t)}, {lit([t],1)}()))'
    if k==12: return f'\tvar e any = {lit([t],1)}\n\tg, ok := e.(func() {t})\n\t{S}, ok, g())'
    if k==13: return f'\ts := struct{{ F func() {t} }}{{{lit([t],1)}}}\n\t{S}, s.F())'
    if k==14: return f'\tmk := func() func() {t} {{\n\t\treturn {lit([t],2)}\n\t}}\n\t{S}, mk()())'
    if k==15: return f'\tc := make(chan {t}, 1)\n\tgo func() {{ c <- {lit([t],1)}() }}()\n\t{S}, <-c)'
    return f'\tf := {lit([t],1)}\n\tx, y := f(), {lit([u],1)}()\n\tswitch z := any(x).(type) {{\n\tcase int32:\n\t\t{S}, "i32", z)\n\tcase int:\n\t\t{S}, "int", z)\n\tcase float64:\n\t\t{S}, "f64", z)\n\tdefault:\n\t\t{S}, z, y)\n\t}}'
s='''package main

import (
	"errors"
	"fmt"
	"time"
)

type (
	Cnt int
	Sm  uint8
	Big uint64
	Ff  float32
	Fd  float64
	Nm  string
	Fg  bool
	E   struct{ n int }
	P   struct{ n int }
)

func (E) Error() string      { return "E" }
func (E) String() string     { return "Es" }
func (*P) Error() string     { return "P" }
func (c Cnt) String() string { return fmt.Sprint("c", int(c)) }

const (
	cI     = 5
	cK int8 = 1
	cF     = 1.5
	cS     = "c"
	cB     = true
)

var _ = errors.New
var n, m, q = 3, 4, 0
var xs, ar = []int{9}, [2]int{8, 8}
'''.replace("	cK int8 = 1\n",'')+'var _ time.Duration\n\nvar (\n'+''.join(f'\t{v} {t} = {"true" if t in("bool","Fg") else chr(34)+"v"+chr(34) if t in("string","Nm") else "2"}\n' for t,v in VAR.items() if t!='rune')+''')

func call[T any](f func() T) T                      { return f() }
func call2[T, U any](f func() (T, U)) (T, U)        { return f() }
func apply[T any](x T, f func(T) T) T               { return f(x) }

func show(i int, vs ...any) {
	fmt.Print(i)
	for _, v := range vs {
		switch v.(type) {
		case *P:
			fmt.Printf(" %T %t", v, v.(*P) == nil)
		default:
			if s := fmt.Sprintf("%T", v); s[0] == 'f' && s[1] == 'u' {
				fmt.Print(" ", s)
			} else {
				fmt.Printf(" %T %v", v, v)
			}
		}
	}
	fmt.Println()
}

'''
for k in T: T[k]=[x for x in T[k] if x!='cK' and (x!='len("abc")' or k in ('int','any'))]
st=[]
for i in range(N):
    x=stmt(i); st.append(x if 'call2(' not in x else x.replace(f'show({i}, call2(',f'showP({i})(call2('))
s+='func showP(i int) func(a, b any) { return func(a, b any) { show(i, a, b) } }\n\n'
s+='\n\n'.join(f'func t{i}() {{\n{x}\n}}' for i,x in enumerate(st))+'\n\nfunc main() {\n'+''.join(f'\tt{i}()\n' for i in range(N))+'}\n'
open(f'./{d}/main.go','w').write(s); open(f'./{d}/go.mod','w').write(f'module example.com/{d}\n\ngo 1.26\n')
