# fngen.py SEED N NAME: random appends whose values are function literals of every kind of result
import random,sys,os
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; random.seed(seed); R=random.choice
# result kind: (Go result list, one-result expressions; for a pair, tuples)
K={
'Err':('error',['nil','errBase','fail(text)','&myErr{text}','valErr{num}','fmt.Errorf("w: %w", errBase)','error(nil)','setErr()','errVar']),
'Any':('any',['nil','1','"c"','1+2','num','text','text[0]','num > 1',"'a'",'1.5','cplx','Name("q")','constInt','untyped','inner{num, 1}','&inner{num, 2}','[]byte(text)','setA()','errBase','small(3)','3/2','1<<3','face','struct{}{}','[2]int{1, num}','-num','!flag','untyped+"x"']),
'Int':('int',['1','1+2',"'a'",'num','num+1','len(text)','constInt','1<<3','num<<2','-5','int(text[0])','setN()','7/2','cap(list)','constInt*2']),
'I64':('int64',['1','1+2','int64(num)','1<<40','constInt','-(7)','int64(setN())','big']),
'U8':('uint8',['1','1+2',"'a'",'text[0]','255','list[0]','^list[0]','byte(num)','constInt','setU()','1<<7']),
'U64':('uint64',['1','1<<63','uint64(num)','1+2','constInt','1<<64-1']),
'F64':('float64',['1','1.5','3/2','1<<3','7%4','float','float*2','1/2.0','constInt','float64(setN())',"'a'",'-(7/2)','3/2+0.5']),
'F32':('float32',['1','1.5','3/2','1/4.0','float32(float)','0.1']),
'C128':('complex128',['1','1i','cplx','-cplx','1+2i','complex(float, 1)','3/2']),
'Str':('string',['"c"','""','"a"+"b"','text','text[1:]','untyped','untyped+"x"','string(list)','setS()','`raw`','string(names["k"])','text+"t"']),
'Nm':('Name',['"c"','""','"a"+"b"','Name(text)','names["k"]','constName','untyped','constName+"z"','Name(text)+"t"','setName()','names["k"][1:]']),
'Bool':('bool',['true','num > 1','flag','!flag','text > "b"','num == 1 && flag','errVar == nil','setB()','1 < 2']),
'Flg':('Flag',['true','num > 1','Flag(flag)','!flags["k"]','flags["k"]','text > "b"','num == 1 || 1 < 2','constFlag','num > 1 && text != ""','flags["k"] && num > 1','errVar == nil']),
'Tmp':('Temp',['1','1.5','3/2','Temp(float)','temps["k"]','-temps["k"]','constInt','1<<2','Temp(num)/2']),
'Sm':('small',['3','1+2','small(num)','constSmall','1<<3',"'a'",'constSmall+1','smalls["k"]','setM()','^smalls["k"]']),
'Byt':('[]byte',['nil','[]byte(text)','list','list[1:]','Bytes{1}','[]byte{text[0]}','append(list[:1:1], 7)','setL()']),
'Bys':('Bytes',['nil','Bytes{1, 2}','[]byte(text)','list','append(Bytes{}, 1+2)','Bytes(list)']),
'Mp':('map[string]int',['nil','map[string]int{"a": num}','Counts{"z": 1}','counts']),
'Cnt':('Counts',['nil','Counts{"a": num}','map[string]int{"b": 2}','counts']),
'Ptr':('*inner',['nil','&inner{num, 1}','&in','new(inner)','byPtr["k"]','byPtr["none"]']),
'Str2':('inner',['inner{}','inner{num, 1}','in','*byPtr["k"]','struct{ x, y int }{num, 9}']),
'Sp':('speaker',['nil','small(3)','inner{num, 1}','&inner{num, 1}','constSmall','smalls["k"]','loud','setM()']),
'Fn':('func() int',['nil','func() int { return 1 }','func() int { return num }','counter','func() int { return 1 + 2 }','in.sum']),
'NFn':('Thunk',['nil','func() int { return 1 }','counter','Thunk(counter)','in.sum','func() int { num++; return num }']),
'Arr':('[2]int',['[2]int{}','[2]int{1, num}','[...]int{num, 2}','pair']),
'Lst':('List[Name]',['nil','List[Name]{"a"}','[]Name{"b"}','append(List[Name](nil), "c", Name(text))']),
}
PAIRS=[('Int','Err'),('Any','Err'),('Str','Bool'),('Nm','Err'),('Byt','Err'),('F64','F64'),('Ptr','Err'),('Flg','Any'),('Sp','Err'),('Fn','Err'),('U8','Any'),('Sm','Nm')]
for a,b in PAIRS: K[a+b]=(f'({K[a][0]}, {K[b][0]})',None)
K['None']=('',None)
def one(z): return R([x for x in K[z][1] if not(z=='Nm' and x=='"a"+"b"')])
def ex(k):
    if K[k][1]: return R(K[k][1])
    for a,b in PAIRS:
        if a+b==k: return f'{one(a)}, {one(b)}'
    return ''
