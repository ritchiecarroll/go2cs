// Control flow through defer, panic, recover and Goexit, and goroutine programs whose output Go fixes.
// Every unit runs in a goroutine of its own under a watchdog; -only=N runs one unit.
package main

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type unit struct {
	name string
	f    func() string
}

var errBase = errors.New("base")

type myErr struct{ code int }

func (e myErr) Error() string { return fmt.Sprint("myErr ", e.code) }

type str5 int

func (s str5) String() string { return fmt.Sprint("str5(", int(s), ")") }

type P struct{ a, b int }
type Arr [3]int
type Big struct {
	arr  Arr
	name string
	p    *P
}

type tv struct{ n int }

func (t tv) show(o *string)   { *o += fmt.Sprint("v", t.n, ";") }
func (t *tv) showp(o *string) { *o += fmt.Sprint("p", t.n, ";") }

type shape interface{ area() int }
type sq struct{ n int }

func (s sq) area() int {
	if s.n < 0 {
		panic(fmt.Sprintf("negative side %d", s.n))
	}
	return s.n * s.n
}

type wrapSq struct {
	sq
	tag string
}

type logger struct {
	mu sync.Mutex
	s  []string
}

func (l *logger) add(a ...any) {
	l.mu.Lock()
	l.s = append(l.s, fmt.Sprint(a...))
	l.mu.Unlock()
}

func (l *logger) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.s, ",")
}

func try[T any](f func() T) (v T, err error) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case error:
			err = fmt.Errorf("try: %w", r)
		default:
			err = fmt.Errorf("try: %v", r)
		}
	}()
	return f(), nil
}

func catch(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

func countTo(n int, l *logger) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer l.add("iter done")
		for i := 0; i < n; i++ {
			if !yield(i) {
				l.add("stopped at ", i)
				return
			}
		}
	}
}

type group struct {
	wg     sync.WaitGroup
	once   sync.Once
	err    error
	cancel context.CancelCauseFunc
}

func (g *group) Go(f func() error) {
	g.wg.Go(func() {
		if err := f(); err != nil {
			g.once.Do(func() {
				g.err = err
				g.cancel(err)
			})
		}
	})
}

func (g *group) Wait() error {
	g.wg.Wait()
	g.cancel(nil)
	return g.err
}

type counter struct {
	sync.Mutex
	m map[string]int
}

func (c *counter) inc(k string) {
	c.Lock()
	defer c.Unlock()
	c.m[k]++
}

type req struct {
	n     int
	reply chan int
}

