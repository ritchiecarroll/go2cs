// A field of the interface's name beside the pointer embed that carries the interface.
package main

import (
	"fmt"
	"m8/lib"
)

type S13 struct {
	Tri int
	*lib.Direct
}

type S13a struct {
	Tri int
	*lib.Direct
}

func (S13a) A() string { return "own A" }

func main() {
	s := S13{7, lib.NewDirect("d")}
	fmt.Println("01", s.A(), s.B(), s.C(), s.Tri)
	var t lib.Tri = s
	fmt.Println("02", t.A(), t.B(), t.C())
	a := S13a{8, lib.NewDirect("e")}
	fmt.Println("03", a.A(), a.B(), a.C(), a.Tri)
	t = a
	fmt.Println("04", t.A(), t.B(), t.C())
	_, ok := any(a).(lib.Tri)
	fmt.Println("05", ok, a.Direct.Tri.A())
}
