package main

import (
	"fmt"

	"example.com/probe/lib"
	"example.com/probe/lib2"
)

type pair[T any] struct {
	lib.HoldsLocker
	lib.HoldsNamer
	v T
}
type named[T any] struct {
	lib.NamedBig
	v T
}
type point[T any] struct {
	*lib.NamedBig
	v []T
}
type useAsk[T any] struct {
	lib2.NamedBigAsks
	v T
}
type over pair[string]
type below struct{ *pair[int] }

func main() {
	d := lib.Door{N: "d"}
	p := pair[int]{lib.HoldsLocker{Locker: lib.Key{}}, lib.HoldsNamer{Namer: d}, 1}
	n := named[string]{lib.NamedBig{Big: d}, "v"}
	q := point[int]{&n.NamedBig, nil}
	fmt.Println(lib.Use(p), lib.Use(&p), lib.Use(n), lib.Use(&n), lib.Use(q), lib.Use(&q))
	u := useAsk[int]{lib2.NamedBigAsks{BigAsks: lib2.Asker{N: "q"}}, 1}
	fmt.Println(lib2.Ask[int](u, 1), lib2.Ask[int](&u, 2))
	o, b := over{p.HoldsLocker, p.HoldsNamer, "o"}, below{&p}
	fmt.Println(lib.Use(o), lib.Use(&o), lib.Use(b), lib.Use(&b))
}
