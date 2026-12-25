package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type outer struct {
	inner
	w int
}

type ch struct{ arr [2]outer }

func (h *ch) leaf(i, v int) {
	q := &h.arr[i].w
	*q = v
}

func (h *ch) elem(i, v int) {
	q := &h.arr[i]
	q.w = v
}

func (h *ch) call(i, v int) { h.arr[i].Set(v) }

type gh[A ~[2]outer] struct{ arr A }

func (h *gh[A]) leaf(i, v int) {
	q := &h.arr[i].w
	*q = v
}

func (h *gh[A]) elem(i, v int) {
	q := &h.arr[i]
	q.w = v
}

func (h *gh[A]) call(i, v int) { h.arr[i].Set(v) }

func (h *gh[A]) value(i, v int) func(int) { return h.arr[i].Set }

type gc[T any] struct {
	arr [2]outer
	t   T
}

func (h *gc[T]) leaf(i, v int) {
	q := &h.arr[i].w
	*q = v
}

func main() {
	var c ch
	c.leaf(0, 1)
	c.elem(1, 2)
	c.call(0, 3)
	fmt.Println(c)
	g := gh[[2]outer]{arr: [2]outer{{inner{0}, 0}, {inner{0}, 0}}}
	g.leaf(0, 1)
	g.elem(1, 2)
	g.call(0, 3)
	g.value(1, 0)(4)
	fmt.Println(g)
	k := gc[int]{arr: [2]outer{{inner{0}, 0}, {inner{0}, 0}}}
	k.leaf(0, 5)
	fmt.Println(k)
}