def named(k):
    if K[k][1]: return f'(r {K[k][0]})',['r']
    for a,b in PAIRS:
        if a+b==k: return f'(r {K[a][0]}, s {K[b][0]})',['r','s']
    return '',[]
PAR={'':('',''),'I':('n int','num'),'S':('ss ...string','"a", text'),'A':('a any, _ string','face, "z"')}
def lit(k,p):
    P=PAR[p][0]; res=K[k][0]; r=random.random()
    e=lambda: 'return '+ex(k) if k!='None' else 'num++'
    use={'':'num++','I':'num += n','S':'text += fmt.Sprint(len(ss))','A':'face = a'}[p]
    if r<.34: b=e()
    elif r<.46: b=f'{use}; {e()}'
    elif r<.58: b=f'if num > {R([0,3,50])} {{ {e()} }}; {e()}' if k!='None' else 'if num > 3 { return }; num++'
    elif r<.66: b=f'switch {{ case num > 3: {e()}; default: {e()} }}'
    elif r<.72: b=f'panic({R([chr(34)+"stop"+chr(34),"errBase","num"])})'
    elif r<.78: b=f'defer change(); {e()}'
    elif r<.84: b=f'for {{ num++; if num > 2 {{ {e()} }} }}' if k!='None' else 'for range 2 { num++ }'
    elif r<.94 and k!='None':
        res,ns=named(k); vals=ex(k)
        b=R([f'{", ".join(ns)} = {vals}; return',f'defer func() {{ recover() }}(); {", ".join(ns)} = {vals}; panic(1)',e(),'return'])
    else: b=f'{{ x := num; _ = x }}; {e()}'
    return f'func({P}) {res} {{ {b} }}'
kinds=list(K); types=[]  # (type name, kind, params, decl, conversion func type or None)
for k in kinds:
    for p in PAR:
        if p and random.random()<.55: continue
        sig=f'func({PAR[p][0]}) {K[k][0]}'.strip()
        if p!='S': types.append((f'Fs{k}{p}',k,p,f'type Fs{k}{p} []{sig}',sig))
        types.append((f'Ds{k}{p}',k,p,f'type D{k}{p} {sig}\ntype Ds{k}{p} []D{k}{p}',f'D{k}{p}'))
        if not p and K[k][1]: types.append((f'Gs[{K[k][0]}]',k,p,'',sig)); types.append((f'Gd[{K[k][0]}]',k,p,'',f'Gf[{K[k][0]}]'))
        if random.random()<.3: types.append((f'[]{sig}',k,p,'',sig))
def shown(k,vals):
    out=[]
    ks=[k] if K[k][1] else next(([a,b] for a,b in PAIRS if a+b==k),[])
    for kk,v in zip(ks,vals): out.append(f'shown({v})')
    return ', '.join(out)
seen={}; funcs=[]; calls=[]
def printer(t,k,p):
    if t in seen: return seen[t]
    n=f'run{len(seen)}'; seen[t]=n
    ks=[k] if K[k][1] else next(([a,b] for a,b in PAIRS if a+b==k),[])
    vs=['a','b'][:len(ks)]; call=f'f({PAR[p][1]})'
    body=(f'{", ".join(vs)} := {call}\n\t\t\tfmt.Print(" ", {shown(k,vs)})' if vs else f'{call}\n\t\t\tfmt.Print(" done")')
    funcs.append(f'''func {n}(i int, fs {t}) {{
	fmt.Printf("%d %T %d:", i, fs, len(fs))
	for _, f := range fs {{
		if f == nil {{
			fmt.Print(" nil")
			continue
		}}
		func() {{
			defer func() {{
				if r := recover(); r != nil {{
					fmt.Print(" panic ", r)
				}}
			}}()
			{body}
		}}()
	}}
	fmt.Println(" |", num, text)
}}''')
    return n