func merge[T any](cs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, c := range cs {
		wg.Go(func() {
			for v := range c {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func produce(out chan<- int, n int) {
	for i := range n {
		out <- i
	}
	close(out)
}

func consume(in <-chan int) (sum int) {
	for v := range in {
		sum += v
	}
	return
}

var units = []unit{
	{"defer: arguments read at the statement", nil},
	{"defer: last in first out in a loop", nil},
	{"defer: in a range body with arguments", nil},
	{"defer: in a switch", nil},
	{"defer: after a goto", nil},
	{"defer: a closure doubles a named result", nil},
	{"defer: the result is read before the deferred call runs", nil},
	{"defer: array named results", nil},
	{"defer: several named results after a panic", nil},
	{"defer: a method value's receiver is read at the statement", nil},
	{"defer: a nil func panics at the end", nil},
	{"defer: function and arguments read at the statement", nil},
	{"defer: builtins", nil},
	{"defer: a struct returned by value before a deferred change", nil},
	{"panic: replaced in a deferred call", nil},
	{"panic: three, the last wins", nil},
	{"panic: recovered and raised again with the same value", nil},
	{"panic: one recovered inside a deferred call leaves the first", nil},
	{"panic: three functions, recovered in the middle", nil},
	{"recover: with no panic", nil},
	{"recover: in a defer of the deferred function", nil},
	{"panic: in a loop, each recovered", nil},
	{"recover: a generic try", nil},
	{"panic: in an interface method, recovered by the caller", nil},
	{"recover: a type switch on the value", nil},
	{"panic: a mutex unlocked by defer", nil},
	{"Goexit: runs the deferred calls", nil},
	{"Goexit: a panic recovered while it is under way", nil},
	{"Goexit: with WaitGroup.Done deferred", nil},
	{"range over func: a panic out of the body", nil},
	{"range over func: defer in the body", nil},
	{"range over func: return out of the body", nil},
	{"range over func: a panic in the iterator", nil},
	{"iter.Pull", nil},
	{"channels: ping-pong, unbuffered", nil},
	{"channels: buffered up to the limit", nil},
	{"channels: nil channels in a select", nil},
	{"channels: a select with one ready case", nil},
	{"channels: select default with no receiver", nil},
	{"channels: close wakes every blocked receiver", nil},
	{"channels: send on a closed channel in a goroutine", nil},
	{"channels: merge in a select loop with nil channels", nil},
	{"channels: request and reply", nil},
	{"channels: a generic merge", nil},
	{"channels: directional, produce and consume", nil},
	{"channels: an unbuffered send returns after the receive", nil},
	{"channels: arrays and structs are copies", nil},
	{"channels: an array of arrays through a goroutine", nil},
	{"channels: pipeline", nil},
	{"sync: WaitGroup over distinct slots", nil},
	{"sync: WaitGroup.Go and atomics", nil},
	{"sync: Mutex counter", nil},
	{"sync: RWMutex", nil},
	{"sync: Once, OnceFunc, OnceValue", nil},
	{"sync: Cond with one waiter", nil},
	{"sync: Cond broadcast", nil},
	{"sync: Map", nil},
	{"sync: a struct with an embedded mutex", nil},
	{"sync: semaphore over a buffered channel", nil},
	{"sync: a worker pool", nil},
	{"goroutines: a panic recovered there", nil},
	{"goroutines: a panic while holding a lock", nil},
	{"goroutines: sleeping ones finish in order", nil},
	{"goroutines: errgroup by hand", nil},
	{"context: cancel", nil},
	{"context: cancel with a cause", nil},
	{"context: timeout and deadline", nil},
	{"context: values, AfterFunc, WithoutCancel", nil},
	{"context: cancel wakes a blocked goroutine", nil},
	{"time: After against a ready channel, timers", nil},
}

func run(id int, u unit) {
	res := make(chan string, 1)
	go func() {
		defer func() {
			if e := recover(); e != nil {
				res <- fmt.Sprintf("ESCAPED %T %v", e, e)
			}
		}()
		res <- callUnit(id)
	}()
	select {
	case s := <-res:
		fmt.Printf("%05d %s | %s\n", id, u.name, s)
	case <-time.After(30 * time.Second):
		fmt.Printf("%05d %s | TIMEOUT\n", id, u.name)
	}
}

func main() {
	only := 0
	for _, a := range os.Args[1:] {
		if v, ok := strings.CutPrefix(a, "-only="); ok {
			only, _ = strconv.Atoi(v)
		}
	}
	for i, u := range units {
		if only == 0 || only == i+1 {
			run(i+1, u)
		}
	}
}

func unitBody1() (out string) {
		x := 1
		defer func(v int) { out += fmt.Sprint(" arg=", v, " now=", x) }(x)
		x = 2
		return "ret"
	}

func unitBody2() (out string) {
		for i := 0; i < 4; i++ {
			defer func() { out += fmt.Sprint(i) }()
		}
		return "r"
	}

func unitBody3() (out string) {
		for i, s := range []string{"a", "b", "c"} {
			defer func(n int, t string) { out += fmt.Sprint(n, t, i, s, ";") }(i*10, s+"!")
		}
		return ""
	}

func unitBody4() (out string) {
		for i := range 4 {
			switch {
			case i == 0:
				defer func() { out += "zero;" }()
			case i%2 == 1:
				defer func(v int) { out += fmt.Sprint("odd", v, ";") }(i)
				continue
			default:
				defer func() { out += "even;" }()
			}
			out += fmt.Sprint("after", i, ";")
		}
		return out + "ret;"
	}

func unitBody5() (out string) {
		i := 0
	again:
		defer func(v int) { out += fmt.Sprint("d", v, ";") }(i)
		i++
		if i < 3 {
			goto again
		}
		return "ret;"
	}

func unitBody6() string {
		f := func() (n int) {
			defer func() { n *= 2 }()
			return 21
		}
		g := func() int {
			n := 21
			defer func() { n *= 2 }()
			return n
		}
		return fmt.Sprint(f(), g())
	}

func unitBody7() string {
		f := func() (s string) {
			x := "a"
			defer func() {
				x = "b"
				s += "!"
			}()
			return x
		}
		return f()
	}

func unitBody8() string {
		f := func() (a Arr, b Arr) {
			defer func() {
				a[0] = 9
				b = a
			}()
			return Arr{1, 2, 3}, Arr{4, 5, 6}
		}
		a, b := f()
		return fmt.Sprint(a, b)
	}

func unitBody9() string {
		f := func(d int) (q int, rem int, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("recovered: %v", r)
					q = -1
				}
			}()
			rem = 100
			q = 10 / d
			rem = 10 % d
			return
		}
		q1, r1, e1 := f(3)
		q2, r2, e2 := f(0)
		return fmt.Sprint(q1, r1, e1, "|", q2, r2, e2)
	}

func unitBody10() (out string) {
		t := tv{1}
		p := &tv{1}
		defer func() { out += "end" }()
		defer t.show(&out)
		defer p.showp(&out)
		defer p.show(&out)
		t.n = 2
		p.n = 2
		return ""
	}

func unitBody11() (out string) {
		defer func() { out += fmt.Sprint(" recovered: ", recover()) }()
		var f func()
		defer f()
		out = "body ran"
		return out
	}

func unitBody12() string {
		var l []string
		pick := func(s string) func(int) {
			l = append(l, "pick "+s)
			return func(n int) { l = append(l, fmt.Sprint("run ", s, n)) }
		}
		arg := func(n int) int {
			l = append(l, fmt.Sprint("arg ", n))
			return n
		}
		func() {
			defer pick("a")(arg(1))
			defer pick("b")(arg(2))
			l = append(l, "body")
		}()
		return strings.Join(l, ",")
	}

func unitBody13() (out string) {
		m := map[string]int{"a": 1, "b": 2}
		c := make(chan int, 1)
		func() {
			defer close(c)
			defer delete(m, "a")
			c <- len(m)
		}()
		v, ok := <-c
		_, ok2 := <-c
		func() {
			defer func() { out = fmt.Sprint(v, ok, ok2, len(m), " ", recover()) }()
			defer panic("deferred panic")
		}()
		return out
	}

func unitBody14() string {
		t := &tv{1}
		f := func() tv {
			defer func() { t.n++ }()
			return *t
		}
		g := func() *tv {
			defer func() { t.n++ }()
			return t
		}
		a := f()
		b := g()
		return fmt.Sprint(a.n, b.n, t.n)
	}

func unitBody15() (out string) {
		defer func() { out = fmt.Sprint("got ", recover(), " then ", recover()) }()
		defer func() { panic("second") }()
		panic("first")
	}

func unitBody16() (out string) {
		defer func() { out = fmt.Sprint(recover()) }()
		defer func() { panic(3) }()
		defer func() { panic(2) }()
		panic(1)
	}

func unitBody17() (out string) {
		defer func() {
			r := recover()
			out = fmt.Sprint(r, r == errBase, errors.Is(r.(error), errBase))
		}()
		func() {
			defer func() {
				if r := recover(); r != nil {
					panic(r)
				}
			}()
			panic(errBase)
		}()
		return "no"
	}

func unitBody18() (out string) {
		defer func() { out += fmt.Sprint(" outer=", recover()) }()
		defer func() {
			func() {
				defer func() { out += fmt.Sprint("inner=", recover()) }()
				panic("second")
			}()
		}()
		panic("first")
	}

func unitBody19() string {
		var l []string
		f3 := func() {
			defer func() { l = append(l, "f3 defer") }()
			panic("deep")
		}
		f2 := func() (err error) {
			defer func() { l = append(l, "f2 defer 1") }()
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("f2: %v", r)
				}
			}()
			defer func() { l = append(l, "f2 defer 3") }()
			f3()
			l = append(l, "f2 not reached")
			return nil
		}
		f1 := func() string {
			err := f2()
			l = append(l, "f1 goes on")
			return fmt.Sprint(err)
		}
		r := f1()
		return r + " " + strings.Join(l, ",")
	}

func unitBody20() string {
		a := recover()
		var b, c any
		func() { defer func() { b = recover() }() }()
		func() {
			defer func() { func() { c = recover() }() }()
			defer func() { recover() }()
			panic("x")
		}()
		return fmt.Sprint(a, b, c)
	}

func unitBody21() (out string) {
		var inner any = "unset"
		g := func() { defer func() { inner = recover() }() }
		defer func() { out = fmt.Sprint("inner=", inner, " outer=", recover()) }()
		defer g()
		panic("p")
	}

func unitBody22() string {
		var l []string
		for i := range 5 {
			func() {
				defer func() {
					if r := recover(); r != nil {
						l = append(l, fmt.Sprint("r", r))
					}
				}()
				if i%2 == 0 {
					panic(i)
				}
				l = append(l, fmt.Sprint("ok", i))
			}()
		}
		return strings.Join(l, ",")
	}

func unitBody23() string {
		v1, e1 := try(func() int { return 7 })
		v2, e2 := try(func() string {
			var m map[string]int
			m["a"] = 1
			return "x"
		})
		v3, e3 := try(func() P { panic(errBase) })
		v4, e4 := try(func() []int { panic(P{1, 2}) })
		var re runtime.Error
		return fmt.Sprint(v1, e1, "|", v2 == "", e2, errors.As(e2, &re), "|", v3, e3, errors.Is(e3, errBase), "|", v4 == nil, e4)
	}

func unitBody24() string {
		total := func(ss ...shape) (sum int, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("%v after %d", r, sum)
				}
			}()
			for _, s := range ss {
				sum += s.area()
			}
			return sum, nil
		}
		a, e1 := total(sq{2}, wrapSq{sq{3}, "w"})
		b, e2 := total(sq{2}, &wrapSq{sq{-3}, "w"}, sq{5})
		return fmt.Sprint(a, e1, b, e2)
	}

