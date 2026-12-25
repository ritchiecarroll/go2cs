package main

import "fmt"

type S struct {
	id [3]int
	n  int
}
type Box[T any] struct{ v T }

func zeros[T any](n int) []T { return make([]T, n) }
func fresh[T any]() *T       { return new(T) }

func main() {
	zs := zeros[S](2)
	n := 0
	for range zs[0].id {
		n++
	}
	fmt.Println(zs[0], len(zs[0].id), zs[0] == S{}, n)
	var b Box[S]
	fmt.Println(b, b.v == S{}, len(b.v.id))
	m := map[string]Box[S]{}
	fmt.Println(m["x"].v.id, m["x"] == Box[S]{v: S{}})
	za := zeros[[3]int](1)
	fmt.Println(za[0], len(za[0]), za[0] == [3]int{})
	p := fresh[S]()
	fmt.Println(*p, len(p.id), *p == S{})
	bs := make([]Box[S], 1)
	fmt.Println(bs[0].v.id, fmt.Sprint(bs[0]) == fmt.Sprint(Box[S]{}))
}
