import random,sys
r=random.Random(int(sys.argv[1])); n=int(sys.argv[2]); name=sys.argv[3]
k=[0]
def c(): k[0]+=1; return k[0]
def i(d):
    x=r.random()
    if d<=0 or x<.25: return f"i({c()})"
    if x<.5: return f"vs(pair({i(d-1)}))"
    if x<.6: return f"add({i(d-1)}, {i(d-1)})"
    if x<.7: return f"{i(d-1)} + {i(d-1)}"
    if x<.76: return f"mk({i(d-1)}).get({i(d-1)})"
    if x<.82: return f"len(str({i(d-1)}))"
    if x<.88: return r.choice(["g","l","lp.n","7","ss[1].n"])
    if x<.94: return f"mm[string(st({i(d-1)}))]"
    return f"(<-ch({i(d-1)}))"
def recv(d):
    x=r.random()
    if x<.25: return f"mk({i(d)})"
    if x<.35: return f"S{{{i(d)}}}"
    if x<.45: return f"pmk({i(d)})"
    if x<.52: return f"(*pmk({i(d)}))"
    if x<.6: return f"emk({i(d)})"
    if x<.66: return f"emk({i(d)}).S"
    if x<.72: return f"imk({i(d)})"
    if x<.78: return f"mk({i(d)}).self({i(d)})"
    if x<.84: return f"ss[i({c()})%3]"
    if x<.9: return r.choice(["ls","lp","gs","ss[1]","es.S","li"])
    if x<.95: return f"ms[str({i(d)})]"
    return f"wmk({i(d)}).in"
def args(m,d):
    if m=="two" and r.random()<.3: return f"pair({i(d)})"
    q={"show":1,"two":2,"va":r.randint(1,4)}[m]
    return ", ".join(i(d) for _ in range(q))
def call(d):
    m=r.choice(["show","show","two","va"]); return f"{recv(d)}.{m}({args(m,d)})"
def store():
    t=r.choice(["mm[string(st(%s))]","mm[str(%s)]","arr[i(%d)%%4]","mk2(%s)[string(st(1))]"])
    t=t%(c() if "%d" in t else i(1))
    x=r.random()
    if x<.4: return f"{t} = {i(2)}"
    if x<.6: return f"{t} {r.choice(['+=','-=','|='])} {i(2)}"
    if x<.8: return f"l, {t} = pair({i(2)})"
    return f"{t}, l = {i(2)}, {i(2)}"
out=["package main","",'import ("fmt"; "strings"; "sync")','''
var log []string
var mu sync.Mutex
var g = 3
type S struct{ n int }
type E struct{ S }
type I interface{ show(int); two(int,int); va(...int) }
type W struct{ in I }
var ss = []S{{1},{2},{3}}
var gs = S{9}
var ms = map[string]S{"k1":{4},"k2":{5}}
var mm = map[string]int{}
var arr [4]int
func w(s string, n ...int) { mu.Lock(); log = append(log, s+strings.Trim(strings.ReplaceAll(fmt.Sprint(n)," ","_"),"[]")); mu.Unlock() }
func i(n int) int { w("i",n); g++; return n }
func add(a,b int) int { w("add",a,b); return a+b }
func pair(n int) (int,int) { w("pair",n); gs.n++; return n, n+1 }
func vs(x ...int) int { w("vs",x...); ss[1].n++; return len(x) }
func str(n int) string { w("str",n); return fmt.Sprint("k", n) }
func st(n int) []byte { w("st",n); return []byte(fmt.Sprint("k", n%3)) }
func ch(n int) chan int { w("ch",n); c := make(chan int,1); c <- n; return c }
func mk(n int) S { w("mk",n); return S{n} }
func pmk(n int) *S { w("pmk",n); return &S{n} }
func emk(n int) E { w("emk",n); return E{S{n}} }
func imk(n int) I { w("imk",n); return S{n} }
func wmk(n int) W { w("wmk",n); return W{S{n}} }
func mk2(n int) map[string]int { w("mk2",n); return mm }
func (s S) get(n int) int { w("get",s.n,n); return n }
func (s S) self(n int) S { w("self",s.n,n); return S{n} }
func (s S) show(n int) { w("show",s.n,n); done() }
func (s S) two(a, b int) { w("two",s.n,a,b); done() }
func (s S) va(x ...int) { w("va",append([]int{s.n},x...)...); done() }
var fin chan bool
func done() { if fin != nil { fin <- true } }
func run(name string, f func()) {
	log, g, gs, arr = nil, 3, S{9}, [4]int{}
	ss = []S{{1},{2},{3}}
	clear(mm)
	f()
	fmt.Println(name, strings.Join(log, " "), g, gs, ss, mm, arr)
}
''']
names=[]
for t in range(n):
    k[0]=0; x=r.random(); body=["l, lp, ls := 5, &S{6}, S{7}","var li I = S{8}","es := E{S{10}}","_, _, _, _, _ = l, lp, ls, li, es"]
    if x<.55: body+=["defer "+call(2)]+(["defer "+call(1)] if r.random()<.3 else [])+(["lp, ls, l = &S{60}, S{70}, 50"] if r.random()<.4 else [])
    elif x<.75: body+=["fin = make(chan bool)","go "+call(2),"<-fin","fin = nil"]
    else: body+=[store(),store()]
    out.append(f"func t{t}() {{\n\t"+"\n\t".join(body)+"\n}"); names.append(f't{t}')
out.append("func main() {\n"+"\n".join(f'\trun("{x}", {x})' for x in names)+"\n}")
import os
d="./"+name; os.makedirs(d,exist_ok=True); open(d+"/main.go","w").write("\n".join(out)+"\n"); open(d+"/go.mod","w").write(f"module example.com/{name}\n\ngo 1.26\n")
