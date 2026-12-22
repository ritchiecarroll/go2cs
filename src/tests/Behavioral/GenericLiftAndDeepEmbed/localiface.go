package main

import "fmt"

// An interface declared in a generic function lifts with the type parameters it names (`localIface_getter<T>`), as a
// local struct does, and a generic type implements it by value or by pointer.

type gval[T any] struct{ v T }

func (g gval[T]) Get() T { return g.v }

func (g *gval[T]) Set(v T) { g.v = v }

func localIface[T any](v T) (bool, T) {
	type getter interface{ Get() T }
	var g getter
	isNil := g == nil
	g = gval[T]{v}
	return isNil, g.Get()
}

func localIfaceSecond[K comparable, V any](k K, v V) V {
	type setter interface{ Set(V) }
	var s setter = &gval[V]{}
	s.Set(v)
	return s.(*gval[V]).Get()
}

func localIfaceSecondValue[K comparable, V any](k K, v V) (V, V, bool) {
	type getter interface{ Get() V }
	var g getter = gval[V]{v}
	held, ok := g.(gval[V])
	return g.Get(), held.v, ok
}

func localIfaces() {
	n, a := localIface(5)
	s, b := localIface("s")
	fmt.Println("local interfaces", n, a, s, b, localIfaceSecond(1, "x"))
	fmt.Println(localIfaceSecondValue(true, 2.5))
}
