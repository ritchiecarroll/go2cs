package main

import "fmt"

type Ord[T interface{ Less(T) bool }] struct{ v T }

func (o Ord[T]) Below(t T) bool { return o.v.Less(t) }

type Lesser[T any] interface{ Less(T) bool }

type Ord2[T Lesser[T]] struct{ v T }

func (o Ord2[T]) Below(t T) bool { return o.v.Less(t) }

type age int

func (a age) Less(b age) bool { return a < b }

type node struct{ k int }

func (n *node) Less(o *node) bool { return n.k < o.k }

type wrap[E any] struct{ n int }

func (w wrap[E]) Less(o wrap[E]) bool { return w.n < o.n }

func main() {
	a := Ord[age]{v: 3}
	b := Ord[*node]{v: &node{1}}
	c := Ord[wrap[string]]{v: wrap[string]{2}}
	d := Ord[wrap[int]]{v: wrap[int]{7}}
	a2 := Ord2[age]{v: 3}
	b2 := Ord2[*node]{v: &node{1}}
	c2 := Ord2[wrap[string]]{v: wrap[string]{2}}
	var l Lesser[wrap[string]] = wrap[string]{1}
	fmt.Println(a.Below(5), b.Below(&node{0}), c.Below(wrap[string]{5}), d.Below(wrap[int]{3}))
	fmt.Println(a2.Below(5), b2.Below(&node{0}), c2.Below(wrap[string]{5}), l.Less(wrap[string]{2}))
}
