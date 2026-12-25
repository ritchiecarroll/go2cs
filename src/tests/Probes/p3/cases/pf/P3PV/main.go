package main

import (
	"fmt"

	"P3PV/lib"
)

type M10 struct{ N int }

type M16 struct {
	lib.A10
	lib.AD14
	*M10
	id int
}

type MD18 M16

func (v MD18) Kind() string { return "method:" + v.A10.Kind }

type md19 MD18

func main() {
	x := md19{A10: lib.A10{K: lib.K{Kind: "field"}}, AD14: lib.AD14{Name: "n"}, M10: &M10{3}, id: 5}
	fmt.Println(1, x.Kind, x.Name, x.N, x.id)
	x.Kind = "w"
	x.N++
	x.id += 2
	fmt.Println(2, x.Kind, x.A10.Kind, MD18(x).Kind(), x.N, x.id)
	p := &x
	p.Kind += "!"
	fmt.Println(3, p.Kind, MD18(*p).Kind(), M16(x).Kind)
	y := MD18(x)
	f := y.Kind
	fmt.Println(4, f(), y.A10.Kind, y.Name)
}
