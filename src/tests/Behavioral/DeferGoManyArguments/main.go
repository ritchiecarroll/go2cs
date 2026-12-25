// A deferred or spawned call with more than 16 values to evaluate at the statement, the receiver or the function value
// among them. golib's defer and go forms take 16, so the call was handed over without a form that holds it, or its receiver
// was read when it ran. Every argument, receiver and function value here changes after the statement.
package main

import (
	"errors"
	"fmt"
)

type T struct {
	s   string
	arr [2]int
}

func (t T) V(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
	fmt.Println("V", tag, t.s, t.arr, a0, a16)
}
func (t *T) P(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
	fmt.Println("P", tag, t == nil, a0, a16)
	if t != nil {
		fmt.Println(t.s, t.arr)
	}
}
func (t *T) Var(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, rest ...string) {
	fmt.Println("Var", tag, t.s, a14, len(rest), rest)
}
func (t *T) Self(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) *T {
	fmt.Println("Self", tag, t.s, a16)
	return t
}

type I interface {
	V(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int)
}

type Gen[K any] struct{ k K }

func (g *Gen[K]) Do(k K, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
	fmt.Println("Do", g.k, k, a16)
}
func (g Gen[K]) Dv(k K, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
	fmt.Println("Dv", g.k, k, a16)
}

type setter[X any] interface {
	*X
	Set(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int)
}
type Num struct{ n int }

func (n *Num) Set(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
	n.n += a16
	fmt.Println("Set", tag, n.n)
}
func viaPT[X any, PT setter[X]](x *X) {
	defer PT(x).Set("witness", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	fmt.Println("viaPT")
}

func arrs(p *[2]int, a [2]int, st T, e error, f func() string, m map[string]int, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int) {
	fmt.Println("arrs", *p, a, st, e, f(), m, a13)
}
func grow(p *int, q *int, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
	*p += a16
	*q += *p
	fmt.Println("grow", *p, *q)
}
func ev(s string, i int) int { fmt.Println("ev", s, i); return i }
func recv(s string) *T       { fmt.Println("recv", s); return &T{s: s} }
func strs(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p, q string) {
	fmt.Println(a + b + c + d + e + f + g + h + i + j + k + l + m + n + o + p + q)
}
func anys(a0 any, a1 any, a2 any, a3 any, a4 any, a5 any, a6 any, a7 any, a8 any, a9 any, a10 any, a11 any, a12 any, a13 any, a14 any, a15 any, a16 any) {
	fmt.Println(a0, a1, a2, a16)
}
func floats(a0 float32, a1 float32, a2 float32, a3 float32, a4 float32, a5 float32, a6 float32, a7 float32, a8 float32, a9 float32, a10 float32, a11 float32, a12 float32, a13 float32, a14 float32, a15 float32, a16 float32) {
	fmt.Println(a0, a1, a2, a16)
}

var pkg = &T{s: "pkg"}
var fn = func(a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
	fmt.Println("fn one", a16)
}

type box struct {
	t *T
	f func(a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int)
	g Gen[string]
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "recovered:", r)
		}
	}()
	fmt.Println("--", name)
	f()
}

