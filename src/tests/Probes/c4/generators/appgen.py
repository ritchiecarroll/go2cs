import random,sys,os
random.seed(int(sys.argv[1])); N=int(sys.argv[2]); name=sys.argv[3]
V={ # expr: type
'text[0]':'byte','text[1]':'byte','text[1:]':'string','text':'string','flag':'bool','!flag':'bool','num == 1':'bool','num':'int','num+1':'int',
'cplx':'complex128','-cplx':'complex128','cplx+1':'complex128','one':'shape','one.b':'bool','one.in':'inner','one.u':'byte','one.c':'complex128',
'byKey["k"]':'shape','byKey["k"].b':'bool','byKey["k"].in':'inner','byKey["k"].in.x':'int','byKey["k"].c':'complex128','byKey["k"].u':'byte',
'flags["k"]':'bool','array':'[2]byte','array[1]':'byte','array[0]+1':'byte','^array[0]':'byte','ptr.n':'int','ptr.u':'byte','ptr.in':'inner','*ptr':'shape',
'ptr.u+1':'byte','list[0]':'byte','list[1]+2':'byte','smalls["k"]':'small','small(text[0])':'small','small(array[0])':'small','inner(one.in)':'inner','inner(byKey["k"].in)':'inner',
'len(text)':'int','arrays["k"]':'[2]byte','arrays["k"][1]':'byte','face':'any','any(text[1])':'any','any(flag)':'any','flag && num > 0':'bool','num > 3 || flag':'bool',
'float':'float64','float*2':'float64','big["k"]':'big','inner{num, len(text)}':'inner','shape{u: text[0]}':'shape','byte(num)':'byte','face.(byte)':'byte'}
SP=['small','inner']
# defined slice type: (element, values without a call, the call that changes everything)
DS={
'Names':('Name',['"c"','""','"a"+"b"','("p")','Name("q")','Name(text)','Name(text[1:])','text2','constName','names["k"]','Name(byKey2["k"].s)','untyped','`raw`','Name(rune(65))'],'setName()'),
'Texts':('string',['"c"','""','"a"+"b"','text','text[1:]','string(text[0])','untyped','string(names["k"])','byKey2["k"].s','string(list)'],'setS()'),
'Smalls':('small',['3','1+2',"'a'",'small(text[0])','small(array[0])','smalls["k"]','small(num)','constSmall','smalls["k"]+1','small(byKey["k"].u)'],'setM()'),
'Flags':('Flag',['true','num > 1','1 < 2','Flag(flag)','!flags2["k"]','flags2["k"]','num == 1','text > "b"','constFlag','flag2 && num > 1','Flag(flags["k"])'],'setFlag()'),
'Bools':('bool',['true','num > 1','flag','!flag','flags["k"]','bool(flags2["k"])','num == 1','1 < 2'],'setB()'),
'Ints':('int',['1','1+2',"'a'",'num','num+1','len(text)','byKey["k"].in.x','constInt','1 << 3','num << 2','-5','int(text[0])','cap(list)'],'setN()'),
'Bytes':('byte',['1','1+2',"'a'",'text[0]','array[1]','byte(num)','^array[0]','list[0]','255','constInt','byKey["k"].u'],'setU()'),
'Runes':('rune',["'a'","'a'+1",'1','rune(text[0])','rune(num)','constInt',"'\\n'"],'rune(setN())'),
'Floats':('float64',['1','1.5','1+2','float','float*2','float64(num)','constInt','1/2.0',"'a'"],'float64(setN())'),
'Temps':('Temp',['1','1.5','Temp(float)','Temp(num)','constInt','1/2.0','temps["k"]','-temps["k"]'],'Temp(setN())'),
'Cplxs':('complex128',['1','1i','1+2i','cplx','-cplx','cplx+1','1.5','byKey["k"].c','complex(float, 1)'],'complex(float64(setN()), 0)'),
'Anys':('any',['1','"c"','text[0]','flags["k"]','byKey["k"]','byKey["k"].in','nil','num > 1','cplx','-cplx','num','1.5',"'a'",'constSmall','Name("q")','names["k"]','smalls["k"]','face','array[0]+1','func() any { return text[0] }()','[]byte{text[0]}','untyped'],'setA()'),
'Speakers':('speaker',['small(3)','small(text[0])','one.in','byKey["k"].in','loud["k"]','nil','constSmall','smalls["k"]','&inner{num, 1}'],'setM()'),
'Shapes':('shape',['shape{}','one','byKey["k"]','*ptr','shape{u: text[0]}'],'shape{n: setN()}'),
'Rows':('[]byte',['nil','[]byte{text[0]}','list','Bytes{1, text[1]}','[]byte(text)','[]byte("lit")','list[1:]'],'[]byte{setU()}'),
'List[Name]':('Name',['"c"','Name(text)','names["k"]','""','constName'],'setName()'),
'List[any]':('any',['1','"c"','text[0]','flags["k"]','num','names["k"]'],'setA()'),
}
def defined(i):
    t=random.choice(list(DS)); e,vals,c=DS[t]
    vs=[random.choice(vals) for _ in range(random.randint(1,4))]
    r=random.random()
    if r<.55: vs.insert(random.randint(0,len(vs)),c)
    if r<.12: vs.insert(random.randint(0,len(vs)),c)
    base=random.choice([f'{t}{{}}',f'{t}(nil)',f'{t}{{{random.choice(vals)}}}','some','some',f'some[:0]'])
    L=[f'some := make({t}, 1, {random.choice([1,1,2,8])})'] if 'some' in base else []
    a=f'append({base}, {", ".join(vs)})'
    form=random.choice(['var','any','direct','grow','field','method','lit','lit2','named','chain','range','nest','map','ret','gen','assign'])
    if form=='gen' and t.startswith('List'): form='var'
    if form=='var': L+=[f'v := {a}',f'kind({i}, v)']
    elif form=='any': L+=[f'var v any = {a}',f'kind({i}, v)']
    elif form=='direct': L+=[f'kind({i}, {a})']
    elif form=='grow': L+=[f'var v {t}',f'for range 3 {{ v = append(v, {", ".join(vs)}) }}',f'kind({i}, v)']
    elif form=='field': L+=[f'h := struct{{ v {t}; n int }}{{v: {a}, n: num}}',f'kind({i}, h.v, h.n)']
    elif form=='method': L+=[f'kind({i}, {a}.count(), {a})'] if t in('Names','Anys') else [f'kind({i}, len({a}), {a})']
    elif form=='lit': L+=[f'v := func() {t} {{ return {a} }}()',f'kind({i}, v)']
    elif form=='lit2': L+=[f'v, w := func() ({t}, any) {{ return {a}, {val(1)[0]} }}()',f'kind({i}, v, w)']
    elif form=='named': L+=[f'v := func() (r {t}) {{ r = {a}; return }}()',f'kind({i}, v)']
    elif form=='chain': L+=[f'kind({i}, append({a}, {random.choice(vals)}, {random.choice(vals)}))']
    elif form=='range': L+=[f'for k, v := range {a} {{ kind({i}, k, v) }}']
    elif form=='nest': L+=[f'kind({i}, append([]any{{}}, {a}, {val(1)[0]})...)']
    elif form=='map': L+=[f'm := map[string]{t}{{"a": {a}}}',f'm["a"] = append(m["a"], {random.choice(vals)})',f'kind({i}, m)']
    elif form=='ret': L+=[f'v, w := {a}, {random.choice(vals+[c]) if not "nil" in vals else c}',f'kind({i}, v, w)']
    elif form=='gen': L+=[f'kind({i}, more({t}{{}}, {e}({c}), {e}({c})))'] if e!='[]byte' else [f'kind({i}, {a})']
    elif form=='assign': L+=[f'v := {t}{{}}',f'v = {a}',f'kind({i}, v)']
    if any('some' in l for l in L[1:]) is False and L[0].startswith('some'): L=L[1:]
    return L
