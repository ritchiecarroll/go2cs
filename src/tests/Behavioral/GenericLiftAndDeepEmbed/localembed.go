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

func localEmbedded() {
	ok, a := localEmbeds[int](&gval[int]{}, 7)
	no, b := localEmbeds("s", "t")
	c, d, e, s := localWrapped(5)
	f, g, h, t := localWrapped("w")
	fmt.Println("local embedded interfaces", ok, a, no, b, c, d, e, s, f, g, h, t)
}