func unitBody25() string {
		var l []string
		for _, v := range []any{"s", 1, errBase, P{1, 2}, &P{3, 4}, nil, 2.5, []int{1}, myErr{4}, str5(5)} {
			func() {
				defer func() {
					switch r := recover().(type) {
					case nil:
						l = append(l, "nil")
					case *runtime.PanicNilError:
						l = append(l, "panicnil")
					case string, int:
						l = append(l, fmt.Sprintf("basic %v", r))
					case error:
						l = append(l, "error "+r.Error())
					case fmt.Stringer:
						l = append(l, "stringer "+r.String())
					case P:
						l = append(l, fmt.Sprint("P ", r.a+r.b))
					case *P:
						l = append(l, fmt.Sprint("*P ", r.a+r.b))
					default:
						l = append(l, fmt.Sprintf("other %T", r))
					}
				}()
				panic(v)
			}()
		}
		return strings.Join(l, ",")
	}

func unitBody26() string {
		var mu sync.Mutex
		f := func() {
			mu.Lock()
			defer mu.Unlock()
			panic("locked")
		}
		func() {
			defer func() { recover() }()
			f()
		}()
		ok := mu.TryLock()
		if ok {
			mu.Unlock()
		}
		return fmt.Sprint(ok)
	}

func unitBody27() string {
		var l logger
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() { l.add("recover=", recover()) }()
			defer l.add("d1")
			func() {
				defer l.add("inner")
				runtime.Goexit()
				l.add("not reached 1")
			}()
			l.add("not reached 2")
		}()
		<-done
		return l.String()
	}

