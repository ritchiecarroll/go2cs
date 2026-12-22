package main

import (
	"fmt"
	"reflect"
)

type point struct{ x, _, y int }

type mixed struct {
	name string
	_    string
	_    [2]int
	_    *int
	_    any
	size int
}

type outer struct {
	_ point
	p point
}

// A defined type over a struct, and a generic struct.
type place point

type pair[T comparable] struct{ first, _, second T }

// A field spelled with two underscores is an ordinary one.
type scored struct {
	n  int
	__ int
}

func noted(s string, v int) int {
	fmt.Println("evaluated", s)
	return v
}

// A blank field given a value in a literal does not keep it, and no comparison sees it.
func main() {
	a, b := point{1, 2, 3}, point{1, 9, 3}
	fmt.Println(a, b, a == b, any(a) == any(b))
	fmt.Println(len(map[point]string{a: "a", b: "b"}))
	fmt.Println(point{noted("x", 1), noted("blank", 5), noted("y", 3)} == a)

	n := 4
	m := mixed{"m", "hidden", [2]int{1, 2}, &n, 7, 5}
	fmt.Printf("%+v %v\n", m, m == mixed{name: "m", size: 5})

	o := outer{point{1, 2, 3}, point{4, 5, 6}}
	fmt.Println(o, o == outer{p: point{x: 4, y: 6}})
	fmt.Println(reflect.ValueOf(a).Field(1).Int(), struct{ a, _ int }{1, 2})

	fmt.Println(place{1, 2, 3}, place{1, 2, 3} == place{1, 7, 3}, pair[string]{"a", "b", "c"}, pair[int]{1, 2, 3} == pair[int]{1, 4, 3})
	fmt.Println(scored{1, 2}, scored{1, 2} == scored{1, 3}, scored{1, 2}.__)

	list := []point{{1, 2, 3}, {4, 5, 6}}
	p := &point{7, 8, 9}
	c := *p
	fmt.Println(list, *p, c == *p)
}