def call(t=None):
    t=t or random.choice(['string','int','byte','bool','inner','small','any'])
    return {'string':'setS()','int':'setN()','byte':'setU()','bool':'setB()','inner':'setI()','small':'setM()','any':'setA()'}[t],t
def val(d=0,types=None):
    c=[(e,t) for e,t in V.items() if types is None or t in types]
    r=random.random()
    if r<.3: 
        return call(random.choice(types) if types else None)
    if d<2 and types is None and r<.38: return 'append([]any{}, '+', '.join(val(d+1)[0] for _ in range(random.randint(1,3)))+')','slice'
    if d<2 and types is None and r<.44:
        return 'pick('+', '.join(val(d+1)[0] for _ in range(random.randint(1,3)))+')','any'
    if d<2 and types is None and r<.50:
        a,b=val(d+1),val(d+1); return f'join(func() (any, any) {{ return {a[0]}, {b[0]} }}())','any'
    if d<2 and types is None and r<.54:
        a=val(d+1); return f'func() any {{ return {a[0]} }}()','any'
    return random.choice(c)
T=lambda t:'any' if t=='slice' else t
def res(vs): return ', '.join(random.choice(['any','any',T(t)]) for _,t in vs)
out=[]
for i in range(N):
    form=random.choice(['append']*4+['appends']*2+['typed','base','spread','lit','lit','lit','litin','named','defer','go','field'])
    vs=[val() for _ in range(random.randint(2,4))]
    e=', '.join(v for v,_ in vs); L=[]
    if form=='append': L=[f'show({i}, append([]any{{}}, {e})...)']
    elif form=='appends':
        vs=[val(0,SP) for _ in range(random.randint(2,4))]; L=[f'speak({i}, append([]speaker{{}}, {", ".join(v for v,_ in vs)}))']
    elif form=='typed':
        t=random.choice(['byte','bool','inner','small']); vs=[val(0,[t]) for _ in range(3)]; L=[f'fmt.Println({i}, append([]{t}{{}}, {", ".join(v for v,_ in vs)}))']
    elif form=='base': L=[f'some := []any{{{val()[0]}}}',f'some = append(some[:1:1], {e})',f'show({i}, some...)']
    elif form=='spread': L=[f'some := []any{{{e}}}',f'show({i}, append(append(some[:1:1], {val()[0]}, {val()[0]}), some...)...)']
    else:
        n=len(vs); r=[f'r{j}' for j in range(n)]; rs=res(vs)
        lit=f'func() ({rs}) {{ return {e} }}'
        if form=='named': lit='func() ('+', '.join(f'a{j} {t}' for j,t in enumerate(rs.split(', ')))+f') {{ return {e} }}'
        if form=='litin':
            ws=[val(1) for _ in range(random.randint(2,4))]
            lit=f'func() ({rs}) {{ {", ".join(f"q{j}" for j in range(len(ws)))} := func() ({res(ws)}) {{ return {", ".join(w for w,_ in ws)} }}(); show({i}, {", ".join(f"q{j}" for j in range(len(ws)))}); return {e} }}'
        use=[f'{", ".join(r)} := {lit}()',f'show({i}, {", ".join(r)})']
        if form=='defer': L=['func() { defer func() { '+'; '.join(use)+' }() }()']
        elif form=='go': L=['done := make(chan bool)','go func() { '+'; '.join(use)+'; close(done) }()','<-done']
        elif form=='field': L=[f'h := struct{{ f func() ({rs}) }}{{{lit}}}',f'{", ".join(r)} := h.f()',use[1]]
        else: L=use
    if len(sys.argv)>4 and random.random()<float(sys.argv[4]): L=defined(i)
    sig=random.choice(['','(any, any)','(byte, string)','(any, any, any)','(bool, int, any)'])
    ret={'':'','(any, any)':'return nil, nil','(byte, string)':'return 0, ""','(any, any, any)':'return nil, nil, nil','(bool, int, any)':'return false, 0, nil'}[sig]
    out.append(f'func t{i}() {sig} {{\n\treset()\n\t'+'\n\t'.join(L)+(f'\n\t{ret}' if ret else '')+'\n}\n')