def stmt(i):
    t,k,p,_,e=R(types); pr=printer(t,k,p)
    def v():
        r=random.random()
        if r<.80: return lit(k,p)
        if r<.86: return 'nil'
        if r<.92 : return f'({lit(k,p)})'
        return f'{e if not e.startswith("func") else "("+e+")"}({lit(k,p)})'
    vs=[v() for _ in range(R([1,1,1,2,2,3]))]
    base=R([f'{t}{{}}',f'({t})(nil)',f'{t}{{{lit(k,p)}}}','some','some','some[:0]']); L=[]
    if base.startswith('some'): L=[f'some := make({t}, {R([0,1])}, {R([1,2,8])})']
    a=f'append({base}, {", ".join(vs)})'
    f=R(['direct','var','grow','any','field','lit','named','chain','map','range','spread','loop','defer','ret','ptr','assign','elem'])
    if f=='direct': L+=[f'{pr}({i}, {a})']
    elif f=='var': L+=[f'v := {a}',f'{pr}({i}, v)']
    elif f=='grow': L+=[f'var v {t}',f'for range 3 {{ v = append(v, {", ".join(vs)}) }}',f'{pr}({i}, v)']
    elif f=='any': L+=[f'var v any = {a}',f'w, ok := v.({t})',f'fmt.Print(ok, " ")',f'{pr}({i}, w)']
    elif f=='field': L+=[f'h := struct{{ v {t}; n int }}{{v: {a}, n: 1}}',f'h.v = append(h.v, {lit(k,p)})',f'{pr}({i}, h.v)']
    elif f=='lit': L+=[f'v := func() {t} {{ return {a} }}()',f'{pr}({i}, v)']
    elif f=='named': L+=[f'v, n := func() (r {t}, n int) {{ r = {a}; n = len(r); return }}()',f'_ = n',f'{pr}({i}, v)']
    elif f=='chain': L+=[f'{pr}({i}, append({a}, {lit(k,p)}, {lit(k,p)}))']
    elif f=='map': L+=[f'm := map[string]{t}{{"a": {a}}}',f'm["a"] = append(m["a"], {lit(k,p)})',f'm["b"] = append(m["b"], {lit(k,p)})',f'{pr}({i}, m["a"])',f'{pr}({i}, m["b"])']
    elif f=='range': L+=[f'for k, v := range {a} {{ {pr}({i}, append(({t})(nil), v)); _ = k }}']
    elif f=='spread': L+=[f'{pr}({i}, append(({t})(nil), {a}...))']
    elif f=='loop': L+=[f'var v {t}',f'for j := range 3 {{ v = append(v, {vs[0]}); num += j }}',f'{pr}({i}, v)']
    elif f=='defer': L+=[f'v := {a}',f'defer func() {{ v = append(v, {lit(k,p)}); {pr}({i}, v) }}()']
    elif f=='ret': L+=[f'v, w := func() ({t}, any) {{ return {a}, {R(K["Any"][1])} }}()',f'fmt.Print(shown(w), " ")',f'{pr}({i}, v)']
    elif f=='ptr': L+=[f'var v {t}',f'q := &v',f'*q = append(*q, {", ".join(vs)})',f'{pr}({i}, v)']
    elif f=='assign': L+=[f'v := {t}{{}}',f'v = {a}',f'{pr}({i}, v)']
    elif f=='elem': L+=[f'v := []{t}{{{t}(nil), {a}}}',f'v[0] = append(v[0], {lit(k,p)})',f'{pr}({i}, v[0])',f'{pr}({i}, v[1])']
    elif f=='gen': L+=[f'{pr}({i}, more({t}(nil), {lit(k,p)}))']
    if L[0].startswith('some') and not any('some' in l for l in L[1:]): L=L[1:]
    return L