func unitBody28() string {
		var l logger
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() { l.add("r2=", recover()) }()
			defer func() {
				defer func() { l.add("r1=", recover()) }()
				panic("inside")
			}()
			runtime.Goexit()
		}()
		<-done
		return l.String()
	}

func unitBody29() string {
		var wg sync.WaitGroup
		var n atomic.Int32
		for i := range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer n.Add(1)
				if i%2 == 0 {
					runtime.Goexit()
				}
				n.Add(10)
			}()
		}
		wg.Wait()
		return fmt.Sprint(n.Load())
	}

func unitBody30() (out string) {
		var l logger
		defer func() { out = fmt.Sprint(recover(), " ", l.String()) }()
		for i := range countTo(5, &l) {
			if i == 2 {
				panic("in body")
			}
			l.add("body ", i)
		}
		return "no"
	}

func unitBody31() string {
		var l logger
		func() {
			for i := range countTo(3, &l) {
				defer l.add("deferred ", i)
			}
			l.add("after loop")
		}()
		return l.String()
	}

func unitBody32() string {
		var l logger
		f := func() (n int) {
			defer func() { n += 100 }()
			for i := range countTo(5, &l) {
				if i == 3 {
					return i
				}
			}
			return -1
		}
		return fmt.Sprint(f(), " ", l.String())
	}

func unitBody33() (out string) {
		var l logger
		var seq iter.Seq[int] = func(yield func(int) bool) {
			defer l.add("iter defer")
			yield(1)
			panic("iterator")
		}
		defer func() { out = fmt.Sprint(recover(), " ", l.String()) }()
		for v := range seq {
			l.add("body ", v)
		}
		return "no"
	}

func unitBody34() string {
		var l logger
		next, stop := iter.Pull(countTo(5, &l))
		a, ok1 := next()
		b, ok2 := next()
		stop()
		c, ok3 := next()
		return fmt.Sprint(a, ok1, b, ok2, c, ok3, " ", l.String())
	}

func unitBody35() string {
		ping, pong := make(chan int), make(chan int)
		var l []string
		go func() {
			for v := range ping {
				l = append(l, fmt.Sprint("pong", v))
				pong <- v * 2
			}
			close(pong)
		}()
		for i := 1; i <= 3; i++ {
			ping <- i
			l = append(l, fmt.Sprint("got", <-pong))
		}
		close(ping)
		_, ok := <-pong
		return strings.Join(l, ",") + fmt.Sprint(" ", ok)
	}

func unitBody36() string {
		c := make(chan int, 3)
		var l []string
		for i := 0; i < 5; i++ {
			select {
			case c <- i:
				l = append(l, fmt.Sprint("sent", i, " len", len(c)))
			default:
				l = append(l, fmt.Sprint("full", i))
			}
		}
		close(c)
		for v := range c {
			l = append(l, fmt.Sprint(v))
		}
		v, ok := <-c
		return strings.Join(l, ",") + fmt.Sprint(" ", v, ok, len(c), cap(c))
	}

func unitBody37() string {
		var never chan int
		ready := make(chan string, 1)
		ready <- "ready"
		var l []string
		for range 2 {
			select {
			case v := <-never:
				l = append(l, fmt.Sprint("never", v))
			case never <- 1:
				l = append(l, "sent to nil")
			case s := <-ready:
				l = append(l, s)
			default:
				l = append(l, "default")
			}
		}
		return strings.Join(l, ",") + fmt.Sprint(len(never), cap(never))
	}

func unitBody38() string {
		a, b, c := make(chan int), make(chan int, 1), make(chan int, 1)
		var l []string
		b <- 1
		c <- 7
		select {
		case v := <-a:
			l = append(l, fmt.Sprint("a", v))
		case b <- 5:
			l = append(l, "sent b")
		case v, ok := <-c:
			l = append(l, fmt.Sprint("c", v, ok))
		}
		<-b
		select {
		case v := <-a:
			l = append(l, fmt.Sprint("a", v))
		case b <- 5:
			l = append(l, "sent b")
		case v := <-c:
			l = append(l, fmt.Sprint("c", v))
		}
		close(a)
		select {
		case v, ok := <-a:
			l = append(l, fmt.Sprint("a", v, ok))
		case b <- 6:
			l = append(l, "sent b again")
		case v := <-c:
			l = append(l, fmt.Sprint("c", v))
		}
		return strings.Join(l, ",")
	}

