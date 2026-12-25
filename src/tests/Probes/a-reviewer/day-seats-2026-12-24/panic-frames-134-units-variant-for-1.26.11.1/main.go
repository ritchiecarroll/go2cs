// What a deferred call sees during a panic: the recovered value, runtime.Callers, runtime.Caller and runtime.Stack,
// for panics the program raises and ones the runtime raises, across functions that defer, recover, panic again, exit
// the goroutine, range over a func, and in other goroutines. One line a unit. WU=<n> runs unit n alone and prints
// "<n> alive"; the units marked fatal end the process and run only that way.
package main

import (
	"errors"; "iter"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
)

var only, _ = strconv.Atoi(os.Getenv("WU"))
var unit int

func show(label string, f func() string) {
	unit++
	if only != 0 && only != unit {
		return
	}
	fmt.Printf("%03d %s: %s\n", unit, label, f())
}

func fatal(label string, f func()) {
	unit++
	if only != unit {
		if only == 0 {
			fmt.Printf("%03d %s: (alone only)\n", unit, label)
		}
		return
	}
	fmt.Printf("%03d %s: starts\n", unit, label)
	f()
}

func base(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[i+1:]
		}
	}
	return path
}

// where lists the functions on the stack of its caller, with the line for those of main.go.
func where() string { return callers(3) }

func callers(skip int) string {
	pcs := make([]uintptr, 64)
	n := runtime.Callers(skip, pcs)
	fr := runtime.CallersFrames(pcs[:n])
	s := ""
	for {
		f, more := fr.Next()
		if s != "" {
			s += " < "
		}
		s += f.Function
		if base(f.File) == "main.go" {
			s += ":" + strconv.Itoa(f.Line)
		}
		if !more {
			break
		}
	}
	return s
}

// stack is runtime.Stack without addresses, arguments and paths: the function lines, and the line for main.go.
func stack() string {
	buf := make([]byte, 1<<16)
	b := buf[:runtime.Stack(buf, false)]
	s, line, first := "", "", true
	flush := func() {
		if first {
			first = false
			line = ""
			return
		}
		if len(line) == 0 {
			return
		}
		if line[0] == '\t' {
			f := line[1:]
			for i := 0; i < len(f); i++ {
				if f[i] == ' ' {
					f = f[:i]
					break
				}
			}
			f = base(f)
			if len(f) > 8 && f[:8] == "main.go:" {
				s += ":" + f[8:]
			}
		} else {
			name := line
			for i := len(name) - 1; i >= 0; i-- {
				if name[i] == '(' {
					name = name[:i]
					break
				}
			}
			if s != "" {
				s += " < "
			}
			s += name
		}
		line = ""
	}
	for _, c := range b {
		if c == '\n' {
			flush()
			continue
		}
		if c != '\r' {
			line += string(rune(c))
		}
	}
	flush()
	return s
}

func val(r any) string {
	switch v := r.(type) {
	case nil:
		return "nil"
	case runtime.Error:
		return "runtime.Error(" + v.Error() + ")"
	case error:
		return "error(" + v.Error() + ")"
	case string:
		return strconv.Quote(v)
	}
	return fmt.Sprintf("%T(%v)", r, r)
}

type T struct{ n int }

func (t *T) deref() int { return t.n }

var zero, five = 0, 5
var arr = []int{1, 2, 3}
var sentinel = errors.New("sentinel")

var kinds = []struct {
	name string
	f    func()
}{
	{"panic of a string", func() { panic("boom") }},
	{"panic of an error", func() { panic(sentinel) }},
	{"panic of a struct", func() { panic(T{7}) }},
	{"panic(nil)", func() { panic(nil) }},
	{"index out of range", func() { _ = arr[five] }},
	{"slice bounds", func() { _ = arr[1:five] }},
	{"write to a nil map", func() { var m map[string]int; m["a"] = 1 }},
	{"nil pointer through a method", func() { var p *T; _ = p.deref() }},
	{"nil pointer field", func() { var p *T; _ = p.n }},
	{"divide by zero", func() { _ = five / zero }},
	{"failed type assertion", func() { var a any = "s"; _ = a.(int) }},
	{"failed assertion to an interface", func() { var a any = T{}; _ = a.(error) }},
	{"close of a nil channel", func() { var c chan int; close(c) }},
	{"close of a closed channel", func() { c := make(chan int); close(c); close(c) }},
	{"send on a closed channel", func() { c := make(chan int, 1); close(c); c <- 1 }},
	{"make with a negative length", func() { _ = make([]int, five-9) }},
	{"negative shift", func() { _ = 1 << (five - 9) }},
	{"array conversion of a short slice", func() { _ = [4]int(arr) }},
	{"a nil func called", func() { var f func(); f() }},
	{"unlock of an unlocked mutex is fatal, so: a WaitGroup below zero", func() { var wg sync.WaitGroup; wg.Add(-1) }},
}