bodies=[]
for i in range(N):
    bodies.append(f'func t{i}() {{\n\treset()\n\t'+'\n\t'.join(stmt(i))+'\n}')
decl='\n'.join(dict.fromkeys(d for *_,d,_ in types if d))
src=r'''package main

import (
	"errors"
	"fmt"
)

type (
	Name   string
	Flag   bool
	Temp   float64
	Bytes  []byte
	Counts map[string]int
	Thunk  func() int
	small  uint8
	inner  struct{ x, y int }
	myErr  struct{ s string }
	valErr struct{ n int }
)
type List[T any] []T
type Gs[T any] []func() T
type Gf[T any] func() T
type Gd[T any] []Gf[T]

type speaker interface{ speak() string }

func (s small) speak() string  { return fmt.Sprint("small", int(s)) }
func (i inner) speak() string  { return fmt.Sprint("inner", i.x, i.y) }
func (i *inner) sum() int      { return i.x + i.y }
func (e *myErr) Error() string { return "my " + e.s }
func (e valErr) Error() string { return fmt.Sprint("val ", e.n) }

const (
	untyped          = "untyped"
	constName  Name  = "const"
	constSmall small = 7
	constFlag  Flag  = true
	constInt         = 5
)

var (
	num     int
	text    string
	flag    bool
	float   float64
	cplx    complex128
	big     int64
	list    []byte
	face    any
	in      inner
	pair    [2]int
	loud    speaker
	errVar  error
	names   map[string]Name
	flags   map[string]Flag
	temps   map[string]Temp
	smalls  map[string]small
	counts  Counts
	byPtr   map[string]*inner
	errBase = errors.New("base")
)

func reset() { num = 0; change() }

//go:noinline
func change() {
	num++
	n := num
	text = fmt.Sprintf("s%dx", n)
	flag = n%2 == 0
	float = float64(n) + 0.5
	cplx = complex(float, -1)
	big = int64(n) << 33
	list = []byte{byte(n), byte(n + 1), 3}
	face = n
	in = inner{n, n + 1}
	pair = [2]int{n, -n}
	loud = small(n)
	if n%2 == 0 {
		errVar = nil
	} else {
		errVar = valErr{n}
	}
	names = map[string]Name{"k": Name(text)}
	flags = map[string]Flag{"k": Flag(flag)}
	temps = map[string]Temp{"k": Temp(n) / 2}
	smalls = map[string]small{"k": small(n)}
	counts = Counts{"c": n}
	byPtr = map[string]*inner{"k": {n, n}}
}

//go:noinline
func fail(s string) error { return errors.New("fail " + s) }
func setErr() error       { change(); return errVar }
func setA() any           { change(); return num }
func setN() int           { change(); return num }
func setU() uint8         { change(); return byte(num) }
func setS() string        { change(); return text }
func setName() Name       { change(); return Name(text) }
func setB() bool          { change(); return flag }
func setM() small         { change(); return small(num) }
func setL() []byte        { change(); return list }
func counter() int        { num += 2; return num }

func more[S ~[]E, E any](s S, e E) S { return append(append(s, e), e) }

func shown(v any) string {
	switch v := v.(type) {
	case nil:
		return "<nil>"
	case *inner:
		if v == nil {
			return "*inner nil"
		}
		return fmt.Sprintf("*inner %v", *v)
	case error:
		return fmt.Sprintf("%T %v", v, v)
	case func() int:
		if v == nil {
			return "func() int nil"
		}
		return fmt.Sprintf("%T gives %d", v, v())
	case Thunk:
		if v == nil {
			return "Thunk nil"
		}
		return fmt.Sprintf("%T gives %d", v, v())
	}
	return fmt.Sprintf("%T(%#v)", v, v)
}

'''
os.makedirs(f'./{name}',exist_ok=True)
open(f'./{name}/go.mod','w').write(f'module {name}\n\ngo 1.26\n')
open(f'./{name}/main.go','w').write(src+decl+'\n\n'+'\n\n'.join(funcs)+'\n\n'+'\n\n'.join(bodies)+'\n\nfunc main() {\n'+'\n'.join(f'\tt{i}()' for i in range(N))+'\n}\n')
