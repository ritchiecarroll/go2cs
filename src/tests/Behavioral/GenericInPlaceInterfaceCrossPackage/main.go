package main

import (
	"fmt"

	"GenericInPlaceInterfaceCrossPackage/slots"
)

type ints struct{ n int }

func (i *ints) Get() int { return i.n }

type word string

func (w word) Get() string { return string(w) }

type names map[string]int

func (n names) Lookup(key string) (int, bool) {
	v, ok := n[key]
	return v, ok
}

type cell[T any] struct{ v T }

func (c *cell[T]) Get() T { return c.v }

type Getter[T any] interface{ Get() T }

func hold[T any](v T) slots.Held[T] {
	return slots.Held[T]{Src: &cell[T]{v}}
}

func pass[T any](s interface{ Get() T }) T { return slots.Read[T](s) }

func through[T any](s Getter[T]) T { return slots.Wrap[T](s).Src.Get() }

func main() {
	h := slots.Held[int]{Src: &ints{1}}
	fmt.Println(h.Src.Get(), slots.Read[int](&ints{2}))
	fmt.Println(slots.Read[string](word("w")), slots.Wrap[string](word("x")).Src.Get())

	t := slots.Table[string, int]{Src: names{"a": 3}}
	v, ok := t.Src.Lookup("a")
	fmt.Println(v, ok)

	fmt.Println(hold("s").Src.Get(), hold(4).Src.Get(), pass[int](&ints{5}), through[int](&ints{6}))

	var g interface{ Get() int } = &ints{7}
	h.Src = g
	fmt.Println(h.Src.Get(), slots.Read[int](g))

	g = h.Src
	fmt.Println(g.Get(), g == h.Src)

	var n Getter[int] = h.Src
	h.Src = n
	fmt.Println(n.Get(), h.Src.(*ints).n)

	if s, ok := any(&ints{8}).(interface{ Get() int }); ok {
		h.Src = s
	}
	fmt.Println(h.Src.Get())
}
