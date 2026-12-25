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
