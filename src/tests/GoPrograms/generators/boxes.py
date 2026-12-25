import random,sys,os
seed=int(sys.argv[1]); N=int(sys.argv[2]); name=sys.argv[3]; random.seed(seed)
# type: (go type, init, changed, print expr of any)
T={'pair':('pair{1, 2}','pair{8, 9}'),'word':('word{1}','word{9}'),'tiny':('tiny{1, 2}','tiny{8, 9}'),'five':('five{a: 1}','five{b: 9}'),
'mixs':('mixs{"a", 1}','mixs{"z", 9}'),'outer':('outer{pair{1, 2}}','outer{pair{8, 9}}'),'bool':('true','false'),'uint8':('uint8(1)','uint8(9)'),
'int':('1','9'),'string':('"a"','"z"'),'complex128':('complex(1, 2)','complex(8, 9)'),'[1]bool':('[1]bool{true}','[1]bool{}'),'[1]int':('[1]int{1}','[1]int{9}'),
'[2]int':('[2]int{1, 2}','[2]int{8, 9}'),'float64':('1.5','9.5'),'[]int':('[]int{1}','[]int{9}'),'empty':('empty{}','empty{}'),
'name':('name("a")','name("z")'),'two':('two{pair{1, 2}, 3}','two{pair{8, 9}, 7}'),'[1]pair':('[1]pair{{1, 2}}','[1]pair{{8, 9}}'),'any':('any(1)','any("z")')}
FIELD={'pair':['.a'],'tiny':['.a'],'mixs':['.s','.n'],'outer':['.in','.in.a'],'two':['.p','.n','.p.b'],'[1]pair':['[0]','[0].a'],'[1]bool':['[0]'],'[2]int':['[1]'],'five':['.b'],'string':['[0]'],'name':['[0]']}
KEY={t for t in T if t not in('[]int',)}
def body(vs,extra=''):
    return extra+'; '.join(f'{v} = {T[t][1]}' for v,t in vs)+'; k++; return k'