func raise(k int) { kinds[k].f() }

func recovered(k int) (out string) {
	defer func() {
		r := recover()
		out = val(r) + " | " + where()
	}()
	raise(k)
	return "not reached"
}

func stacked(k int) (out string) {
	defer func() {
		before := stack()
		r := recover()
		after := stack()
		out = val(r) + " | " + before + " | the same after recover: " + strconv.FormatBool(before == after)
	}()
	raise(k)
	return "not reached"
}

func level3(k int) int { raise(k); return 1 }
func level2(k int) int { return level3(k) + 1 }
func level1(k int) int { return level2(k) + 1 }

var mu sync.Mutex

func locked2(k int) int {
	mu.Lock()
	defer mu.Unlock()
	return level3(k) + 1
}
func locked1(k int) int {
	defer func() {}()
	return locked2(k) + 1
}

type M struct{ log []string }

func (m *M) step(k int) int {
	defer func() { m.log = append(m.log, "step") }()
	return gen[int](k, 2)
}

func gen[V any](k int, depth int) int {
	var v V
	defer func() { _ = v }()
	if depth > 0 {
		return gen[V](k, depth-1)
	}
	return func() int {
		defer func() {}()
		return level3(k)
	}()
}

func again(k int, fresh bool) int {
	defer func() {
		r := recover()
		if fresh {
			panic(fmt.Sprint("second after ", val(r)))
		}
		panic(r)
	}()
	return level3(k)
}

func whilePanicking(k int) int {
	defer func() { panic("raised in a deferred call") }()
	return level3(k)
}

func onReturn() int {
	defer func() { panic("raised on a normal return") }()
	return 1
}

func seq(yield func(int) bool) {
	defer func() {}()
	for i := 0; i < 3; i++ {
		if !yield(i) {
			return
		}
	}
}

func overFunc(k int) int {
	n := 0
	for i := range iter.Seq[int](seq) {
		n += i
		if i == 1 {
			raise(k)
		}
	}
	return n
}

func seqPanics(yield func(int) bool) {
	yield(0)
	panic("raised by the iterator")
}

func handle(f func()) (out string) {
	defer func() {
		r := recover()
		out = val(r) + " | " + where()
	}()
	f()
	return "no panic"
}

func handleStack(f func()) (out string) {
	defer func() {
		st := stack()
		r := recover()
		out = val(r) + " | " + st
	}()
	f()
	return "no panic"
}

func nested() string { return where() }

type big struct{ pad [1 << 16]byte }

