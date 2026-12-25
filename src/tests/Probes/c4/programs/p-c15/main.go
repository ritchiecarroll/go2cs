package main

import (
	"c15/lib"
	"fmt"
)

type T5 struct {
	lib.Mid
	x5 int
}
type T8 struct{ T5 }
type T3 struct {
	lib.Str
	x3 int
}
type T14 struct {
	*T3
	*T8
	x14 int
}

func main() {
	t := T14{&T3{"s", 1}, &T8{T5{lib.Mid{V: lib.V{N: "v"}, T: lib.T{Z: 2}}, 3}}, 4}
	var e lib.E = t
	n, err := e.Num(3)
	fmt.Println(e.Dec(), n, err)
	e = &t
	fmt.Println(e.Dec())
}
