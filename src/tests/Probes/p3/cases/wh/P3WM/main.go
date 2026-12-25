package main

import (
	"fmt"

	"P3WM/lib"
)

func main() {
	for _, s := range lib.Report() {
		fmt.Println(s)
	}
	var m lib.Marker[int] = lib.Tag("x")
	var g lib.Getter[[]int] = lib.Listed[int]{Elems: []int{1}}
	var c lib.Cloner[lib.CM[string, int]] = lib.CM[string, int]{"a": 1}
	fmt.Println(m.Name(), g.Get(), c.Clone())
	var a any = lib.Tag("y")
	_, ok := a.(lib.Marker[int])
	_, ok2 := a.(lib.Marker[string])
	_, ok3 := a.(lib.Getter[[]int])
	var b any = lib.Listed[string]{}
	_, ok4 := b.(lib.Getter[[]string])
	_, ok5 := b.(lib.Getter[[]int])
	fmt.Println(ok, ok2, ok3, ok4, ok5)
	fmt.Printf("%T %T\n", m, g)
}
