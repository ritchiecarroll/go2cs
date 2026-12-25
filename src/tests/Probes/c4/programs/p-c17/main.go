package main

import (
	"c17/lib"
	"fmt"
)

type inner struct{ lib.Mid }
type A struct{ x int }
type B struct{ inner }
type T struct {
	*A
	lib.Str
	*B
}

func (t T) Dec() string            { return t.B.Dec() }
func (t T) Num(i int) (int, error) { return t.B.Num(i) }

func main() {
	t := T{&A{1}, "s", &B{inner{lib.Mid{V: lib.V{N: "v"}, T: lib.T{Z: 2}}}}}
	var e lib.E = t
	n, err := e.Num(3)
	fmt.Println(e.Dec(), n, err)
	e = &t
	fmt.Println(e.Dec())
}