func main() {
	for k := range kinds {
		show("recovered where it was raised, Callers: "+kinds[k].name, func() string { return recovered(k) })
	}
	for k := range kinds {
		show("recovered where it was raised, Stack: "+kinds[k].name, func() string { return stacked(k) })
	}
	for _, k := range []int{0, 4, 7, 9, 10} {
		show("three plain functions below the handler: "+kinds[k].name, func() string { return handle(func() { level1(k) }) })
		show("the same, Stack: "+kinds[k].name, func() string { return handleStack(func() { level1(k) }) })
		show("a function with defer mu.Unlock() between: "+kinds[k].name, func() string {
			s := handle(func() { locked1(k) })
			return s + " | lock free " + strconv.FormatBool(mu.TryLock() && func() bool { mu.Unlock(); return true }())
		})
		show("the same, Stack: "+kinds[k].name, func() string { return handleStack(func() { locked1(k) }) })
		show("a method, a generic function, recursion and a closure, all deferring: "+kinds[k].name, func() string {
			m := &M{}
			return handle(func() { m.step(k) }) + " | " + fmt.Sprint(m.log)
		})
		show("recovered and raised again, the same value: "+kinds[k].name, func() string { return handle(func() { again(k, false) }) })
		show("the same, Stack: "+kinds[k].name, func() string { return handleStack(func() { again(k, false) }) })
		show("recovered and a new panic raised: "+kinds[k].name, func() string { return handle(func() { again(k, true) }) })
		show("a deferred call panics while it passes: "+kinds[k].name, func() string { return handle(func() { whilePanicking(k) }) })
		show("the same, Stack: "+kinds[k].name, func() string { return handleStack(func() { whilePanicking(k) }) })
		show("out of the body of a range over a func: "+kinds[k].name, func() string { return handle(func() { overFunc(k) }) })
		show("the same, Stack: "+kinds[k].name, func() string { return handleStack(func() { overFunc(k) }) })
		show("in another goroutine, recovered there: "+kinds[k].name, func() string {
			c := make(chan string)
			go func() { c <- handle(func() { level1(k) }) }()
			return <-c
		})
		show("the same, Stack: "+kinds[k].name, func() string {
			c := make(chan string)
			go func() { c <- handleStack(func() { level1(k) }) }()
			return <-c
		})
	}
	show("a deferred call panics on a normal return", func() string { return handle(func() { onReturn() }) })
	show("the same, Stack", func() string { return handleStack(func() { onReturn() }) })
	show("the iterator itself panics", func() string {
		return handle(func() {
			for range iter.Seq[int](seqPanics) {
			}
		})
	})
	show("the stack asked twice, and from a function the handler calls", func() (out string) {
		defer func() {
			a, b := where(), where()
			c := nested()
			s1, s2 := stack(), stack()
			r := recover()
			d := where()
			out = fmt.Sprint(a == b, s1 == s2, a == d, " ", val(r), " | ", c)
		}()
		level1(0)
		return ""
	})
	show("runtime.Caller, 0 to 8, in the handler", func() (out string) {
		defer func() {
			recover()
			for i := 0; i < 9; i++ {
				pc, file, line, ok := runtime.Caller(i)
				name := "?"
				if f := runtime.FuncForPC(pc); f != nil {
					name = f.Name()
				}
				if base(file) != "main.go" {
					line = 0
				}
				out += fmt.Sprintf("%d:%s:%d:%v ", i, name, line, ok)
			}
		}()
		level1(4)
		return ""
	})
	show("Callers with skip 0 to 4 in the handler, the first function of each", func() (out string) {
		defer func() {
			recover()
			for skip := 0; skip < 5; skip++ {
				pcs := make([]uintptr, 3)
				n := runtime.Callers(skip, pcs)
				f, _ := runtime.CallersFrames(pcs[:n]).Next()
				out += fmt.Sprintf("%d:%d:%s ", skip, n, f.Function)
			}
		}()
		level1(0)
		return ""
	})
	show("recover in a function the deferred call calls answers nil, the panic goes on", func() string {
		return handle(func() {
			defer func() {
				func() {
					if r := recover(); r != nil {
						panic("recover answered in a nested call")
					}
				}()
			}()
			level1(0)
		})
	})
	show("deferred calls in order, a named result set by the handler, a second panic after the first was recovered", func() string {
		var log []string
		f := func() (n int) {
			defer func() { log = append(log, "outer "+val(recover())); n = 42 }()
			defer func() { log = append(log, "middle") }()
			func() {
				defer func() { log = append(log, "inner "+val(recover())) }()
				level1(0)
			}()
			log = append(log, "between")
			level1(4)
			return 1
		}
		return fmt.Sprint(f(), log)
	})
	show("Goexit in a deferred call during a panic", func() string {
		var log []string
		done := make(chan bool)
		go func() {
			defer close(done)
			defer func() { log = append(log, "last "+val(recover())) }()
			defer func() { log = append(log, "goexit"); runtime.Goexit() }()
			defer func() { log = append(log, "first") }()
			level1(0)
		}()
		<-done
		return fmt.Sprint(log)
	})
	show("a panic in a deferred call during Goexit, recovered", func() string {
		var log []string
		done := make(chan bool)
		go func() {
			defer close(done)
			defer func() { log = append(log, "recovered "+val(recover())) }()
			defer func() { panic("during Goexit") }()
			runtime.Goexit()
		}()
		<-done
		return fmt.Sprint(log)
	})
	show("a recursion 500 deep, the number of frames the handler lists", func() (out string) {
		var rec func(n int) int
		rec = func(n int) int {
			if n == 0 {
				raise(4)
			}
			return rec(n-1) + 1
		}
		defer func() {
			recover()
			pcs := make([]uintptr, 2000)
			out = strconv.Itoa(runtime.Callers(0, pcs))
		}()
		rec(500)
		return ""
	})
	show("errors.Is on the recovered value, and the value's identity", func() string {
		var got any
		func() {
			defer func() { got = recover() }()
			panic(fmt.Errorf("wrapped: %w", sentinel))
		}()
		e, _ := got.(error)
		p := &T{3}
		var got2 any
		func() {
			defer func() { got2 = recover() }()
			panic(p)
		}()
		return fmt.Sprint(errors.Is(e, sentinel), got2 == any(p))
	})
	show("an object only the panic value holds is collected after the recover", func() string {
		freed := make(chan bool, 1)
		func() {
			defer func() { recover() }()
			b := &big{}
			runtime.SetFinalizer(b, func(*big) { freed <- true })
			func() {
				defer func() {}()
				panic(b)
			}()
		}()
		for i := 0; i < 50; i++ {
			runtime.GC()
			select {
			case <-freed:
				return "collected"
			case <-time.After(20 * time.Millisecond):
			}
		}
		return "still held after 50 collections"
	})
	show("an object a panicking frame's handler asked the stack of is collected too", func() string {
		freed := make(chan bool, 1)
		func() {
			defer func() { _ = where(); _ = stack(); recover() }()
			b := &big{}
			runtime.SetFinalizer(b, func(*big) { freed <- true })
			locked1(0)
			panic(b)
		}()
		func() {
			defer func() { _ = where(); recover() }()
			b := &big{}
			runtime.SetFinalizer(b, func(*big) { freed <- true })
			func() {
				defer mu.Unlock()
				mu.Lock()
				panic(b)
			}()
		}()
		n := 0
		for i := 0; i < 50 && n < 1; i++ {
			runtime.GC()
			select {
			case <-freed:
				n++
			case <-time.After(20 * time.Millisecond):
			}
		}
		return strconv.Itoa(n) + " collected"
	})
	show("memory after 20,000 recovered panics through three deferring functions", func() string {
		run := func(n int) {
			for i := 0; i < n; i++ {
				func() {
					defer func() { recover() }()
					locked1(0)
				}()
			}
		}
		run(2000)
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		run(20000)
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&b)
		grew := int64(b.HeapAlloc) - int64(a.HeapAlloc)
		return "heap grew by less than 4 MB: " + strconv.FormatBool(grew < 4<<20)
	})
	if os.Getenv("PC_TIME") != "" {
		for _, deep := range []bool{false, true} {
			for _, ask := range []bool{false, true} {
				n := 20000
				t := time.Now()
				for i := 0; i < n; i++ {
					func() {
						defer func() {
							if ask {
								_ = where()
							}
							recover()
						}()
						if deep {
							locked1(0)
						} else {
							raise(0)
						}
					}()
				}
				fmt.Printf("TIME through deferring functions %v, the stack asked %v: %.1f us a panic\n", deep, ask, float64(time.Since(t).Microseconds())/float64(n))
			}
		}
	}
	fatal("fatal: a panic of a string nobody recovers", func() { level1(0) })
	fatal("fatal: an index out of range nobody recovers", func() { level1(4) })
	fatal("fatal: recovered and raised again, nobody recovers the second", func() { again(0, false) })
	fatal("fatal: recovered and a new one raised", func() { again(0, true) })
	fatal("fatal: a deferred call panics while the first passes", func() { whilePanicking(4) })
	fatal("fatal: through the deferring functions", func() { locked1(0) })
	fatal("fatal: in another goroutine", func() {
		go level1(0)
		time.Sleep(2 * time.Second)
	})
	fatal("fatal: an error value", func() { panic(fmt.Errorf("wrapped: %w", sentinel)) })
	fatal("fatal: out of the body of a range over a func", func() { overFunc(0) })
	if only != 0 {
		fmt.Printf("%03d alive\n", only)
	}
}