func unitBody39() string {
		c := make(chan int)
		var l []string
		select {
		case c <- 1:
			l = append(l, "sent")
		default:
			l = append(l, "no receiver")
		}
		select {
		case v := <-c:
			l = append(l, fmt.Sprint(v))
		default:
			l = append(l, "no sender")
		}
		return strings.Join(l, ",")
	}

func unitBody40() string {
		c := make(chan int)
		res := make(chan string, 5)
		var started sync.WaitGroup
		for range 5 {
			started.Add(1)
			go func() {
				started.Done()
				v, ok := <-c
				res <- fmt.Sprint(v, ok)
			}()
		}
		started.Wait()
		close(c)
		var l []string
		for range 5 {
			l = append(l, <-res)
		}
		return strings.Join(l, ",")
	}

func unitBody41() string {
		c := make(chan int, 1)
		close(c)
		res := make(chan string)
		go func() {
			defer func() {
				r := recover()
				_, isErr := r.(runtime.Error)
				res <- fmt.Sprint(r, " ", isErr)
			}()
			c <- 1
		}()
		return <-res
	}

func unitBody42() string {
		a, b := make(chan int), make(chan int)
		go func(c chan<- int) {
			for i := range 5 {
				c <- i
			}
			close(c)
		}(a)
		go func(c chan<- int) {
			for i := range 3 {
				c <- i * 100
			}
			close(c)
		}(b)
		sum, n := 0, 0
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				sum += v
				n++
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				sum += v
				n++
			}
		}
		return fmt.Sprint(sum, n)
	}

func unitBody43() string {
		reqs := make(chan req)
		go func() {
			for r := range reqs {
				r.reply <- r.n * r.n
			}
		}()
		var l []int
		for i := range 4 {
			r := req{i, make(chan int)}
			reqs <- r
			l = append(l, <-r.reply)
		}
		close(reqs)
		return fmt.Sprint(l)
	}

func unitBody44() string {
		mk := func(vs ...string) <-chan string {
			c := make(chan string)
			go func() {
				for _, v := range vs {
					c <- v
				}
				close(c)
			}()
			return c
		}
		var l []string
		for v := range merge(mk("a", "b"), mk("c"), mk(), mk("d", "e", "f")) {
			l = append(l, v)
		}
		sort.Strings(l)
		return strings.Join(l, "")
	}

func unitBody45() string {
		c := make(chan int, 2)
		go produce(c, 10)
		done := make(chan struct{})
		n := 0
		go func() {
			defer close(done)
			for range 3 {
				n++
			}
		}()
		s := consume(c)
		<-done
		return fmt.Sprint(s, n)
	}

func unitBody46() string {
		c, c2 := make(chan int), make(chan int)
		var l []string
		go func() {
			v := <-c
			l = append(l, fmt.Sprint("received ", v))
			c2 <- 1
		}()
		c <- 5
		<-c2
		l = append(l, "sender went on")
		return strings.Join(l, ",")
	}

func unitBody47() string {
		c := make(chan Arr, 2)
		cb := make(chan Big, 1)
		cp := make(chan *Big, 1)
		a := Arr{1, 2, 3}
		c <- a
		a[0] = 9
		c <- a
		b := Big{arr: a, name: "b", p: &P{1, 2}}
		cb <- b
		cp <- &b
		b.arr[1] = 8
		b.name = "changed"
		b.p.a = 7
		x, y := <-c, <-c
		gb, gp := <-cb, <-cp
		x[2] = 0
		return fmt.Sprint(x, y, a, gb.arr, gb.name, gb.p.a, gp.arr, gp.name, gp == &b)
	}

func unitBody48() string {
		c := make(chan [2]Arr)
		back := make(chan [2]Arr)
		go func() {
			v := <-c
			v[0][0] = 100
			back <- v
		}()
		orig := [2]Arr{{1, 2, 3}, {4, 5, 6}}
		c <- orig
		got := <-back
		got[1][1] = 50
		return fmt.Sprint(orig, got)
	}

func unitBody49() string {
		gen := func(n int) <-chan int {
			c := make(chan int)
			go func() {
				for i := 1; i <= n; i++ {
					c <- i
				}
				close(c)
			}()
			return c
		}
		square := func(in <-chan int) <-chan int {
			c := make(chan int)
			go func() {
				defer close(c)
				for v := range in {
					c <- v * v
				}
			}()
			return c
		}
		var l []int
		for v := range square(square(gen(5))) {
			l = append(l, v)
		}
		return fmt.Sprint(l)
	}

