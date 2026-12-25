package main

import (
	"fmt"

	"P32E/lib"
)

type wraps struct{ lib.Gate }
type below struct{ wraps }
type ptr struct{ *lib.Holds }
type gen[T any] struct {
	lib.Gate
	v T
}
type mine struct {
	lib.Below
	n int
}
type named struct {
	lib.Gate
	name string
}

func (n named) Name() string { return n.name }

func main() {
	d := lib.Door{N: "d"}
	w := wraps{d}
	wt := wraps{&lib.Turn{}}
	fmt.Println("1", lib.Use(w), "|", lib.Use(&w), "|", lib.Use(wt), "|", lib.Use(&wt))
	fmt.Println("2", lib.Use(below{w}), "|", lib.Use(&below{wt}), "|", lib.Use(ptr{&lib.Holds{Gate: d}}), "|", lib.Use(&ptr{&lib.Holds{Gate: wt}}))
	g := gen[int]{d, 1}
	gt := gen[string]{&lib.Turn{Count: 10}, "s"}
	fmt.Println("3", lib.Use(g), "|", lib.Use(&g), "|", lib.Use(gt), "|", lib.Use(&gt))
	m := mine{lib.Below{Holds: lib.Holds{Gate: d}}, 1}
	n := named{wt, "named"}
	fmt.Println("4", lib.Use(m), "|", lib.Use(&m), "|", lib.Use(n), "|", lib.Use(&n), "|", lib.Use(lib.Holds{Gate: n}), "|", lib.Use(&lib.Below{Holds: lib.Holds{Gate: &n}}))
	s, l := lib.Values(&w)
	s2, l2 := lib.Values(n)
	fmt.Println("5", s(7), l(), s2(7), l2(), lib.Is(w), lib.Is(&gt), lib.Is(m), lib.Is(1), lib.Is(d))
}
