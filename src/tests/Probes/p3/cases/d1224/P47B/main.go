// The interface's unexported methods, reached through pointers to another package's structs: the other forms.
package main

import (
	"fmt"

	"P47B/lib"
	"P47B/lib2"
)

type g1 struct{ *lib.OverBox[int] }
type g2 struct{ lib.OverBox[string] }
type f1 struct{ *lib.PtrDoorFirst }
type f2 struct{ *lib.DoorFirst }
type n1 struct{ *lib.OverNamed }
type n2 struct{ *lib.Named }
type t1 struct{ *lib2.Farther }
type t2 struct{ *lib2.Far }
type own struct {
	*lib2.Farther
	n int
}

// This package's own lock is another method than lib's lock.
func (o *own) lock() string { return "mine" }

func try(f func() string) (s string) {
	defer func() {
		if recover() != nil {
			s = "panicked"
		}
	}()
	return f()
}

func main() {
	d := lib.Door{N: "d"}
	h := &lib.Holds{Gate: d}
	// 1: a generic struct between
	v1, v2 := g1{&lib.OverBox[int]{Box: &lib.Box[int]{Gate: d, V: 1}}}, g2{lib.OverBox[string]{Box: &lib.Box[string]{Gate: d}}}
	fmt.Println(1, lib.Use(v1), "|", lib.Use(&v1), "|", lib.Use(v2), "|", lib.Use(&v2))
	// 2: a door above the interface
	df := &lib.DoorFirst{Door: lib.Door{N: "first"}, Deep: &lib.Deep{Gate: d}}
	w1, w2 := f1{&lib.PtrDoorFirst{DoorFirst: df}}, f2{df}
	fmt.Println(2, lib.Use(w1), "|", lib.Use(&w1), "|", lib.Use(w2), "|", lib.Use(&w2))
	// 3: a type defined over the struct that holds the interface
	nm := (*lib.Named)(h)
	x1, x2 := n1{&lib.OverNamed{Named: nm}}, n2{nm}
	fmt.Println(3, lib.Use(x1), "|", lib.Use(&x1), "|", lib.Use(x2), "|", lib.Use(&x2))
	// 4: three packages
	far := &lib2.Far{Holds: h}
	y1, y2 := t1{&lib2.Farther{Far: far}}, t2{far}
	fmt.Println(4, lib.Use(y1), "|", lib.Use(&y1), "|", lib.Use(y2), "|", lib.Use(&y2))
	// 5: a nil pointer in the middle
	var g lib.Gate = n1{&lib.OverNamed{}}
	fmt.Println(5, g != nil, try(func() string { return lib.Use(g) }))
	// 6: its own method of the same unexported name
	o := &own{&lib2.Farther{Far: far}, 1}
	fmt.Println(6, lib.Use(o), "|", o.lock())
}