func unitBody50() string {
		res := make([]int, 20)
		var wg sync.WaitGroup
		for i := range res {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res[i] = i * i
			}()
		}
		wg.Wait()
		sum := 0
		for _, v := range res {
			sum += v
		}
		return fmt.Sprint(sum, res[3], res[19])
	}

func unitBody51() string {
		var wg sync.WaitGroup
		var n atomic.Int64
		var u atomic.Uint32
		var flag atomic.Bool
		var pp atomic.Pointer[P]
		var val atomic.Value
		for i := range 50 {
			wg.Go(func() {
				n.Add(int64(i))
				u.Add(1)
			})
		}
		wg.Wait()
		s1 := flag.CompareAndSwap(false, true)
		s2 := flag.CompareAndSwap(false, true)
		pp.Store(&P{1, 2})
		old := pp.Swap(&P{3, 4})
		val.Store(Arr{1, 2, 3})
		got := val.Load().(Arr)
		got[0] = 9
		total := n.Load()
		cas := n.CompareAndSwap(1225, 1)
		sw := n.Swap(5)
		return fmt.Sprint(total, u.Load(), s1, s2, flag.Load(), *old, *pp.Load(), val.Load(), got, cas, sw, n.Load())
	}

func unitBody52() string {
		var mu sync.Mutex
		var wg sync.WaitGroup
		n := 0
		for range 50 {
			wg.Go(func() {
				for range 200 {
					mu.Lock()
					n++
					mu.Unlock()
				}
			})
		}
		wg.Wait()
		return fmt.Sprint(n)
	}

func unitBody53() string {
		var mu sync.RWMutex
		m := map[int]int{}
		var wg sync.WaitGroup
		for i := range 10 {
			wg.Go(func() {
				mu.Lock()
				m[i] = i * 2
				mu.Unlock()
			})
		}
		wg.Wait()
		var sum atomic.Int64
		for i := range 10 {
			wg.Go(func() {
				mu.RLock()
				defer mu.RUnlock()
				sum.Add(int64(m[i]))
			})
		}
		wg.Wait()
		mu.RLock()
		r2, w := mu.TryRLock(), mu.TryLock()
		if r2 {
			mu.RUnlock()
		}
		mu.RUnlock()
		w2 := mu.TryLock()
		r3 := mu.TryRLock()
		mu.Unlock()
		return fmt.Sprint(sum.Load(), len(m), r2, w, w2, r3)
	}

func unitBody54() string {
		var once sync.Once
		var n atomic.Int32
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() { once.Do(func() { n.Add(1) }) })
		}
		wg.Wait()
		var o2 sync.Once
		r := catch(func() { o2.Do(func() { panic("once panics") }) })
		ran := false
		o2.Do(func() { ran = true })
		ov := sync.OnceValue(func() int {
			n.Add(1)
			return int(n.Load()) * 10
		})
		of := sync.OnceFunc(func() { n.Add(100) })
		of()
		of()
		op := sync.OnceValues(func() (int, error) { panic(myErr{6}) })
		p1 := catch(func() { op() })
		p2 := catch(func() { op() })
		a, b := ov(), ov()
		return fmt.Sprint(n.Load(), r, ran, a, b, p1, p2, p1 == p2)
	}

func unitBody55() string {
		var mu sync.Mutex
		c := sync.NewCond(&mu)
		ready := false
		done := make(chan string)
		go func() {
			mu.Lock()
			for !ready {
				c.Wait()
			}
			mu.Unlock()
			done <- "woke"
		}()
		mu.Lock()
		ready = true
		c.Signal()
		mu.Unlock()
		return <-done
	}

func unitBody56() string {
		var mu sync.Mutex
		c := sync.NewCond(&mu)
		gate := false
		var woke atomic.Int32
		var wg sync.WaitGroup
		for range 5 {
			wg.Go(func() {
				mu.Lock()
				for !gate {
					c.Wait()
				}
				mu.Unlock()
				woke.Add(1)
			})
		}
		mu.Lock()
		gate = true
		c.Broadcast()
		mu.Unlock()
		wg.Wait()
		return fmt.Sprint(woke.Load())
	}

func unitBody57() string {
		var m sync.Map
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() { m.Store(i, i*i) })
		}
		wg.Wait()
		v, ok := m.Load(7)
		a, loaded := m.LoadOrStore(7, -1)
		b, loaded2 := m.LoadOrStore(100, "new")
		m.Delete(3)
		d, had := m.LoadAndDelete(4)
		sw := m.CompareAndSwap(5, 25, "swapped")
		var keys []int
		m.Range(func(k, _ any) bool {
			keys = append(keys, k.(int))
			return true
		})
		slices.Sort(keys)
		s, _ := m.Load(5)
		return fmt.Sprint(v, ok, a, loaded, b, loaded2, d, had, sw, s, len(keys), keys[:5])
	}

func unitBody58() string {
		c := &counter{m: map[string]int{}}
		var wg sync.WaitGroup
		for i := range 30 {
			wg.Go(func() { c.inc(strconv.Itoa(i % 3)) })
		}
		wg.Wait()
		return fmt.Sprint(c.m)
	}

