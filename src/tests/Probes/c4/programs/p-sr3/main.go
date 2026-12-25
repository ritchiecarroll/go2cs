package main

import (
	"fmt"
	"sync/atomic"
)

type conn struct {
	n    int
	hits atomic.Int64
}
type session struct{ *conn }
type handler struct{ session }

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	f()
}
func viaVar() { var h handler; p := &h.n; fmt.Println("taken"); *p = 1 }
func viaPtr() { h := &handler{}; p := &h.n; fmt.Println("taken"); *p = 1 }
func viaMV()  { h := &handler{}; f := h.hits.Add; fmt.Println("taken"); f(1) }
func viaSes() { h := &session{}; p := &h.n; fmt.Println("taken"); *p = 1 }
func viaVarS() { var h session; p := &h.n; fmt.Println("taken"); *p = 1 }

type S[T any] struct{ s []T }

func (s *S[T]) at(i int) any { return s.s[i] }
func mk[T any]() any         { return make([]T, 1)[0] }
func rc[T any]() any         { c := make(chan T); close(c); return <-c }
func is2(v any) bool         { _, ok := v.([2]int); return ok }
func is3(v any) bool         { _, ok := v.([3]int); return ok }

func main() {
	try("var", viaVar)
	try("ptr", viaPtr)
	try("mv", viaMV)
	try("ses", viaSes)
	try("ses var", viaVarS)
	x := mk[[3]int]()
	fmt.Println("mk", is2(x), is3(x))
	try("rc", func() { x := rc[[3]int](); fmt.Println("rc", is2(x), is3(x)) })
	x = (&S[[3]int]{make([][3]int, 1)}).at(0)
	fmt.Println("at", is2(x), is3(x))
	c := make(chan [3]int)
	close(c)
	x = <-c
	fmt.Println("chan", is2(x), is3(x))
	x, _ = <-c
	fmt.Println("chan2", is2(x), is3(x))
	var m map[string][3]int
	x = m["a"]
	fmt.Println("map", is2(x), is3(x))
	_, ok := any([][3]int(nil)).([][2]int)
	_, ok2 := any([][][3]int{nil}).([][][2]int)
	_, ok3 := any([][][3]int{{}}).([][][2]int)
	_, ok4 := any((*[3]int)(nil)).(*[2]int)
	_, ok5 := any(map[string][3]int{}).(map[string][2]int)
	_, ok6 := any(make(chan [3]int)).(chan [2]int)
	fmt.Println(ok, ok2, ok3, ok4, ok5, ok6)
	var s [][3]int
	y := any(s)
	_, ok = y.([][2]int)
	t := [][][3]int{nil}
	y = t
	_, ok2 = y.([][][2]int)
	t = append(t, nil)
	y = t[1:]
	_, ok3 = y.([][][2]int)
	u := make([][][3]int, 2)
	y = u
	_, ok4 = y.([][][2]int)
	y = u[0]
	_, ok5 = y.([][2]int)
	fmt.Println(ok, ok2, ok3, ok4, ok5)
	func(v any) { switch v.(type) { case [2]int: fmt.Println("2"); case [3]int: fmt.Println("3") } }(x)
}
