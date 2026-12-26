# defers.py SEED CASES NAME: defer, go and a method value of a value or pointer method, of a variable, a field, an element, an embed (one to three deep,
# by value or by pointer, exported or not, of this or another package, under an alias, generic, in an unnamed struct), where the receiver or the
# argument changes between the statement and the call. One line for a function.
import os,random,sys
seed,N,name=int(sys.argv[1]),int(sys.argv[2]),sys.argv[3]; R=random.Random(seed); pick=R.choice; P=lambda p: R.random()<p
LIB='''package lib

import "fmt"

type inner struct {
	N   int
	Log []string
	A   [2]int
}

func (i *inner) Ptr(s string) { i.N++; i.A[1]++; Out = append(Out, fmt.Sprint("ptr", s, i.N, i.A)) }
func (i inner) Val(s string)  { i.N += 100; Out = append(Out, fmt.Sprint("val", s, i.N, i.A)) }
func (i *inner) Get() int     { return i.N }
func (i *inner) Sig(c chan int) { i.N++; Out = append(Out, fmt.Sprint("sig", i.N)); c <- 1 }
func (i inner) SigV(c chan int) { i.N++; Out = append(Out, fmt.Sprint("sigv", i.N)); c <- 1 }

type mid struct{ inner }
type Low struct {
	N int
	A [2]int
}

func (i *Low) Ptr(s string) { i.N++; i.A[1]++; Out = append(Out, fmt.Sprint("ptr", s, i.N, i.A)) }
func (i Low) Val(s string)  { i.N += 100; Out = append(Out, fmt.Sprint("val", s, i.N, i.A)) }

func (i *Low) Sig(c chan int) { i.N++; Out = append(Out, fmt.Sprint("sig", i.N)); c <- 1 }
func (i Low) SigV(c chan int) { i.N++; Out = append(Out, fmt.Sprint("sigv", i.N)); c <- 1 }

type Hid struct{ inner }
type Hid2 struct{ mid }
type HidP struct{ *inner }
type Pub struct{ Low }
type PubP struct{ *Low }
type Gen[T any] struct {
	V T
	N int
	A [2]int
}

func (g *Gen[T]) Ptr(s string) { g.N++; g.A[1]++; Out = append(Out, fmt.Sprintf("ptr%s %v %d %v", s, g.V, g.N, g.A)) }
func (g Gen[T]) Val(s string)  { g.N += 100; Out = append(Out, fmt.Sprintf("val%s %v %d %v", s, g.V, g.N, g.A)) }

func (i *Gen[T]) Sig(c chan int) { i.N++; Out = append(Out, fmt.Sprint("sig", i.N)); c <- 1 }
func (i Gen[T]) SigV(c chan int) { i.N++; Out = append(Out, fmt.Sprint("sigv", i.N)); c <- 1 }

type Alias = Hid
type LowA = Low

var Out []string

func NewHid(n int) (h Hid)    { h.N = n; return }
func NewHid2(n int) (h Hid2)  { h.N = n; return }
func NewHidP(n int) HidP      { return HidP{&inner{N: n}} }
func NewPub(n int) Pub        { return Pub{Low{N: n}} }
func NewPubP(n int) PubP      { return PubP{&Low{N: n}} }
func NewLow(n int) Low        { return Low{N: n} }
func NewGen(n int) Gen[int]   { return Gen[int]{V: 7, N: n} }
'''
T={ # type: (constructor, comparable by copy)
 'lib.Hid':'lib.NewHid','lib.Hid2':'lib.NewHid2','lib.HidP':'lib.NewHidP','lib.Pub':'lib.NewPub','lib.PubP':'lib.NewPubP','lib.Low':'lib.NewLow','lib.Alias':'lib.NewHid','lib.LowA':'lib.NewLow','lib.Gen[int]':'lib.NewGen','low':'newLow','e1':'newE1','e2':'newE2','e3':'newE3','ep':'newEP','el':'newEL','el2':'newEL2','ea':'newEA','eg':'newEG','egp[string]':'newEGP','eh':'newEH','lowA':'newLow','elp':'newELP'}
