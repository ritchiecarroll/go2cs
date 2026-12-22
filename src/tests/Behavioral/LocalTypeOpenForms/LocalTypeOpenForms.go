package main

import "fmt"

type gval[T any] struct{ v T }

func (g *gval[T]) Get() T  { return g.v }
func (g *gval[T]) Set(t T) { g.v = t }

// A local struct embeds a local interface over the function's type parameter: the interface's methods are promoted
// onto each instantiation of the struct.
func embeds[T any](t, u T) T {
	type accessor interface {
		Get() T
		Set(T)
	}
	type holder struct {
		accessor
		n int
	}
	h := holder{accessor: &gval[T]{t}, n: 2}
	var a accessor = h
	fmt.Println(a.Get(), h.Get(), h.n)
	h.Set(u)
	var p accessor = &h
	fmt.Println(a.Get(), p.Get())
	return h.Get()
}

// An interface written in place over the type parameter, in an assertion on a value of either type.
func asserts[T any](t T) {
	type getter interface{ Get() T }
	type holder struct{ getter }
	var boxed any = &holder{&gval[T]{t}}
	fmt.Println(boxed.(interface{ Get() T }).Get(), boxed.(getter).Get())
	_, sets := boxed.(interface{ Set(T) })
	var direct any = &gval[T]{t}
	_, directSets := direct.(interface{ Set(T) })
	fmt.Println(sets, directSets)
}

// Fields of a local struct, written and addressed through a pointer to it.
func fields[K comparable](k, other K) (K, bool) {
	type pair struct{ L, R K }
	o := pair{L: k}
	p := &o
	p.R = other
	q := &p.L
	*q = other
	return o.L, o.L == o.R
}

func counts[N ~int | ~int64](n N) N {
	type cell struct{ N N }
	c := cell{N: n}
	p := &c
	p.N++
	p.N += 2
	return c.N
}

func main() {
	fmt.Println(embeds("a", "b"), embeds(1, 2))
	asserts("s")
	asserts(1.5)
	fmt.Println(fields("k", "o"))
	fmt.Println(fields(3, 4))
	fmt.Println(counts(4), counts(int64(5)))
}