func unitBody59() string {
		sem := make(chan struct{}, 3)
		var cur, peak, total atomic.Int32
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				sem <- struct{}{}
				defer func() { <-sem }()
				c := cur.Add(1)
				for {
					p := peak.Load()
					if c <= p || peak.CompareAndSwap(p, c) {
						break
					}
				}
				total.Add(1)
				cur.Add(-1)
			})
		}
		wg.Wait()
		return fmt.Sprint(total.Load(), peak.Load() <= 3, peak.Load() >= 1, cur.Load(), len(sem))
	}

func unitBody60() string {
		jobs := make(chan int)
		results := make(chan int, 4)
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				for j := range jobs {
					results <- j * 3
				}
			})
		}
		go func() {
			for i := range 12 {
				jobs <- i
			}
			close(jobs)
			wg.Wait()
			close(results)
		}()
		var l []int
		for r := range results {
			l = append(l, r)
		}
		slices.Sort(l)
		return fmt.Sprint(l)
	}

func unitBody61() string {
		errs := make(chan error, 3)
		var wg sync.WaitGroup
		for i := range 3 {
			wg.Go(func() {
				defer func() {
					if r := recover(); r != nil {
						if e, ok := r.(error); ok {
							errs <- fmt.Errorf("worker %d: %w", i, e)
						} else {
							errs <- fmt.Errorf("worker %d: %v", i, r)
						}
					}
				}()
				switch i {
				case 0:
					panic("text")
				case 1:
					var a []int
					_ = a[i]
				case 2:
					panic(errBase)
				}
			})
		}
		wg.Wait()
		close(errs)
		var l []string
		for e := range errs {
			var re runtime.Error
			l = append(l, fmt.Sprint(e, " ", errors.Is(e, errBase), errors.As(e, &re)))
		}
		sort.Strings(l)
		return strings.Join(l, ";")
	}

func unitBody62() string {
		var mu sync.Mutex
		done := make(chan any)
		go func() {
			defer func() { done <- recover() }()
			mu.Lock()
			defer mu.Unlock()
			var p *P
			p.a = 1
		}()
		r := <-done
		mu.Lock()
		mu.Unlock()
		_, isErr := r.(runtime.Error)
		return fmt.Sprint(r, " ", isErr)
	}

func unitBody63() string {
		var l logger
		var wg sync.WaitGroup
		for _, d := range []int{140, 20, 80} {
			wg.Go(func() {
				time.Sleep(time.Duration(d) * time.Millisecond)
				l.add(d)
			})
		}
		wg.Wait()
		return l.String()
	}

func unitBody64() string {
		ctx, cancel := context.WithCancelCause(context.Background())
		g := &group{cancel: cancel}
		var stopped atomic.Int32
		for i := range 5 {
			g.Go(func() error {
				if i == 3 {
					return myErr{i}
				}
				<-ctx.Done()
				stopped.Add(1)
				return ctx.Err()
			})
		}
		err := g.Wait()
		var me myErr
		return fmt.Sprint(err, errors.As(err, &me), me.code, stopped.Load(), context.Cause(ctx), ctx.Err())
	}

func unitBody65() string {
		ctx, cancel := context.WithCancel(context.Background())
		child, cancel2 := context.WithCancel(ctx)
		defer cancel2()
		e0 := ctx.Err()
		select {
		case <-ctx.Done():
			return "early"
		default:
		}
		cancel()
		<-child.Done()
		cancel()
		return fmt.Sprint(e0, ctx.Err(), child.Err(), errors.Is(child.Err(), context.Canceled), context.Cause(child), ctx.Err() == context.Canceled)
	}

func unitBody66() string {
		ctx, cancel := context.WithCancelCause(context.Background())
		child, c2 := context.WithCancel(ctx)
		defer c2()
		kid2, c3 := context.WithCancelCause(child)
		c3(myErr{1})
		a := fmt.Sprint(context.Cause(ctx), context.Cause(kid2), kid2.Err(), child.Err())
		cancel(fmt.Errorf("stop: %w", errBase))
		cancel(errors.New("ignored"))
		<-child.Done()
		return a + "|" + fmt.Sprint(ctx.Err(), context.Cause(ctx), context.Cause(child), errors.Is(context.Cause(child), errBase), context.Cause(kid2))
	}

func unitBody67() string {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, has := ctx.Deadline()
		select {
		case <-ctx.Done():
		case <-time.After(10 * time.Second):
			return "no timeout"
		}
		past, c2 := context.WithDeadline(context.Background(), time.Now().Add(-time.Hour))
		defer c2()
		tc, c3 := context.WithTimeoutCause(context.Background(), time.Millisecond, myErr{8})
		defer c3()
		<-tc.Done()
		var de interface{ Timeout() bool }
		return fmt.Sprint(has, ctx.Err(), errors.Is(ctx.Err(), context.DeadlineExceeded), context.Cause(ctx), past.Err(), tc.Err(), context.Cause(tc), errors.As(ctx.Err(), &de) && de.Timeout())
	}

