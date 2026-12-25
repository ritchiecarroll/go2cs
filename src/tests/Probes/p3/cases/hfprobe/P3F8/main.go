package main

// Followups3, the swap's neighbours: a map, a struct over any type parameter, a method's own field, a closure, and
// the plain element swap that must stay as it was.

import "fmt"

type tbox[T any] struct {
	n int
	v T
}

type bag[T any] struct{ items []tbox[T] }

func (b *bag[T]) swap(i, j int) { b.items[i], b.items[j] = b.items[j], b.items[i] }

func (b bag[T]) swapped(i, j int) bag[T] {
	b.items[i], b.items[j] = b.items[j], b.items[i]
	return b
}

func mapSwap[T any](x, y T) string {
	m := map[string]tbox[T]{"a": {1, x}, "b": {2, y}}
	m["a"], m["b"] = m["b"], m["a"]
	return fmt.Sprint(m["a"], m["b"])
}

func anySwap[T any](x, y T) string {
	a, b := tbox[T]{1, x}, tbox[T]{2, y}
	pa, pb := &a, &b
	a, b = b, a
	pa.n += 10
	pb.n += 20
	return fmt.Sprint(a, b)
}

func elemSwap[E any](s []E) []E {
	s[0], s[1] = s[1], s[0]
	return s
}

func closureSwap[T any](x, y T) string {
	a, b := tbox[T]{1, x}, tbox[T]{2, y}
	f := func() { a, b = b, a }
	f()
	f()
	f()
	return fmt.Sprint(a, b)
}

func resultSwap[T any](x, y T) string {
	mk := func(n int, v T) tbox[T] { return tbox[T]{n, v} }
	a, b := mk(1, x), mk(2, y)
	a, b = mk(3, y), a
	return fmt.Sprint(a, b)
}

func arraySwap[T any](x, y T) string {
	arr := [2]tbox[T]{{1, x}, {2, y}}
	i, j := 0, 1
	arr[i], arr[j] = arr[j], arr[i]
	return fmt.Sprint(arr)
}

func main() {
	fmt.Println("map swap:", mapSwap(1, 2), mapSwap([2]int{1}, [2]int{2}))
	fmt.Println("any swap:", anySwap("x", "y"), anySwap([2]int{1}, [2]int{2}))
	fmt.Println("element swap:", elemSwap([]int{1, 2}), elemSwap([][2]int{{1}, {2}}), elemSwap([]tbox[[2]int]{{1, [2]int{1}}, {2, [2]int{2}}}))
	fmt.Println("closure swap:", closureSwap(1, 2), closureSwap([2]int{1}, [2]int{2}))
	fmt.Println("result swap:", resultSwap(1, 2), resultSwap([2]int{1}, [2]int{2}))
	fmt.Println("array swap:", arraySwap(1, 2), arraySwap([2]int{1}, [2]int{2}))
	b := &bag[[2]int]{items: []tbox[[2]int]{{1, [2]int{1}}, {2, [2]int{2}}}}
	first := &b.items[0]
	b.swap(0, 1)
	first.n += 10
	fmt.Println("method swap:", b.items, b.swapped(0, 1).items, b.items)
	c := &bag[string]{items: []tbox[string]{{1, "x"}, {2, "y"}}}
	c.swap(0, 1)
	fmt.Println("method swap string:", c.items)
}
