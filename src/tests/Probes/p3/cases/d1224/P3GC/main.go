package main

import (
	"fmt"

	"P3GC/lib"
)

type Box[T any] struct{ Value T }

func show[T any](v T) string { return fmt.Sprintf("%T %+v", v, v) }

func id[T any](v T) T { return v }

func fields[T any](p *T) string { return fmt.Sprintf("%+v", *p) }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func wrapA[T any](v T) string { return show(&struct{ V T }{v}) }

func wrapB[T any](v T) string { return show(&struct{ V T }{v}) }

func wrapS[T fmt.Stringer](v T) string {
	p := id(&struct{ V T }{v})
	return p.V.String() + " " + fields(p)
}

func wrapN[T ~int | ~float64](v T) string {
	p := id(&struct{ V T }{v})
	p.V += 1
	return fields(p)
}

func (b *Box[T]) Wrap() string { return show(&struct{ V T }{b.Value}) }

func (b Box[T]) Deep() string {
	return fields(&struct {
		M map[string]T
		S []T
	}{map[string]T{"k": b.Value}, []T{b.Value}})
}

func inClosure[T any](v T) string {
	f := func(w T) string { return fields(&struct{ V, W T }{v, w}) }
	return f(v)
}

type name string

func (n name) String() string { return "name " + string(n) }

func c1() { line(1, wrapA(1), wrapB("b"), wrapA("a"), wrapB(2.5)) }

func c2() { line(2, wrapS(name("n")), wrapN(41), wrapN(1.5)) }

func c3first() *struct{ A int } { return id(&struct{ A int }{1}) }

func c3() {
	x := c3first()
	y := struct{ A int }{2}
	*x = y
	x.A++
	var z *struct{ A int } = id(&y)
	z.A += 10
	line(3, *x, y, x == z, fmt.Sprintf("%T %T", x, z))
}

func c4() {
	b := Box[string]{"s"}
	c := &Box[[2]int]{[2]int{1, 2}}
	line(4, b.Wrap(), c.Wrap(), b.Deep(), c.Deep())
}

func c5() { line(5, inClosure(5), inClosure("five")) }

func c6() { line(6, lib.Wrap(6), wrapA(6), lib.Wrap("six"), lib.Pair(6), lib.Plain(), show(&struct{ A, B int }{3, 4})) }

func c7a() string {
	type local struct{ A int }
	return show(&struct{ local }{local{7}})
}

func c7b() string {
	type local struct{ B string }
	return show(&struct{ local }{local{"seven"}})
}

func c7() { line(7, c7a(), c7b()) }

func c8a() any { return id(&struct{ A int }{8}) }

func c8() {
	v := c8a()
	p, ok := v.(*struct{ A int })
	q, ok2 := v.(*struct{ B int })
	line(8, ok, ok2, p.A, q == nil)
}

func c9() {
	type T struct{ n int }
	line(9, show(&struct{ V T }{T{9}}), wrapA(T{9}))
}

func c10() {
	a := id(&struct{ V Box[int] }{Box[int]{10}})
	b := id(&struct{ V Box[string] }{Box[string]{"ten"}})
	line(10, a.V.Value, b.V.Value, fmt.Sprintf("%T %T", a, b))
}

func main() {
	c1()
	c2()
	c3()
	c4()
	c5()
	c6()
	c7()
	c8()
	c9()
	c10()
}
