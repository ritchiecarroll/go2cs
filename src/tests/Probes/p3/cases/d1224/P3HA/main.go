package main

import (
	"errors"
	"fmt"
	"reflect"

	"P3HA/lib"
)

type IntOp func(int) int

func (op IntOp) Twice(x int) int { return op(op(x)) }

type twicer interface{ Twice(int) int }

type counter struct{ n int }

func (c *counter) Add(x int) int { c.n += x; return c.n }

func (c counter) Peek(x int) int { return c.n + x }

func double(x int) int { return 2 * x }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func apply[F ~func(int) int](f F, x int) int { return f(x) }

func makeAdd[F ~func(int) int](n int) F { return func(x int) int { return x + n } }

func roundTrip[F ~func(int) int](f F) F {
	var g func(int) int = f
	var h F = g
	return h
}

func isNil[F ~func(int) int](f F) bool { return f == nil }

func zero[F ~func(int) int]() F {
	var z F
	return z
}

func collect[F ~func(int) int](fs ...F) []func(int) int {
	out := []func(int) int{}
	for _, f := range fs {
		out = append(out, f)
	}
	return out
}

func sum[S ~func(yield func(int) bool)](seq S) (n int) {
	for v := range seq {
		n += v
	}
	return n
}

func mapAll[F ~func(T) U, T, U any](xs []T, f F) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func describe[F ~func(int) int](f F) string {
	t, isTwicer := any(f).(twicer)
	_, isPlain := any(f).(func(int) int)
	twice := -1
	if isTwicer {
		twice = t.Twice(3)
	}
	return fmt.Sprintf("%T %v %v %d", f, isTwicer, isPlain, twice)
}

func deferred[F ~func()](f F) (order []string) {
	defer f()
	done := make(chan bool)
	go func() { f(); done <- true }()
	<-done
	return append(order, "body")
}

func compose[F ~func(int) int](f, g F) F { return func(x int) int { return g(f(x)) } }

type Holder[F ~func(int) int] struct {
	f   F
	all []F
	m   map[string]F
}

func (h *Holder[F]) Set(f func(int) int) {
	h.f = f
	h.all = append(h.all, f)
	if h.m == nil {
		h.m = map[string]F{}
	}
	h.m["last"] = f
}

func (h *Holder[F]) Call(x int) int { return h.f(x) + h.m["last"](x) + h.all[0](x) }

func viaChan[F ~func(int) int](f F) int {
	ch := make(chan func(int) int, 1)
	ch <- f
	back := make(chan F, 1)
	back <- <-ch
	return (<-back)(1)
}

func literals[F ~func(int) int](f F) int {
	fs := []func(int) int{f, double}
	st := struct {
		g func(int) int
		h F
	}{f, double}
	m := map[string]F{"d": double, "f": f}
	arr := [2]F{f, func(x int) int { return x - 1 }}
	return fs[0](1) + fs[1](1) + st.g(1) + st.h(1) + m["d"](1) + m["f"](1) + arr[1](1)
}

func convert[F ~func(int) int](f F) (int, string) {
	g := (func(int) int)(f)
	op := IntOp(f)
	back := F(op)
	return g(1) + op.Twice(1) + back(1), fmt.Sprintf("%T %T", g, op)
}

func handOn[F ~func(int) int](f F, x int) int { return plain(f, x) + apply(f, x) + lib.Apply(f, x) }

func plain(f func(int) int, x int) int { return f(x) }

func variadic[F ~func(...int) int](f F) int { return f() + f(1) + f(1, 2) + f([]int{4, 5}...) }

func twoResults[F ~func(string) (int, error)](f F, s string) string {
	n, err := f(s)
	return fmt.Sprint(n, err)
}

func poll[F ~func() (bool, error)](f F, tries int) (int, error) {
	for i := 1; i <= tries; i++ {
		if f == nil {
			return 0, errors.New("nil func")
		}
		done, err := f()
		if err != nil {
			return i, err
		}
		if done {
			return i, nil
		}
	}
	return tries, errors.New("gave up")
}

func boxed[F ~func(int) int](f F) string {
	var a any = f
	_, isF := a.(F)
	switch a.(type) {
	case func(int) int:
		return fmt.Sprint("plain ", isF)
	case IntOp:
		return fmt.Sprint("IntOp ", isF)
	}
	return fmt.Sprint("other ", isF)
}

func build[F ~func(int) int](ok bool) (F, error) {
	if !ok {
		return nil, errors.New("no")
	}
	return func(x int) int { return x * x }, nil
}

