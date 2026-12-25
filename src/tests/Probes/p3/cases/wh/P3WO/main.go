package main

import (
	"fmt"

	"P3WO/lib"
)

func main() {
	fmt.Println(len(lib.Report()))
	var m lib.Marker[int] = lib.Tag("x")
	var m2 lib.Marker[int] = lib.Tag("x")
	var n lib.Marker[string] = lib.Tag("x")
	var a, b any = m, n
	fmt.Println(m == m2, a == b, a == any(lib.Tag("x")), a == any(lib.Tag("y")))
	set := map[lib.Marker[int]]int{m: 1}
	set[m2]++
	set[lib.Tag("z")]++
	fmt.Println(len(set), set[lib.Tag("x")])
	switch v := a.(type) {
	case lib.Tag:
		fmt.Println("tag", v)
	default:
		fmt.Println("other")
	}
	t, ok := a.(lib.Tag)
	fmt.Println(t, ok)
	var g lib.Getter[[]int] = lib.Listed[int]{Elems: []int{1}}
	l, ok2 := g.(lib.Listed[int])
	_, ok3 := any(g).(lib.Getter[[]string])
	fmt.Println(len(l.Elems), ok2, ok3)
	fmt.Printf("%T %T %v\n", m, g, m)
}