func main() {
	x := 5
	try("literal", func() {
		s := "seen"
		defer func(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
			fmt.Println("lit", tag, s, a0, a16)
		}("l", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		s, x = "changed", 6
	})
	try("literal recovers", func() {
		defer func(a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
			fmt.Println("in", recover(), a0)
		}(x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		panic("boom")
	})
	try("variadic literal", func() {
		defer func(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, rest ...int) {
			defer func(z int) { fmt.Println("z", z, recover()) }(a5)
			fmt.Println("vl", tag, rest)
			panic("again")
		}("v", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18)
		x++
	})
	try("literal result", func() {
		defer func(a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) (int, error) {
			fmt.Println("res", a0)
			return a0, nil
		}(x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		x++
	})
	try("order", func() {
		defer recv("a").P("t", ev("1", 1), ev("2", 2), 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, ev("last", 9))
		fmt.Println("body")
	})
	try("nil pointer", func() {
		var t *T
		defer t.P("nil", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		t = pkg
	})
	try("nil interface", func() {
		var i I
		defer fmt.Println("runs")
		defer i.V("nil", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		fmt.Println("not reached")
	})
	try("nil func", func() {
		var f func(a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int)
		defer f(x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		fmt.Println("reached")
	})
	try("nil deref", func() {
		var t *T
		defer t.V("nil", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		fmt.Println("not reached")
	})
	try("variadic", func() {
		t := &T{s: "one"}
		r := []string{"a", "b"}
		b := box{t: t}
		defer b.t.Var("spread", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, r...)
		defer b.t.Var("loose", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, "p", r[0])
		defer b.t.Var("none", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14)
		r[0] = "A"
		b.t = &T{s: "two"}
	})
	try("fields", func() {
		b := &box{t: &T{s: "one"}, f: fn, g: Gen[string]{"g"}}
		defer b.t.P("field", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer b.t.V("field", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer b.f(x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer b.g.Do("do", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer b.g.Dv("dv", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer b.t.Self("inner", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16).Self("outer", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		b.t = &T{s: "two"}
		b.g.k = "changed"
		b.f = nil
	})
	try("package", func() {
		defer pkg.P("package", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer pkg.V("package", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer fn(x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		old, of := pkg, fn
		pkg, fn = &T{s: "new"}, nil
		defer func() { pkg, fn = old, of }()
	})
	try("array receiver", func() {
		t := T{s: "arr", arr: [2]int{1, 2}}
		defer t.V("copy", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer t.P("addr", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		t.arr[0], t.s = 9, "arr2"
	})
	try("args", func() {
		a, n, m := [2]int{1, 2}, 1, map[string]int{"k": 1}
		p, q := 1, 2
		defer func() { fmt.Println("p q", p, q) }()
		defer grow(&p, &q, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer arrs(&a, a, T{arr: a}, errors.New("e"), func() string { return fmt.Sprint("n", n) }, m, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13)
		defer arrs(&a, a, T{}, nil, func() string { return "s" }, nil, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13)
		a[0], n, m["k"] = 7, 8, 9
	})
	try("typed", func() {
		s := "s"
		defer strs(s, "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p")
		defer pkg.V(s+"x", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer anys(x, "str", nil, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 'c')
		defer anys(x, s, 2.5, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, x)
		f := float32(1.5)
		defer floats(f, 2, 'a', 3+f, 4+f, 5+f, 6+f, 7+f, 8+f, 9+f, 10+f, 11+f, 12+f, 13+f, 14+f, 15+f, 1<<3)
		s = "t"
	})
	try("boxed", func() {
		f := fn
		set := func() { f = nil }
		defer f(x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		set()
		var i I = T{s: "i"}
		seti := func() { i = T{s: "j"} }
		defer i.V("boxed", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		seti()
		v := T{s: "v"}
		pv := &v
		defer v.V("boxed", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		pv.s = "w"
	})
	try("witness", func() { n := Num{1}; viaPT(&n); fmt.Println(n) })
	try("method values", func() {
		t := T{s: "mv"}
		f, g := t.V, (*T).P
		defer f("value", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer g(&t, "expr", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer T.V(t, "texpr", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		defer I.V(t, "iexpr", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
		t.s = "changed"
	})
	done := make(chan bool)
	b := &box{t: &T{s: "go"}}
	go func(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
		fmt.Println("golit", tag, a0)
		done <- true
	}("g", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	<-done
	go func(tag string, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, rest ...int) {
		fmt.Println("govl", tag, rest)
		done <- true
	}("g", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18)
	<-done
	go func(c chan bool, a0 int, a1 int, a2 int, a3 int, a4 int, a5 int, a6 int, a7 int, a8 int, a9 int, a10 int, a11 int, a12 int, a13 int, a14 int, a15 int, a16 int) {
		defer close(c)
		b.t.Self("gosync", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16).Var("x", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, "r")
	}(done, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	<-done
	func() {
		defer func() { fmt.Println("go nil interface", recover() != nil) }()
		var i I
		go i.V("nil", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	}()
}
