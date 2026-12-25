package main

import "fmt"

func box[T any](v T) any { return v }

type H struct {
	B chan int
	R <-chan int
	S chan<- int
}

func main() {
	var b chan int
	var r <-chan int
	var s chan<- int
	fmt.Println("vars", any(b) == any(r), any(b) == any(s), any(r) == any(s), any(b) == any(b))
	fmt.Println("lits", any((chan int)(nil)) == any((<-chan int)(nil)), any((chan int)(nil)) == any((chan<- int)(nil)))
	h := H{}
	fmt.Println("fields", any(h.B) == any(h.R), any(h.B) == any(h.S), any(h.R) == any(h.S))
	fmt.Println("boxed", box(b) == box(r), box(b) == any(r), box(r) == any(b), box(r) == box(s))
	m := map[any]int{b: 1, r: 2, s: 3}
	fmt.Println("map", len(m), m[b], m[r], m[s], m[box(b)])
	c := make(chan int)
	r, s = c, c
	fmt.Println("made", any(c) == any(r), any(c) == any(s), any(r) == any(s), box(c) == any(r), box(r) == any(r), box(r) == box(s))
	m = map[any]int{c: 1, r: 2, s: 3}
	fmt.Println("map made", len(m), m[c], m[r], m[s], m[box(r)])
}