HEAD=f'''package main

import (
	"fmt"
	"strings"

	"example.com/{name}/lib"
)

type low struct {{
	N int
	A [2]int
}}

func (i *low) Ptr(s string) {{ i.N++; i.A[1]++; lib.Out = append(lib.Out, fmt.Sprint("ptr", s, i.N, i.A)) }}
func (i low) Val(s string)  {{ i.N += 100; lib.Out = append(lib.Out, fmt.Sprint("val", s, i.N, i.A)) }}

func (i *low) Sig(c chan int) {{ i.N++; lib.Out = append(lib.Out, fmt.Sprint("sig", i.N)); c <- 1 }}
func (i low) SigV(c chan int) {{ i.N++; lib.Out = append(lib.Out, fmt.Sprint("sigv", i.N)); c <- 1 }}

type lowA = low
type e1 struct{{ low }}
type e2 struct{{ e1 }}
type e3 struct{{ *e2 }}
type ep struct{{ *low }}
type el struct{{ lib.Low }}
type el2 struct{{ lib.Pub }}
type elp struct{{ *lib.Pub }}
type ea struct{{ lowA }}
type eh struct{{ lib.Hid }}
type eg struct{{ lib.Gen[string] }}
type egp[T any] struct{{ *lib.Gen[T] }}

func newLow(n int) low           {{ return low{{N: n}} }}
func newE1(n int) e1             {{ return e1{{low{{N: n}}}} }}
func newE2(n int) e2             {{ return e2{{newE1(n)}} }}
func newE3(n int) e3             {{ x := newE2(n); return e3{{&x}} }}
func newEP(n int) ep             {{ return ep{{&low{{N: n}}}} }}
func newEL(n int) el             {{ return el{{lib.NewLow(n)}} }}
func newEL2(n int) el2           {{ return el2{{lib.NewPub(n)}} }}
func newELP(n int) elp           {{ x := lib.NewPub(n); return elp{{&x}} }}
func newEA(n int) ea             {{ return ea{{low{{N: n}}}} }}
func newEH(n int) eh             {{ return eh{{lib.NewHid(n)}} }}
func newEG(n int) eg             {{ return eg{{lib.Gen[string]{{V: "g", N: n}}}} }}
func newEGP(n int) egp[string]   {{ return egp[string]{{&lib.Gen[string]{{V: "p", N: n}}}} }}

func ask(id string, f func()) {{
	lib.Out = nil
	defer func() {{
		if r := recover(); r != nil {{
			lib.Out = append(lib.Out, "PANIC "+strings.SplitN(fmt.Sprint(r), "\\n", 2)[0])
		}}
		fmt.Println(id, strings.Join(lib.Out, "; "))
	}}()
	f()
}}

func note(s string, n int) int {{ lib.Out = append(lib.Out, fmt.Sprint(s, n)); return n }}
func arg(s string) string     {{ lib.Out = append(lib.Out, "arg"+s); return s }}
func wait(f func(c chan int)) {{ c := make(chan int); f(c); <-c }}
'''
out=[HEAD]; main=[]
for c in range(N):
    t=pick(list(T)); mk=T[t]; m=pick(['Ptr','Ptr','Val']); kind=pick(['defer','defer','defer','go','gos','gos','value','loop']); a=pick(['"a"','arg("a")','s'])
    form=pick(['var','ptr','field','elem','arr','mapptr','pp','unnamed','ptrunnamed','param','idxcall','call','nilptr','global','closure','fieldptr','alias','gen'])
    if form=='nilptr' and kind in('gos','go'): kind='defer'   # in a goroutine it ends the program in Go too
    pre=['\ts := "s"','\t_ = s']; chg=['\ts = "t"']
    if form=='var': pre+=[f'\tx := {mk}(1)']; r='x'; chg+=['\tx.N = 10',f'\tx = {mk}(20)'][:R.randint(1,2)]
    elif form=='ptr': pre+=[f'\ty := {mk}(1)','\tx := &y']; r='x'; chg+=[pick(['\ty.N = 10',f'\tz := {mk}(30)\n\tx = &z'])]
    elif form=='field': pre+=[f'\tx := struct {{\n\t\tF {t}\n\t\tn int\n\t}}{{F: {mk}(1)}}']; r='x.F'; chg+=[pick(['\tx.F.N = 10',f'\tx.F = {mk}(40)'])]
    elif form=='elem': pre+=[f'\tx, i := []{t}{{{mk}(1), {mk}(2)}}, 0']; r=pick(['x[i]','x[note("i", i)]','x[len(x)-1]']); chg+=['\ti = 1\n\t_ = i',pick(['\tx[0].N = 10','\tx = nil',f'\tx[0] = {mk}(50)'])]
    elif form=='arr': pre+=[f'\tx, i := [2]{t}{{{mk}(1), {mk}(2)}}, 0']; r='x[i]'; chg+=['\ti = 1\n\t_ = i','\tx[0].N = 10']
    elif form=='mapptr': pre+=[f'\ty := {mk}(1)',f'\tx := map[string]*{t}{{"k": &y}}']; r='x["k"]'; chg+=[pick(['\tdelete(x, "k")','\ty.N = 10'])]
    elif form=='pp': pre+=[f'\ty := {mk}(1)','\tx := &y','\tp := &x']; r='(*p)'; chg+=[f'\tz := {mk}(60)','\t*p = &z']
    elif form=='unnamed': pre+=[f'\tx := struct{{ {t} }}{{{mk}(1)}}']; r='x'; chg+=['\tx.N = 10']
    elif form=='ptrunnamed': pre+=[f'\tx := &struct{{ {t} }}{{{mk}(1)}}']; r='x'; chg+=[pick(['\tx.N = 10','\tx = nil'])]
    elif form=='param': pre+=[]; r='x'; chg+=['\tx.N = 10']
    elif form=='idxcall': pre+=[f'\ty := {mk}(1)',f'\tx := func(n int) *{t} {{ note("call", n); return &y }}']; r='x(3)'; chg+=['\ty.N = 10','\tx = nil']
    elif form=='call': pre+=[]; r=f'{mk}(note("mk", 4))'; m='Val'
    elif form=='nilptr': pre+=[f'\tvar x *{t}']; r='x'; chg+=[f'\ty := {mk}(1)','\tx = &y']
    elif form=='global': out.append(f'var g{c} = {mk}(1)'); r=f'g{c}'; chg+=[f'\tg{c}.N = 10']
    elif form=='closure': pre+=[f'\tx := {mk}(1)','\tf := func() { x.N += 5 }']; r='x'; chg+=['\tf()']
    elif form=='fieldptr': pre+=[f'\ty := {mk}(1)',f'\tx := struct{{ F *{t} }}{{&y}}']; r='x.F'; chg+=[pick(['\tx.F = nil','\ty.N = 10'])]
    elif form=='alias': pre+=[f'\ttype al = {t}',f'\tvar x al = {mk}(1)']; r=pick(['x','(&x)']); chg+=['\tx.N = 10']
    elif form=='gen': pre+=[f'\tx := lib.Gen[{t}]{{V: {mk}(1)}}']; r='x.V'; chg+=['\tx.V.N = 10']
    if form=='mapptr' and t in(): pass
    if form in('unnamed','ptrunnamed') and '[' in t: r=r   # embeds an instantiated type, as Go allows
    st={'defer':f'\tdefer {r}.{m}({a})','go':None,'gos':None,'value':f'\tf0 := {r}.{m}','loop':None}[kind]
    tail='\tlib.Out = append(lib.Out, "end")'
    body=pre[:]
    if kind=='defer': body+=[st]+chg+[tail]
    elif kind=='value': body+=[st]+chg+['\tf0(s)',tail]
    elif kind=='loop': body+=['\tfor j := range 3 {','\t\tif j > 0 {','\t\t\tcontinue','\t\t}',f'\t\tdefer {r}.{m}({a})','\t}']+chg+[tail]
    elif kind=='gos': # what changes before the wait is not what the call reads
        body+=['\tc := make(chan int)',f'\tgo {r}.{"SigV" if m=="Val" else "Sig"}(c)']+[x for x in chg if '.N' not in x and 'x = ' in x and form in('ptr','idxcall','ptrunnamed') or 'i = 1' in x]+['\t<-c']+[x for x in chg if not (form=='ptr' and 'z :=' in x)]+[tail]
    else:   # go: nothing it shares changes until it has run
        body+=[f'\tdone := make(chan int)','\tgo func() {',f'\t\tdefer close(done)',f'\t\tdefer {r}.{m}({a})','\t}()','\t<-done']+chg+[tail]
    main.append(f'\task("q{c}", {"q%d"%c if form!="param" else "func() { q%d(%s(1)) }"%(c,mk)})')
    out.append(f'func q{c}({"x "+t if form=="param" else ""}) {{ // {t} {form} {kind} {m}\n'+'\n'.join(body)+'\n}\n')
os.makedirs(name+'/lib',exist_ok=True); open(name+'/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n'); open(name+'/lib/lib.go','w').write(LIB)
open(name+'/main.go','w').write('\n'.join(out)+'\nfunc main() {\n'+'\n'.join(main)+'\n}\n')
