package main

import (
	"fmt"

	"example.com/probe/lib"
)

type a1 struct {
	lib.T
	lib.S
}
type a2 struct {
	lib.U
	lib.S
}
type a3 struct {
	*lib.W
	lib.S
	lib.N
}
type a4 struct {
	lib.R
	lib.M
}
type a5 struct {
	a1
	name string
}

func (a5) Name() string { return "a5" }

type a6 struct {
	lib.W
	lib.S
}
type a7[E any] struct {
	lib.U
	lib.S
	e E
}
type a8 struct {
	lib.T
	inner
}
type inner struct{ lib.S }
type a9 struct {
	lib.U
	*inner
	S int
}

func main() {
	s, m := lib.NewS("s"), lib.NewM("m")
	d := lib.NewD("d")
	x1 := a1{lib.T{N: "t"}, s}
	x3 := a3{&lib.W{N: "w"}, s, d}
	x6 := a6{lib.W{N: "w"}, s}
	for i, v := range []any{x1, &x1, a2{lib.U{N: "u"}, s}, &a2{lib.U{N: "u"}, s}, x3, &x3, a4{lib.R{N: "r"}, m}, &a4{lib.R{N: "r"}, m},
		a5{x1, ""}, &a5{x1, ""}, x6, &x6, a7[int]{lib.U{N: "u"}, s, 1}, &a7[string]{lib.U{N: "u"}, s, ""}, a8{lib.T{N: "t"}, inner{s}}, &a8{lib.T{N: "t"}, inner{s}},
		a9{lib.U{N: "u"}, &inner{s}, 1}, &a9{lib.U{N: "u"}, &inner{s}, 1}} {
		fmt.Println(i, lib.Is(v))
	}
	var c lib.C = x1
	fmt.Println(lib.Is(c))
	c = a2{lib.U{N: "u"}, s}
	fmt.Println(lib.Is(c))
}
