import random,sys,os
r=random.Random(int(sys.argv[1])); n=int(sys.argv[2]); name=sys.argv[3]
out=['''package main

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
)

var _ sync.Mutex
var never bool
var trace int

type T struct{ n int }

var looks int

// window: room for size frames, from skip on; and the two callers there
func window(skip, size int) string {
	pcs := make([]uintptr, size)
	n := runtime.Callers(skip, pcs)
	out := fmt.Sprint("<", skip, "+", size, "=", n)
	fr := runtime.CallersFrames(pcs[:n])
	for n > 0 {
		f, more := fr.Next()
		out += fmt.Sprintf(" %s:%d", f.Function[strings.LastIndex(f.Function, "/")+1:], f.Line*b2i(strings.HasPrefix(f.Function, "main.")))
		if !more {
			break
		}
	}
	for i := skip; i < skip+2; i++ {
		_, _, line, ok := runtime.Caller(i)
		if !ok {
			line = -1
		}
		out += fmt.Sprint(" @", line)
	}
	return out + ">"
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func frames(skip int) string {
	looks++
	s := all(skip + 1)
	for i := 0; i < 3; i++ {
		s += window(1+(looks*7+i*5)%23, 1+(looks*3+i)%6)
	}
	return s
}

func all(skip int) string {
	pcs := make([]uintptr, 128)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(skip+1, pcs)])
	var out []string
	for {
		f, more := fr.Next()
		if strings.HasPrefix(f.Function, "main.") {
			out = append(out, fmt.Sprintf("%s:%d", f.Function[5:], f.Line))
		} else if f.Function != "runtime.main" {
			out = append(out, f.Function[strings.LastIndex(f.Function, "/")+1:])
		}
		if !more {
			return strings.Join(out, " ")
		}
	}
}

func printed() string {
	var out []string
	ls := strings.Split(string(debug.Stack()), "\\n")
	for i, l := range ls {
		if i == 0 || l == "" || strings.HasPrefix(l, "\\t") || strings.HasPrefix(l, "runtime/debug.") || strings.HasPrefix(l, "main.printed") {
			continue
		}
		if k := strings.LastIndex(l, "("); k > 0 {
			l = l[:k]
		}
		if strings.HasPrefix(l, "main.") && i+1 < len(ls) {
			p := ls[i+1]
			p = p[strings.LastIndex(p, ":"):]
			if k := strings.Index(p, " "); k > 0 {
				p = p[:k]
			}
			l = l[5:] + p
		}
		out = append(out, l)
	}
	return strings.Join(out, " ")
}

func fail(k int, t *T) {
	switch k {
	case 0:
		panic("p")
	case 1:
		_ = []int{1}[t.n+k]
	case 2:
		var m map[string]int
		m["a"] = 1
	case 3:
		var p *T
		p.n++
	case 4:
		var x any = t
		_ = x.(string)
	case 5:
		panic(errors.New("e"))
	}
}

func note() { trace++ }
''']
body=[]; k=[0]
def fn(d):
    """returns a call expression text of a chain of depth d ending in a failure"""
    k[0]+=1; me=k[0]
    if d==0:
        c=r.randint(0,5); x=r.random()
        if x<.5: return f"fail({c}, &T{{3}})"
        body.append(f"func f{me}() {{\n\tnote()\n\tfail({c}, &T{{2}})\n}}"); return f"f{me}()"
    inner=fn(d-1); kind=r.choice(['plain','defer','defer','unlock','cond','again','againnew','method','closure','rec','two','gen','lit','res','loop','inrecover'])
    L=[]
    sig=f"func f{me}()"; call=f"f{me}()"
    if kind=='plain': L=["note()",inner,"note()"]
    elif kind=='defer': L=["defer note()",inner]
    elif kind=='unlock': L=["var mu sync.Mutex","mu.Lock()","defer mu.Unlock()",inner]
    elif kind=='cond': L=["if never {","\tdefer note()","}",inner]
    elif kind=='again': L=["defer func() {","\tif r := recover(); r != nil {","\t\tnote()","\t\tpanic(r)","\t}","}()",inner]
    elif kind=='againnew': L=["defer func() {","\tr := recover()","\tpanic(fmt.Sprint(\"new \", r))","}()",inner]
    elif kind=='method': sig=f"func (t *T) f{me}()"; call=f"(&T{{{me}}}).f{me}()"; L=[r.choice(["defer note()","note()"]),inner]
    elif kind=='closure': L=["func() {","\t"+r.choice(["defer note()","note()"]),"\t"+inner,"}()"]
    elif kind=='rec': sig=f"func f{me}(d int)"; call=f"f{me}({r.randint(1,3)})"; L=[r.choice(["defer note()","note()","if d == 1 {\n\t\tdefer note()\n\t}"]),"if d > 0 {",f"\tf{me}(d - 1)","\treturn","}",inner]
    elif kind=='two': L=["defer note()","defer func() { note() }()",inner]
    elif kind=='gen': sig=f"func f{me}[P any](v P)"; call=f"f{me}({r.choice(['1','true'])})"; L=["defer note()",inner]
    elif kind=='lit': L=["g := func(f func()) {","\tdefer note()","\tf()","}","g(func() {","\t"+inner,"})"]
    elif kind=='res': sig=f"func f{me}() (n int, err error)"; L=["defer func() { n++ }()",inner,"return 1, nil"]
    elif kind=='loop': L=["for range 2 {","\tdefer note()","}",inner]
    elif kind=='inrecover': L=["func() {","\tdefer func() { recover() }()","\tpanic(\"done\")","}()","defer note()",inner]
    body.append(sig+" {\n\t"+"\n\t".join(L)+"\n}"); return call
tests=[]
for t in range(n):
    c=fn(r.randint(1,5)); x=r.random()
    if x<.8: h=["defer func() {","\tr := recover()","\tfmt.Println(name, r)","\tfmt.Println(\"  C\", frames(1))","\tfmt.Println(\"  S\", printed())","}()",c]
    elif x<.9: h=["defer func() { show(name, recover()) }()",c]
    else: h=["defer note()","defer func() {","\tfmt.Println(name, \"passing\")","\tfmt.Println(\"  C\", frames(1))","\tfmt.Println(\"  S\", printed())","\trecover()","}()","defer note()",c]
    body.append(f"func t{t}(name string) {{\n\t"+"\n\t".join(h)+"\n}"); tests.append(f'\tt{t}("t{t}")' if r.random()<.9 else f'\twg.Go2(func() {{ t{t}("t{t}") }})')
body.append('func show(name string, r any) {\n\tfmt.Println(name, r)\n\tfmt.Println("  C", frames(1))\n\tfmt.Println("  S", printed())\n}')
body.append('type group struct{}\n\nfunc (group) Go2(f func()) {\n\tdone := make(chan bool)\n\tgo func() {\n\t\tdefer close(done)\n\t\tf()\n\t}()\n\t<-done\n}\n\nvar wg group')
body.append("func main() {\n"+"\n".join(tests)+"\n}")
d="./"+name; os.makedirs(d,exist_ok=True); open(d+"/main.go","w").write("\n\n".join(out+body)+"\n"); open(d+"/go.mod","w").write(f"module example.com/{name}\n\ngo 1.26\n")
