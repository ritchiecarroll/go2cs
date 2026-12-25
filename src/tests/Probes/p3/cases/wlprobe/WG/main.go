package main

import (
	"fmt"

	"go2cs/P3WG/lib"
)

// A generic struct embedding the foreign generic over its own type parameter.
type genOuter[T any] struct{ lib.Box[T] }

type genPtr[T any] struct{ *lib.Box[T] }

func main() {
	g := genOuter[int]{lib.NewBox(4)}
	g.Val++
	g.Tag = 6
	fmt.Println(g.Val, g.Tag, g.Box.Note())
	s := lib.NewBox("p")
	gp := genPtr[string]{&s}
	gp.Val += "q"
	fmt.Println(s.Val, gp.Tag)
}