func reflected[F ~func(int) int](f F) string {
	v := reflect.ValueOf(f)
	out := v.Call([]reflect.Value{reflect.ValueOf(6)})
	return fmt.Sprint(v.Kind(), " ", v.Type(), " ", out[0].Int())
}

func h1() {
	line(1, apply(double, 4), apply(IntOp(double), 4), apply(func(x int) int { return -x }, 4))
}

func h2() {
	a := makeAdd[func(int) int](2)
	b := makeAdd[IntOp](3)
	line(2, a(1), b(1), b.Twice(1), fmt.Sprintf("%T %T", a, b))
}

func h3() {
	r := roundTrip(IntOp(double))
	line(3, r(5), r.Twice(5), fmt.Sprintf("%T", r), roundTrip(double)(1))
}

func h4() {
	var none IntOp
	line(4, isNil(double), isNil(none), isNil[func(int) int](nil), zero[IntOp]() == nil, zero[func(int) int]() == nil)
}

func h5() {
	fs := collect(IntOp(double), func(x int) int { return x + 1 })
	line(5, len(fs), fs[0](3), fs[1](3), fmt.Sprintf("%T", fs[0]), len(collect[IntOp]()))
}

func h6() {
	seq := func(yield func(int) bool) {
		for i := 1; i <= 4; i++ {
			if !yield(i) {
				return
			}
		}
	}
	line(6, sum(seq))
}

func h7() {
	line(7, mapAll([]int{1, 2}, func(x int) string { return fmt.Sprint("<", x, ">") }), mapAll([]string{"a"}, func(s string) int { return len(s) }))
}

func h8() { line(8, describe(double), describe(IntOp(double)), describe(lib.Op(double))) }

func h9() {
	n := 0
	line(9, deferred(func() { n++ }), n)
}

func h10() {
	c := compose(double, func(x int) int { return x + 1 })
	d := compose(IntOp(double), IntOp(double))
	line(10, c(3), d(3), d.Twice(1), fmt.Sprintf("%T %T", c, d))
}

func h11() {
	var h Holder[IntOp]
	h.Set(double)
	h.Set(func(x int) int { return x + 100 })
	line(11, h.Call(1), h.f.Twice(1), len(h.all), fmt.Sprintf("%T", h.m["last"]))
}

func h12() { line(12, viaChan(double), viaChan(IntOp(double))) }

func h13() { line(13, literals(double), literals(IntOp(func(x int) int { return x * 10 }))) }

func h14() {
	n, s := convert(double)
	m, t := convert(IntOp(double))
	line(14, n, s, m, t)
}

func h15() { line(15, handOn(double, 2), handOn(IntOp(double), 2), handOn(lib.Op(double), 2)) }

func h16() {
	c := &counter{}
	add := c.Add
	line(16, apply(c.Add, 2), apply(add, 3), apply(c.Peek, 1), apply(counter{n: 10}.Peek, 1), c.n)
}

func h17() {
	line(17, variadic(func(xs ...int) int { return len(xs) }))
}

func h18() {
	parse := func(s string) (int, error) {
		if s == "" {
			return 0, errors.New("empty")
		}
		return len(s), nil
	}
	line(18, twoResults(parse, "abc"), twoResults(parse, ""))
}

func h19() {
	calls := 0
	n, err := poll(func() (bool, error) { calls++; return calls == 3, nil }, 5)
	m, err2 := poll[func() (bool, error)](nil, 5)
	k, err3 := poll(func() (bool, error) { return false, nil }, 2)
	line(19, n, err, m, err2, k, err3)
}

func h20() { line(20, boxed(double), boxed(IntOp(double)), boxed(lib.Op(double))) }

func h21() {
	f, err := build[IntOp](true)
	g, err2 := build[func(int) int](false)
	line(21, f(7), f.Twice(2), err, g == nil, err2)
}

func h22() { line(22, reflected(double), reflected(IntOp(double))) }

func h23() {
	op := lib.Make[lib.Op](5)
	evens := lib.Each([]int{1, 2, 3, 4}, func(x int) bool { return x%2 == 0 })
	var c lib.Chain[IntOp]
	c.Add(double).Add(func(x int) int { return x + 1 })
	line(23, lib.Apply(double, 3), lib.Apply(op, 1), op.Twice(1), evens, c.Run(5), len(c.Steps), c.Steps[0].Twice(1))
}

func main() {
	h1()
	h2()
	h3()
	h4()
	h5()
	h6()
	h7()
	h8()
	h9()
	h10()
	h11()
	h12()
	h13()
	h14()
	h15()
	h16()
	h17()
	h18()
	h19()
	h20()
	h21()
	h22()
	h23()
}
