# pafuzz.py <seed> <name>: $OUT/<name>, random nests of defer, recover and panic: re-raised, replaced and run-time panics, named results,
# Goexit, method values, loops that defer, recursion that a panic leaves; the last call panics uncaught, so its stack trace is compared too
import os,random,sys
seed,name=int(sys.argv[1]),sys.argv[2]; R=random.Random(seed); pick=R.choice; N=R.randrange(6,11)
class G:
    def __init__(s): s.o=[]; s.i=1; s.n=0
    def put(s,l): s.o.append('\t'*s.i+l)
    def raise_(s):
        s.n+=1
        return pick([f'panic("p{s.n}")',f'panic({s.n})',f'panic(fmt.Errorf("e{s.n}: %w", errBase))',f'panic(custom{{{s.n}}})',f'panic(&custom{{{s.n}}})','_ = zeros[n+7]','var m map[string]int; m["a"] = n','var p *node; p.v = n','_ = 7 / zero','_ = any(n).(string)','_ = zeros[2:zero]','panic(nil)','close(closed)','leave(3, "deep")'])
    def deferred(s,k,d):
        s.put('defer func() {'); s.i+=1; r=R.randrange(9)
        if r<3: s.put(f'if r := recover(); r != nil {{ note("{k} got", show(r)) }}')
        elif r==3: s.put(f'if r := recover(); r != nil {{ note("{k} again", show(r)); panic(r) }}')
        elif r==4: s.put(f'r := recover(); note("{k} new", show(r)); {s.raise_()}')
        elif r==5: s.put(f'note("{k} runs"); res += {R.randrange(1,9)}')
        elif r==6: s.put(f'if n%2 == {R.randrange(2)} {{ {s.raise_()} }}')
        elif r==7 and d<2: s.block(k,d+1)
        else: s.put(f'defer func() {{ note("{k} inner", show(recover())) }}(); {s.raise_()}')
        s.i-=1; s.put('}()')
    def block(s,k,d):
        for _ in range(R.randrange(1,4)):
            r=R.randrange(13)
            if r<4: s.deferred(k,d)
            elif r==4: s.put(f'defer note("{k} arg", n, res)')
            elif r==5: s.put(f'defer nd.say(n + {R.randrange(9)})')
            elif r==6: s.put('for i := range 3 { defer func() { note("loop", i, res); res++ }() }')
            elif r==7 and k<N-1: s.put(f'res += f{R.randrange(k+1,N)}(n + {R.randrange(1,4)})')
            elif r==8: s.put(f'if n%3 == {R.randrange(3)} {{ {s.raise_()} }}')
            elif r==9 and k<N-1: s.put(f'func() {{ defer func() {{ note("lit", show(recover())) }}(); res += f{R.randrange(k+1,N)}(n) }}()')
            elif r==10: s.put(f'climb({R.randrange(2,30)}, n)')
            elif r==11 and k<N-1: s.put(f'inGoroutine(func() {{ res += f{R.randrange(k+1,N)}(n + 1) }}, {pick(["true","false"])})')
            else: s.put(f'res = res*2 + {R.randrange(9)}')
def func(k):
    g=G()
    for _ in range(R.randrange(1,3)): g.block(k,0)
    if R.random()<.6: g.put(g.raise_())
    return f'func f{k}(n int) (res int) {{\n\tnote("f{k}", n)\n\tnd := &node{{n}}\n\t_ = nd\n'+'\n'.join(g.o)+'\n\treturn res + n\n}\n'
src='''package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
)

type node struct{ v int }

func (n *node) say(k int) { note("say", n.v, k); n.v += k }

type custom struct{ n int }

func (c custom) Error() string { return fmt.Sprint("custom ", c.n) }

var (
	errBase = errors.New("base")
	zeros   = make([]int, 3)
	zero    int
	closed  = func() chan int { c := make(chan int); close(c); return c }()
	lines   int
)

func note(vs ...any) {
	if lines++; lines > 4000 {
		os.Exit(3)
	}
	fmt.Println(vs...)
}

func show(r any) string {
	if e, ok := r.(error); ok {
		var rt runtime.Error
		return fmt.Sprintf("%T %v base=%v runtime=%v", r, e, errors.Is(e, errBase), errors.As(e, &rt))
	}
	return fmt.Sprintf("%T %v", r, r)
}

// leave panics at the bottom of a recursion that defers at every level.
func leave(depth int, v string) {
	defer func() { zero += 0 }()
	if depth == 0 {
		panic(v)
	}
	leave(depth-1, v)
}

// climb recovers a panic on the way up, and raises it again at every fifth level.
func climb(depth, n int) {
	defer func() {
		if r := recover(); r != nil {
			if depth%5 == 0 {
				note("climb", depth, show(r))
			}
			if depth > 1 && depth%7 != 0 {
				panic(r)
			}
		}
	}()
	if depth > 40 {
		panic(fmt.Sprint("top ", n))
	}
	climb(depth+1, n)
}

func inGoroutine(f func(), exit bool) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { note("goroutine", show(recover())) }()
		if exit {
			defer runtime.Goexit()
		}
		f()
	}()
	wg.Wait()
}

func names() string {
	pcs := make([]uintptr, 30)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	var s []string
	for {
		f, more := frames.Next()
		if strings.HasPrefix(f.Function, "main.") {
			s = append(s, strings.TrimPrefix(f.Function, "main."))
		}
		if !more {
			return strings.Join(s, " ")
		}
	}
}

'''+'\n'.join(func(k) for k in range(N))+f'''
func main() {{
	for k, f := range []func(int) int{{{', '.join(f'f{k}' for k in range(N))}}} {{
		for n := range 3 {{
			func() {{
				defer func() {{ note("main", k, n, show(recover())) }}()
				note("result", f(n))
			}}()
		}}
	}}
	func() {{
		defer func() {{ r := recover(); note(show(r), names()) }}()
		leave(200, "far")
	}}()
	for k := range 6 {{
		_ = k
	}}
	f{R.randrange(N)}({R.randrange(3)})
	leave({R.randrange(2,8)}, "end")
}}
'''
out=os.environ.get('OUT','out'); d=f'{out}/{name}'; os.makedirs(d,exist_ok=True); open(d+'/main.go','w').write(src); open(d+'/go.mod','w').write(f'module {name}\n\ngo 1.23\n')
