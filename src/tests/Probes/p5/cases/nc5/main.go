package main

import "fmt"

func eq[T comparable](a, b T) bool              { return any(a) == any(b) }
func box[T any](a T) any                        { return a }
func is[T any](a T) bool                        { _, ok := any(a).(<-chan int); return ok }
func zero[T any]() any                          { var z T; return z }
func has[T comparable](m map[any]int, k T) bool { _, ok := m[k]; return ok }

type St[T any] struct{ m map[any]T }

func (s *St[T]) put(k any, v T) { s.m[k] = v }

func main() {
	var r <-chan int
	b := make(chan int)
	var set <-chan int = b
	fmt.Println("eq", eq(r, r), eq(set, set), eq(r, set))
	fmt.Println("box", box(r) == any(r), box(r) == box(r), box(set) == any(set))
	fmt.Println("is", is(r), is(set))
	fmt.Println("nil literal", box((<-chan int)(nil)) == any(r), is((<-chan int)(nil)))
	fmt.Println("map", has(map[any]int{any(r): 1}, r), has(map[any]int{any(set): 1}, set))
	s := make([]<-chan int, 1)
	fmt.Println("elem", box(s[0]) == any(r), is(s[0]))
	m := map[string]<-chan int{}
	fmt.Println("miss", box(m["x"]) == any(r), is(m["x"]), any(m["x"]) == any(r))
	var w struct{ C <-chan int }
	fmt.Println("field", box(w.C) == any(r), is(w.C))
}
