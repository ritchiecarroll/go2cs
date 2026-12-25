package main

import (
	"fmt"
	"unsafe"
)

type PT *int
type withPT struct { a PT; b int }
type withIP struct { a *int; b int }
type cell[T any] struct{ V T }
type Cell[T any] struct{ V T }

func genU[T any](v T) any { var l [2]cell[T]; l[1].V = v; return l[1].V }

func main() {
	s := [3]string{"a", "b", "c"}
	p := (*[2]string)(unsafe.Pointer(&s))
	*p = [2]string{"x", "y"}
	fmt.Printf("%q\n", s)
	t := [3]string{"a", "b", "c"}
	q := (*[2]string)(t[:2])
	*q = [2]string{"x", "y"}
	fmt.Printf("%q %d %v\n", t, len(q[:]), any(q) == any(&t))
	n := 7
	w := withPT{&n, 5}
	v := withIP{(*int)(w.a), w.b}
	fmt.Println(*v.a, v.b)
	m := map[string]*Cell[[2]int]{"k": {V: [2]int{1, 2}}}
	y := m["k"]
	fmt.Println(y.V, genU(4))
	const (
		A = iota
		B
	)
	idx := 5
	fmt.Println(A, B, idx)
}