func unitBody68() string {
		type key string
		type key2 int
		ctx := context.WithValue(context.Background(), key("a"), 1)
		ctx2 := context.WithValue(ctx, key2(1), "two")
		ctx3 := context.WithValue(ctx2, key("a"), 3)
		c, cancel := context.WithCancel(ctx3)
		ran := make(chan string, 1)
		stop := context.AfterFunc(c, func() { ran <- "after" })
		stop2 := context.AfterFunc(c, func() { ran <- "never" })
		s2 := stop2()
		nc := context.WithoutCancel(c)
		cancel()
		r := <-ran
		s1 := stop()
		return fmt.Sprint(ctx.Value(key("a")), ctx2.Value(key("a")), ctx3.Value(key("a")), c.Value(key2(1)), c.Value("a"), c.Value(key2(2)), r, s2, s1, nc.Err(), nc.Value(key2(1)), c.Err())
	}

func unitBody69() string {
		ctx, cancel := context.WithCancelCause(context.Background())
		work := make(chan int)
		res := make(chan string)
		go func() {
			select {
			case v := <-work:
				res <- fmt.Sprint(v)
			case <-ctx.Done():
				res <- fmt.Sprint(ctx.Err(), "/", context.Cause(ctx))
			}
		}()
		cancel(errBase)
		return <-res
	}

func unitBody70() string {
		ready := make(chan int, 1)
		ready <- 1
		var l []string
		for range 2 {
			select {
			case v := <-ready:
				l = append(l, fmt.Sprint("ready", v))
			case <-time.After(30 * time.Millisecond):
				l = append(l, "timer")
			}
		}
		t := time.NewTimer(time.Hour)
		s1 := t.Stop()
		s2 := t.Stop()
		r := t.Reset(time.Millisecond)
		<-t.C
		fired := make(chan bool, 1)
		af := time.AfterFunc(time.Millisecond, func() { fired <- true })
		f := <-fired
		tk := time.NewTicker(2 * time.Millisecond)
		n := 0
		for range tk.C {
			n++
			if n == 3 {
				tk.Stop()
				break
			}
		}
		return strings.Join(l, ",") + fmt.Sprint(" ", s1, s2, r, f, af.Stop(), n)
	}

func callUnit(id int) string {
	switch id {
	case 1:
		return unitBody1()
	case 2:
		return unitBody2()
	case 3:
		return unitBody3()
	case 4:
		return unitBody4()
	case 5:
		return unitBody5()
	case 6:
		return unitBody6()
	case 7:
		return unitBody7()
	case 8:
		return unitBody8()
	case 9:
		return unitBody9()
	case 10:
		return unitBody10()
	case 11:
		return unitBody11()
	case 12:
		return unitBody12()
	case 13:
		return unitBody13()
	case 14:
		return unitBody14()
	case 15:
		return unitBody15()
	case 16:
		return unitBody16()
	case 17:
		return unitBody17()
	case 18:
		return unitBody18()
	case 19:
		return unitBody19()
	case 20:
		return unitBody20()
	case 21:
		return unitBody21()
	case 22:
		return unitBody22()
	case 23:
		return unitBody23()
	case 24:
		return unitBody24()
	case 25:
		return unitBody25()
	case 26:
		return unitBody26()
	case 27:
		return unitBody27()
	case 28:
		return unitBody28()
	case 29:
		return unitBody29()
	case 30:
		return unitBody30()
	case 31:
		return unitBody31()
	case 32:
		return unitBody32()
	case 33:
		return unitBody33()
	case 34:
		return unitBody34()
	case 35:
		return unitBody35()
	case 36:
		return unitBody36()
	case 37:
		return unitBody37()
	case 38:
		return unitBody38()
	case 39:
		return unitBody39()
	case 40:
		return unitBody40()
	case 41:
		return unitBody41()
	case 42:
		return unitBody42()
	case 43:
		return unitBody43()
	case 44:
		return unitBody44()
	case 45:
		return unitBody45()
	case 46:
		return unitBody46()
	case 47:
		return unitBody47()
	case 48:
		return unitBody48()
	case 49:
		return unitBody49()
	case 50:
		return unitBody50()
	case 51:
		return unitBody51()
	case 52:
		return unitBody52()
	case 53:
		return unitBody53()
	case 54:
		return unitBody54()
	case 55:
		return unitBody55()
	case 56:
		return unitBody56()
	case 57:
		return unitBody57()
	case 58:
		return unitBody58()
	case 59:
		return unitBody59()
	case 60:
		return unitBody60()
	case 61:
		return unitBody61()
	case 62:
		return unitBody62()
	case 63:
		return unitBody63()
	case 64:
		return unitBody64()
	case 65:
		return unitBody65()
	case 66:
		return unitBody66()
	case 67:
		return unitBody67()
	case 68:
		return unitBody68()
	case 69:
		return unitBody69()
	case 70:
		return unitBody70()
	}
	return "none"
}
