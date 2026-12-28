package main

import (
	"fmt"
	"strings"
	"time"
)

type base[K any] struct{ k K }

func (b base[K]) Key() K { return b.k }

type pbase[K any] struct{ k K }

func (b *pbase[K]) Key() K  { return b.k }
func (b *pbase[K]) Set(k K) { b.k = k }

type keyed[K any] interface{ Key() K }

type setter[K any] interface {
	keyed[K]
	Set(K)
}

type tag struct{ s string }

func (l tag) Tag() string { return l.s }

type tagged interface{ Tag() string }

// embeds: the interface is asked of a local type whose instantiations are told apart by the function's argument alone.
func embeds[T any](v T) []any {
	type wrap[K any] struct {
		base[K]
		n int
	}
	type pwrap[K any] struct {
		*pbase[K]
		tag
	}
	type iwrap[K any] struct {
		keyed[K]
	}
	type vwrap[K any] struct {
		pbase[K]
	}
	w := wrap[int]{base[int]{3}, 1}
	var k keyed[int] = w
	var s keyed[string] = wrap[string]{base[string]{"s"}, 2}
	var pk keyed[int] = &w
	w.k = 9
	fmt.Println(k.Key(), s.Key(), pk.Key())

	p := pwrap[string]{&pbase[string]{"p"}, tag{"l"}}
	var ps setter[string] = p
	ps.Set("q")
	var l tagged = p
	fmt.Println(p.Key(), ps.Key(), l.Tag())

	i := iwrap[int]{w}
	var ik keyed[int] = i
	fmt.Println(ik.Key(), i.Key())

	vw := &vwrap[int]{pbase[int]{5}}
	var vs setter[int] = vw
	vs.Set(6)
	fmt.Println(vw.k, vs.Key())

	_, ok := any(w).(keyed[int])
	_, bad := any(w).(keyed[string])
	_, vok := any(*vw).(keyed[int])
	fmt.Println(ok, bad, vok, k == keyed[int](wrap[int]{base[int]{3}, 1}))
	return []any{w, k, s, &w, p, i, vw, []wrap[int]{w}, map[string]wrap[string]{}}
}

type unit struct{ n int }

func (o unit) Get() int { return o.n }

type number int

func (n number) Get() int { return int(n) }

type cell struct{ n int }

func (c *cell) Get() int { c.n++; return c.n }

type gen[X any] struct{ x X }

func (g gen[X]) Get() X { return g.x }

type call func() int

func (f call) Get() int { return f() }

type inner struct{ unit }

// faces: the argument of the interface follows from the method of the type that is stored.
func faces[T any](v T) []any {
	type getter[E any] interface{ Get() E }
	type lener[E any] interface{ Len() E }
	type secs[E any] interface{ Seconds() E }
	type cmp[E comparable] interface{ Get() E }
	type little[E ~int | ~string] interface{ Get() E }
	type taker[E any] interface{ Set(E) }
	type both[E any] interface {
		getter[E]
		fmt.Stringer
	}
	c := &cell{}
	gs := []getter[int]{unit{1}, number(2), c, &unit{3}, gen[int]{4}, call(func() int { return 5 }), inner{unit{6}}, &inner{unit{7}}}
	for _, g := range gs {
		fmt.Print(g.Get(), " ")
	}
	fmt.Println(c.n)

	var gt getter[T] = gen[T]{v}
	var gl getter[[]string] = gen[[]string]{[]string{"x"}}
	var lb lener[int] = strings.NewReader("abcd")
	var sc secs[float64] = 1500 * time.Millisecond
	var cm cmp[int] = unit{8}
	var li little[int] = unit{9}
	var ta taker[string] = &pbase[string]{}
	ta.Set("t")
	var bo both[int] = str{10}
	var up getter[int] = bo
	fmt.Println(gt.Get(), gl.Get(), lb.Len(), sc.Seconds(), cm.Get(), li.Get(), bo.Get(), bo.String(), up.Get())

	take := func(g getter[int]) int { return g.Get() }
	fmt.Println(take(unit{11}), take(number(12)), take(cm))
	m := map[string]getter[int]{"a": unit{13}}
	m["b"] = number(14)
	fmt.Println(m["a"].Get(), m["b"].Get(), m["a"] == getter[int](unit{13}), m["a"] == m["b"])

	_, ok := any(unit{}).(getter[int])
	_, bad := any(unit{}).(getter[string])
	switch x := any(number(15)).(type) {
	case getter[string]:
		fmt.Println("string", x)
	case getter[int]:
		fmt.Println("int", x.Get())
	}
	o, isOne := gs[0].(unit)
	fmt.Println(ok, bad, o, isOne)
	return []any{gs, &gt, &gl, &lb, &sc, &cm, &li, &ta, &bo, m}
}

type str struct{ n int }

func (s str) Get() int       { return s.n }
func (s str) String() string { return fmt.Sprint("str", s.n) }

func returned[T any](n int) any {
	type getter[E any] interface{ Get() E }
	make := func() getter[int] {
		if n == 0 {
			return unit{20}
		}
		return number(21)
	}
	g := make()
	fmt.Printf("%v %T\n", g.Get(), g)
	return []getter[int]{g}
}

type owner[T any] struct{ t T }

func (o owner[T]) method() []any {
	type getter[E any] interface{ Get() E }
	type wrap[K any] struct {
		base[K]
		n int
	}
	var g getter[int] = unit{30}
	var k keyed[bool] = wrap[bool]{base[bool]{true}, 1}
	fmt.Println(g.Get(), k.Key())
	return []any{&g, k}
}

func literal[T any](v T) []any {
	return func(n int) []any {
		type getter[E any] interface{ Get() E }
		type wrap[K any] struct {
			base[K]
			t T
		}
		var g getter[int] = number(n)
		var k keyed[string] = wrap[string]{base[string]{"lit"}, v}
		fmt.Println(g.Get(), k.Key())
		return []any{&g, k}
	}(40)
}

func show(x, y []any) {
	for i := range x {
		fmt.Printf("%T | %T\n", x[i], y[i])
	}
}

func locals() {
	show(embeds(1), embeds("a"))
	fmt.Println(embeds(1)[0] == embeds("a")[0], embeds(1)[1] == embeds("a")[1], embeds(1)[1] == embeds(2)[1])
	show(faces(1), faces("a"))
	fmt.Printf("%T %T\n", returned[int](0), returned[string](1))
	show(owner[int]{}.method(), owner[string]{}.method())
	show(literal(1), literal("a"))
}