out=[]
for i in range(N):
    n=random.choice([1,1,2,3]); vs=[(f'v{j}',random.choice(list(T))) for j in range(n)]
    form=random.choice(['held']*6+['twice']*2+['lit']*3+['defer','loop','call','stored','nested','var','if','late','passed','param','wrapped','switch','nested','nest2','inlit','inlit2','inlit3','nestst','nestdef'])
    L=[]; params=''
    if form=='param':
        params=', '.join(f'{v} {t}' for v,t in vs)
    else:
        for v,t in vs: L.append(f'var {v} {t} = {T[t][0]}' if random.random()<.5 or t in('float64','int','bool','string') else f'{v} := {T[t][0]}')
    L.append('k := 0')
    L+=[f'_ = {v}' for v,t in vs if form!='param']
    f='func() int { '+body(vs)+' }'; call='set()'
    if form=='defer': f='func() int { defer func() {}(); '+body(vs)+' }'
    if form=='loop': f='func() int { for i := range 3 { k += i }; '+body(vs)+' }'
    if form=='call': f='func() int { fmt.Print(); '+body(vs)+' }'
    if form=='if': f='func() int { if k > 5 { return 0 }; '+body(vs)+' }'
    if form=='switch': f='func() int { switch { case k > 5: return 0 }; '+body(vs)+' }'
    if form=='lit': call=f+'()'
    elif form=='passed': call='run('+f+')'
    elif form=='late': L+=['var set func() int','set = '+f]
    elif form=='var': L.append('var set = '+f)
    elif form=='nest2': L+=['set0 := '+f,'set := func() int { set0(); return set0() }']
    elif form=='nestst': L+=['set0 := '+f,'set := func() int { return set0() }','kept = set']
    elif form=='nestdef': L+=['set0 := '+f,'set := func() int { defer fmt.Print(); return set0() }']
    elif form=='inlit': L+=['set := func() int { return '+f+'() }']
    elif form=='inlit2': L+=['set := func() int { g := '+f+'; return g() }']
    elif form=='inlit3': L+=['set := func() int { return run('+f+') }']
    elif form=='nested': L+=['set0 := '+f,'set := func() int { return set0() }']
    else: L.append('set := '+f)
    if form=='stored': L.append('kept = set')
    def op():
        v,t=random.choice(vs); e=v
        if t in FIELD and random.random()<.35: e+=random.choice(FIELD[t]); return e,None
        return e,t
    def val():
        r=random.random(); e,t=op()
        if r<.12 and t and t not in('[]int',): return f'{e} == {T[t][0]}'
        if r<.2: return f'any({e})'
        if r<.26 and t and t!='[]int': return f'keyed(map[any]int{{{T[t][0]}: 1}}[{e}])'
        if r<.32 and t and t!='[]int': return f'map[{t}]int{{{T[t][0]}: 1}}[{e}]'
        if r<.36 and t: return f'boxed{{{e}, 1}}'
        return e
    ops=[val() for _ in range(random.choice([1,1,2,3]))]
    c=[call] if form not in('twice',) else [call,call]
    if form=='lit' and random.random()<.0: c=[]
    seq=ops+c; 
    if random.random()<.35: random.shuffle(seq)
    else:
        pass
    a=', '.join(seq); ctx=random.choice(['print']*4+['slice','append','ret','litret','assign','field','typed','map','send','arr'])
    pre=[]; 
    if ctx=='print': st=[f'fmt.Println("{i}", {a})']
    elif ctx=='slice': st=[f'q := []any{{{a}}}',f'fmt.Println("{i}", q)']
    elif ctx=='arr': st=[f'q := [...]any{{{a}}}',f'fmt.Println("{i}", q)']
    elif ctx=='append': st=[f'q := append([]any(nil), {a})',f'fmt.Println("{i}", q)']
    elif ctx=='assign': st=['var '+', '.join(f'x{j}' for j in range(len(seq)))+' any',', '.join(f'x{j}' for j in range(len(seq)))+' = '+a,f'fmt.Println("{i}", '+', '.join(f'x{j}' for j in range(len(seq)))+')']
    elif ctx=='litret':
        ty=', '.join(['any']*len(seq)); xs=', '.join(f'x{j}' for j in range(len(seq)))
        # whole body inside literal
        pre=[f'{xs} := func() ({ty}) {{']; st=[f'return {a}','}()',f'fmt.Println("{i}", {xs})']
    elif ctx=='ret': st=[f'return []any{{{i}, {a}}}']
    elif ctx=='field': st=[f'q := boxes{{{", ".join((seq+["nil"]*7)[:7])}}}',f'fmt.Println("{i}", q)']
    elif ctx=='typed': st=[f'fmt.Println("{i}", show({a}))']
    elif ctx=='map': st=[f'q := map[int]any{{'+', '.join(f'{j}: {s}' for j,s in enumerate(seq))+'}',f'fmt.Println("{i}", q)']
    elif ctx=='send': st=['ch := make(chan []any, 1)',f'ch <- []any{{{a}}}',f'fmt.Println("{i}", <-ch)']
    ret=' []any' if ctx=='ret' else ''
    if ctx=='ret' : pass
    L=[x for x in L]
    out.append((i,f'func t{i}({params}){ret} {{\n'+'\n'.join(pre+L+st)+'\n}',ctx=='ret',', '.join(T[t][0] for v,t in vs) if params else '',form,ctx))
d=f'./{name}'; os.makedirs(d,exist_ok=True)
open(d+'/go.mod','w').write(f'module {name}\n\ngo 1.26\n')
s='''package main

import (
	"errors"
	"fmt"
)

type pair struct{ a, b int }
type word struct{ n int }
type tiny struct{ a, b uint8 }
type five struct{ a, b, c, d, e int }
type mixs struct { s string; n int }
type outer struct{ in pair }
type two struct { p pair; n int }
type empty struct{}
type name string
type err error
type boxed struct { v any; n int }
type boxes struct{ a, b, c, d, e, f, g any }

var e1, e2 = errors.New("one"), errors.New("two")
var kept func() int

//go:noinline
func run(f func() int) int { return f() }

//go:noinline
func keyed(n int) int { return n }

//go:noinline
func show(v ...any) string { return fmt.Sprint(v...) }

'''
s+='\n\n'.join(o[1] for o in out)+'\n\nfunc main() {\n'
for i,_,r,p,_,_ in out: s+=(f'\tfmt.Println(t{i}({p})...)\n' if r else f'\tt{i}({p})\n')
open(d+'/main.go','w').write(s+'}\n')
open(d+'/forms.txt','w').write('\n'.join(f'{o[0]} {o[4]} {o[5]}' for o in out))
