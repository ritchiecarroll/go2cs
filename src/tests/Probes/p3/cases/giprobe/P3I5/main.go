package main

import (
	"fmt"

	"P3I5/lib"
)

type item struct{ name string }

func (i item) Name() string { return i.name }

type pod struct{ name string }

func (p *pod) Name() string { return p.name }

func main() {
	a := &pod{"a"}
	fmt.Println(lib.Run[item](func(o item) string { return "cb " + o.name }, item{"i"}))
	fmt.Println(lib.Run[*pod](func(o *pod) string { o.name += "'"; return "cb " + o.name }, a), a.name)
	fmt.Println(lib.Kind[item](item{"k"}), lib.Kind[*pod](a), lib.Kind[item](a), lib.Kind[*pod](item{"k"}), lib.Kind[item](3))
}