head='''package main

import "fmt"

type inner struct{ x, y int }
type shape struct {
	b  bool
	n  int
	c  complex128
	u  byte
	in inner
}
type big struct{ v [20]int }
type small byte
type Name string
type Flag bool
type Temp float64
type (
	Names    []Name
	Texts    []string
	Smalls   []small
	Flags    []Flag
	Bools    []bool
	Ints     []int
	Bytes    []byte
	Runes    []rune
	Floats   []float64
	Temps    []Temp
	Cplxs    []complex128
	Anys     []any
	Speakers []speaker
	Shapes   []shape
	Rows     [][]byte
)
type List[T any] []T
type texts struct{ s string }

func (n Names) count() int { return len(n) }
func (n Anys) count() int  { return len(n) }

func more[S ~[]E, E any](s S, a, b E) S { return append(append(s, a), b) }

const (
	untyped         = "untyped"
	constName  Name = "const"
	constSmall small = 7
	constFlag  Flag = true
	constInt        = 5
)

type speaker interface{ speak() string }

func (s small) speak() string { return fmt.Sprint("small ", byte(s)) }
func (i inner) speak() string { return fmt.Sprint("inner ", i.x, i.y) }

var (
	step   int
	text   string
	flag   bool
	num    int
	float  float64
	cplx   complex128
	one    shape
	byKey  map[string]shape
	flags  map[string]bool
	array  [2]byte
	arrays map[string][2]byte
	smalls map[string]small
	bigs   int
	big_   = map[string]big{}
	list   []byte
	ptr    *shape
	face   any
	names  map[string]Name
	text2  Name
	flags2 map[string]Flag
	flag2  Flag
	byKey2 map[string]texts
	loud   map[string]inner
	temps  map[string]Temp
)

func change() {
	step++
	n := step
	text = string(rune('a'+n)) + string(rune('k'+n)) + "tail"[:n%4]
	flag, num, float, cplx = n%2 == 1, n, float64(n)/2, complex(float64(n), 1)
	one = shape{flag, n, cplx, byte(n), inner{n, n + 1}}
	byKey = map[string]shape{"k": one}
	flags = map[string]bool{"k": flag}
	array = [2]byte{byte(n), byte(n + 1)}
	arrays = map[string][2]byte{"k": array}
	smalls = map[string]small{"k": small(n)}
	big_ = map[string]big{"k": {[20]int{n}}}
	list = []byte{byte(n), byte(n + 1)}
	ptr = &shape{flag, n, cplx, byte(n), inner{n, n + 1}}
	face = byte(n)
	names = map[string]Name{"k": Name(text)}
	text2 = Name(text)
	flags2 = map[string]Flag{"k": Flag(flag)}
	flag2 = Flag(flag)
	byKey2 = map[string]texts{"k": {text}}
	loud = map[string]inner{"k": {n, n + 1}}
	temps = map[string]Temp{"k": Temp(n) / 2}
}

func reset() { step = 0; change() }

//go:noinline
func setS() string { change(); return "S" }

//go:noinline
func setN() int { change(); return 100 + step }

//go:noinline
func setU() byte { change(); return byte(100 + step) }

//go:noinline
func setB() bool { change(); return step%3 == 0 }

//go:noinline
func setI() inner { change(); return inner{-step, 0} }

//go:noinline
func setM() small { change(); return small(200 + step) }

//go:noinline
func setA() any { change(); return "A" }

//go:noinline
func pick(values ...any) any { change(); return fmt.Sprint(values...) }

//go:noinline
func join(a, b any) any { return fmt.Sprint(a, "|", b) }

//go:noinline
func setName() Name { change(); return "N" }

//go:noinline
func setFlag() Flag { change(); return step%3 == 0 }

func kind(i int, values ...any) {
	fmt.Print(i)
	for _, v := range values {
		if m, ok := v.(Speakers); ok {
			fmt.Print(" ", len(m))
			for _, s := range m {
				if s == nil {
					fmt.Print(" none")
				} else {
					fmt.Print(" ", s.speak())
				}
			}
			continue
		}
		if m, ok := v.(map[string]Speakers); ok {
			v = len(m["a"])
		}
		if m, ok := v.(*inner); ok {
			v = *m
		}
		fmt.Printf(" %T %v;", v, v)
	}
	fmt.Println()
}

func show(i int, values ...any) { fmt.Println(i, values) }

func speak(i int, values []speaker) {
	for _, v := range values {
		fmt.Print(i, " ", v.speak(), "; ")
	}
	fmt.Println()
}

'''.replace('big_ ','bigOf').replace('\tbigs   int\n','')
src=head+'\n'.join(out)+'\nfunc main() {\n'+''.join(f'\tt{i}()\n' for i in range(N))+'}\n'
src=src.replace('big["k"]','bigOf["k"]')
d=f'./{name}'; os.makedirs(d,exist_ok=True); open(d+'/main.go','w').write(src); open(d+'/go.mod','w').write(f'module {name}\n\ngo 1.26\n')
