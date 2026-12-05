package main

import "fmt"

// A receiver's type parameter may be the blank identifier: the method needs the
// receiver type to be generic but never names the type argument.

type Box[T any] struct{ v T }

// A blank type parameter beside a blank value parameter.
func (b Box[_]) Kind(_ int) string { return "box" }

// A blank type parameter on a pointer receiver, with a discard in the body.
func (b *Box[_]) Count() int {
	n := 0
	for range 3 {
		n++
	}
	_ = n
	return n
}

type Pair[K comparable, V any] struct {
	k K
	v V
}

// Every type parameter blank.
func (p Pair[_, _]) Name() string { return "pair" }

// One blank, one named.
func (p Pair[_, V]) Value() V { return p.v }

func main() {
	b := Box[string]{"x"}
	fmt.Println(b.Kind(1), b.Count())
	f := Box[float64]{2.5}
	fmt.Println(f.Kind(2), f.Count())
	p := Pair[string, int]{"a", 7}
	fmt.Println(p.Name(), p.Value())
	q := Pair[int, string]{1, "seven"}
	fmt.Println(q.Name(), q.Value())
}
