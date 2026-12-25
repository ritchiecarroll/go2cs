package main

import (
	"fmt"

	"P3NT4/lib"
)

type NP *lib.Node

func local[T interface {
	*lib.Node
	lib.Cmp
}](p T) int {
	return lib.Read(p) + (*p).V
}

func main() {
	x := 0
	lib.Inc(&x)
	lib.Inc[*int](&x)
	f := lib.Inc[*int]
	f(&x)
	fmt.Println(x)
	n := &lib.Node{V: 4}
	var np NP = &lib.Node{V: 5}
	fmt.Println(lib.Read(n), lib.Read(np), local(n))
	var s string
	lib.Set(&s, "set")
	lib.Set[int, *int](&x, 9)
	fmt.Println(s, x)
	fmt.Println(lib.Hold[*lib.Node]{P: n}.Read(), lib.HoldApx[NP]{P: np}.Read(), lib.HoldApx[*lib.Node]{P: n}.Read())
}
