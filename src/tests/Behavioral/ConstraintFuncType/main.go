// Type parameters constrained to a func type: calls, conversions either way, a range, methods of a named func type passed for one,
// struct fields, containers, closures, defer and go, and another package's.
package main

import (
	"ConstraintFuncType/lib"
	"fmt"
	"iter"
	"runtime"
	"strings"
	"sync"
	"time"
)

type cond func() (bool, error)
type Wrapper func(int) int

func (w Wrapper) Twice(v int) int { return w(w(v)) }

func poll[F ~func() (bool, error)](f F) bool {
	ok, err := f()
	return ok && err == nil
}

func conv[F ~func(int) int](f F) Wrapper { return Wrapper(f) }

func back[F ~func(int) int](n int) F {
	return func(v int) int { return v + n }
}

func compose[F ~func(int) int](a, b F) F {
	if a == nil {
		return b
	}
	var c F
	c = func(v int) int { return b(a(v)) }
	return c
}

func collect[T any, I ~func(func(T) bool)](seq I) (out []T) {
	seq(func(v T) bool { out = append(out, v); return true })
	return
}

func apply(f func(int) int, v int) int { return f(v) }

func pass[F ~func(int) int](f F) int { return apply(f, 1) + apply(F(f), 2) }

type Box[F ~func() int] struct{ f F }

func (b Box[F]) call() int { return b.f() }

func count(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

type Constraint[T any] interface{ ~func() T }

func Foo[T Constraint[T]]() T {
	var t T
	t = func() T { return t }
	return t
}

type handler func(string, ...int) string

func (h handler) Do(s string) string { return "do " + h(s, 1, 2) }

type vari interface{ ~func(string, ...int) string }

type mux[H vari] struct {
	byName map[string]H
	list   []H
	last   H
	any    any
}

func hello(s string, n ...int) string { return fmt.Sprint("hello ", s, n) }

func (m *mux[H]) add(name string, h func(string, ...int) string) *mux[H] {
	m.byName[name] = h
	m.list = append(m.list, h, hello)
	m.last = h
	m.any = m.last
	return m
}

func (m *mux[H]) run(s string) (out []string) {
	for _, h := range m.list {
		out = append(out, h(s), h(s, 3), h(s, []int{4, 5}...))
	}
	return
}

func literals[H vari](h H, f func(string, ...int) string) []func(string, ...int) string {
	a := [2]H{f, h}
	m := map[int]H{1: f, 2: hello}
	c := make(chan H, 1)
	c <- f
	s := struct {
		H H
		F func(string, ...int) string
	}{f, h}
	return []func(string, ...int) string{h, a[0], m[2], <-c, s.H, s.F}
}

func panics[F ~func()](f F) (r string) {
	defer func() { r = fmt.Sprint(recover()) }()
	f()
	return "none"
}

func deferred[F ~func()](f F) {
	defer f()
	defer fmt.Print("in deferred, ")
}

func spawned[F ~func(*sync.WaitGroup)](f F) {
	var wg sync.WaitGroup
	wg.Add(2)
	go f(&wg)
	go F(func(w *sync.WaitGroup) { time.Sleep(time.Millisecond); w.Done() })(&wg)
	wg.Wait()
}

func choose[F func() | func(int)](f F) string {
	switch v := any(f).(type) {
	case func():
		v()
		return "func()"
	case func(int):
		v(1)
		return "func(int)"
	}
	return "?"
}

func names[F ~func() string](f F) string {
	return f() + " " + F(func() string {
		pc, _, _, _ := runtime.Caller(0)
		n := runtime.FuncForPC(pc).Name()
		return n[strings.LastIndex(n, ".")+1:]
	})()
}

func two[F ~func() int](f F) (F, func() int, error) { return func() int { return 1 }, f, nil }

func wrap[F ~func(int) (int, error)](f F, times int) F {
	for range times {
		inner := f
		f = func(v int) (int, error) {
			n, err := inner(v)
			if err != nil {
				return 0, err
			}
			return n * 2, nil
		}
	}
	return f
}

type done func()

func (d done) name() string { return "done" }

func more() {
	type Bar func() Bar
	fmt.Println(Foo[Bar]()() != nil)
	m := (&mux[handler]{byName: map[string]handler{}}).add("x", func(s string, n ...int) string { return fmt.Sprint(s, len(n)) })
	fmt.Println(m.run("a"), m.byName["x"].Do("b"))
	_, isHandler := m.any.(handler)
	fmt.Println(isHandler, m.any.(handler).Do("c"))
	for _, f := range literals(handler(hello), hello) {
		fmt.Print(f("z", 9), "; ")
	}
	fmt.Println()
	fmt.Println(panics(func() { panic("p") }), panics(done(func() {})), strings.Contains(panics(done(nil)), "nil pointer"))
	deferred(done(func() { fmt.Println("deferred") }))
	spawned(func(w *sync.WaitGroup) { time.Sleep(time.Millisecond); w.Done() })
	fmt.Println(choose(func() {}), choose(func(int) {}))
	fmt.Println(names(func() string { return "f" }))
	a, b, _ := two(func() int { return 2 })
	fmt.Println(a(), b())
	w := wrap(func(v int) (int, error) { return v, nil }, 3)
	fmt.Println(w(5))
	var np F0
	fmt.Println(isNil(np), isNil(F0(func() {})))
	fmt.Printf("%T %v\n", boxed(np), boxed(np) == nil)
}

type F0 func()

func isNil[F ~func()](f F) bool { return f == nil }
func boxed[F ~func()](f F) any  { return f }

type tree struct{ f func(int) int }

func (t *tree) m(v int) int { return v * 2 }

func mv[F ~func(int) int](t *tree) (int, F) {
	var f F = t.m
	g := F(t.m)
	t.f = f
	return f(1) + g(2) + t.f(3), t.f
}

func rec[F ~func(int) int](n int, f F) int {
	if n == 0 {
		return f(0)
	}
	return rec(n-1, func(v int) int { return f(v) + 1 })
}

func outer[F ~func(int) int](f F) func() F {
	return func() F { return func(v int) int { return f(v) + 100 } }
}

type cfg struct{ n int }
type cfgOpt func(*cfg)

func withN(n int) cfgOpt { return func(c *cfg) { c.n += n } }

func edges() {
	n, f := mv[func(int) int](&tree{})
	fmt.Println(n, f(7))
	fmt.Println(rec(3, func(v int) int { return v }))
	fmt.Println(outer(func(v int) int { return v })()(1))
	fmt.Println(lib.Build[cfg](withN(1), withN(2)).n, *lib.Build[int](func(p *int) { *p = 5 }))
}

func main() {
	more()
	edges()
	fmt.Println(poll(func() (bool, error) { return true, nil }), poll(cond(func() (bool, error) { return false, nil })))
	w := conv(func(v int) int { return v * 3 })
	fmt.Println(w.Twice(2), conv(w).Twice(1))
	b := back[Wrapper](5)
	fmt.Println(b.Twice(1), back[func(int) int](6)(1))
	fmt.Printf("%T %T\n", b, back[func(int) int](1))
	fmt.Println(compose(w, b)(1), compose(nil, b)(1), compose[Wrapper](w, func(v int) int { return -v }).Twice(1))
	for v := range lib.Filter(count(10), func(v int) bool { return v%3 == 0 }) {
		fmt.Print(v, " ")
	}
	fmt.Println(collect(lib.Filter(count(6), func(v int) bool { return v > 3 })))
	fmt.Println(pass(w), pass(func(v int) int { return v }))
	fmt.Println(Box[func() int]{func() int { return 7 }}.call())
}
