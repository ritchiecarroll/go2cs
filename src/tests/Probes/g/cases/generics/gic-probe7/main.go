package main

import (
	"fmt"

	"example.com/xord/lib"
)

type age int

func (a age) Less(b age) bool { return a < b }

type node struct{ k int }

func (n *node) Less(o *node) bool { return n.k < o.k }

type wrap[E any] struct{ n int }

func (w wrap[E]) Less(o wrap[E]) bool { return w.n < o.n }

func main() {
	fmt.Println(lib.Ord[age]{V: 3}.Below(5), lib.Ord[age]{V: 3}.Below(2))
	fmt.Println(lib.Ord[*node]{V: &node{1}}.Below(&node{0}), lib.Ord[*node]{V: &node{1}}.Below(&node{4}))
	fmt.Println(lib.Ord[wrap[string]]{V: wrap[string]{2}}.Below(wrap[string]{5}))
	fmt.Println(lib.Min(age(5), age(3)))
	fmt.Println(lib.Ord2[age]{V: 3}.Below(5), lib.Ord2[*node]{V: &node{1}}.Below(&node{0}), lib.Ord2[wrap[string]]{V: wrap[string]{2}}.Below(wrap[string]{5}))
}
