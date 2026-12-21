package main

import "fmt"

// A local interface that reaches T only through the local interfaces it embeds lifts with T, and a local struct of a
// generic function converted to an interface is recorded over its open definition, by value and by pointer.

func localEmbeds[T any](x any, v T) (bool, T) {
	type getter interface{ Get() T }
	type setter interface{ Set(T) }
	type both interface {
		getter
		setter
	}
	_, ok := x.(both)
	var held both = &gval[T]{}
	held.Set(v)
	return ok, held.Get()
}

type peeker[T any] interface{ Get() T }

type label string

func (l label) String() string { return "label " + string(l) }

func localWrapped[T any](v T) (T, T, T, string) {
	type getter interface{ Get() T }
	type wrap struct{ gval[T] }
	type tagged struct {
		label
		v T
	}
	var c getter = wrap{gval[T]{v}}
	var d peeker[T] = wrap{gval[T]{v}}
	var e getter = &wrap{gval[T]{v}}
	var s fmt.Stringer = tagged{"t", v}
	return c.Get(), d.Get(), e.Get(), s.String()
}

// A local type whose field is named like a type parameter it reaches only through another local type renames that
// field, as any lift over that parameter does.
func fieldThroughLocal[K comparable](k K) (int, K) {
	type inner struct{ x K }
	type outer struct {
		K  int
		in inner
	}
	o := outer{K: 1, in: inner{k}}
	o.K++
	return o.K, o.in.x
}

func localEmbedded() {
	ok, a := localEmbeds[int](&gval[int]{}, 7)
	no, b := localEmbeds("s", "t")
	c, d, e, s := localWrapped(5)
	f, g, h, t := localWrapped("w")
	fmt.Println("local embedded interfaces", ok, a, no, b, c, d, e, s, f, g, h, t)
	n, k := fieldThroughLocal("k")
	m, j := fieldThroughLocal(9)
	fmt.Println("field named like a parameter", n, k, m, j)
}
