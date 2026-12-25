package main

import (
	"em2/lib"
	"em2/mid"
	"fmt"
)

type taker struct{}

func (*taker) Take(a string, b ...int) (int, error) { return 99, nil }

type t0 struct{ lib.Counter }
type t1 struct {
	taker
	lib.Sealed
}
type s1 struct{ lib.Sealed }

// deeper has lib's Decode two below through an interface, and PGen one below.
type b1 struct {
	t1
	lib.PGen[string]
}
type b2 struct {
	s1
	lib.V
}
type b3u[T any] struct {
	s1
	Item T
}
type b3 struct {
	b3u[int]
	lib.PGen[string]
}
type b4u struct{ mid.GTwice[int] }
type b4 struct {
	b4u
	lib.PGen[string]
}
type b5u struct {
	mid.GTwice[int]
	t0
}
type b5 struct {
	b5u
	lib.PGen[string]
}
type b6u struct {
	t0
	s1
}
type b6 struct {
	b6u
	lib.PGen[string]
}
type b7u struct {
	t0
	s1
}
type b7 struct {
	b7u
	lib.V
}
type b8u struct{ s1 }
type b8 struct {
	b8u
	lib.PGen[string]
}
type b9u struct{ s1 }
type b9 struct {
	b9u
	lib.Holder
}

func main() {
	c := &lib.Counter{Count: 1}
	pg := lib.PGen[string]{Counter: c}
	v := lib.V{Name: "v"}
	s := s1{v}
	show := func(n string, v any) { fmt.Println(n, lib.Ask(v)) }
	show("b1", b1{t1{Sealed: v}, pg})
	show("b2", b2{s, v})
	show("b3", b3{b3u[int]{s1: s}, pg})
	show("b4", b4{PGen: pg})
	show("b5", b5{PGen: pg})
	show("b6", b6{b6u{s1: s}, pg})
	show("b7", b7{b7u{s1: s}, v})
	show("b8", b8{b8u{s}, pg})
	show("b9", b9{b9u{s}, lib.NewHolder("h")})
}
