// Another package's self-referential constraints, instantiated here at this package's pointers: a heap that holds them, a
// variadic minimum, a tree whose constraint hands out its children, and a type here that embeds the heap under a constraint
// written in place.
package main

import (
	"fmt"

	"SelfConstraintCrossPackage/lib"
)

type item struct{ n int }

func (a *item) Less(b *item) bool { return a.n < b.n }

type dir struct {
	size int
	sub  []*dir
}

func (d *dir) Children() []*dir { return d.sub }
func (d *dir) Weight() int      { return d.size }

type queue[T interface{ Less(T) bool }] struct {
	lib.Heap[T]
	last map[string]T
}

func biggest[T interface{ Less(T) bool }](s []T) (m T) {
	m = s[0]
	for _, v := range s {
		if m.Less(v) {
			m = v
		}
	}
	return
}

type num int

func (a num) Less(b num) bool { return a < b }

func main() {
	h := &lib.Heap[*item]{}
	for _, n := range []int{5, 3, 4} {
		h.Push(&item{n})
	}
	fmt.Println(h.Top().n, h.Items[1].n, len(h.Items))
	fmt.Println(lib.MinOf(h.Items...).n, lib.MinOf(&item{9}, &item{8}).n, lib.Min(h.Items[1], h.Items[2]).n)
	d := &dir{1, []*dir{{2, nil}, {3, []*dir{{4, nil}}}}}
	fmt.Println(lib.Sum(d))
	q := &queue[*item]{last: map[string]*item{}}
	q.Push(&item{2})
	q.last["a"] = q.Top()
	q.last["a"].n++
	fmt.Println(q.Top().n, q.Items[0] == q.last["a"])
	fmt.Println(biggest(h.Items).n, biggest([]num{1, 4, 2}))
	var hn lib.Heap[num]
	hn.Push(2)
	hn.Push(1)
	fmt.Println(hn.Items, lib.MinOf[num](3, 2))
}
