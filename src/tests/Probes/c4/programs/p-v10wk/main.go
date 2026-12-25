package main

import "fmt"

type entry[T any] struct{ V T }
type getter[T any] interface{ Get() T }
type G[T any] map[string]entry[T]
type result struct{ Y int }
type FN map[string]func(int) result
type Box[T any] struct{ v T }
type pnt struct{ X int }
type BS = Box[pnt]

func (b Box[T]) Get() T { return b.v }
func f[T any](b Box[T]) T { type L [2]entry[T]; var l L; l[0].V = b.v; fmt.Println(l); return getter[T](b).Get() }

func main() {
	fmt.Println(G[int]{"a": {1}}, f(Box[int]{1}), BS{pnt{1}}, Box[struct{ X int }]{struct{ X int }{2}})
	fmt.Println(FN{"a": func(i int) result { return result{i} }}["a"](3))
}
